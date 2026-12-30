package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/akruglikov/m40-local/internal/miio"
	"github.com/akruglikov/m40-local/internal/robot"
)

type Stream struct {
	Active, Connected, Partial bool
	Message, Updated           string
	Frames, Missing            int
	Left, Top, Step            int
	Track                      []trace
	Image                      bool
}
type snapshot struct {
	Stream Stream
	Image  []byte
}
type observer struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	release context.CancelFunc
	done    chan struct{}
	snap    snapshot
}

func (o *observer) load(dir string) {
	data, err := os.ReadFile(filepath.Join(dir, "route.json"))
	if err == nil {
		json.Unmarshal(data, &o.snap)
	}
	o.snap.Stream.Active = false
	o.snap.Stream.Connected = false
}
func (o *observer) picture() []byte { o.mu.Lock(); defer o.mu.Unlock(); return o.snap.Image }
func (o *observer) status() Stream  { o.mu.Lock(); defer o.mu.Unlock(); return o.snap.Stream }
func (o *observer) stop() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.cancel != nil {
		o.cancel()
	}
}

// On application exit release the robot's subscription immediately, without
// waiting for the normal final-frame and missing-frame requests.
func (o *observer) shutdown() {
	o.mu.Lock()
	done := o.done
	if o.release != nil {
		o.release()
	}
	o.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
	}
}
func (a *app) stream(b input) (any, error) {
	o := &a.watch
	if b.Action == "stop" {
		o.stop()
		return true, nil
	}
	if a.p.ID == 0 || b.Action != "start" || o.status().Active {
		return nil, errors.New("Проверьте состояние записи.")
	}
	c, err := a.open()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Hour)
	o.mu.Lock()
	o.cancel = cancel
	sub, release := context.WithCancel(context.Background())
	done := make(chan struct{})
	o.release = release
	o.done = done
	o.snap.Stream.Active = true
	o.snap.Stream.Message = "Ожидаем подписку M40"
	o.mu.Unlock()
	p, dir := a.p, a.dir
	go func() { defer close(done); defer release(); o.listen(ctx, sub, release, c, p, dir) }()
	return true, nil
}
func (o *observer) listen(ctx, sub context.Context, release context.CancelFunc, c *miio.Client, p profile, dir string) {
	defer c.Close()
	var scan capture
	var lastSaved string
	onFrame := func(data string) {
		f, err := decode(data)
		if err != nil || !scan.accept(f) {
			return
		}
		points, missing := scan.summary()
		img, geo, _, _ := scan.canvas.render(false, !scan.key)
		msg := "Запись из локальной сети"
		if f.meta.Rism != "" && f.meta.Rism != lastSaved {
			if archive(dir, f) == nil {
				lastSaved = f.meta.Rism
				msg = "Снимок добавлен в архив"
			}
		}
		st := Stream{Left: geo.Left, Top: geo.Top, Step: geo.Step, Active: true, Connected: true, Track: points, Frames: len(scan.seen), Missing: missing, Updated: time.Now().Format("02.01 15:04:05.000"), Image: len(img) > 0, Message: msg, Partial: !scan.key || missing > 0 || scan.unaligned}
		snap := snapshot{st, img}
		if store(filepath.Join(dir, "route.json"), snap) != nil {
			snap.Stream.Message = "Не удалось сохранить запись"
		}
		o.mu.Lock()
		o.snap = snap
		o.mu.Unlock()
	}
	ready := make(chan struct{})
	events := make(chan string, 32)
	stopped := make(chan error, 1)
	go func() {
		stopped <- c.Listen(sub, func() {
			o.mu.Lock()
			o.snap.Stream.Connected = true
			o.snap.Stream.Message = "Ждём первый кадр M40"
			o.mu.Unlock()
			close(ready)
		}, func(data string) {
			select {
			case events <- data:
			case <-sub.Done():
			}
		})
	}()
	request := func(final bool) {
		d, e := connect(p.IP, p.Token, p.ID)
		if e == nil {
			val, _ := robot.Frame(d, final)
			d.Close()
			if val != "" {
				onFrame(val)
			}
		}
	}
	var err error
	stop := ctx.Done()
	connected := false
	var grace <-chan time.Time
	attempts := map[int]int{}
	repairs := 0
listening:
	for {
		select {
		case <-ready:
			ready = nil
			connected = true
			request(false)
		case data := <-events:
			onFrame(data)
		case <-stop:
			stop = nil
			if connected {
				request(true)
				grace = time.After(5 * time.Second)
			} else {
				release()
			}
		case <-grace:
			// Only request missed deltas after the user finishes recording.
			lost := scan.base - 1
			if repairs < 6 && scan.started {
				for count := 0; count < 2 && lost < scan.base; count++ {
					for i := scan.base; i <= scan.latest; i++ {
						if scan.seen[i] == 0 && attempts[i] == count {
							lost = i
							break
						}
					}
				}
			}
			if lost < scan.base {
				release()
				continue
			}
			d, e := connect(p.IP, p.Token, p.ID)
			if e != nil {
				release()
				continue
			}
			value, _ := robot.Delta(d, scan.session, int(uint16(lost)), attempts[lost] > 0)
			d.Close()
			if value != "" {
				onFrame(value)
			}
			attempts[lost]++
			repairs++
			grace = time.After(4 * time.Second)
		case err = <-stopped:
			break listening
		}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.cancel()
	o.cancel = nil
	o.release = nil
	st := &o.snap.Stream
	st.Active = false
	st.Connected = false
	st.Message = "Запись завершена"
	if !scan.started {
		st.Message = "Новых кадров нет. Предыдущая запись сохранена."
	}
	if err != nil {
		st.Message = err.Error()
	}
	if scan.started {
		store(filepath.Join(dir, "route.json"), o.snap)
	}
}
func (a *app) mapping(c robot.Device, s robot.State, b input) (any, error) {
	if b.Action == "survey" {
		if !a.watch.status().Connected {
			return nil, errors.New("Сначала подключите запись маршрута.")
		}
		pr := a.p
		pr.Verified = false
		if err := a.save(pr); err != nil {
			return nil, err
		}
	}
	err := robot.Mapping(c, s, b.Action)
	a.record(b.Action, err)
	return err == nil, err
}
