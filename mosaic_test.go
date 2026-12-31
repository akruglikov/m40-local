package main

import (
	"bytes"
	"testing"
	"time"
)

func testFloor() tile {
	t := tile{40, 40, 0, 0, 50, bytes.Repeat([]byte{1}, 1600)}
	for i := 0; i < 40; i++ {
		t.grid[i] = 2
		t.grid[i*40] = 2
	}
	return t
}
func TestSketchAndAlignment(t *testing.T) {
	a := testFloor()
	a.grid[415] = 0
	a.grid[417] = 2
	a.grid[418] = 0
	c := capture{canvas: a, obs: map[int]observation{0: {500, 500, [][2]int{{1000, 500}}}}}
	sk := c.sketch()
	if sk.grid[415] != 3 || sk.grid[418] != 0 || a.grid[415] != 0 {
		t.Fatal("ray must stop at wall, leaving source unmodified")
	}
	b := testFloor()
	b.left = 100
	m, added, ok := joinSketch(sk, b)
	if !ok || added != 2 || m.w != 40 || m.grid[415] != 1 || sk.grid[415] != 3 {
		t.Fatal("alignment", ok, added, m.w)
	}
	b.left = 9000
	if _, _, ok = joinSketch(sk, b); ok {
		t.Fatal("foreign map")
	}
	b.left = 0
	b.step = 100
	if _, _, ok = joinSketch(sk, b); ok {
		t.Fatal("step")
	}
	dir := t.TempDir()
	var o, restored observer
	if !o.assemble(dir, &c, false) {
		t.Fatal("save")
	}
	restored.loadMosaic(dir)
	if !bytes.Equal(restored.combined.grid, sk.grid) || !restored.assemble(dir, &capture{canvas: testFloor()}, true) || restored.assembled().Passes != 2 {
		t.Fatal("restore")
	}
}
func TestSeriesLimitAndCancellation(t *testing.T) {
	a := app{}
	a.watch.mosaic.Passes = 2
	for _, b := range []input{{Action: "survey", Repeat: 6}, {Action: "survey", Repeat: -1}, {Action: "survey", Extend: true, Repeat: 4}} {
		if _, err := a.execute("mapping", b); err == nil || err.Error() == "Подключите M40." {
			t.Fatal(err)
		}
	}
	s := &Series{Running: true, Limit: 5, Attempt: 5}
	a.series = s
	if _, err := a.execute("mapping", input{Action: "survey", series: s}); err != errStopped {
		t.Fatal(err)
	}
	s.Attempt = 1
	if _, err := a.execute("cancel-series", input{}); err != nil || s.Running {
		t.Fatal(err)
	}
	if _, err := a.execute("mapping", input{Action: "survey", series: s}); err != errStopped {
		t.Fatal(err)
	}
}
func TestSavedFragmentsOnly(t *testing.T) {
	a := app{dir: t.TempDir()}
	now := time.Now()
	for i, mid := range []int{9, 7, 7} {
		m := testFloor()
		if i == 2 {
			m.left = 100
		}
		img, g, _, _ := m.render(false, true)
		s := snapshot{Stream: Stream{Step: g.Step, Left: g.Left, Top: g.Top, Track: []trace{{Map: mid, Step: g.Step}}}, Image: img}
		if err := a.watch.gallery.add(a.dir, now.Add(time.Duration(i)*time.Second), s, snapshot{}); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			if _, e := a.execute("assemble", input{}); e == nil {
				t.Fatal("mixed unrelated maps")
			}
		}
	}
	result, err := a.execute("assemble", input{})
	if err != nil || result.(Assembly).Fragments != 2 || a.watch.combined.w != 42 || a.watch.combined.grid[0] != 3 || a.watch.combined.grid[2] != 2 {
		t.Fatal(result, err)
	}
	if a.series != nil || a.watch.status().Active || a.plan != nil {
		t.Fatal("assembly started motion or changed the plan")
	}
}
func TestRetriesEndOnSuccessOrLimit(t *testing.T) {
	for limit := 1; limit <= 5; limit++ {
		s := Series{Limit: limit, Running: true}
		for pass := 1; pass <= limit; pass++ {
			s.Attempt = pass
			if s.next("") != (pass < limit) {
				t.Fatal(pass, limit)
			}
		}
		if s.Running || s.next("") {
			t.Fatal("limit")
		}
	}
	for _, reason := range []string{"complete", "fault", "lost subscription"} {
		s := Series{Running: true, Attempt: 1, Limit: 5}
		if s.next(reason) || s.Running || s.Message != reason {
			t.Fatal(reason)
		}
	}
}
