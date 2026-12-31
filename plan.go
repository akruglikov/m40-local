package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
)

// The 1.6 plan is a paletted PNG. Keep its original bytes and edits untouched.
// Only render a local copy. A new plan or edit set needs explicit confirmation.
type Plan struct {
	Width, Height             int
	Hash                      string
	Usable, Pending, Editable bool
	Zones                     []Zone
	ReviewZones               []Zone
	MapID, Left, Top, Step    int
	Rooms                     map[int]string
	Centers                   map[int][2]int
	Shapes                    []Shape
	original, png, grid       []byte
	source                    string
	scene                     Scene
	info                      geo
	left, top, step           int
}
type Zone struct {
	Label  string
	Rect   [4]int
	Repeat int
}
type layerItem struct {
	Kind, Label           string
	Coords, Origin, Frame []int
	Room, Repeat          int
	Keep, Review          bool
}
type layer struct{ Patches, Mirrors, Zones []layerItem }
type geo struct {
	MapID, Left, Top, Step int
	VW                     map[string][][]int
	Rooms                  map[string]map[string]any
	Temporary              bool
	Status                 *int
}
type edits struct {
	Names   map[int]string
	Geo     geo
	Frame   []json.RawMessage
	Pending bool
	Layers  map[string]layer
}

var badPlan = errors.New("проверьте plan.png и edits.json из одной резервной копии")

