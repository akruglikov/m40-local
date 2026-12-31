package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReflectionSideAndConnectivity(t *testing.T) {
	floor := bytes.Repeat([]byte{1}, 100)
	for i := 0; i < 10; i++ {
		floor[10*i+6] = 0
	}
	for _, pts := range [][]int{{1, 5, 4, 5, 3, 3}, {4, 5, 1, 5, 3, 3}} {
		mask := reflected(10, 10, floor, pts)
		if len(mask) != 100 || mask[0] != 1 || mask[55] != 0 || mask[9] != 0 {
			t.Fatal(mask)
		}
	}
	for _, pts := range [][]int{{0, 0, 0, 0, 1, 1}, {0, 0, 1, 1}, {0, 1, 6, 1, 2, 1}, {0, 1, 5, 1, 2, 11}} {
		if reflected(10, 10, floor, pts) != nil {
			t.Fatal(pts)
		}
	}
}
func TestPlanReflectionAndUndo(t *testing.T) {
	a := sample(t)
	h := a.plan.Hash
	pts := []int{0, 10, 45, 10, 20, 4}
	if _, err := a.execute("reflection", input{Action: "plan", Hash: h, Points: pts}); err != nil || a.plan.grid[20] != 1 {
		t.Fatal(err)
	}
	sc, err := a.plan.modify(input{Action: "reflection", Points: pts})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.saveScene(sc); err != nil {
		t.Fatal(err)
	}
	p, err := readPlan(a.dir)
	if err != nil || p.grid[20] != 255 || p.grid[1200] != 1 || p.Hash == h {
		t.Fatal("mask not persisted", err)
	}
	if _, err = p.area([4]int{0, 0, 4, 4}, 1); err == nil {
		t.Fatal("hidden floor accepted")
	}
	zero := 0
	sc, err = p.modify(input{Action: "remove", Kind: "mirror", Index: &zero})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.saveScene(sc); err != nil || a.plan.grid[20] != 1 {
		t.Fatal("undo", err)
	}
}

func TestSharedReflectionFollowsCropAndNeverChangesPlan(t *testing.T) {
	a := sample(t)
	h := a.plan.Hash
	img, e := os.ReadFile(filepath.Join(a.dir, "plan.png"))
	if e != nil {
		t.Fatal(e)
	}
	s := snapshot{Stream: Stream{Track: []trace{{Map: 4, Step: 50}}, Left: 50, Top: 300, Step: 50}, Image: img}
	now := time.Now()
	if e = a.watch.gallery.add(a.dir, now, s, snapshot{}); e != nil {
		t.Fatal(e)
	}
	id := a.watch.gallery.list()[0].ID
	get := func(b input) reflectionView {
		t.Helper()
		v, err := a.execute("reflection", b)
		if err != nil {
			t.Fatal(err)
		}
		return v.(reflectionView)
	}
	v := get(input{Action: "view", Label: id})
	b := input{Label: id, Action: "preview", Hash: v.Hash, Points: []int{2, 5, 20, 5, 7, 2}}
	if !v.Shared || get(b).Preview[0] != 1 {
		t.Fatal("preview")
	}
	b.Action = "add"
	if get(b).Mask[0] != 1 {
		t.Fatal("save")
	}
	if _, err := a.execute("reflection", b); err != stale {
		t.Fatal("stale", err)
	}
	s.Stream.Left = 0
	a.watch.snap = s
	read := input{Action: "view", Label: "route"}
	v = get(read)
	if v.Lines[0][0] != 3 || v.Mask[0] != 1 || h != a.plan.Hash {
		t.Fatal("wrong scope")
	}
	a.watch.snap.Stream.Track = []trace{{Map: 5, Step: 50}}
	if get(read).Mask != nil {
		t.Fatal("other map")
	}
	zero := 0
	if get(input{Action: "remove", Hash: get(input{Label: id, Action: "view"}).Hash, Label: id, Index: &zero}).Mask != nil {
		t.Fatal("not removed")
	}
	if !bytes.Equal(a.watch.gallery.image(a.dir, id), img) {
		t.Fatal("original changed")
	}
}
