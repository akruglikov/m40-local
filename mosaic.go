package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type observation struct {
	x, y int
	ends [][2]int
}

func observeTile(f frame) observation {
	o := observation{x: f.x, y: f.y}
	if abs(f.x) >= 32760 || abs(f.y) >= 32760 || f.kind != 'P' {
		return o
	}
	for i, v := range f.grid {
		if v == 1 || v == 2 {
			o.ends = append(o.ends, [2]int{f.left + i%f.w*f.step, f.bottom + i/f.w*f.step})
			if len(o.ends) >= 4096 {
				break
			}
		}
	}
	return o
}
func (c *capture) sketch() tile {
	t := c.canvas
	t.grid = bytes.Clone(t.grid)
	if t.step <= 0 {
		return t
	}
	for i, v := range t.grid {
		if v > 2 {
			t.grid[i] = 0
		}
	}
	// Positive updates suggest a clear line of sight, not measured floor.
	// Mark inferred cells separately and stop at the first known wall.
	if c.key {
		return t
	}
	for _, o := range c.obs {
		x, y := (o.x-t.left)/t.step, (o.y-t.bottom)/t.step
		if x < 0 || x >= t.w || y < 0 || y >= t.h {
			continue
		}
		for _, p := range o.ends {
			dx, dy := (p[0]-t.left)/t.step-x, (p[1]-t.bottom)/t.step-y
			d := max(abs(dx), abs(dy))
			if d*t.step > 8000 {
				continue
			}
			for j := 0; j < d; j++ {
				xx, yy := x+dx*j/d, y+dy*j/d
				if xx < 0 || xx >= t.w || yy < 0 || yy >= t.h {
					break
				}
				k := yy*t.w + xx
				if t.grid[k] == 2 {
					break
				}
				if t.grid[k] == 0 {
					t.grid[k] = 3
				}
			}
		}
	}
	return t
}

// Sketches never supply room IDs or coordinates for movement. Only join
// near-coincident surveys with independent evidence from walls and floor.
func joinSketch(a, b tile) (tile, int, bool) {
	if a.step != b.step || a.step < 1 || len(a.grid) == 0 || len(b.grid) == 0 {
		return a, 0, false
	}
	dx, dy := (b.left-a.left)/a.step, (b.bottom-a.bottom)/a.step
	var walls []int
	floorA, floorB, wallsA := 0, 0, 0
	for _, v := range a.grid {
		if v == 1 {
			floorA++
		}
		if v == 2 {
			wallsA++
		}
	}
	for i, v := range b.grid {
		if v == 2 {
			walls = append(walls, i)
		}
		if v == 1 {
			floorB++
		}
	}
	if min(wallsA, len(walls)) < 40 || len(walls) > 60000 || min(floorA, floorB) < 300 {
		return a, 0, false
	}
	best, bx, by := -1, 0, 0
	for y := dy - 5; y <= dy+5; y++ {
		for x := dx - 5; x <= dx+5; x++ {
			score := 0
			for _, i := range walls {
				u, v := i%b.w+x, i/b.w+y
				if u >= 0 && u < a.w && v >= 0 && v < a.h && a.grid[v*a.w+u] == 2 {
					score++
				}
			}
			if score > best {
				best, bx, by = score, x, y
			}
		}
	}
	if best < 25 || best*5 < min(len(walls), wallsA) {
		return a, 0, false
	}
	l, d := min(bx, 0), min(by, 0)
	w, h := max(a.w, bx+b.w)-l, max(a.h, by+b.h)-d
	if w > 2000 || h > 2000 {
		return a, 0, false
	}
	m := tile{w, h, a.left + l*a.step, a.bottom + d*a.step, a.step, make([]byte, w*h)}
	for y := 0; y < a.h; y++ {
		copy(m.grid[(y-d)*w-l:], a.grid[y*a.w:(y+1)*a.w])
	}
	overlap, added := 0, 0
	for i, v := range b.grid {
		if v == 0 {
			continue
		}
		j := (i/b.w+by-d)*w + i%b.w + bx - l
		prev := m.grid[j]
		if v == 1 && prev == 1 {
			overlap++
		}
		if prev == 0 || prev == 3 {
			if v == 1 || v == 2 {
				added++
			}
			m.grid[j] = v
		} else if v == 2 {
			m.grid[j] = 2
		}
	}
	if overlap*2 < min(floorA, floorB) {
		return a, 0, false
	}
	return m, added, true
}

type Assembly struct {
	Passes, Added, Fragments int
	Updated                  string
}
type mosaic struct {
	Assembly
	Image           []byte
	Left, Top, Step int
}

func (o *observer) loadMosaic(dir string) {
	var m mosaic
	if b, e := os.ReadFile(filepath.Join(dir, "assembly.json")); e == nil && json.Unmarshal(b, &m) == nil {
		im := frameRaster(m.Image)
		if im == nil {
			return
		}
		w, h := im.Rect.Dx(), im.Rect.Dy()
		if m.Step <= 0 || m.Step > 500 || w > 2000 || h > 2000 || m.Passes < 1 || m.Passes > 5 {
			return
		}
		o.combined = tile{w, h, m.Left, m.Top - h*m.Step, m.Step, make([]byte, w*h)}
		for y := 0; y < h; y++ {
			copy(o.combined.grid[(h-y-1)*w:], im.Pix[y*im.Stride:y*im.Stride+w])
		}
		o.mosaic = m
	}
}
func (o *observer) assembled() mosaic { o.mu.Lock(); defer o.mu.Unlock(); return o.mosaic }

// Called while holding the observer lock at the end of a completed survey.
func (o *observer) assemble(dir string, c *capture, more bool) bool {
	t := c.sketch()
	count, added := 1, 0
	if more {
		var ok bool
		t, added, ok = joinSketch(o.combined, t)
		if !ok {
			return false
		}
		count = o.mosaic.Passes + 1
	}
	frames := len(c.seen)
	if more {
		frames += o.mosaic.Fragments
	}
	return o.saveMosaic(dir, t, count, added, frames)
}
func (o *observer) saveMosaic(dir string, t tile, count, added, frames int) bool {
	img, g, _, err := t.render(false, false)
	if err != nil {
		return false
	}
	m := mosaic{Assembly{count, added, frames, time.Now().Format("02.01 15:04:05")}, img, g.Left, g.Top, g.Step}
	if store(filepath.Join(dir, "assembly.json"), m) != nil {
		return false
	}
	o.mosaic = m
	o.combined = t
	return true
}
