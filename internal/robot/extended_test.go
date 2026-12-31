package robot

import (
	"encoding/json"
	"strings"
	"testing"
)

type hours string

func (h hours) Call(method string, in, out any) error { return json.Unmarshal([]byte(h), out) }
func TestNight(t *testing.T) {
	h := hours(`[{"siid":5,"piid":1,"value":true,"code":0},{"siid":5,"piid":2,"value":"22:00","code":0},{"siid":5,"piid":3,"value":"08:00","code":0}]`)
	if Allowed(h, "08:00") != nil || Allowed(h, "22:00") == nil || Allowed(h, "01:00") == nil || Allowed(hours("[]"), "10:00") == nil {
		t.Fatal("quiet hours")
	}
}
func TestCommands(t *testing.T) {
	f := new(fake)
	s := State{Values: map[string]int{"status": 6, "power": 2, "water": 2, "fault": 0, "task": 0, "washing": 0, "battery": 32}}
	if err := Rooms(f, s, []int{3}); err != nil || !strings.Contains(f.action, "selects") {
		t.Fatal(err, f.action)
	}
	if err := Mapping(f, s, "survey"); err != nil || !strings.Contains(f.action, "21") {
		t.Fatal(err)
	}
	s.Values["battery"] = 29
	if Mapping(f, s, "survey") == nil {
		t.Fatal("battery")
	}
	f.action = ""
	if ChangeMap(f, s, nil, true, func() error { t.Fatal("preflight"); return nil }) == nil || f.action != "" {
		t.Fatal("lift unavailable")
	}
	delete(s.Values, "task")
	if Rooms(f, s, []int{3}) == nil {
		t.Fatal("missing task")
	}
}
