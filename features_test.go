package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sample(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	im := image.NewPaletted(image.Rect(0, 0, 50, 40), color.Palette{color.White, color.Black, color.RGBA{0, 100, 200, 255}})
	for i := range im.Pix {
		im.Pix[i] = 1
		if i%50 >= 30 {
			im.Pix[i] = 2
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, im); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plan.png"), out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(bytes.Repeat([]byte{1}, len(im.Pix)))
	data := map[string]any{"geo": geo{MapID: 12, Step: 50, Top: 200, VW: map[string][][]int{"addcpt": {{0, 0, 250, 200, 1}}, "nocpt": {}}}, "frame": []any{50, 40, hex.EncodeToString(hash[:])}}
	if err := store(filepath.Join(dir, "edits.json"), data); err != nil {
		t.Fatal(err)
	}
	p, err := readPlan(dir)
	if err != nil || p == nil || !p.Usable {
		t.Fatal("plan", err)
	}
	return &app{dir: dir, p: profile{ID: 4, PlanHash: p.Hash, Verified: true}, plan: p}
}
func TestVisibleRoomsAndUndo(t *testing.T) {
	a := sample(t)
	before := a.plan.Hash
	v, e := a.plan.preview([]int{1})
	if e != nil || !v.Native || v.Total != 1200 {
		t.Fatal(v, e)
	}
	edit := input{Hash: before, Action: "outline", Points: []int{0, 0, 10, 20}}
	if _, err := a.execute("edit", edit); err != nil {
		t.Fatal(err)
	}
	if _, err := a.execute("edit", edit); err != stale {
		t.Fatal("stale update")
	}
	p, e := readPlan(a.dir)
	if e != nil || p.Hash != a.plan.Hash || !a.view(nil).Ready {
		t.Fatal("restore")
	}
	v, e = p.preview([]int{1})
	if e != nil || v.Native || v.Covered != 1000 || v.Total != 1000 || len(v.Rects) != 2 {
		t.Fatal(v, e)
	}
	for _, r := range v.Rects {
		if _, err := p.area(r, 1); err != nil || r[2] > 30 {
			t.Fatal("outside", r)
		}
	}
	zero := 0
	if _, err := a.execute("edit", input{Action: "remove", Hash: p.Hash, Kind: "patch", Index: &zero}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.plan.grid, a.plan.original) {
		t.Fatal("undo")
	}
	if _, err := a.execute("edit", input{Action: "keep", Hash: a.plan.Hash, Points: []int{0, 0, 60, 20}}); err == nil {
		t.Fatal("invalid contour")
	}
}
func TestRobotEdits(t *testing.T) {
	a := sample(t)
	p := a.plan
	s, body, err := p.native(input{Action: "addcpt", Points: []int{0, 0, 10, 10}, Rect: [4]int{0, 0, 10, 10}})
	if err != nil || body["cpt"] == nil || len(s.VW["addcpt"]) != 2 || s.VW["addcpt"][1][4] != 2 || len(p.scene.VW["addcpt"]) != 1 {
		t.Fatal(body, err)
	}
	for _, b := range []input{{Action: "merge", Room: 1, Rooms: []int{1, 2}}, {Action: "split", Room: 1, Points: []int{15, 0, 15, 40}}} {
		s, _, err := p.native(b)
		if err != nil || !s.Pending {
			t.Fatal(err)
		}
	}
	if _, _, err = p.native(input{Action: "split", Room: 1, Points: []int{31, 0, 31, 40}}); err == nil {
		t.Fatal("missed room")
	}
}
func TestTimerNoReplay(t *testing.T) {
	a := sample(t)
	b := input{Action: "add", Job: Job{Label: "test", Kind: "all", Days: []int{0}, Time: "09:30", Enabled: true}}
	if _, err := a.schedule(b); err != nil {
		t.Fatal(err)
	}
	b.Revision++
	if _, err := a.schedule(b); err == nil {
		t.Fatal("duplicate")
	}
	n := 0
	start := func(Job) error { n++; return nil }
	date := time.Date(2025, 1, 6, 9, 30, 1, 0, time.UTC)
	a.due(date, start)
	other := app{dir: a.dir}
	other.initBook()
	other.due(date, start)
	other.due(date.Add(time.Minute), start)
	if n != 1 || len(other.book.History) != 1 {
		t.Fatal(n)
	}
	other.due(date.AddDate(0, 0, 7), start)
	if n != 2 {
		t.Fatal(n)
	}
}
func packed(t *testing.T, extra any) string {
	raw := make([]byte, 27+16)
	write := func(i, v int) { binary.LittleEndian.PutUint16(raw[i:], uint16(v)) }
	write(0, 3)
	write(2, 17)
	raw[4] = 'I'
	write(17, 50)
	write(19, 4)
	write(21, 4)
	write(23, -50)
	write(25, -150)
	for i := 27; i < len(raw); i++ {
		raw[i] = 1
	}
	meta, _ := json.Marshal(extra)
	var out bytes.Buffer
	z := zlib.NewWriter(&out)
	z.Write(append(raw, meta...))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(out.Bytes())
}
func TestFramesAndArchive(t *testing.T) {
	a := sample(t)
	f, e := decode(packed(t, map[string]any{"curid": "3", "rism": packed(t, nil), "ris": 2}))
	if e != nil || f.id != 3 || f.left != -50 {
		t.Fatal(e)
	}
	var c capture
	f.seq = 65535
	if !c.accept(f) || c.accept(f) {
		t.Fatal("duplicate")
	}
	f.kind = 'P'
	f.seq = 1
	f.grid[0] = 255
	if !c.accept(f) || c.canvas.grid[0] != 0 {
		t.Fatal("delta")
	}
	points, missing := c.summary()
	if missing != 1 || len(points) != 2 || !points[1].Gap {
		t.Fatal(points, missing)
	}
	f.seq = 0
	f.left -= 50
	if !c.accept(f) || c.canvas.w != 5 {
		t.Fatal("expand")
	}
	if _, loss := c.summary(); loss != 0 {
		t.Fatal("repair")
	}
	if err := archive(a.dir, f); err != nil {
		t.Fatal(err)
	}
	if err := archive(a.dir, f); err != nil {
		t.Fatal(err)
	}
	list := maps(a.dir)
	if len(list) != 2 {
		t.Fatal(list)
	}
	if _, err := a.selectMap(list[0]); err != nil || a.plan.MapID != 3 || a.view(nil).Ready {
		t.Fatal(err)
	}
	if _, err := a.selectMap(""); err != nil || a.plan.MapID != 12 {
		t.Fatal(err)
	}
	if _, err := a.selectMap("../"); err == nil {
		t.Fatal("unchecked path")
	}
	if _, err := decode("broken"); err == nil {
		t.Fatal("invalid value")
	}
}
