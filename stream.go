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
	Survey, Keyframe, SurveyEmpty                       bool
	Requested                                           bool
	Active, Connected, Partial, Single, Auto, Finishing bool
	Archived                                            string
	Message, Updated                                    string
	Frames, Missing                                     int
	Left, Top, Step                                     int
	Track                                               []trace
	Image                                               bool
}
type snapshot struct {
	Stream Stream
	Image  []byte
}
type observer struct {
	extendNext bool
	mosaic     mosaic
	combined   tile
	outcome    string
	gallery    gallery
	mu         sync.Mutex
	cancel     context.CancelFunc
	release    context.CancelFunc
	done       chan struct{}
	snap       snapshot
	shot       snapshot
	ready      chan struct{}
}

func (o *observer) load(dir string) {
	o.loadMosaic(dir)
	data, err := os.ReadFile(filepath.Join(dir, "route.json"))
	if err == nil {
		json.Unmarshal(data, &o.snap)
	}
	if b, e := os.ReadFile(filepath.Join(dir, "frame.json")); e == nil {
		json.Unmarshal(b, &o.shot)
	}
	if err := o.gallery.load(dir, o.shot); err != nil {
		o.snap.Stream.Message = "Не удалось открыть историю снимков."
	}
	o.snap.Stream.Single = false
	o.snap.Stream.Auto = false
	o.snap.Stream.Finishing = false
	o.snap.Stream.Active = false
	o.snap.Stream.Connected = false
}
func (o *observer) latest() snapshot { o.mu.Lock(); defer o.mu.Unlock(); return o.shot }
func (o *observer) picture() []byte  { o.mu.Lock(); defer o.mu.Unlock(); return o.snap.Image }
func (o *observer) status() Stream   { o.mu.Lock(); defer o.mu.Unlock(); return o.snap.Stream }
func (o *observer) stop() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.cancel != nil {
		o.snap.Stream.Finishing = true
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
func (a *app) stream(b input) (any, error) { return a.startStream(b, false) }
func (a *app) startStream(b input, survey bool) (any, error) {
	o := &a.watch
	if b.Action == "stop" {
		o.stop()
		return true, nil
	}
	single := b.Action == "snapshot"
	if a.p.ID == 0 || (!single && b.Action != "start") || o.status().Active {
		return nil, errors.New("Проверьте состояние записи.")
	}
	c, err := a.open()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	o.mu.Lock()
	o.outcome = ""
	o.extendNext = b.Extend
	o.cancel = cancel
	sub, release := context.WithCancel(context.Background())
	done := make(chan struct{})
	o.release = release
	o.done = done
	o.ready = make(chan struct{})
	previous := o.snap
	if !single {
		o.snap = snapshot{Stream: Stream{Survey: survey}}
	}
	o.snap.Stream.Requested = single
	o.snap.Stream.Single = single
	o.snap.Stream.Archived = ""
	o.snap.Stream.Active = true
	o.snap.Stream.Message = "Ожидаем подписку M40"
	o.mu.Unlock()
	p, dir := a.p, a.dir
	go func() {
		defer close(done)
		defer release()
		o.listen(ctx, sub, release, c, p, dir, single, survey, previous, b.Extend)
	}()
	return true, nil
}
func (o *observer) listen(ctx, sub context.Context, release context.CancelFunc, c *miio.Client, p profile, dir string, single, survey bool, previous snapshot, more bool) {
	defer c.Close()
	var scan capture
	var lastSaved, archived string
	var lastErr error
	var saveErr error
	var gotImage bool
	onFrame := func(data string) {
		f, err := decode(data)
		if err != nil {
			lastErr = err
			return
		}
		msg := "Записываем маршрут"
		if f.meta.Rism != "" && f.meta.Rism != lastSaved {
			if name, e := saveArchive(dir, f); e == nil {
				archived = name
				lastSaved = f.meta.Rism
				msg = "Снимок добавлен в архив"
			} else {
				lastErr = e
			}
		}
		if !scan.accept(f) {
			return
		}
		points, missing := scan.summary()
		img, geo, _, _ := scan.canvas.render(false, !scan.key)
		if len(img) == 0 && archived != "" {
			if pl, e := readPlan(filepath.Join(dir, "maps", archived)); e == nil && pl != nil {
				img = pl.png
				geo = pl.info
				points = nil
			}
		}

		st := Stream{Survey: survey, Keyframe: scan.key, Left: geo.Left, Top: geo.Top, Step: geo.Step, Active: true, Connected: true, Track: points, Frames: len(scan.seen), Missing: missing, Updated: time.Now().Format("02.01 15:04:05.000"), Image: len(img) > 0, Message: msg, Partial: !scan.key || missing > 0 || scan.unaligned}
		st.Archived = archived
		snap := snapshot{st, img}
		if len(img) > 0 {
			gotImage = true
			still := snap
			still.Stream.Active = false
			still.Stream.Connected = false
			if err := o.gallery.add(dir, time.Now(), still, o.latest()); err != nil {
				saveErr = errors.New("Не удалось сохранить снимок в историю.")
			}
			if err := store(filepath.Join(dir, "frame.json"), still); err != nil {
				saveErr = errors.New("Ошибка сохранения кадра.")
			}
			o.mu.Lock()
			o.shot = still
			o.mu.Unlock()
		}
		if single {
			return
		}
		if store(filepath.Join(dir, "route.json"), snap) != nil {
			snap.Stream.Message = "Не удалось сохранить запись"
		}
		o.mu.Lock()
		snap.Stream.Auto = o.snap.Stream.Auto
		snap.Stream.Finishing = o.snap.Stream.Finishing
		o.snap = snap
		o.mu.Unlock()
	}
	ready := o.ready
	events := make(chan string, 32)
	stopped := make(chan error, 1)
	go func() {
		stopped <- c.Listen(sub, func() {
			o.mu.Lock()
			o.snap.Stream.Connected = true
			o.snap.Stream.Message = "Запись включена. Ждём данные от M40."
			o.mu.Unlock()
			close(o.ready)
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
			val, e := robot.Frame(d, final)
			if e != nil {
				lastErr = e
			}
			d.Close()
			if val != "" {
				onFrame(val)
			}
		}
	}
	var err error
	monitor := time.NewTicker(12 * time.Second)
	defer monitor.Stop()
	home := returnWatch{}
	returned, interrupted := false, false
	stop := ctx.Done()
	connected := false
	var grace <-chan time.Time
	var retry <-chan time.Time
	var first <-chan time.Time
	asked := false
	attempts := map[int]int{}
	repairs := 0
listening:
	for {
		select {
		case <-ready:
			ready = nil
			connected = true
			if single {
				request(true)
				retry = time.After(5 * time.Second)
				grace = time.After(10 * time.Second)
			} else if !survey {
				request(false)
			}
		case <-retry:
			retry = nil
			if !gotImage && archived == "" && sub.Err() == nil && ctx.Err() == nil {
				request(false)
			}
		case <-monitor.C:
			if stop != nil && o.status().Auto {
				d, e := connect(p.IP, p.Token, p.ID)
				if e != nil {
					interrupted = true
				}
				if e == nil {
					s, e := robot.Read(d)
					d.Close()
					if e == nil {
						if len(s.Issues) > 0 || s.Values["status"] == 3 || s.Values["fault"] != 0 {
							interrupted = true
						}
						if home.finished(s) {
							returned = home.away && robot.CanSurvey(s)
							o.stop()
						}
					} else {
						interrupted = true
					}
				}
			}
		case data := <-events:
			onFrame(data)
			// Request once after motion starts. A docked request can return
			// an older map or no data. Repeated requests interrupt the feed.
			if survey && !asked && scan.started && stop != nil {
				asked = true
				first = time.After(1500 * time.Millisecond)
			}
		case <-first:
			first = nil
			if stop != nil && ctx.Err() == nil && !scan.key && archived == "" && o.status().Auto {
				request(true)
			}
		case <-stop:
			stop = nil
			if connected && !single {
				request(true)
				grace = time.After(5 * time.Second)
			} else {
				release()
			}
		case <-grace:
			if single {
				release()
				continue
			}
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
	if !single && !scan.started {
		o.snap = previous
		o.snap.Stream.SurveyEmpty = survey
		o.snap.Stream.Requested = false
	}
	st := &o.snap.Stream
	st.Active = false
	st.Connected = false
	st.Single = false
	st.Finishing = false
	st.Auto = false
	st.Archived = archived
	st.Message = "Запись завершена"
	if !scan.started {
		st.Message = "M40 не передал маршрут. Предыдущие данные сохранены."
	}
	if single {
		st.Message = "M40 не передал изображение карты. На базе это возможно. Повторите запрос во время уборки."
		if gotImage {
			st.Message = "Снимок карты получен."
		}
	}
	if lastErr != nil && (!single || !gotImage) {
		st.Message = lastErr.Error()
	} else if archived != "" {
		st.Message = "Снимок добавлен в архив"
	}
	if err != nil {
		st.Message = err.Error()
	}
	if saveErr != nil {
		st.Message = saveErr.Error()
	}
	if !single && scan.started {
		if e := store(filepath.Join(dir, "route.json"), o.snap); e != nil {
			saveErr = e
		}
	}
	if survey {
		switch {
		case archived != "":
			o.outcome = "План с комнатами получен."
		case !returned || err != nil || saveErr != nil:
			o.outcome = "Повтор отменён. Проверьте состояние M40 и связь."
		case interrupted:
			o.outcome = "Повторы отменены из-за паузы или потери связи."
		case !scan.started || scan.unaligned || len(scan.points) < 5 || len(scan.canvas.grid) == 0:
			st.Message = "Недостаточно данных для совмещения."
		default:
			complete := scan.key && st.Missing == 0
			switch {
			case o.assemble(dir, &scan, more && !complete):
				o.extendNext = true
				if complete {
					o.outcome = "Получено цельное изображение карты."
				}
			case more && !complete:
				st.Message = "Объезды не удалось совместить. Предыдущая сборка сохранена."
			default:
				o.outcome = "Не удалось сохранить сборку."
			}
		}
	}
}

// A map survey owns only the subscription it started.
type returnWatch struct {
	away  bool
	polls int
}

func (w *returnWatch) finished(s robot.State) bool {
	v := s.Values
	w.polls++
	if v["status"] == 11 || v["task"] == 5 || v["status"] == 5 {
		w.away = true
	}
	return (w.away || w.polls >= 5) && robot.Ready(s) && (v["status"] == 6 || v["status"] == 13)
}
func (a *app) mapping(ctx context.Context, c robot.Device, s robot.State, b input) (any, error) {
	owned := false
	if b.Action == "survey" {
		if !robot.CanSurvey(s) {
			return nil, errors.New("Для старта нужны база, заряд от 30% и свободная станция.")
		}
		o := &a.watch
		current := o.status()
		if current.Active || current.Finishing {
			return nil, errors.New("Дождитесь завершения записи.")
		}
		if _, e := a.startStream(input{Action: "start", series: b.series, Extend: b.Extend}, true); e != nil {
			return nil, e
		}
		owned = true
		wait := time.NewTimer(11 * time.Second)
		defer wait.Stop()
		select {
		case <-o.ready:
		case <-o.done:
		case <-wait.C:
		case <-ctx.Done():
		}
		abort := func() {
			if owned {
				o.stop()
			}
		}
		st := o.status()
		if !st.Connected || st.Finishing || ctx.Err() != nil {
			abort()
			return nil, errors.New("Запись не подключена. " + st.Message)
		}
		var err error
		s, err = robot.Read(c)
		if err != nil || !robot.CanSurvey(s) || ctx.Err() != nil || !o.status().Connected {
			abort()
			return nil, errors.New("Состояние изменилось. Проверьте M40 и запись.")
		}
		pr := a.p
		pr.Verified = false
		if err = a.save(pr); err != nil {
			abort()
			return nil, err
		}
	}
	if ctx.Err() != nil {
		if owned {
			a.watch.stop()
		}
		return nil, ctx.Err()
	}
	err := robot.Mapping(c, s, b.Action)
	if owned {
		a.watch.mu.Lock()
		if a.watch.snap.Stream.Active {
			a.watch.snap.Stream.Auto = true
		}
		a.watch.mu.Unlock()
	}
	a.record(b.Action, err)
	if owned && err == nil {
		a.followSurvey(b)
	}
	return err == nil, err
}
