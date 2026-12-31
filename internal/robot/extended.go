package robot

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type arg struct {
	P int `json:"piid"`
	V any `json:"value"`
}

func action(d Device, s, a int, args ...arg) ([]result, error) {
	if args == nil {
		args = []arg{}
	}
	var r struct {
		Code *int
		Out  []result
	}
	err := d.Call("action", map[string]any{"siid": s, "aiid": a, "did": fmt.Sprintf("%d.%d", s, a), "in": args}, &r)
	if err != nil || r.Code == nil {
		return nil, uncertain
	}
	if *r.Code != 0 {
		return nil, fmt.Errorf("M40 отклонил команду (%d).", *r.Code)
	}
	return r.Out, nil
}
func Ready(s State) bool {
	_, task := s.Values["task"]
	fault, ok := s.Values["fault"]
	return task && ok && fault == 0 && idle(s)
}
func Rooms(d Device, s State, ids []int) error {
	v := s.Values
	power, ok := v["power"]
	water := v["water"]
	if !Ready(s) || len(ids) == 0 || !ok || power < 0 || power > 3 || water < 1 || water > 3 {
		return changed
	}
	rows := make([][5]int, len(ids))
	for i, id := range ids {
		if id < 1 || id > 63 {
			return changed
		}
		rows[i] = [5]int{id, 1, power, water, i + 1}
	}
	data, _ := json.Marshal(map[string]any{"selects": rows})
	_, err := action(d, 4, 1, arg{1, 18}, arg{10, string(data)})
	return err
}
func ChangeMap(d Device, s State, payload any, carpet bool, beforeSend func() error) error {
	if !Ready(s) {
		return changed
	}
	if carpet {
		_, err := read(d, []field{{"detect", 4, 33}, {"lift", 4, 36}}, &s)
		if err != nil || s.Values["detect"] != 1 || s.Values["lift"] != 2 {
			return errors.New("Проверьте распознавание ковров и подъём салфеток на M40. Ковёр не отправлен.")
		}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := beforeSend(); err != nil {
		return err
	}
	out, err := action(d, 6, 2, arg{4, string(data)})
	if err != nil {
		return err
	}
	for _, r := range out {
		if r.P == 6 && strings.Trim(string(r.Value), "\"") != "0" {
			return errors.New("M40 не применил правку.")
		}
	}
	return nil
}
func Metrics(d Device) (map[string]int, error) {
	s := State{Values: map[string]int{}}
	for _, group := range [][]field{
		{{"minutes", 12, 2}, {"count", 12, 3}, {"area", 12, 4}},
		{{"brush", 9, 2}, {"side", 10, 2}, {"filter", 11, 1}, {"mop", 18, 1}, {"detergent", 20, 1}},
		{{"brushHours", 9, 1}, {"sideHours", 10, 1}, {"filterHours", 11, 2}, {"mopHours", 18, 2}, {"detergentHours", 20, 2}},
	} {
		if _, err := read(d, group, &s); err != nil {
			return nil, err
		}
	}
	return s.Values, nil
}
func Allowed(d Device, clock string) error {
	var out []result
	err := d.Call("get_properties", []property{identify(field{"", 5, 1}), identify(field{"", 5, 2}), identify(field{"", 5, 3})}, &out)
	if err != nil {
		return err
	}
	var flag, start, end string
	for _, r := range out {
		if r.Code == nil || *r.Code != 0 || r.S != 5 {
			continue
		}
		switch r.P {
		case 1:
			flag = string(r.Value)
		case 2:
			json.Unmarshal(r.Value, &start)
		case 3:
			json.Unmarshal(r.Value, &end)
		}
	}
	if flag == "0" || flag == "false" {
		return nil
	}
	missing := errors.New("Не удалось проверить тихие часы.")
	if flag != "1" && flag != "true" {
		return missing
	}
	for _, t := range []string{start, end} {
		if _, err := time.Parse("15:04", t); err != nil || len(t) != 5 {
			return missing
		}
	}
	if start < end && clock >= start && clock < end || start >= end && (clock >= start || clock < end) {
		return errors.New("Пропуск в тихие часы.")
	}
	return nil
}
func CanSurvey(s State) bool {
	v := s.Values
	wash, ok := v["washing"]
	return Ready(s) && (v["status"] == 6 || v["status"] == 13) && v["battery"] >= 30 && ok && wash == 0
}
func Mapping(d Device, s State, op string) error {
	v := s.Values
	paused := v["status"] == 3 && v["task"] == 5
	active := v["status"] == 11
	switch {
	case op == "survey" && CanSurvey(s):
		_, err := action(d, 4, 1, arg{1, 21})
		return err
	case op == "pauseMap" && active:
		_, err := action(d, 2, 14)
		return err
	case op == "resumeMap" && paused && len(s.Issues) == 0:
		_, err := action(d, 2, 15)
		return err
	case op == "finishMap" && (paused || active):
		_, err := action(d, 2, 16)
		return err
	}
	return errors.New("Проверьте состояние построения. Для старта нужны база, заряд от 30% и свободная станция.")
}
func Frame(d Device, final bool) (string, error) {
	req := map[string]any{"frame_type": "I"}
	if final {
		req["req_type"] = 1
		req["force_type"] = 1
	}
	return requestFrame(d, req)
}
func Delta(d Device, session, seq int, retry bool) (string, error) {
	req := map[string]any{"frame_type": "P", "map_id": session, "frame_id": seq}
	if retry {
		req["req_type"] = 1
	}
	return requestFrame(d, req)
}
func requestFrame(d Device, req map[string]any) (string, error) {
	b, _ := json.Marshal(req)
	out, err := action(d, 6, 1, arg{2, string(b)})
	var value string
	for _, row := range out {
		if row.P == 1 {
			json.Unmarshal(row.Value, &value)
		}
	}
	return value, err
}
