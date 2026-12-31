package main

import (
	"bufio"
	"context"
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
	"sync/atomic"
	"time"

	"github.com/akruglikov/m40-local/internal/miio"
	"github.com/akruglikov/m40-local/internal/robot"
)

//go:embed web/*
var ui embed.FS

type app struct {
	phone          *phone
	androidLink    string
	mu             dispatcher
	requests       atomic.Uint64
	dir, host, key string
	p              profile
	last, search   time.Time
	plan           *Plan
	book           Book
	bookErr        error
	watch          observer
	series         *Series
}
type input struct {
	Extend                  bool
	series                  *Series
	IP, Token, Action, Hash string
	ID                      uint32
	Task                    int
	Settings                map[string]int
	Rect                    [4]int
	Repeat                  int
	Points, Rooms           []int
	Room                    int
	Label, Kind             string
	Index                   *int
	Partial                 bool
	Job                     Job
	Revision                int
}
type view struct {
	Series         Series
	Assembly       Assembly
	Paired         bool
	IP             string
	ID             uint32
	Error          string
	State          *robot.State
	Plan           *Plan
	Ready          bool
	Maps           []string
	Current        string
	Log            Book
	Clock, Storage string
	Weekday        int
	Stream, Frame  Stream
	Shots          []shotInfo
}

