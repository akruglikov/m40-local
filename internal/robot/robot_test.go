package robot

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fake struct {
	calls                []string
	action               string
	status, fault, power int
	raw                  string
	fail                 bool
}

func (f *fake) Call(method string, in, out any) error {
	f.calls = append(f.calls, method)
	var reply any
	switch method {
	case "miIO.info":
		reply = map[string]string{"model": "unsupported"}
	case "get_properties":
		values := map[string]any{"2.1": f.status, "4.7": 2, "4.25": 4, "2.2": f.fault, "4.18": f.raw, "2.3": f.power, "2.8": 2}
		var rows []map[string]any
		for _, p := range in.([]property) {
			rows = append(rows, map[string]any{"code": 0, "siid": p.S, "piid": p.P, "value": values[p.DID]})
		}
		reply = rows
	case "action":
		data, _ := json.Marshal(in)
		f.action = string(data)
		if f.fail {
			return errors.New("timeout")
		}
		reply = map[string]int{"code": 0}
	case "set_properties":
		f.power = in.([]property)[0].Value.(int)
		reply = []map[string]int{{"code": 0}}
	}
	b, _ := json.Marshal(reply)
	return json.Unmarshal(b, out)
}
func TestStation(t *testing.T) {
	f := &fake{status: 21, raw: "[107,107]"}
	if Verify(f) == nil {
		t.Fatal("unsupported model")
	}
	s, err := Read(f)
	if err != nil || len(s.Issues) != 1 || !strings.Contains(s.Issues[0], "107") || s.CanWash {
		t.Fatal(s)
	}
	if Act(f, s, "wash", 2, nil) == nil {
		t.Fatal("resumed with issue")
	}
	f.raw = "0"
	s, _ = Read(f)
	if !s.CanWash || Act(f, s, "wash", 1, nil) == nil || Act(f, s, "wash", 2, nil) != nil || !strings.Contains(f.action, "1,1") {
		t.Fatal(s)
	}
}
func TestActions(t *testing.T) {
	f := &fake{status: 13, power: 2}
	s, _ := Read(f)
	s.Values["task"] = 0
	if Settings(f, s, map[string]int{"power": 4}) == nil || Settings(f, s, map[string]int{"power": 0}) != nil || f.power != 0 {
		t.Fatal("settings")
	}
	if Act(f, s, "areas", 0, [][5]int{{-50, 20, 30, 100, 1}}) != nil || !strings.Contains(f.action, "[-50,20,30,100,1,2,2]") {
		t.Fatal(f.action)
	}
	f.fail = true
	n := len(f.calls)
	if Act(f, s, "start", 0, nil) == nil || len(f.calls) != n+1 {
		t.Fatal("action repeated")
	}
	s.Values["status"] = 11
	if Act(f, s, "dock", 0, nil) == nil || len(f.calls) != n+1 {
		t.Fatal("mapping interrupted")
	}
}
