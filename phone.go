package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/akruglikov/m40-local/internal/miio"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type endpoint struct{ Address, Pin, Access string }
type preference struct {
	Mode   string
	Server endpoint
}
type savedImage struct {
	When string
	PNG  []byte
}
type phone struct {
	mu     sync.Mutex
	wifi   netip.Prefix
	dir    string
	pref   preference
	box    cipher.AEAD
	active string
	client *http.Client
	remote endpoint
}

func seal(box cipher.AEAD, label string, data []byte) (string, error) {
	nonce := make([]byte, box.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return encoding.EncodeToString(box.Seal(nonce, nonce, data, []byte(label))), nil
}
func unseal(box cipher.AEAD, label, encoded string) ([]byte, error) {
	b, err := encoding.DecodeString(encoded)
	n := box.NonceSize()
	if err != nil || len(b) < n {
		return nil, errors.New("Повреждены защищённые данные телефона.")
	}
	return box.Open(nil, b[:n], b[n:], []byte(label))
}
func newPhone(dir, wifi string, secret []byte) (*phone, error) {
	c, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	box, err := cipher.NewGCM(c)
	if err != nil {
		return nil, err
	}
	ph := &phone{dir: dir, box: box}
	if wifi != "" {
		prefix, e := netip.ParsePrefix(wifi)
		if e != nil || !prefix.Addr().Is4() || !prefix.Addr().IsPrivate() || prefix.Bits() < 8 || prefix.Bits() > 30 {
			return nil, errors.New("Нужна частная сеть Wi-Fi с IPv4.")
		}
		ph.wifi = prefix
	}
	b, err := os.ReadFile(filepath.Join(dir, "phone.json"))
	if errors.Is(err, os.ErrNotExist) {
		return ph, nil
	}
	var s string
	if err != nil || json.Unmarshal(b, &s) != nil {
		return nil, errors.New("Профиль телефона недоступен.")
	}
	raw, err := unseal(box, "phone", s)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &ph.pref); err != nil {
		return nil, err
	}
	return ph, nil
}
func (ph *phone) save(pref preference) error {
	b, err := json.Marshal(pref)
	if err != nil {
		return err
	}
	data, err := seal(ph.box, "phone", b)
	if err != nil {
		return err
	}
	if err = store(filepath.Join(ph.dir, "phone.json"), data); err != nil {
		return err
	}
	ph.pref = pref
	return nil
}
func (ph *phone) allowed(addr string) bool {
	ap, err := netip.ParseAddrPort(addr)
	return err == nil && ap.Addr().IsPrivate() && ph.wifi.Contains(ap.Addr()) && ap.Addr() != ph.wifi.Addr() && ap.Port() > 0
}

var badLink = errors.New("Вставьте полную личную ссылку m40:// из консоли сервера в этой сети.")

func (ph *phone) parseLink(raw string) (endpoint, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "m40" || u.User != nil || u.Path != "/" || u.RawQuery != "" || !ph.allowed(u.Host) {
		return endpoint{}, badLink
	}
	pin, access, ok := strings.Cut(u.Fragment, ".")
	if !ok {
		return endpoint{}, badLink
	}
	for _, v := range []string{pin, access} {
		if b, e := encoding.DecodeString(v); e != nil || len(b) != 32 {
			return endpoint{}, badLink
		}
	}
	return endpoint{u.Host, pin, access}, nil
}

func (ph *phone) find() []endpoint {
	found := []endpoint{}
	if !ph.wifi.IsValid() {
		return found
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ph.wifi.Addr().AsSlice()})
	if err != nil {
		return found
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(1300 * time.Millisecond))
	if _, err = conn.WriteToUDPAddrPort([]byte(question), netip.AddrPortFrom(miio.Broadcast(ph.wifi), beaconPort)); err != nil {
		return found
	}
	var buf [180]byte
	for len(found) < 16 {
		n, from, err := conn.ReadFromUDPAddrPort(buf[:])
		if err != nil {
			break
		}
		fields := strings.Fields(string(buf[:n]))
		if len(fields) != 3 || fields[0] != "M40-LOCAL/1" || len(fields[2]) != 43 || from.Port() != beaconPort {
			continue
		}
		address := net.JoinHostPort(from.Addr().Unmap().String(), fields[1])
		if ph.allowed(address) {
			found = append(found, endpoint{Address: address, Pin: fields[2]})
		}
	}
	return found
}

