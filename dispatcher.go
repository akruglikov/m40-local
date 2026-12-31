package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

var errBusy = errors.New("Сервер занят. Команда не отправлена.")
var errStopped = errors.New("Команда отменена после запроса остановки.")

// Stop requests take the next available slot. Do not interrupt a UDP
// transaction already in flight or replay a queued start after a stop.
type dispatcher struct {
	mu      sync.Mutex
	active  bool
	urgent  int
	epoch   uint64
	changed chan struct{}
}

func priority(path, action string) bool {
	return path == "action" && (action == "pause" || action == "dock") ||
		path == "mapping" && (action == "pauseMap" || action == "finishMap")
}
func (d *dispatcher) enter(ctx context.Context, path, action string) error {
	stop := priority(path, action)
	motion := path == "scene" || path == "action" || path == "mapping" || path == "sync"
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if stop {
		d.urgent++
		d.epoch++
		defer func() { d.urgent--; d.notify() }()
	}
	epoch := d.epoch
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if motion && !stop && d.epoch != epoch {
			return errStopped
		}
		if !d.active && (stop || d.urgent == 0) {
			d.active = true
			return nil
		}
		if d.changed == nil {
			d.changed = make(chan struct{})
		}
		wait := d.changed
		d.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
		}
		d.mu.Lock()
	}
}
func (d *dispatcher) notify() {
	if d.changed != nil {
		close(d.changed)
		d.changed = nil
	}
}
func (d *dispatcher) Lock()   { _ = d.enter(context.Background(), "", "") }
func (d *dispatcher) Unlock() { d.mu.Lock(); d.active = false; d.notify(); d.mu.Unlock() }
func (d *dispatcher) acquire(ctx context.Context, path, action string) error {
	wait, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := d.enter(wait, path, action)
	if err == context.DeadlineExceeded && ctx.Err() == nil {
		return errBusy
	}
	return err
}
