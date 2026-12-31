package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGalleryRetention(t *testing.T) {
	dir := t.TempDir()
	var g gallery
	now := time.Now()
	var prev snapshot
	for i := 0; i < galleryLimit+2; i++ {
		current := snapshot{Stream: Stream{Partial: i%2 == 0}, Image: []byte{byte(i)}}
		if err := g.add(dir, now.Add(time.Duration(i)*time.Second), current, prev); err != nil {
			t.Fatal(err)
		}
		prev = current
	}
	if err := g.add(dir, now.Add(time.Hour), prev, prev); err != nil {
		t.Fatal(err)
	}
	if err := g.add(dir, now.Add(time.Hour), snapshot{}, prev); err != nil {
		t.Fatal(err)
	}
	var reopened gallery
	if err := reopened.load(dir, snapshot{}); err != nil {
		t.Fatal(err)
	}
	shots := reopened.list()
	entries, err := os.ReadDir(filepath.Join(dir, "frames"))
	if err != nil || len(entries) != galleryLimit || len(shots) != galleryLimit {
		t.Fatal("retention", err, len(entries), len(shots))
	}
	for i, shot := range shots {
		n := galleryLimit + 1 - i
		if shot.Partial != (n%2 == 0) || !bytes.Equal(reopened.image(dir, shot.ID), []byte{byte(n)}) {
			t.Fatalf("wrong image at %d", i)
		}
	}
}

func TestGalleryHTTP(t *testing.T) {
	a := &app{key: "test", host: "localhost", dir: t.TempDir()}
	s := snapshot{Stream: Stream{Image: true}, Image: []byte("previous")}
	if err := store(filepath.Join(a.dir, "frame.json"), s); err != nil {
		t.Fatal(err)
	}
	a.watch.load(a.dir)
	shots := a.view(nil).Shots
	if len(shots) != 1 {
		t.Fatal("legacy image missing")
	}
	a.watch.shot.Image = []byte("current")
	for _, tc := range []struct {
		body, key string
		code      int
		want      string
	}{
		{"{}", "test", 200, "current"},
		{"{\"Label\":\"" + shots[0].ID + "\"}", "test", 200, "previous"},
		{"{\"Label\":\"../profile\"}", "test", 404, ""},
		{"{}", "invalid", 401, ""},
	} {
		r := httptest.NewRequest("POST", "http://localhost/api/frame", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://localhost")
		r.Header.Set("Authorization", "Bearer "+tc.key)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != tc.code || (tc.code == 200 && w.Body.String() != tc.want) {
			t.Fatal(tc, w.Code)
		}
	}
}
