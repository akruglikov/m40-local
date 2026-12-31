package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type Scene struct {
	Source  string
	Layer   layer
	Names   map[int]string
	VW      map[string][][]int
	Drafts  []layerItem
	Pending bool
}
type Shape struct {
	Kind   string
	Index  int
	Points []float64
	Label  string
}

var invalidEdit = errors.New("Проверьте точки, название и выбранную комнату.")
var stale = errors.New("План изменился или не подтверждён. Обновите страницу и сверьте карту.")

func (p *Plan) describe() {
	p.Rooms = map[int]string{}
	p.Centers = map[int][2]int{}
	// Place each label in the largest square fully inside its room.
	side := make([]int, len(p.grid))
	var best [256]int
	for i, r := range p.grid {
		if r == 0 || r == 255 {
			continue
		}
		id := int(r)
		x, y := i%p.Width, i/p.Width
		side[i] = 1
		if x > 0 && y > 0 && p.grid[i-1] == r && p.grid[i-p.Width] == r && p.grid[i-p.Width-1] == r {
			side[i] += min(side[i-1], side[i-p.Width], side[i-p.Width-1])
		}
		if side[i] > best[r] {
			best[r] = side[i]
			p.Centers[id] = [2]int{x - side[i]/2, y - side[i]/2}
		}
		if _, ok := p.Rooms[id]; !ok {
			name := p.scene.Names[id]
			if name == "" {
				name = fmt.Sprintf("Комната %d", id)
			}
			p.Rooms[id] = name
		}
	}
	l := p.scene.Layer
	for _, list := range []struct {
		kind  string
		items []layerItem
	}{{"patch", l.Patches}, {"mirror", l.Mirrors}, {"zone", l.Zones}, {"draft", p.scene.Drafts}} {
		for i, t := range list.items {
			p.Shapes = append(p.Shapes, Shape{list.kind, i, p.project(t.Coords), t.Label})
		}
	}
	for _, key := range []string{"line", "rect", "mop", "addcpt", "nocpt"} {
		for i, r := range p.scene.VW[key] {
			if len(r) >= 4 {
				p.Shapes = append(p.Shapes, Shape{key, i, p.project(r[:4]), ""})
			}
		}
	}
	p.Editable = p.Usable && len(p.Rooms) > 0
	if p.scene.Pending {
		p.Pending = true
		p.Usable = false
	}
}
func (p *Plan) copyScene() Scene {
	var s Scene
	raw, _ := json.Marshal(p.scene)
	json.Unmarshal(raw, &s)
	if s.Names == nil {
		s.Names = map[int]string{}
	}
	return s
}
func (p *Plan) world(pts []int) ([]int, error) {
	if len(pts)%2 != 0 || len(pts) > 128 {
		return nil, invalidEdit
	}
	c := make([]int, len(pts))
	for i, x := range pts {
		if x < 0 || i%2 == 0 && x > p.Width || i%2 == 1 && x > p.Height {
			return nil, invalidEdit
		}
		if i%2 == 0 {
			c[i] = p.left + x*p.step
		} else {
			c[i] = p.top - x*p.step
		}
	}
	return c, nil
}
func (p *Plan) modify(b input) (Scene, error) {
	s := p.copyScene()
	l := &s.Layer
	label := strings.TrimSpace(b.Label)
	if utf8.RuneCountInString(label) > 40 {
		return s, invalidEdit
	}
	coords, err := p.world(b.Points)
	if err != nil {
		return s, err
	}
	t := layerItem{Kind: b.Action, Label: label, Coords: coords}
	switch b.Action {
	case "name":
		if p.Rooms[b.Room] == "" {
			return s, invalidEdit
		}
		s.Names[b.Room] = label
	case "zone", "draft":
		local := *p
		local.Usable = p.Editable
		z, e := local.area(b.Rect, b.Repeat)
		if e != nil {
			return s, e
		}
		t.Coords = z[:4]
		t.Repeat = b.Repeat
		if b.Action == "zone" {
			if label == "" {
				return s, invalidEdit
			}
			for _, z := range l.Zones {
				if z.Label == label {
					return s, errors.New("Такое название зоны уже есть.")
				}
			}
			l.Zones = append(l.Zones, t)
		} else {
			s.Drafts = append(s.Drafts, t)
		}
	case "boundary", "outline", "keep":
		if len(coords) < 4 {
			return s, invalidEdit
		}
		if len(coords) == 4 && (coords[0] == coords[2] || coords[1] == coords[3]) {
			return s, invalidEdit
		}
		if b.Action == "boundary" {
			if p.Rooms[b.Room] == "" {
				return s, invalidEdit
			}
			t.Room = b.Room
		}
		t.Keep = b.Action == "keep"
		l.Patches = append(l.Patches, t)
	case "reflection", "mirror":
		if b.Action == "reflection" && reflected(p.Width, p.Height, p.grid, b.Points) == nil {
			return s, noReflection
		}
		if mirror(p.project(coords)) == nil {
			return s, invalidEdit
		}
		t.Origin = []int{p.info.MapID, p.left, p.top, p.step}
		t.Frame = []int{p.Width, p.Height}
		l.Mirrors = append(l.Mirrors, t)
	case "remove":
		items := map[string]*[]layerItem{"zone": &l.Zones, "patch": &l.Patches, "mirror": &l.Mirrors, "draft": &s.Drafts}[b.Kind]
		if items == nil || b.Index == nil || *b.Index < 0 || *b.Index >= len(*items) {
			return s, invalidEdit
		}
		i := *b.Index
		*items = append((*items)[:i], (*items)[i+1:]...)
	default:
		return s, invalidEdit
	}
	if len(l.Mirrors)+len(l.Patches)+len(l.Zones)+len(s.Drafts) > 150 {
		return s, errors.New("Удалите ненужные элементы.")
	}
	return s, nil
}
func (a *app) saveScene(s Scene) (any, error) {
	p, err := compose(a.mapDir(), &s)
	if err != nil || p == nil || p.source != s.Source || !p.Editable {
		return nil, invalidEdit
	}
	if err = store(filepath.Join(a.mapDir(), "local.json"), s); err != nil {
		return nil, err
	}
	a.plan = p
	pr := a.p
	pr.PlanHash = p.Hash
	pr.Verified = pr.Verified && a.p.PlanHash != "" && p.Usable
	return p, a.save(pr)
}
