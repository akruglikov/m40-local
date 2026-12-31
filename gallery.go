package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const galleryLimit = 20
const shotLayout = "20060102-150405.000000000"

type shotInfo struct {
	ID, Updated string
	Partial     bool
}

type gallery struct {
	mu    sync.Mutex
	items []shotInfo // newest first
}

func (g *gallery) list() []shotInfo {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.items)
}

func shotAt(t time.Time, partial bool) shotInfo {
	id := t.UTC().Format(shotLayout)
	if partial {
		id += "-part"
	}
	return shotInfo{id, t.Local().Format("02.01.2006 15:04:05"), partial}
}

func (g *gallery) load(dir string, last snapshot) error {
	root := filepath.Join(dir, "frames")
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || len(name) < len(shotLayout) {
			continue
		}
		t, err := time.Parse(shotLayout, name[:len(shotLayout)])
		if err != nil {
			continue
		}
		item := shotAt(t, name == name[:len(shotLayout)]+"-part.json")
		if name == item.ID+".json" {
			g.items = append(g.items, item)
		}
	}
	slices.Reverse(g.items)
	// Upgrade only recent legacy screenshots tied to the last known crop.
	if ref := position(last.Stream); ref.Map > 0 && len(last.Image) > 0 {
		if fi, e := os.Stat(filepath.Join(dir, "frame.json")); e == nil {
			for _, item := range g.items[:min(len(g.items), galleryLimit)] {
				t, _ := time.Parse(shotLayout, item.ID[:len(shotLayout)])
				if fi.ModTime().Sub(t).Abs() > 2*time.Minute {
					continue
				}
				path := filepath.Join(root, item.ID+".json")
				raw, e := os.ReadFile(path)
				if e == nil && len(raw) > 0 && raw[0] == '"' {
					f := unpackFrame(raw)
					if sameCrop(f.Image, last.Image) {
						f.Position = ref
						if err := store(path, f); err != nil {
							return err
						}
					}
				}
			}
		}
	}
	if err := g.trim(root); err != nil {
		return err
	}
	// Import the single image retained by earlier versions, never a route.
	if len(g.items) == 0 && len(last.Image) > 0 {
		fi, err := os.Stat(filepath.Join(dir, "frame.json"))
		if err != nil {
			return err
		}
		return g.add(dir, fi.ModTime(), last, snapshot{})
	}
	return nil
}

func (g *gallery) trim(root string) error {
	for len(g.items) > galleryLimit {
		i := len(g.items) - 1
		if err := os.Remove(filepath.Join(root, g.items[i].ID+".json")); err != nil && !os.IsNotExist(err) {
			return err
		}
		g.items = g.items[:i]
	}
	return nil
}

func (g *gallery) add(dir string, now time.Time, next, last snapshot) error {
	if len(next.Image) == 0 {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	root := filepath.Join(dir, "frames")
	if len(g.items) > 0 && next.Stream.Partial == last.Stream.Partial && position(next.Stream) == position(last.Stream) && bytes.Equal(next.Image, last.Image) {
		return g.trim(root)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	item := shotAt(now, next.Stream.Partial)
	if err := store(filepath.Join(root, item.ID+".json"), savedFrame{position(next.Stream), next.Image}); err != nil {
		return err
	}
	g.items = append([]shotInfo{item}, g.items...)
	return g.trim(root)
}

func (g *gallery) image(dir, id string) []byte { return g.frame(dir, id).Image }
func (g *gallery) frame(dir, id string) savedFrame {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, it := range g.items {
		if it.ID == id {
			raw, err := os.ReadFile(filepath.Join(dir, "frames", id+".json"))
			if err == nil {
				return unpackFrame(raw)
			}
			break
		}
	}
	return savedFrame{}
}
