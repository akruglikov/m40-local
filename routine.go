package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/akruglikov/m40-local/internal/robot"
)

type Job struct {
	Label, Kind, Hash, Time, Last string
	Days, Rooms, Zones            []int
	Enabled                       bool
}
type Entry struct{ When, Message string }
type Book struct {
	Revision int
	Jobs     []Job
	History  []Entry
	Issue    string
}

func (a *app) initBook() {
	raw, err := os.ReadFile(filepath.Join(a.dir, "routines.json"))
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err == nil {
		err = json.Unmarshal(raw, &a.book)
	}
	if err != nil {
		a.book = Book{}
		a.bookErr = err
	}
}
func (a *app) persist(b Book) error {
	if a.bookErr != nil {
		return a.bookErr
	}
	if err := store(filepath.Join(a.dir, "routines.json"), b); err != nil {
		a.bookErr = err
		return err
	}
	a.book = b
	return nil
}
func (a *app) record(label string, err error) {
	if a.dir == "" || a.bookErr != nil {
		return
	}
	b := a.book
	if err != nil {
		label += " · " + err.Error()
	}
	b.History = append([]Entry{{time.Now().Format("02.01 15:04"), label}}, b.History...)
	if len(b.History) > 120 {
		b.History = b.History[:120]
	}
	a.persist(b)
}
func (a *app) observe(s robot.State) {
	msg := strings.Join(s.Issues, " · ")
	if msg != a.book.Issue {
		a.book.Issue = msg
		if msg == "" {
			msg = "Ошибки сняты"
		}
		a.record(msg, nil)
	}
}

var invalidJob = errors.New("Проверьте название, дни недели, время и выбранные цели.")

func (a *app) validate(j Job) error {
	if strings.TrimSpace(j.Label) == "" || utf8.RuneCountInString(j.Label) > 40 {
		return invalidJob
	}
	if j.Time != "" || j.Enabled {
		if _, e := time.Parse("15:04", j.Time); e != nil || len(j.Time) != 5 || len(j.Days) == 0 {
			return invalidJob
		}
		for _, day := range j.Days {
			if day < 0 || day > 6 {
				return invalidJob
			}
		}
	}
	if j.Kind == "all" {
		return nil
	}
	if !a.view(nil).Ready || j.Hash != a.plan.Hash {
		return stale
	}
	switch j.Kind {
	case "rooms":
		preview, err := a.plan.preview(j.Rooms)
		if err != nil {
			return err
		}
		if preview.Total != preview.Covered {
			return errors.New("Сценарий требует полного покрытия комнат.")
		}
	case "zones":
		if len(j.Zones) == 0 || len(j.Zones) > 5 {
			return invalidJob
		}
		for n, i := range j.Zones {
			if i < 0 || i >= len(a.plan.Zones) || slices.Contains(j.Zones[:n], i) {
				return invalidJob
			}
		}
	default:
		return invalidJob
	}
	return nil
}
func (a *app) find(b input) (Job, error) {
	if b.Revision != a.book.Revision || b.Index == nil || *b.Index < 0 || *b.Index >= len(a.book.Jobs) {
		return Job{}, errors.New("Обновите список сценариев.")
	}
	return a.book.Jobs[*b.Index], nil
}
func (a *app) schedule(b input) (any, error) {
	if a.p.ID == 0 || b.Revision != a.book.Revision {
		return nil, invalidJob
	}
	book := a.book
	book.Jobs = slices.Clone(book.Jobs)
	var j Job
	if b.Action == "add" {
		j = b.Job
		j.Last = ""
		if len(book.Jobs) >= 50 {
			return nil, invalidJob
		}
	} else {
		var err error
		j, err = a.find(b)
		if err != nil {
			return nil, err
		}
		switch b.Action {
		case "toggle":
			j.Enabled = !j.Enabled
		case "delete":
			book.Jobs = slices.Delete(book.Jobs, *b.Index, *b.Index+1)
		default:
			return nil, invalidJob
		}
	}
	if b.Action == "add" || b.Action == "toggle" && j.Enabled {
		if err := a.validate(j); err != nil {
			return nil, err
		}
		for _, other := range book.Jobs {
			if j.Enabled && other.Enabled && j.Time == other.Time {
				for _, day := range j.Days {
					if slices.Contains(other.Days, day) {
						return nil, errors.New("На это время уже есть запуск.")
					}
				}
			}
		}
	}
	if b.Action == "add" {
		book.Jobs = append(book.Jobs, j)
	} else if b.Action == "toggle" {
		book.Jobs[*b.Index] = j
	}
	book.Revision++
	return book, a.persist(book)
}
func (a *app) launch(d robot.Device, s robot.State, j Job) error {
	if err := a.validate(j); err != nil {
		return err
	}
	if !robot.Ready(s) {
		return errors.New("Робот занят или есть ошибка.")
	}
	switch j.Kind {
	case "all":
		return robot.Act(d, s, "start", 0, nil)
	case "rooms":
		return a.plan.cleanRooms(d, s, j.Rooms, false)
	case "zones":
		var areas [][5]int
		for _, i := range j.Zones {
			z := a.plan.Zones[i]
			area, err := a.plan.area(z.Rect, z.Repeat)
			if err != nil {
				return err
			}
			areas = append(areas, area)
		}
		return robot.Act(d, s, "areas", 0, areas)
	}
	return invalidJob
}
func (a *app) due(now time.Time, start func(Job) error) {
	minute := now.Format("2006-01-02 15:04")
	for i, j := range a.book.Jobs {
		if !j.Enabled || minute <= j.Last || minute[11:] != j.Time || !slices.Contains(j.Days, (int(now.Weekday())+6)%7) {
			continue
		}
		b := a.book
		b.Jobs = slices.Clone(b.Jobs)
		b.Jobs[i].Last = minute
		if a.persist(b) != nil {
			return
		}
		err := start(j)
		a.record(fmt.Sprintf("По расписанию · %s", j.Label), err)
		return
	}
}
func (a *app) tick() {
	for {
		a.mu.Lock()
		if a.bookErr == nil && a.p.ID != 0 {
			now := time.Now()
			a.due(now, func(j Job) error {
				if time.Since(a.last) < 5*time.Second {
					return errors.New("Недавно отправлена другая команда.")
				}
				if err := a.validate(j); err != nil {
					return err
				}
				c, err := a.open()
				if err != nil {
					return err
				}
				defer c.Close()
				s, err := robot.Read(c)
				if err != nil {
					return err
				}
				if err = robot.Allowed(c, j.Time); err != nil {
					return err
				}
				if now.Truncate(time.Minute) != time.Now().Truncate(time.Minute) {
					return errors.New("Время запуска прошло.")
				}
				a.last = time.Now()
				return a.launch(c, s, j)
			})
		}
		a.mu.Unlock()
		time.Sleep(10 * time.Second)
	}
}