func readPlan(dir string) (*Plan, error) {
	return compose(dir, nil)
}
func compose(dir string, next *Scene) (*Plan, error) {
	b, err := os.ReadFile(filepath.Join(dir, "plan.png"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width > 1200 || cfg.Height > 1200 {
		return nil, badPlan
	}
	raw, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, badPlan
	}
	p := &Plan{Width: cfg.Width, Height: cfg.Height, png: b, Zones: []Zone{}}
	meta, err := os.ReadFile(filepath.Join(dir, "edits.json"))
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	var e edits
	if err != nil || json.Unmarshal(meta, &e) != nil {
		return p, badPlan
	}
	digest := sha256.Sum256(append(b[:len(b):len(b)], meta...))
	p.Hash = hex.EncodeToString(digest[:])
	im, ok := raw.(*image.Paletted)
	g := e.Geo
	p.Pending = e.Pending
	if !ok || e.Pending || g.Temporary || g.MapID <= 0 || g.Step < 1 || g.Step > 200 || g.Left < -200000 || g.Left > 200000 || g.Top < -200000 || g.Top > 200000 || (g.Status != nil && *g.Status != 2) || len(e.Frame) < 3 {
		return p, nil
	}
	var w, h int
	var mask string
	json.Unmarshal(e.Frame[0], &w)
	json.Unmarshal(e.Frame[1], &h)
	json.Unmarshal(e.Frame[2], &mask)
	if w != p.Width || h != p.Height {
		return p, nil
	}
	pixels := make([]byte, w*h)
	for i, n := range im.Pix {
		if n != 0 {
			pixels[i] = 1
		}
	}
	hash := sha256.Sum256(pixels)
	if mask != hex.EncodeToString(hash[:]) {
		return p, nil
	}
	p.left, p.top, p.step = g.Left, g.Top, g.Step
	p.grid = make([]byte, w*h)
	for i, v := range im.Pix {
		if v > 0 && v < 127 {
			p.grid[i] = v & 63
		}
	}
	p.info = g
	p.MapID = g.MapID
	p.Left = g.Left
	p.Top = g.Top
	p.Step = g.Step
	p.original = bytes.Clone(p.grid)
	p.source = p.Hash
	sc := Scene{Source: p.Hash, Layer: e.Layers[strconv.Itoa(g.MapID)], Names: e.Names, VW: g.VW}
	if next == nil {
		var saved Scene
		data, err := os.ReadFile(filepath.Join(dir, "local.json"))
		if err == nil {
			if json.Unmarshal(data, &saved) != nil {
				return nil, badPlan
			}
			if saved.Source == p.Hash {
				next = &saved
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	if next != nil {
		if next.Source != p.Hash {
			return nil, badPlan
		}
		sc = *next
		data, _ := json.Marshal(sc)
		h := sha256.Sum256(data)
		p.Hash = hex.EncodeToString(h[:])
	}
	p.scene = sc
	l := sc.Layer
	p.Usable = true
	for _, t := range l.Patches {
		pts := p.project(t.Coords)
		if t.Review || len(pts) < 4 || t.Room < 0 || t.Room > 63 {
			p.Usable = false
			continue
		}
		if len(pts) == 4 {
			pts = []float64{pts[0], pts[1], pts[2], pts[1], pts[2], pts[3], pts[0], pts[3]}
		}
		if t.Kind == "boundary" && t.Room == 0 {
			p.Usable = false
			continue
		}
		p.paint(pts, t.Keep, byte(t.Room), t.Kind == "boundary")
	}
	for _, t := range l.Mirrors {
		if len(t.Origin) != 4 || t.Origin[0] != g.MapID || t.Origin[1] != p.left || t.Origin[2] != p.top || t.Origin[3] != p.step || len(t.Frame) < 2 || t.Frame[0] != w || t.Frame[1] != h || t.Review {
			p.Usable = false
			continue
		}
		if t.Kind == "reflection" {
			pts := p.project(t.Coords)
			r := make([]int, len(pts))
			for i, x := range pts {
				r[i] = int(x)
			}
			mask := reflected(w, h, p.grid, r)
			if mask == nil {
				p.Usable = false
				continue
			}
			for i, n := range mask {
				if n != 0 {
					p.grid[i] = 255
				}
			}
			continue
		}
		poly := mirror(p.project(t.Coords))
		if len(poly) == 0 {
			p.Usable = false
			continue
		}
		p.paint(poly, false, 0, false)
	}
	for _, t := range l.Zones {
		pts := p.project(t.Coords)
		if len(pts) != 4 || t.Review {
			continue
		}
		r := [4]int{int(pts[0]), int(pts[3]), int(pts[2]), int(pts[1])}
		if _, err := p.area(r, t.Repeat); err == nil {
			p.Zones = append(p.Zones, Zone{t.Label, r, t.Repeat})
		} else if p.Usable && t.Repeat >= 1 && t.Repeat <= 3 {
			// Keep these visible for correction, never as runnable schedule targets.
			p.ReviewZones = append(p.ReviewZones, Zone{t.Label, r, t.Repeat})
		}
	}
	p.describe()
	out := image.NewRGBA(im.Bounds())
	for i, v := range im.Pix {
		x, y := i%w, i/w
		c := im.At(x, y)
		if p.grid[i] == 255 {
			c = color.White
		} else if n := p.grid[i]; n > 0 && n != v&63 && int(n) < len(im.Palette) {
			c = im.Palette[n]
		}
		out.Set(x, y, c)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	p.png = buf.Bytes()
	return p, nil
}
func (p *Plan) project(coords []int) []float64 {
	if len(coords)%2 != 0 || len(coords) > 128 {
		return nil
	}
	out := make([]float64, len(coords))
	for i, v := range coords {
		if v < -500000 || v > 500000 {
			return nil
		}
		d, lim := v-p.left, p.Width
		if i%2 == 1 {
			d, lim = p.top-v, p.Height
		}
		x := math.Round(float64(d) / float64(p.step))
		if x < 0 || x > float64(lim) {
			return nil
		}
		out[i] = x
	}
	return out
}
func mirror(pts []float64) []float64 {
	if len(pts) != 6 {
		return nil
	}
	x, y, u, v, a, b := pts[0], pts[1], pts[2], pts[3], pts[4], pts[5]
	dx, dy := u-x, v-y
	size := dx*dx + dy*dy
	if size < 4 {
		return nil
	}
	k := (dx*(b-y) - dy*(a-x)) / size
	if math.Abs(k)*math.Sqrt(size) < 1 {
		return nil
	}
	t := ((a-x)*dx + (b-y)*dy) / size
	m := max(0, -t, t-1)
	return []float64{x, y, u, v, u - dy*k + dx*m, v + dx*k + dy*m, x - dy*k - dx*m, y + dx*k - dy*m}
}
func (p *Plan) paint(poly []float64, invert bool, room byte, existingOnly bool) {
	if room == 0 {
		room = 255
	}
	for i, n := range p.grid {
		if existingOnly && (n == 0 || n == 255) {
			continue
		}
		x, y := float64(i%p.Width)+.5, float64(i/p.Width)+.5
		inside := false
		for j, k := 0, len(poly)-2; j < len(poly); k, j = j, j+2 {
			a, b, u, v := poly[j], poly[j+1], poly[k], poly[k+1]
			if (b > y) != (v > y) && x < (u-a)*(y-b)/(v-b)+a {
				inside = !inside
			}
		}
		if inside != invert {
			p.grid[i] = room
		}
	}
}
func (p *Plan) area(r [4]int, count int) ([5]int, error) {
	if !p.Usable {
		return [5]int{}, stale
	}
	if err := p.checkRect(r, count); err != nil {
		return [5]int{}, err
	}
	x, y, u, v := r[0], r[1], r[2], r[3]
	return [5]int{p.left + x*p.step, p.top - v*p.step, p.left + u*p.step, p.top - y*p.step, count}, nil
}

func (p *Plan) checkRect(r [4]int, count int) error {
	x, y, u, v := r[0], r[1], r[2], r[3]
	if x < 0 || y < 0 || u > p.Width || v > p.Height || u < x || v < y || u-x < 2 || v-y < 2 || count < 1 || count > 3 {
		return errors.New("Проверьте границы зоны и число проходов.")
	}
	found := false
	for row := y; row < v; row++ {
		for _, n := range p.grid[row*p.Width+x : row*p.Width+u] {
			if n == 255 {
				return errors.New("Зона заходит на скрытый участок плана.")
			}
			found = found || n != 0
		}
	}
	if !found {
		return errors.New("В зоне нет пола.")
	}
	return nil
}
