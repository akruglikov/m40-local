package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func archive(dir string, live frame) error { _, err := saveArchive(dir, live); return err }
func saveArchive(dir string, live frame) (string, error) {
	f, err := decode(live.meta.Rism)
	if err != nil || string(live.meta.Curid) != strconv.Itoa(f.id) && string(live.meta.Curid) != "\""+strconv.Itoa(f.id)+"\"" || f.id <= 0 || f.step > 200 {
		return "", badFrame
	}
	img, g, mask, err := f.render(true, false)
	if err != nil {
		return "", err
	}
	g.MapID = f.id
	g.Status = live.meta.Ris
	g.Temporary = (live.meta.Suw == 5 || live.meta.Suw == 6) && live.meta.Fsm == nil
	if g.Temporary || g.Status != nil && *g.Status != 2 {
		return "", badFrame
	}
	g.VW = map[string][][]int{}
	for _, m := range []map[string][][]int{live.meta.VW, live.meta.Cpt, f.meta.VW, f.meta.Cpt} {
		for k, v := range m {
			if len(v) > 0 || g.VW[k] == nil {
				g.VW[k] = v
			}
		}
	}
	g.Rooms = f.meta.Rooms
	if g.Rooms == nil {
		g.Rooms = live.meta.Rooms
	}
	h := sha256.Sum256(mask)
	cfg, err := png.DecodeConfig(bytes.NewReader(img))
	if err != nil {
		return "", err
	}
	meta := map[string]any{"geo": g, "frame": []any{cfg.Width, cfg.Height, hex.EncodeToString(h[:])}}
	data, _ := json.Marshal(meta)
	digest := sha256.Sum256(append(img[:len(img):len(img)], data...))
	suffix := "-" + hex.EncodeToString(digest[:8])
	for _, m := range maps(dir) {
		if strings.HasSuffix(m, suffix) {
			if p, e := readPlan(filepath.Join(dir, "maps", m)); e != nil || p == nil || p.Pending {
				continue
			}
			return m, nil
		}
	}
	root := filepath.Join(dir, "maps")
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	temp, err := os.MkdirTemp(root, ".snapshot-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)
	if err = os.WriteFile(filepath.Join(temp, "plan.png"), img, 0600); err != nil {
		return "", err
	}
	if err = store(filepath.Join(temp, "edits.json"), meta); err != nil {
		return "", err
	}
	check, err := readPlan(temp)
	if err != nil || check == nil || !check.Usable || len(check.Rooms) == 0 {
		return "", badPlan
	}
	name := time.Now().Format("2006-01-02_15-04-05") + suffix
	return name, os.Rename(temp, filepath.Join(root, name))
}
func maps(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "maps"))
	var names []string
	for _, e := range entries {
		if e.IsDir() && len(e.Name()) == 36 && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	slices.Reverse(names)
	if _, err := os.Stat(filepath.Join(dir, "plan.png")); err == nil {
		names = append(names, "")
	}
	return names
}
func (a *app) mapDir() string {
	if a.p.Map == "" {
		return a.dir
	}
	return filepath.Join(a.dir, "maps", a.p.Map)
}
func (a *app) selectMap(name string) (any, error) {
	if a.p.ID == 0 || !slices.Contains(maps(a.dir), name) {
		return nil, errors.New("Карта не найдена.")
	}
	path := a.dir
	if name != "" {
		path = filepath.Join(a.dir, "maps", name)
	}
	p, err := readPlan(path)
	if err != nil || p == nil {
		return nil, badPlan
	}
	pr := a.p
	pr.Map = name
	pr.Verified = false
	pr.PlanHash = ""
	if err = a.save(pr); err != nil {
		return nil, err
	}
	a.plan = p
	return true, nil
}
