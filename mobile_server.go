package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const beaconPort = 48040
const question = "M40-LOCAL/1?"

var encoding = base64.RawURLEncoding

type identity struct {
	Certificate, Key []byte
	Access           string
}

func fingerprint(cert []byte) string { h := sha256.Sum256(cert); return encoding.EncodeToString(h[:]) }
func credentials(dir string) (identity, error) {
	file := filepath.Join(dir, "mobile-server.json")
	var id identity
	raw, err := os.ReadFile(file)
	if err == nil {
		if json.Unmarshal(raw, &id) != nil || len(id.Access) != 43 || len(id.Certificate) == 0 {
			return id, errors.New("Повреждён ключ сервера Android.")
		}
		return id, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return id, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return id, err
	}
	id.Key, err = x509.MarshalECPrivateKey(key)
	if err != nil {
		return id, err
	}
	now := time.Now()
	cert := &x509.Certificate{SerialNumber: big.NewInt(now.UnixNano()), NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	id.Certificate, err = x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		return id, err
	}
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		return id, err
	}
	id.Access = encoding.EncodeToString(secret)
	return id, store(file, id)
}
func (a *app) mobileHandler(access string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.Method != "POST" || !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/pair" || r.URL.Path == "/api/discover" || strings.HasPrefix(r.URL.Path, "/api/phone") {
			http.Error(w, "denied", 403)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+access)) != 1 {
			http.Error(w, "login", 401)
			return
		}
		if r.URL.Path == "/api/hello" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"Version":1}`))
			return
		}
		r.Host = a.host
		r.Header.Set("Authorization", "Bearer "+a.key)
		r.Header.Set("Origin", "http://"+a.host)
		a.ServeHTTP(w, r)
	})
}
func (a *app) mobileServer(addr string) (func(), error) {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil || !ap.Addr().Is4() || !ap.Addr().IsPrivate() || ap.Port() == 0 {
		return nil, errors.New("Для Android нужен локальный IPv4 компьютера и порт.")
	}
	id, err := credentials(a.dir)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParseECPrivateKey(id.Key)
	if err != nil {
		return nil, err
	}
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{id.Certificate}, PrivateKey: key}}}
	l, err := tls.Listen("tcp4", ap.String(), tlsCfg)
	if err != nil {
		return nil, err
	}
	srv := &http.Server{Handler: a.mobileHandler(id.Access), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go func() {
		if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("Подключение Android остановлено.")
		}
	}()
	pin := fingerprint(id.Certificate)
	fmt.Printf("Личная ссылка для Android (храните в секрете)\nm40://%s/#%s.%s\n", ap, pin, id.Access)
	stop := announce(ap, pin)
	return func() { stop(); srv.Close() }, nil
}

func announce(ap netip.AddrPort, pin string) func() {
	var prefix netip.Prefix
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		p, e := netip.ParsePrefix(a.String())
		if e == nil && p.Addr() == ap.Addr() {
			prefix = p
			break
		}
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: beaconPort})
	if err != nil || !prefix.IsValid() {
		if conn != nil {
			conn.Close()
		}
		fmt.Println("Автопоиск сервера недоступен. Используйте личную ссылку.")
		return func() {}
	}
	answer := []byte("M40-LOCAL/1 " + strconv.Itoa(int(ap.Port())) + " " + pin)
	go func() {
		var buf [64]byte
		var last time.Time
		for {
			n, from, e := conn.ReadFromUDPAddrPort(buf[:])
			if e != nil {
				return
			}
			if !prefix.Contains(from.Addr().Unmap()) || string(buf[:n]) != question || time.Since(last) < 100*time.Millisecond {
				continue
			}
			last = time.Now()
			conn.WriteToUDPAddrPort(answer, from)
		}
	}()
	return func() { conn.Close() }
}
