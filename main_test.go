package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTTP(t *testing.T) {
	a := &app{key: "session", host: "localhost:8040", p: profile{Token: "sensitive"}}
	for _, tc := range []struct {
		path, host, key, origin, body string
		status                        int
	}{
		{"/api/state", a.host, "bad", a.host, "{}", 401},
		{"/api/state", "invalid", a.key, a.host, "{}", 403},
		{"/api/state", a.host, a.key, "foreign", "{}", 403},
		{"/api/state", a.host, a.key, a.host, "{} {}", 400},
		{"/api/state", a.host, a.key, a.host, "{}", 200},
		{"/api/action", a.host, a.key, a.host, strings.Repeat("A", 3000), 400},
	} {
		r := httptest.NewRequest("POST", "http://"+tc.host+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Authorization", "Bearer "+tc.key)
		r.Header.Set("Origin", "http://"+tc.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != tc.status || strings.Contains(w.Body.String(), "sensitive") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for _, url := range []string{"/", "/app.css", "/app.js", "/profile.json", "/plan.png"} {
		r := httptest.NewRequest("GET", "http://"+a.host+url, nil)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if (w.Code == http.StatusOK) != (url == "/" || strings.HasPrefix(url, "/app.")) {
			t.Fatal(url, w.Code)
		}
	}
}
func TestPlan(t *testing.T) {
	dir := t.TempDir()
	im := image.NewPaletted(image.Rect(0, 0, 12, 10), color.Palette{color.White, color.Black})
	im.Pix = bytes.Repeat([]byte{1}, 120)
	var buf bytes.Buffer
	if e := png.Encode(&buf, im); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "plan.png"), buf.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	p, err := readPlan(dir)
	if err != nil || p.Usable {
		t.Fatal("unverified file")
	}
	hash := sha256.Sum256(im.Pix)
	meta := map[string]any{"geo": geo{MapID: 3, Step: 50, Top: 100}, "frame": []any{12, 10, hex.EncodeToString(hash[:])},
		"layers": map[string]layer{"3": {Mirrors: []layerItem{{Coords: []int{250, 100, 250, -200, 400, -100}, Frame: []int{12, 10}, Origin: []int{3, 0, 100, 50}}},
			Zones: []layerItem{{Label: "Safe", Coords: []int{0, -50, 100, 100}, Repeat: 2}, {Label: "Mirror", Coords: []int{250, -100, 350, 100}, Repeat: 1}}}}}
	if err = store(filepath.Join(dir, "edits.json"), meta); err != nil {
		t.Fatal(err)
	}
	p, err = readPlan(dir)
	if err != nil || !p.Usable || len(p.Zones) != 1 || p.Zones[0].Label != "Safe" {
		t.Fatal(err)
	}
	if z, e := p.area(p.Zones[0].Rect, 2); e != nil || z != [5]int{0, -50, 100, 100, 2} {
		t.Fatal(z, e)
	}
	for _, r := range [][4]int{{5, 0, 7, 3}, {-1, 2, 4, 5}, {1, 1, 12, 12}, {2, 2, 2, 3}} {
		if _, e := p.area(r, 1); e == nil {
			t.Fatal(r)
		}
	}
	a := &app{dir: dir, plan: p}
	pr := profile{ID: 123, IP: "10.0.0.3", PlanHash: p.Hash, Verified: true, Token: strings.Repeat("a", 32)}
	if a.save(pr) != nil {
		t.Fatal("save")
	}
	copy, err := load(filepath.Join(dir, "profile.json"))
	if err != nil || copy != pr || !a.view(nil).Ready {
		t.Fatal("restore")
	}
	p.Hash = "changed"
	if a.view(nil).Ready {
		t.Fatal("changed map verified")
	}
	data, _ := json.Marshal(a.view(nil))
	if bytes.Contains(data, []byte(pr.Token)) {
		t.Fatal("profile exposed")
	}
}
