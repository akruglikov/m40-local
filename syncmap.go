package main

import (
	"encoding/base64"
	"errors"
	"github.com/akruglikov/m40-local/internal/robot"
	"path/filepath"
	"slices"
	"strconv"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func (p *Plan) native(b input) (Scene, map[string]any, error) {
	s := p.copyScene()
	id := b.Room
	body := map[string]any{"mapid": p.info.MapID}
	bad := func() (Scene, map[string]any, error) { return s, nil, invalidEdit }
	if b.Action == "split" || b.Action == "merge" || b.Action == "sendName" {
		if id < 1 || id > 63 || !slices.Contains(p.original, byte(id)) {
			return bad()
		}
		switch b.Action {
		case "sendName":
			rooms := map[string]map[string]any{}
			for _, r := range p.original {
				if r == 0 {
					continue
				}
				key := strconv.Itoa(int(r))
				if rooms[key] != nil {
					continue
				}
				raw := p.info.Rooms[key]
				if raw == nil {
					return s, nil, errors.New("В снимке нет названий M40. Доступно локальное переименование.")
				}
				m := map[string]any{}
				for k, v := range raw {
					m[k] = v
				}
				if name := s.Names[int(r)]; name != "" {
					m["name"] = base64.StdEncoding.EncodeToString([]byte(name))
					m["type"] = 0
					m["index"] = 0
				}
				rooms[key] = m
			}
			if s.Names[id] == "" {
				return bad()
			}
			body["nsr"] = rooms
		case "merge":
			if len(b.Rooms) != 2 || b.Rooms[0] != id || id == b.Rooms[1] || b.Rooms[1] < 1 || b.Rooms[1] > 63 {
				return bad()
			}
			other := byte(b.Rooms[1])
			adjacent := false
			for i, n := range p.original {
				if int(n) != id {
					continue
				}
				if i%p.Width > 0 && p.original[i-1] == other || i%p.Width+1 < p.Width && p.original[i+1] == other || i >= p.Width && p.original[i-p.Width] == other || i+p.Width < len(p.original) && p.original[i+p.Width] == other {
					adjacent = true
					break
				}
			}
			if !adjacent {
				return s, nil, errors.New("Комнаты должны граничить.")
			}
			body["msr"] = b.Rooms
			s.Pending = true
		case "split":
			c, e := p.world(b.Points)
			if e != nil || len(c) != 4 {
				return bad()
			}
			x, y := b.Points[0], b.Points[1]
			dx, dy := b.Points[2]-x, b.Points[3]-y
			n := max(abs(dx), abs(dy))
			if n < 2 {
				return bad()
			}
			var pos, neg, cross bool
			for i, r := range p.original {
				if int(r) == id {
					z := dx*(i/p.Width-y) - dy*(i%p.Width-x)
					pos = pos || z > 0
					neg = neg || z < 0
				}
			}
			for i := 0; i <= n; i++ {
				u, v := min(p.Width-1, x+dx*i/n), min(p.Height-1, y+dy*i/n)
				cross = cross || int(p.original[v*p.Width+u]) == id
			}
			if !pos || !neg || !cross {
				return bad()
			}
			body["dsrid"] = append(c, id)
			s.Pending = true
		}
		return s, body, nil
	}
	key := b.Action
	if !slices.Contains([]string{"line", "rect", "mop", "addcpt"}, key) || s.VW == nil {
		return s, nil, errors.New("Нет данных о зонах M40. Обновите снимок перед отправкой.")
	}
	parent, keys := "vw", []string{"line", "rect", "mop"}
	if key == "addcpt" {
		parent, keys = "cpt", []string{"addcpt", "nocpt"}
	}
	// The robot replaces the whole group. Only an explicit [] means empty.
	for _, k := range keys {
		if s.VW[k] == nil {
			return s, nil, errors.New("Снимок неполный. Для защиты зон M40 отправка отключена. Получите новый план.")
		}
		for _, item := range s.VW[k] {
			if len(item) < 4 {
				return bad()
			}
		}
	}
	items := s.VW[key]
	if b.Index != nil {
		i := *b.Index
		if i < 0 || i >= len(items) {
			return bad()
		}
		items = append(items[:i], items[i+1:]...)
	} else {
		c, e := p.world(b.Points)
		if e != nil || len(c) != 4 || max(abs(c[0]-c[2]), abs(c[1]-c[3])) < 2*p.step {
			return bad()
		}
		if key != "line" {
			z, e := p.area(b.Rect, 1)
			if e != nil {
				return bad()
			}
			c = z[:4]
		}
		if key == "addcpt" {
			used := map[int]bool{}
			for _, r := range items {
				if len(r) > 4 {
					used[r[4]] = true
				}
			}
			i := 1
			for used[i] {
				i++
			}
			c = append(c, i)
		}
		items = append(items, c)
	}
	s.VW[key] = items
	group := map[string][][]int{}
	for _, k := range keys {
		group[k] = append([][]int{}, s.VW[k]...)
	}
	return s, map[string]any{parent: group}, nil
}
func (a *app) syncMap(d robot.Device, state robot.State, b input) (any, error) {
	sc, payload, err := a.plan.native(b)
	if err != nil {
		return nil, err
	}
	// Write the old geometry as pending only after the robot preflight.
	// Its new hash invalidates the previous verification even across a crash.
	err = robot.ChangeMap(d, state, payload, b.Action == "addcpt" && b.Index == nil, func() error {
		pending := a.plan.copyScene()
		pending.Pending = true
		p, e := compose(a.mapDir(), &pending)
		if e != nil || p == nil || !p.Editable {
			return invalidEdit
		}
		if e = store(filepath.Join(a.mapDir(), "local.json"), pending); e != nil {
			return e
		}
		a.plan = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	if sc.Pending {
		return a.plan, nil
	}
	return a.saveScene(sc)
}
