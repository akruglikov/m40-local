package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// Flood only connected floor beyond the selected line. Walls, gaps and
// disconnected rooms on that side must not be erased by a half-plane cut.
func reflected(w, h int, floor []byte, pts []int) []byte {
	if len(pts) != 6 || len(floor) != w*h {
		return nil
	}
	for i, n := range pts {
		if n < 0 || i%2 == 0 && n > w || i%2 == 1 && n > h {
			return nil
		}
	}
	x, y, dx, dy := pts[0], pts[1], pts[2]-pts[0], pts[3]-pts[1]
	side := dx*(pts[5]-y) - dy*(pts[4]-x)
	length := math.Hypot(float64(dx), float64(dy))
	if length < 2 || math.Abs(float64(side)) < length {
		return nil
	}
	ok := func(u, v int) bool {
		if u < 0 || u >= w || v < 0 || v >= h {
			return false
		}
		value := floor[v*w+u]
		cross := dx*(2*(v-y)+1) - dy*(2*(u-x)+1)
		return value != 0 && value != 255 && cross != 0 && (cross > 0) == (side > 0)
	}
	start, best := -1, 26
	for v := pts[5] - 2; v <= pts[5]+2; v++ {
		for u := pts[4] - 2; u <= pts[4]+2; u++ {
			a, b := 2*(u-pts[4])+1, 2*(v-pts[5])+1
			if d := a*a + b*b; d < best && ok(u, v) {
				start = v*w + u
				best = d
			}
		}
	}
	if start < 0 {
		return nil
	}
	mask := make([]byte, w*h)
	queue := []int{start}
	mask[start] = 1
	touches := false
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		u, v := i%w, i/w
		a, b := float64(u-x)+.5, float64(v-y)+.5
		proj := (a*float64(dx) + b*float64(dy)) / length
		if proj >= -1 && proj <= length+1 && math.Abs(float64(dx)*b-float64(dy)*a) <= 3*length {
			touches = true
		}
		for _, d := range [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
			m, n := u+d[0], v+d[1]
			j := n*w + m
			if ok(m, n) && mask[j] == 0 {
				mask[j] = 1
				queue = append(queue, j)
			}
		}
	}
	if !touches {
		return nil
	}
	return mask
}

var noReflection = errors.New("Укажите края зеркала и коснитесь цветной области отражения рядом с линией.")

type framePosition struct{ Map, Step, Left, Top int }

func position(s Stream) framePosition {
	p := framePosition{Step: s.Step, Left: s.Left, Top: s.Top}
	for _, q := range s.Track {
		if q.Map <= 0 || q.Step != p.Step || p.Map != 0 && p.Map != q.Map {
			return framePosition{}
		}
		p.Map = q.Map
	}
	if p.Map == 0 || p.Step < 1 || p.Step > 500 {
		return framePosition{}
	}
	return p
}

type savedFrame struct {
	Position framePosition
	Image    []byte
}

func unpackFrame(raw []byte) (s savedFrame) {
	if len(raw) > 0 && raw[0] == '{' {
		json.Unmarshal(raw, &s)
	} else {
		json.Unmarshal(raw, &s.Image)
	}
	return
}
func frameRaster(b []byte) *image.Paletted {
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width > 2400 || cfg.Height > 2400 {
		return nil
	}
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	p, _ := im.(*image.Paletted)
	return p
}

// Legacy files omitted the coordinate origin. Match only the same crop
// with near-identical nonempty pixels from the current recording, for display only.
func sameCrop(b, ref []byte) bool {
	if bytes.Equal(b, ref) {
		return true
	}
	a, r := frameRaster(b), frameRaster(ref)
	if a == nil || r == nil || a.Rect != r.Rect {
		return false
	}
	count, same := 0, 0
	for i, n := range a.Pix {
		if n != 0 || r.Pix[i] != 0 {
			count++
			if n == r.Pix[i] {
				same++
			}
		}
	}
	return count >= 200 && same*100 >= count*96
}

type reflectionView struct {
	Hash          string
	Shared        bool
	Lines         [][]int
	Mask, Preview []byte
}

func (a *app) reflection(b input) (any, error) {
	if b.Action == "plan" {
		p := a.plan
		if p == nil || !p.Editable || p.Hash != b.Hash {
			return nil, stale
		}
		m := reflected(p.Width, p.Height, p.grid, b.Points)
		if m == nil {
			return nil, noReflection
		}
		return reflectionView{Preview: m}, nil
	}
	var f savedFrame
	if b.Label == "assembly" {
		f = savedFrame{Image: a.watch.assembled().Image}
	} else if b.Label == "route" {
		a.watch.mu.Lock()
		s := a.watch.snap
		a.watch.mu.Unlock()
		f = savedFrame{position(s.Stream), s.Image}
	} else {
		f = a.watch.gallery.frame(a.dir, b.Label)
	}
	im := frameRaster(f.Image)
	if im == nil {
		return nil, badFrame
	}
	p := f.Position
	scope := fmt.Sprintf("image-%x", sha256.Sum256(f.Image))
	shared := p.Map > 0 && p.Step > 0
	if shared {
		scope = fmt.Sprintf("%d-%d-%d", a.p.ID, p.Map, p.Step)
	} else {
		p.Step = 1
	}
	file := filepath.Join(a.dir, "reflections.json")
	rules := map[string][][]int{}
	if data, e := os.ReadFile(file); e == nil {
		if json.Unmarshal(data, &rules) != nil || rules == nil {
			return nil, badFrame
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	lines := rules[scope]
	digest := func() string {
		data, _ := json.Marshal([]any{scope, p, sha256.Sum256(f.Image), lines})
		return fmt.Sprintf("%x", sha256.Sum256(data))
	}
	if b.Action != "view" && b.Hash != digest() {
		return nil, stale
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	floor := make([]byte, w*h)
	for i, n := range im.Pix {
		if n != 0 && n != 2 && n != 250 {
			floor[i] = 1
		}
	}
	out := reflectionView{Shared: shared}
	switch b.Action {
	case "view":
	case "preview", "add":
		mask := reflected(w, h, floor, b.Points)
		if mask == nil {
			return nil, noReflection
		}
		if b.Action == "preview" {
			out.Preview = mask
			break
		}
		if len(lines) >= 16 {
			return nil, errors.New("Уберите ненужные линии зеркал.")
		}
		coords := make([]int, 6)
		for i, v := range b.Points {
			if i%2 == 0 {
				coords[i] = p.Left + v*p.Step
			} else {
				coords[i] = p.Top - v*p.Step
			}
		}
		lines = append(lines, coords)
	case "remove":
		if b.Index == nil || *b.Index < 0 || *b.Index >= len(lines) {
			return nil, invalidEdit
		}
		lines = append(lines[:*b.Index], lines[*b.Index+1:]...)
	default:
		return nil, invalidEdit
	}
	if b.Action == "add" || b.Action == "remove" {
		if len(lines) == 0 {
			delete(rules, scope)
		} else {
			rules[scope] = lines
		}
		if e := store(file, rules); e != nil {
			return nil, e
		}
	}
	out.Hash = digest()
	for _, line := range lines {
		pts := make([]int, len(line))
		for i, v := range line {
			if i%2 == 0 {
				pts[i] = (v - p.Left) / p.Step
			} else {
				pts[i] = (p.Top - v) / p.Step
			}
		}
		out.Lines = append(out.Lines, pts)
		if mask := reflected(w, h, floor, pts); mask != nil {
			if out.Mask == nil {
				out.Mask = mask
			} else {
				for i, v := range mask {
					out.Mask[i] |= v
				}
			}
		}
	}
	return out, nil
}