func pinnedClient(pin string) *http.Client {
	// This local service has a self-signed certificate. Trust only the exact
	// certificate transferred by the owner, never one received in a broadcast.
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(state tls.ConnectionState) error {
		if len(state.PeerCertificates) != 1 || fingerprint(state.PeerCertificates[0].Raw) != pin {
			return errors.New("Сертификат сервера изменился.")
		}
		cert := state.PeerCertificates[0]
		if time.Now().Before(cert.NotBefore) || time.Now().After(cert.NotAfter) {
			return errors.New("Проверьте дату сертификата.")
		}
		return nil
	}}
	tr := &http.Transport{TLSClientConfig: cfg, DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext, TLSHandshakeTimeout: 3 * time.Second, IdleConnTimeout: 20 * time.Second}
	return &http.Client{Transport: tr, Timeout: 32 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func sendPhone(ctx context.Context, c *http.Client, s endpoint, path string, b io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", "https://"+s.Address+path, b)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.Access)
	return c.Do(req)
}

var noServer = errors.New("Сохранённый сервер недоступен или его ключ изменился. Управление с телефона автоматически не включается.")

func (ph *phone) connect(s endpoint) error {
	if !ph.allowed(s.Address) {
		return noServer
	}
	c := pinnedClient(s.Pin)
	res, err := sendPhone(context.Background(), c, s, "/api/hello", strings.NewReader("{}"))
	if err != nil {
		return noServer
	}
	defer res.Body.Close()
	var hello struct{ Version int }
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 128)).Decode(&hello) != nil || hello.Version != 1 {
		c.CloseIdleConnections()
		return noServer
	}
	if err = ph.save(preference{Mode: "server", Server: s}); err != nil {
		c.CloseIdleConnections()
		return err
	}
	ph.remote = s
	ph.client = c
	ph.active = "server"
	return nil
}
func (ph *phone) choose(b input, a *app) (any, error) {
	if ph.active != "" && b.Action != "menu" {
		return nil, errors.New("Сначала вернитесь к выбору режима.")
	}
	pref := ph.pref
	if b.Action == "menu" {
		if ph.client != nil {
			ph.client.CloseIdleConnections()
			ph.client = nil
		}
		if ph.active == "direct" {
			a.watch.stop()
		}
		ph.active = ""
	}
	if b.Action == "forget" {
		file := filepath.Join(ph.dir, "cached-"+pref.Server.Pin+".json")
		if pref.Server.Pin != "" {
			if e := os.Remove(file); e != nil && !errors.Is(e, os.ErrNotExist) {
				return nil, e
			}
		}
		pref.Server = endpoint{}
		if pref.Mode == "server" {
			pref.Mode = ""
		}
		ph.remote = endpoint{}
		if err := ph.save(pref); err != nil {
			return nil, err
		}
	}
	info := map[string]any{"Mode": pref.Mode, "Known": pref.Server.Address, "Wifi": ph.wifi.IsValid(), "Paired": a.p.ID != 0}
	if !ph.wifi.IsValid() || b.Action == "menu" || b.Action == "forget" || b.Action == "info" {
		return info, nil
	}
	switch b.Action {
	case "search":
		servers := ph.find()
		var addresses []string
		for _, s := range servers {
			addresses = append(addresses, s.Address)
		}
		info["Servers"] = addresses
	case "direct":
		if err := ph.save(preference{Mode: "direct", Server: pref.Server}); err != nil {
			return nil, err
		}
		ph.active = "direct"
	case "server":
		if a.watch.status().Active {
			return nil, errors.New("Дождитесь завершения местной записи.")
		}
		if b.Label != "" {
			s, e := ph.parseLink(b.Label)
			if e != nil {
				return nil, e
			}
			if e = ph.connect(s); e != nil {
				return nil, e
			}
		} else {
			s := pref.Server
			if s.Pin == "" {
				return nil, badLink
			}
			if ph.connect(s) != nil {
				for _, v := range ph.find() {
					if v.Pin == s.Pin {
						v.Access = s.Access
						if ph.connect(v) == nil {
							break
						}
					}
				}
				if ph.active != "server" {
					return nil, noServer
				}
			}
		}
	default:
		return nil, badLink
	}
	info["Active"] = ph.active
	return info, nil
}
func reply(w http.ResponseWriter, value any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(409)
		value = map[string]string{"Error": err.Error()}
	}
	json.NewEncoder(w).Encode(value)
}
func (ph *phone) cachePath() string {
	if ph.pref.Mode == "server" {
		return filepath.Join(ph.dir, "cached-"+ph.pref.Server.Pin+".json")
	}
	return filepath.Join(ph.dir, "cached-local.json")
}
func (ph *phone) route(a *app, w http.ResponseWriter, r *http.Request) bool {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	path := r.URL.Path
	if path == "/api/phone" {
		var b input
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&b) != nil {
			reply(w, nil, badLink)
			return true
		}
		a.mu.Lock()
		result, e := ph.choose(b, a)
		a.mu.Unlock()
		reply(w, result, e)
		return true
	}
	if path == "/api/phone-cache" {
		var img savedImage
		if ph.pref.Mode == "direct" {
			a.mu.Lock()
			if a.plan != nil {
				img.PNG = a.plan.png
			}
			a.mu.Unlock()
		} else if ph.pref.Mode == "server" {
			raw, e := os.ReadFile(ph.cachePath())
			if e == nil {
				json.Unmarshal(raw, &img)
			}
		}
		reply(w, img, nil)
		return true
	}
	if !ph.wifi.IsValid() || ph.active == "" {
		reply(w, nil, errors.New("Подключитесь к домашней сети и выберите режим."))
		return true
	}
	if ph.active == "direct" {
		if path == "/api/schedule" {
			buf, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
			var in input
			if json.Unmarshal(buf, &in) != nil || in.Job.Enabled || in.Job.Time != "" || in.Action == "toggle" {
				reply(w, nil, errors.New("На телефоне доступны только ручные сценарии."))
				return true
			}
			r.Body = io.NopCloser(bytes.NewReader(buf))
		}
		return false
	}
	if path == "/api/pair" || path == "/api/discover" {
		reply(w, nil, errors.New("Настройте подключение робота на домашнем сервере."))
		return true
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	if err != nil {
		reply(w, nil, err)
		return true
	}
	res, e := sendPhone(r.Context(), ph.client, ph.remote, path, bytes.NewReader(b))
	if e != nil {
		reply(w, nil, noServer)
		return true
	}
	defer res.Body.Close()
	data, e := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if e != nil || len(data) >= 8<<20 {
		reply(w, nil, noServer)
		return true
	}
	if res.StatusCode == 200 && path == "/api/plan" && res.Header.Get("Content-Type") == "image/png" {
		store(ph.cachePath(), savedImage{When: time.Now().Format("02.01.2006 15:04"), PNG: data})
	}
	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(res.StatusCode)
	w.Write(data)
	return true
}
func startPhone(dir, wifi string) (*phone, *bufio.Reader, error) {
	in := bufio.NewReader(io.LimitReader(os.Stdin, 256))
	line, e := in.ReadString('\n')
	if e != nil {
		return nil, nil, e
	}
	secret, e := encoding.DecodeString(strings.TrimSpace(line))
	if e != nil || len(secret) != 32 {
		return nil, nil, fmt.Errorf("Нет ключа Android.")
	}
	ph, e := newPhone(dir, wifi, secret)
	if e == nil {
		miio.SetPhoneNetwork(ph.wifi)
	}
	return ph, in, e
}
