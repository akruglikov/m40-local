package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/akruglikov/m40-local/internal/miio"
	"github.com/akruglikov/m40-local/internal/robot"
)

//go:embed web/*
var ui embed.FS

type app struct {
	mu             sync.Mutex
	dir, host, key string
	p              profile
	last, search   time.Time
	plan           *Plan
}
type input struct {
	IP, Token, Action, Hash string
	ID                      uint32
	Task                    int
	Settings                map[string]int
	Rect                    [4]int
	Repeat                  int
}
type view struct {
	Paired bool
	IP     string
	ID     uint32
	Error  string
	State  *robot.State
	Plan   *Plan
	Ready  bool
}

func (a *app) view(s *robot.State) view {
	return view{Paired: a.p.ID != 0, IP: a.p.IP, ID: a.p.ID, State: s, Plan: a.plan, Ready: a.plan != nil && a.p.Verified && a.p.PlanHash == a.plan.Hash}
}
func (a *app) execute(path string, b input) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch path {
	case "discover":
		return miio.Discover(), nil
	case "pair":
		if a.p.ID != 0 && b.ID != 0 && a.p.ID != b.ID {
			return nil, errors.New("Для другого робота выберите новый каталог данных.")
		}
		id := a.p.ID
		if id == 0 {
			id = b.ID
		}
		if b.Token == "" {
			b.Token = a.p.Token
		}
		p, s, err := checked(b.IP, b.Token, id)
		if err != nil {
			return nil, err
		}
		if a.p.ID == p.ID {
			p.PlanHash = a.p.PlanHash
			p.Verified = a.p.Verified
		}
		if err = a.save(p); err != nil {
			return nil, err
		}
		return a.view(&s), nil
	case "state", "settings", "action", "verify-plan":
	default:
		return nil, errors.New("Неизвестный запрос.")
	}
	if a.p.ID == 0 {
		return a.view(nil), nil
	}
	c, err := a.open()
	var s robot.State
	if err == nil {
		defer c.Close()
		s, err = robot.Read(c)
	}
	if err != nil {
		if path == "state" {
			v := a.view(nil)
			v.Error = err.Error()
			return v, nil
		}
		return nil, err
	}
	switch path {
	case "state":
		return a.view(&s), nil
	case "verify-plan":
		if a.plan == nil || b.Hash != a.plan.Hash || !a.plan.Usable {
			return nil, errors.New("Невозможно подтвердить карту.")
		}
		p := a.p
		p.Verified = true
		p.PlanHash = b.Hash
		if err = a.save(p); err != nil {
			return nil, err
		}
		return a.view(&s), nil
	}
	if time.Since(a.last) < 3*time.Second {
		return nil, errors.New("Подождите несколько секунд.")
	}
	var areas [][5]int
	if path == "action" && b.Action == "areas" {
		if !a.view(nil).Ready || a.plan.Hash != b.Hash {
			return nil, errors.New("Сначала сверьте план.")
		}
		z, err := a.plan.area(b.Rect, b.Repeat)
		if err != nil {
			return nil, err
		}
		areas = append(areas, z)
	}
	a.last = time.Now()
	if path == "settings" {
		err = robot.Settings(c, s, b.Settings)
	} else {
		err = robot.Act(c, s, b.Action, b.Task, areas)
	}
	return map[string]bool{"ok": err == nil}, err
}
func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Host != a.host {
		http.Error(w, "host", 403)
		return
	}
	switch r.URL.Path {
	case "/", "/app.js", "/app.css":
		if r.Method != "GET" {
			http.Error(w, "method", 405)
			return
		}
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		http.ServeFileFS(w, r, ui, "web"+path)
		return
	}
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if a.key == "" || subtle.ConstantTimeCompare([]byte(auth), []byte(a.key)) != 1 {
		http.Error(w, "login", 401)
		return
	}
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "http://"+a.host || !strings.HasPrefix(r.URL.Path, "/api/") {
		http.Error(w, "origin", 403)
		return
	}
	if r.URL.Path == "/api/plan" && a.plan != nil {
		w.Header().Set("Content-Type", "image/png")
		w.Write(a.plan.png)
		return
	}
	var b input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if dec.Decode(&b) != nil || dec.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "body", 400)
		return
	}
	data, err := a.execute(strings.TrimPrefix(r.URL.Path, "/api/"), b)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(409)
		data = map[string]string{"Error": err.Error()}
	}
	json.NewEncoder(w).Encode(data)
}
func run() error {
	dir := flag.String("data", "", "Private data directory (default: user config/m40-local)")
	addr := flag.String("listen", "127.0.0.1:8040", "Exact private IPv4 or loopback, with port")
	discover := flag.Bool("discover", false, "Discover local miIO devices and exit")
	check := flag.String("check", "", "Read-only status check of IP using token on stdin, no files written")
	pair := flag.String("pair", "", "Pair IP using token on stdin and exit")
	flag.Parse()
	if *discover {
		return json.NewEncoder(os.Stdout).Encode(miio.Discover())
	}
	if *check != "" || *pair != "" {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, 128))
		if err != nil {
			return err
		}
		if *check != "" {
			_, s, err := checked(*check, string(b), 0)
			if err != nil {
				return err
			}
			return json.NewEncoder(os.Stdout).Encode(s)
		}
		if err = prepare(dir); err != nil {
			return err
		}
		p, err := load(filepath.Join(*dir, "profile.json"))
		if err != nil {
			return err
		}
		a := &app{dir: *dir, p: p}
		_, err = a.execute("pair", input{IP: *pair, Token: string(b)})
		if err == nil {
			fmt.Println("M40 подключён.")
		}
		return err
	}
	ap, err := netip.ParseAddrPort(*addr)
	if err != nil || !ap.Addr().Is4() || !(ap.Addr().IsPrivate() || ap.Addr().IsLoopback()) {
		return errors.New("Выберите конкретный локальный IPv4 и порт.")
	}
	if err = prepare(dir); err != nil {
		return err
	}
	p, err := load(filepath.Join(*dir, "profile.json"))
	if err != nil {
		return err
	}
	plan, err := readPlan(*dir)
	if err != nil {
		fmt.Println("Карта недоступна:", err)
	}
	l, err := net.Listen("tcp4", ap.String())
	if err != nil {
		return err
	}
	defer l.Close()
	var key [24]byte
	if _, err = rand.Read(key[:]); err != nil {
		return err
	}
	a := &app{dir: *dir, p: p, plan: plan, key: base64.RawURLEncoding.EncodeToString(key[:]), host: l.Addr().String()}
	fmt.Printf("M40 Local • Данные: %s\nОткройте личную ссылку в браузере:\nhttp://%s/#%s\n", a.dir, a.host, a.key)
	if !ap.Addr().IsLoopback() {
		fmt.Println("Доступ по HTTP. Используйте только доверенную сеть.")
	}
	srv := http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 8192}
	return srv.Serve(l)
}
func prepare(dir *string) error {
	if *dir == "" {
		root, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		*dir = filepath.Join(root, "m40-local")
	}
	return os.MkdirAll(*dir, 0700)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
