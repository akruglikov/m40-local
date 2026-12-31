package main

import (
	"bytes"
	"encoding/json"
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
	if len(g.items) > 0 && next.Stream.Partial == last.Stream.Partial && bytes.Equal(next.Image, last.Image) {
		return g.trim(root)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	item := shotAt(now, next.Stream.Partial)
	if err := store(filepath.Join(root, item.ID+".json"), next.Image); err != nil {
		return err
	}
	g.items = append([]shotInfo{item}, g.items...)
	return g.trim(root)
}

func (g *gallery) image(dir, id string) []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, it := range g.items {
		if it.ID == id {
			b, err := os.ReadFile(filepath.Join(dir, "frames", it.ID+".json"))
			var img []byte
			if err == nil && json.Unmarshal(b, &img) == nil {
				return img
			}
			break
		}
	}
	return nil
}
