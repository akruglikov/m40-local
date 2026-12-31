package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"slices"
	"strconv"
	"strings"
)

type tile struct {
	w, h, left, bottom, step int
	grid                     []byte
}
type frame struct {
	tile
	id, seq, x, y int
	kind          byte
	meta          struct {
		Rism    string
		Curid   json.RawMessage
		Ris     *int
		Suw     int
		Fsm     any
		VW, Cpt map[string][][]int
		Rooms   map[string]map[string]any `json:"seg_inf"`
	}
}

var badFrame = errors.New("Кадр карты повреждён или имеет неизвестный формат.")

func decode(value string) (frame, error) {
	var f frame
	if len(value) > 5<<20 {
		return f, badFrame
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.TrimSpace(value), "="))
	if err != nil {
		return f, badFrame
	}
	r, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return f, badFrame
	}
	defer r.Close()
	raw, err := io.ReadAll(io.LimitReader(r, 5<<20))
	if err != nil || len(raw) < 27 || len(raw) >= 5<<20 {
		return f, badFrame
	}
	u := func(i int) int { return int(binary.LittleEndian.Uint16(raw[i:])) }
	n := func(i int) int { return int(int16(u(i))) }
	f.id, f.seq, f.kind, f.x, f.y = n(0), u(2), raw[4], n(5), n(7)
	f.tile = tile{u(19), u(21), n(23), n(25), n(17), nil}
	if f.w > 2000 || f.h > 2000 || f.w*f.h > len(raw)-27 || f.step <= 0 || f.step > 500 {
		return f, badFrame
	}
	f.grid = bytes.Clone(raw[27 : 27+f.w*f.h])
	rest := bytes.TrimRight(raw[27+len(f.grid):], "\x00")
	if len(rest) > 0 && json.Unmarshal(rest, &f.meta) != nil {
		return f, badFrame
	}
	return f, nil
}
func (t *tile) add(b tile) bool {
	if len(b.grid) == 0 {
		return true
	}
	if len(t.grid) == 0 {
		*t = b
		t.grid = bytes.Clone(b.grid)
		return true
	}
	if t.step != b.step || (b.left-t.left)%t.step != 0 || (b.bottom-t.bottom)%t.step != 0 {
		return false
	}
	dx, dy := (b.left-t.left)/t.step, (b.bottom-t.bottom)/t.step
	x, y := min(0, dx), min(0, dy)
	w, h := max(t.w, dx+b.w)-x, max(t.h, dy+b.h)-y
	if w > 2000 || h > 2000 {
		return false
	}
	if w != t.w || h != t.h {
		pixels := make([]byte, w*h)
		for i := 0; i < t.h; i++ {
			copy(pixels[(i-y)*w-x:], t.grid[i*t.w:(i+1)*t.w])
		}
		t.w, t.h, t.grid = w, h, pixels
		t.left += x * t.step
		t.bottom += y * t.step
	}
	for i, v := range b.grid {
		t.grid[(i/b.w+dy-y)*w+i%b.w+dx-x] += v
	}
	return true
}
func (t tile) render(saved, partial bool) ([]byte, geo, []byte, error) {
	var g geo
	x, y, u, v := t.w, t.h, 0, 0
	for i, val := range t.grid {
		if val == 0 || partial && val > 2 {
			continue
		}
		x = min(x, i%t.w)
		y = min(y, i/t.w)
		u = max(u, i%t.w+1)
		v = max(v, i/t.w+1)
	}
	w, h := u-x, v-y
	if w <= 0 || h <= 0 || saved && max(w, h) > 1200 {
		return nil, g, nil, badFrame
	}
	g.Left = t.left + x*t.step
	g.Top = t.bottom + v*t.step
	g.Step = t.step
	pal := make(color.Palette, 256)
	colors := []uint32{0x99d9cb, 0xf2cc99, 0xafc4ec, 0xc2dfad, 0xdab9ee, 0xadddf3, 0xeeb8af}
	for i := range pal {
		c := uint32(0x72cabc)
		switch {
		case !saved && i == 3:
			c = 0xb3ddd9
		case i == 0:
			c = 0xf7faf9
		case saved && i&128 != 0 || !saved && (i == 2 || i == 250):
			c = 0x27484a
		case saved && i > 64 && i < 127:
			c = 0x668498
		case saved:
			c = colors[(i&63)%len(colors)]
		}
		pal[i] = color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255}
	}
	im := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	for i := 0; i < h; i++ {
		k := (v-1-i)*t.w + x
		copy(im.Pix[i*w:], t.grid[k:k+w])
	}
	mask := make([]byte, len(im.Pix))
	for i, n := range im.Pix {
		if partial && n > 2 {
			im.Pix[i] = 0
		} else if n != 0 {
			mask[i] = 1
		}
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, im)
	return buf.Bytes(), g, mask, err
}

type trace struct {
	X, Y, Step, Map int
	Gap             bool
}
type capture struct {
	obs                         map[int]observation
	samples                     int
	started                     bool
	session, latest, base, size int
	retired                     map[int]bool
	seen                        map[int]byte
	points                      map[int]trace
	canvas                      tile
	key, unaligned              bool
}

func (c *capture) accept(f frame) bool {
	if f.kind != 'I' && f.kind != 'P' {
		return false
	}
	if !c.started || f.id != c.session {
		if c.retired[f.id] {
			return false
		}
		old := c.retired
		if old == nil {
			old = map[int]bool{}
		}
		if c.started {
			old[c.session] = true
		}
		*c = capture{started: true, session: f.id, latest: f.seq, base: f.seq, retired: old, seen: map[int]byte{}, points: map[int]trace{}}
	}
	i := c.latest + int(int16(f.seq-c.latest))
	if abs(i-c.latest) > 4096 || len(c.seen) >= 4000 {
		return false
	}
	prior := c.seen[i]
	if prior != 0 && (f.kind != 'I' || prior == 'I') {
		return false
	}
	if f.kind == 'I' && len(f.grid) > 0 {
		// An old keyframe cannot be mixed with newer deltas already applied.
		if i < c.latest {
			return false
		}
		c.canvas = tile{}
		c.key = true
		c.base = i
		c.unaligned = false
	}
	if !c.key {
		c.base = min(c.base, i)
	}
	if i >= c.base && !c.canvas.add(f.tile) {
		c.unaligned = true
	}
	if len(f.grid) > 0 && c.samples < 500000 && !c.key {
		if c.obs == nil {
			c.obs = map[int]observation{}
		}
		o := observeTile(f)
		c.obs[i] = o
		c.samples += len(o.ends)
	}
	c.seen[i] = f.kind
	c.latest = max(c.latest, i)
	if abs(f.x) < 32760 && abs(f.y) < 32760 {
		id, _ := strconv.Atoi(strings.Trim(string(f.meta.Curid), "\""))
		c.points[i] = trace{X: f.x, Y: f.y, Step: f.step, Map: id}
	}
	return true
}
func (c *capture) summary() ([]trace, int) {
	ids := make([]int, 0, len(c.points))
	for id := range c.points {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out []trace
	var last trace
	for i, id := range ids {
		p := c.points[id]
		p.Gap = i == 0 || id != ids[i-1]+1 || abs(p.X-last.X) > 2600 || abs(p.Y-last.Y) > 2600
		out = append(out, p)
		last = p
	}
	missing := 0
	for i := c.base; i <= c.latest; i++ {
		if c.seen[i] == 0 {
			missing++
		}
	}
	return out, missing
}
