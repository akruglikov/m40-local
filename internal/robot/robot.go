// Package robot defines the supported Xiaomi Mijia M40 MIoT profile.
package robot

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const Model = "xiaomi.vacuum.d110ch"

type Device interface{ Call(string, any, any) error }

type State struct {
	Values  map[string]int
	Issues  []string
	CanWash bool
}
type field struct {
	Name string
	S, P int
}

var core = []field{{"status", 2, 1}, {"battery", 3, 1}, {"power", 2, 3}, {"mode", 2, 6}, {"fault", 2, 2}, {"water", 2, 8}}
var extra = []field{{"task", 4, 7}, {"washing", 4, 25}, {"faults", 4, 18}, {"minutes", 4, 2}, {"area", 4, 3}}
var bounds = map[string][2]int{"mode": {1, 4}, "power": {0, 3}, "water": {1, 3}}
var actions = map[string][2]int{"start": {2, 1}, "pause": {2, 2}, "resume": {2, 18}, "dock": {3, 1}, "wash": {4, 4}, "areas": {4, 1}}

type property struct {
	DID   string `json:"did"`
	S     int    `json:"siid"`
	P     int    `json:"piid"`
	Value any    `json:"value,omitempty"`
}
type result struct {
	S     int `json:"siid"`
	P     int `json:"piid"`
	Value json.RawMessage
	Code  *int
}

func identify(f field) property { return property{fmt.Sprintf("%d.%d", f.S, f.P), f.S, f.P, nil} }
func Verify(d Device) error {
	var info struct{ Model string }
	if err := d.Call("miIO.info", []int{}, &info); err != nil {
		return fmt.Errorf("Не удалось проверить модель. %w", err)
	}
	if info.Model != Model {
		return errors.New("Поддерживается только Mijia M40 (xiaomi.vacuum.d110ch).")
	}
	return nil
}
func read(d Device, fields []field, s *State) (string, error) {
	props := make([]property, len(fields))
	for i, f := range fields {
		props[i] = identify(f)
	}
	var rows []result
	if err := d.Call("get_properties", props, &rows); err != nil {
		return "", err
	}
	raw := ""
	for _, r := range rows {
		if r.Code == nil || *r.Code != 0 {
			continue
		}
		for _, f := range fields {
			if r.S == f.S && r.P == f.P {
				if f.Name == "faults" {
					json.Unmarshal(r.Value, &raw)
					continue
				}
				var value *int
				if json.Unmarshal(r.Value, &value) == nil && value != nil {
					s.Values[f.Name] = *value
				}
			}
		}
	}
	return strings.TrimSpace(raw), nil
}

var codes = regexp.MustCompile(`[0-9]+`)
var list = regexp.MustCompile(`^[0-9,;\[\]\s]{1,96}$`)

func Read(d Device) (State, error) {
	s := State{Values: map[string]int{}, Issues: []string{}}
	if _, err := read(d, core, &s); err != nil {
		return s, err
	}
	v := s.Values
	if _, ok := v["status"]; !ok {
		return s, errors.New("Статус M40 недоступен.")
	}
	raw, _ := read(d, extra, &s)
	fault, ok := v["fault"]
	var faults []int
	if fault > 0 {
		faults = append(faults, fault)
	}
	if list.MatchString(raw) {
		for _, str := range codes.FindAllString(raw, -1) {
			n, err := strconv.Atoi(str)
			if err == nil && n > 0 && n <= 65535 && !slices.Contains(faults, n) {
				faults = append(faults, n)
			}
		}
	}
	for _, n := range faults {
		if n == 68 && (len(faults) > 1 || (!slices.Contains([]int{3, 4, 21}, v["status"]) && v["washing"] != 4)) {
			continue
		}
		hint := hints[n]
		if hint == "" {
			hint = "Уточните причину на роботе или станции."
		}
		s.Issues = append(s.Issues, fmt.Sprintf("Код %d · %s", n, hint))
	}
	if v["status"] == 4 && len(s.Issues) == 0 {
		s.Issues = append(s.Issues, "Ошибка без кода. Проверьте станцию и робот.")
	}
	s.CanWash = ok && fault == 0 && len(s.Issues) == 0 && v["status"] == 21 && v["washing"] == 4 && slices.Contains([]int{1, 2, 3, 31, 32, 33}, v["task"]) && slices.Contains([]string{"0", "[]", "[0]"}, raw)
	return s, nil
}
func idle(s State) bool {
	return slices.Contains([]int{2, 6, 8, 13}, s.Values["status"]) && len(s.Issues) == 0 && s.Values["task"] == 0
}

var changed = errors.New("Состояние M40 изменилось. Обновите показания.")
var uncertain = errors.New("Нет подтверждения M40. Проверьте состояние перед повтором.")

func Settings(d Device, s State, want map[string]int) error {
	if !idle(s) {
		return changed
	}
	for k, v := range want {
		b, ok := bounds[k]
		if !ok || v < b[0] || v > b[1] {
			return errors.New("Проверьте настройки уборки.")
		}
	}
	var props []property
	for _, f := range core {
		if val, ok := want[f.Name]; ok {
			current, known := s.Values[f.Name]
			if !known {
				return changed
			}
			if val != current {
				p := identify(f)
				p.Value = val
				props = append(props, p)
			}
		}
	}
	if len(props) == 0 {
		return nil
	}
	var rows []result
	if d.Call("set_properties", props, &rows) != nil || len(rows) != len(props) {
		return uncertain
	}
	for _, r := range rows {
		if r.Code == nil || *r.Code != 0 {
			return uncertain
		}
	}
	next, err := Read(d)
	if err != nil {
		return uncertain
	}
	for k, v := range want {
		if n, ok := next.Values[k]; !ok || n != v {
			return uncertain
		}
	}
	return nil
}
func Act(d Device, s State, name string, task int, areas [][5]int) error {
	a, ok := actions[name]
	if !ok {
		return errors.New("Неизвестная команда.")
	}
	v := s.Values
	if v["status"] == 11 || v["task"] == 5 || v["status"] == 14 {
		return errors.New("Завершите построение карты или обновление.")
	}
	in := []map[string]any{}
	switch name {
	case "start", "areas":
		if !Ready(s) {
			return changed
		}
	case "resume":
		if v["status"] != 3 || v["washing"] == 4 || len(s.Issues) > 0 {
			return changed
		}
	case "wash":
		if !s.CanWash || v["task"] != task {
			return changed
		}
		in = append(in, map[string]any{"piid": 10, "value": "1,1"})
	}
	if name == "areas" {
		power, ok := v["power"]
		water := v["water"]
		if !ok || power < 0 || power > 3 || water < 1 || water > 3 || len(areas) < 1 || len(areas) > 5 {
			return changed
		}
		var rows [][7]int
		for _, z := range areas {
			if z[0] >= z[2] || z[1] >= z[3] || z[4] < 1 || z[4] > 3 {
				return changed
			}
			rows = append(rows, [7]int{z[0], z[1], z[2], z[3], z[4], power, water})
		}
		b, _ := json.Marshal(map[string]any{"areas": rows})
		in = append(in, map[string]any{"piid": 1, "value": 19}, map[string]any{"piid": 10, "value": string(b)})
	}
	body := map[string]any{"did": fmt.Sprintf("%d.%d", a[0], a[1]), "siid": a[0], "aiid": a[1], "in": in}
	var r result
	if d.Call("action", body, &r) != nil || r.Code == nil {
		return uncertain
	}
	if *r.Code != 0 {
		return fmt.Errorf("Робот отклонил команду (%d).", *r.Code)
	}
	return nil
}