func (a *app) view(s *robot.State) view {
	var problem string
	if a.bookErr != nil {
		problem = "Журнал недоступен. Расписание остановлено."
	}
	var series Series
	if a.series != nil {
		series = *a.series
	}
	return view{Series: series, Assembly: a.watch.assembled().Assembly, Maps: maps(a.dir), Current: a.p.Map, Log: a.book, Weekday: (int(time.Now().Weekday()) + 6) % 7, Clock: time.Now().Format("15:04 MST"), Storage: problem, Stream: a.watch.status(), Frame: a.watch.latest().Stream, Shots: a.watch.gallery.list(), Paired: a.p.ID != 0, IP: a.p.IP, ID: a.p.ID, State: s, Plan: a.plan, Ready: a.plan != nil && a.plan.Usable && a.p.Verified && a.p.PlanHash == a.plan.Hash}
}
func (a *app) execute(path string, b input) (any, error) {
	return a.dispatch(context.Background(), path, b)
}
func (a *app) dispatch(ctx context.Context, path string, b input) (any, error) {
	if e := a.mu.acquire(ctx, path, b.Action); e != nil {
		return nil, e
	}
	defer a.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if path == "mapping" && b.Action == "survey" {
		if b.Extend {
			n := a.watch.assembled().Passes
			if n < 1 || max(b.Repeat, 1) > 5-n {
				return nil, errors.New("В сборке может быть до пяти объездов.")
			}
		}
		if b.Repeat < 0 || b.Repeat > 5 {
			return nil, errors.New("Допустимо от одного до пяти объездов.")
		}
		if b.series != nil {
			if a.series != b.series || !a.series.Running || a.series.Attempt >= a.series.Limit {
				return nil, errStopped
			}
		} else if a.series != nil && a.series.Running {
			return nil, errBusy
		}
	} else if priority(path, b.Action) || path == "stream" || path == "pair" || path == "action" || path == "cancel-series" || path == "scene" {
		a.endSeries("Повторы отменены.")
		if path == "cancel-series" {
			return true, nil
		}
	}
	if path == "edit" && (a.plan == nil || !a.plan.Editable || a.plan.Hash != b.Hash || (!a.plan.Pending && !a.view(nil).Ready)) {
		return nil, stale
	}
	if path == "preview" || path == "sync" || path == "action" && (b.Action == "areas" || b.Action == "rooms") {
		if !a.view(nil).Ready || a.plan.Hash != b.Hash {
			return nil, stale
		}
	}
	switch path {
	case "edit":
		sc, err := a.plan.modify(b)
		if err != nil {
			return nil, err
		}
		return a.saveScene(sc)
	case "preview":
		return a.plan.preview(b.Rooms)
	case "assemble":
		if a.series != nil && a.series.Running {
			return nil, errBusy
		}
		return a.watch.fromGallery(a.dir)
	case "reflection":
		return a.reflection(b)
	case "quick-preview":
		// No device access or verification changes, even on a pending map.
		if a.plan == nil || a.plan.Hash != b.Hash || !a.plan.Editable {
			return nil, stale
		}
		switch b.Action {
		case "rooms":
			return a.plan.roomLayout(b.Rooms)
		case "areas":
			return Preview{}, a.plan.checkRect(b.Rect, b.Repeat)
		}
		return nil, invalidEdit
	case "select":
		return a.selectMap(b.Label)
	case "schedule":
		return a.schedule(b)
	case "stream":
		return a.stream(b)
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
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if a.p.ID == p.ID {
			p.PlanHash = a.p.PlanHash
			p.Map = a.p.Map
			p.Verified = a.p.Verified
		}
		if err = a.save(p); err != nil {
			return nil, err
		}
		return a.view(&s), nil
	case "state", "settings", "action", "verify-plan", "metrics", "sync", "mapping", "scene":
	default:
		return nil, errors.New("Неизвестный запрос.")
	}
	if a.p.ID == 0 {
		if path != "state" {
			return nil, errors.New("Подключите M40.")
		}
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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch path {
	case "metrics":
		return robot.Metrics(c)
	case "state":
		a.observe(s)
		return a.view(&s), nil
	case "verify-plan":
		if s.Values["status"] == 11 || s.Values["task"] == 5 {
			return nil, errors.New("Дождитесь завершения построения карты.")
		}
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
	if !priority(path, b.Action) && time.Since(a.last) < 3*time.Second {
		return nil, errors.New("Подождите несколько секунд.")
	}
	var areas [][5]int
	if path == "action" && b.Action == "areas" {
		z, err := a.plan.area(b.Rect, b.Repeat)
		if err != nil {
			return nil, err
		}
		areas = append(areas, z)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	a.last = time.Now()
	switch path {
	case "sync":
		return a.syncMap(c, s, b)
	case "mapping":
		return a.mapping(ctx, c, s, b)
	case "scene":
		j, e := a.find(b)
		if e != nil {
			return nil, e
		}
		b.Action = j.Label
		err = a.launch(c, s, j)
	case "settings":
		err = robot.Settings(c, s, b.Settings)
	default:
		if b.Action == "rooms" {
			err = a.plan.cleanRooms(c, s, b.Rooms, b.Partial)
		} else {
			err = robot.Act(c, s, b.Action, b.Task, areas)
		}
	}
	if path != "settings" {
		a.record(b.Action, err)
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
	case "/", "/app.js", "/app.css", "/panel.js", "/i18n.js", "/phone.js", "/phone.html":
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
	if a.phone != nil && a.phone.route(a, w, r) {
		return
	}
	if r.URL.Path == "/api/assembly" || r.URL.Path == "/api/frame" || r.URL.Path == "/api/plan" || r.URL.Path == "/api/survey" {
		var selector struct{ Label string }
		if r.URL.Path == "/api/frame" && r.ContentLength != 0 {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&selector); err != nil {
				http.Error(w, "selector", 400)
				return
			}
		}
		a.mu.Lock()
		var data []byte
		if r.URL.Path == "/api/assembly" {
			data = a.watch.assembled().Image
		} else if r.URL.Path == "/api/plan" && a.plan != nil {
			data = a.plan.png
		} else if r.URL.Path == "/api/survey" {
			data = a.watch.picture()
		} else if selector.Label != "" {
			data = a.watch.gallery.image(a.dir, selector.Label)
		} else if r.URL.Path == "/api/frame" {
			data = a.watch.latest().Image
		}
		a.mu.Unlock()
		if len(data) == 0 {
			http.Error(w, "empty", 404)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(data)
		return
	}
	var b input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(&b) != nil || dec.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "body", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	w.Header().Set("X-Operation-ID", fmt.Sprint(a.requests.Add(1)))
	data, err := a.dispatch(ctx, strings.TrimPrefix(r.URL.Path, "/api/"), b)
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
	phoneMode := flag.Bool("phone", false, "Embedded Android UI")
	wifi := flag.String("wifi", "", "Android Wi-Fi IPv4/prefix")
	mobile := flag.String("mobile", "", "Enable Android API on a private IPv4:port")
	privateLinks := flag.Bool("private-links", false, "Save links to links.json in the data directory instead of printing them")
	flag.Parse()
	if *phoneMode && (*mobile != "" || *pair != "" || *discover || *check != "" || *dir == "") {
		return errors.New("Invalid Android options")
	}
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
		lock, err := lockProfile(*dir)
		if err != nil {
			return err
		}
		defer lock.Close()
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
	lock, err := lockProfile(*dir)
	if err != nil {
		return err
	}
	defer lock.Close()
	var ph *phone
	var life *bufio.Reader
	if *phoneMode {
		if !ap.Addr().IsLoopback() {
			return errors.New("Android requires loopback")
		}
		ph, life, err = startPhone(*dir, *wifi)
		if err != nil {
			return err
		}
	}
	p, err := loadProfile(filepath.Join(*dir, "profile.json"), ph)
	if err != nil {
		return err
	}
	plan, err := readPlan((&app{dir: *dir, p: p}).mapDir())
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
	a := &app{dir: *dir, p: p, phone: ph, plan: plan, key: base64.RawURLEncoding.EncodeToString(key[:]), host: l.Addr().String()}
	a.initBook()
	a.watch.load(a.dir)
	if *mobile != "" {
		stop, err := a.mobileServer(*mobile)
		if err != nil {
			return err
		}
		defer stop()
	}
	if ph == nil {
		url := "http://" + a.host + "/#" + a.key
		if *privateLinks {
			if err := store(filepath.Join(a.dir, "links.json"), map[string]string{"Web": url, "Android": a.androidLink}); err != nil {
				return err
			}
			fmt.Println("Личные ссылки сохранены в каталоге данных в links.json.")
		} else {
			fmt.Printf("M40 Local • Данные: %s\nОткройте личную ссылку в браузере:\n%s\n", a.dir, url)
			if a.androidLink != "" {
				fmt.Println("Личная ссылка для Android (храните в секрете)\n" + a.androidLink)
			}
		}
		go a.tick()
	} else {
		fmt.Printf("M40_URL http://%s/phone.html#%s\n", a.host, a.key)
	}
	if !ap.Addr().IsLoopback() {
		fmt.Println("Доступ по HTTP. Используйте только доверенную сеть.")
	}
	srv := http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 8192}
	if ph != nil {
		go func() { life.ReadByte(); a.watch.shutdown(); srv.Close() }()
	}
	err = srv.Serve(l)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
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
