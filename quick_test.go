package main

import "testing"

func TestQuickPreviewDoesNotUnlockPendingPlan(t *testing.T) {
	a := sample(t)
	sc := a.plan.copyScene()
	sc.Pending = true
	if _, err := a.saveScene(sc); err != nil {
		t.Fatal(err)
	}
	hash := a.plan.Hash
	for _, b := range []input{
		{Action: "rooms", Hash: hash, Rooms: []int{1}},
		{Action: "areas", Hash: hash, Rect: [4]int{1, 1, 20, 20}, Repeat: 2},
	} {
		if _, err := a.execute("quick-preview", b); err != nil {
			t.Fatal(err)
		}
		if _, err := a.execute("action", b); err != stale {
			t.Fatal("unsafe launch", err)
		}
		b.Hash = "old"
		if _, err := a.execute("quick-preview", b); err != stale {
			t.Fatal("stale selection", err)
		}
	}
	if !a.plan.Pending || a.view(nil).Ready || a.plan.Hash != hash {
		t.Fatal("preview modified map")
	}
}

func TestQuickTargets(t *testing.T) {
	a := sample(t)
	b := input{Action: "rooms", Hash: a.plan.Hash, Rooms: []int{1, 2}}
	v, e := a.execute("quick-preview", b)
	if e != nil || !v.(Preview).Native {
		t.Fatal(v, e)
	}
	b.Rooms = []int{42}
	if _, err := a.execute("quick-preview", b); err == nil {
		t.Fatal("unknown room")
	}
	b = input{Action: "areas", Hash: a.plan.Hash, Rect: [4]int{1, 1, 21, 30}, Repeat: 3}
	if _, err := a.execute("quick-preview", b); err != nil {
		t.Fatal(err)
	}
	if _, err := a.plan.area(b.Rect, b.Repeat); err != nil {
		t.Fatal(err)
	}
	a.plan.grid[52] = 255
	if _, err := a.execute("quick-preview", b); err == nil {
		t.Fatal("hidden floor")
	}
	if _, err := a.plan.area(b.Rect, b.Repeat); err == nil {
		t.Fatal("hidden floor allowed at launch")
	}
}
