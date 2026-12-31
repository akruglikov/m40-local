package main

import (
	"context"
	"errors"
	"github.com/akruglikov/m40-local/internal/robot"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type mapDevice func(string, any, any) error

func (f mapDevice) Call(m string, p, r any) error { return f(m, p, r) }
func atDock() robot.State {
	return robot.State{Values: map[string]int{"status": 13, "task": 0, "fault": 0, "washing": 0, "battery": 90}}
}

func TestLostMapAck(t *testing.T) {
	a := sample(t)
	called := false
	_, err := a.syncMap(mapDevice(func(m string, p, r any) error {
		called = true
		persisted, e := readPlan(a.dir)
		if e != nil || !persisted.Pending || persisted.Usable || a.view(nil).Ready {
			t.Fatal("sent before pending was saved")
		}
		return errors.New("lost ack")
	}), atDock(), input{Action: "merge", Room: 1, Rooms: []int{1, 2}})
	if err == nil || !called || !a.plan.Editable {
		t.Fatal(err)
	}
	if _, err = a.execute("edit", input{Hash: a.plan.Hash, Action: "outline", Points: []int{0, 0, 10, 20}}); err != nil {
		t.Fatal(err)
	}
	if a.view(nil).Ready || !a.plan.Pending {
		t.Fatal("local edit unlocked stale geometry")
	}
	for _, path := range []string{"action", "preview", "sync"} {
		if _, err = a.execute(path, input{Action: "areas", Hash: a.plan.Hash}); err != stale {
			t.Fatal(path, err)
		}
	}
}
func TestMapStorageFailure(t *testing.T) {
	a := sample(t)
	if e := os.Mkdir(filepath.Join(a.dir, "local.json"), 0700); e != nil {
		t.Fatal(e)
	}
	_, err := a.syncMap(mapDevice(func(string, any, any) error { t.Fatal("sent before write"); return nil }), atDock(), input{Action: "merge", Room: 1, Rooms: []int{1, 2}})
	if err == nil {
		t.Fatal("storage failure ignored")
	}
}
func TestIncompleteGroups(t *testing.T) {
	p := sample(t).plan
	b := input{Action: "line", Points: []int{0, 0, 10, 10}}
	for _, items := range []map[string][][]int{{}, {"line": {}, "mop": {}, "rect": nil}, {"rect": {}, "line": {}}} {
		p.scene.VW = items
		if _, body, err := p.native(b); err == nil || body != nil {
			t.Fatal(body)
		}
	}
	p.scene.VW = map[string][][]int{"line": {}, "mop": {}, "rect": {{1, 2, 3, 4}}}
	s, _, err := p.native(b)
	if err != nil || len(s.VW["rect"]) != 1 || len(s.VW["line"]) != 1 {
		t.Fatal(err)
	}
}
func TestCancelledSchedule(t *testing.T) {
	a := sample(t)
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	defer a.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		_, err := a.dispatch(ctx, "schedule", input{Action: "add", Job: Job{Label: "cancelled", Kind: "all"}})
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled || len(a.book.Jobs) > 0 {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked")
	}
}
func TestStopPriority(t *testing.T) {
	var d dispatcher
	d.Lock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	wait := func(urgent int) {
		for ctx.Err() == nil {
			d.mu.Lock()
			ready := d.changed != nil && d.urgent == urgent
			d.mu.Unlock()
			if ready {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("waiter not queued")
	}
	done := make(chan error, 1)
	stopped := make(chan error, 1)
	go func() { stopped <- d.enter(ctx, "action", "start") }()
	wait(0)
	go func() { done <- d.enter(ctx, "action", "pause") }()
	wait(1)
	d.Unlock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	d.Unlock()
	if err := <-stopped; err != errStopped {
		t.Fatal(err)
	}
}
func TestSurveyAutoStop(t *testing.T) {
	var w returnWatch
	s := atDock()
	if w.finished(s) {
		t.Fatal("early stop")
	}
	s.Values["status"] = 11
	if w.finished(s) || !w.finished(atDock()) {
		t.Fatal("return missed")
	}
}
func TestArchiveWrongMap(t *testing.T) {
	f, e := decode(packed(t, map[string]any{"curid": "4", "rism": packed(t, nil), "ris": 2}))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = saveArchive(t.TempDir(), f); e == nil {
		t.Fatal("wrong map accepted")
	}
}
