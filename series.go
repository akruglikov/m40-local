package main

import (
	"context"
	"time"
)

// The dispatcher owns the series. No automatic motion after process restart.
// A continuation carries the original pointer, which HTTP cannot supply.
type Series struct {
	Attempt, Limit int
	Running        bool
	Message        string
}

func (a *app) endSeries(reason string) {
	if s := a.series; s != nil && s.Running {
		s.Running = false
		s.Message = reason
	}
}
func (s *Series) next(reason string) bool {
	if !s.Running {
		return false
	}
	if reason == "" && s.Attempt >= s.Limit {
		reason = "Лимит объездов достигнут. Полная карта M40 не получена."
	}
	if reason != "" {
		s.Message = reason
		s.Running = false
		return false
	}
	s.Message = "Следующий объезд через 20 секунд."
	return true
}
func (a *app) followSurvey(b input) {
	s := b.series
	if s == nil {
		s = &Series{Running: true, Limit: max(1, b.Repeat)}
		a.series = s
	}
	s.Attempt++
	s.Message = ""
	done := a.watch.done
	go func() {
		<-done
		a.mu.Lock()
		if a.series != s || !s.Running {
			a.mu.Unlock()
			return
		}
		a.watch.mu.Lock()
		reason := a.watch.outcome
		extend := a.watch.extendNext
		a.watch.mu.Unlock()
		again := s.next(reason)
		a.mu.Unlock()
		if !again {
			return
		}
		time.Sleep(20 * time.Second)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := a.dispatch(ctx, "mapping", input{Action: "survey", series: s, Extend: extend}); err != nil {
			a.mu.Lock()
			if a.series == s {
				a.endSeries(err.Error())
			}
			a.mu.Unlock()
		}
	}()
}
