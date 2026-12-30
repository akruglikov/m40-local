package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhoneRoleAndStorage(t *testing.T) {
	d := t.TempDir()
	key := bytes.Repeat([]byte{7}, 32)
	ph, e := newPhone(d, "10.1.2.3/24", key)
	if e != nil {
		t.Fatal(e)
	}
	a := &app{dir: d, phone: ph}
	profileValue := profile{ID: 8, IP: "10.1.2.5", Token: strings.Repeat("af", 16)}
	if e = a.save(profileValue); e != nil {
		t.Fatal(e)
	}
	if _, e = ph.choose(input{Action: "direct"}, a); e != nil {
		t.Fatal(e)
	}
	if _, e = ph.choose(input{Action: "server"}, a); e == nil {
		t.Fatal("switched while active")
	}
	path := filepath.Join(d, "profile.json")
	raw, e := os.ReadFile(path)
	if e != nil || bytes.Contains(raw, []byte(profileValue.Token)) {
		t.Fatal("plain or missing profile")
	}
	offline, e := newPhone(d, "", key)
	if e != nil || offline.pref.Mode != "direct" || offline.active != "" {
		t.Fatal("startup mode", e)
	}
	restored, e := loadProfile(path, offline)
	if e != nil || restored != profileValue {
		t.Fatal("restore", e)
	}
	if _, e = newPhone(d, "", make([]byte, 32)); e == nil {
		t.Fatal("accepted different key")
	}
	for _, tc := range []struct {
		p          *phone
		path, body string
	}{
		{offline, "action", `{"Action":"start"}`},
		{ph, "schedule", `{"Action":"add","Job":{"Time":"10:00"}}`},
		{ph, "schedule", `{"Action":"toggle"}`},
	} {
		w := httptest.NewRecorder()
		if !tc.p.route(a, w, httptest.NewRequest("POST", "/api/"+tc.path, strings.NewReader(tc.body))) || w.Code != 409 {
			t.Fatal(tc.path, w.Code)
		}
	}
}
func TestServerBinding(t *testing.T) {
	d := t.TempDir()
	id, e := credentials(d)
	if e != nil {
		t.Fatal(e)
	}
	next, e := credentials(d)
	if e != nil || next.Access != id.Access || !bytes.Equal(id.Certificate, next.Certificate) {
		t.Fatal("identity changed")
	}
	ph, e := newPhone(d, "10.0.1.9/24", make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	frag := "/#" + fingerprint(id.Certificate) + "." + id.Access
	s, e := ph.parseLink("m40://10.0.1.8:8041" + frag)
	if e != nil || s.Access != id.Access {
		t.Fatal(e)
	}
	for _, addr := range []string{"m40://10.0.2.2:8041", "m40://10.0.1.9:8041", "m40://localhost:8041", "https://10.0.1.8:8041", "m40://10.0.1.8:0"} {
		if _, e := ph.parseLink(addr + frag); e == nil {
			t.Fatal(addr)
		}
	}
	if e = ph.save(preference{"server", s}); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(d, "phone.json"))
	if e != nil || bytes.Contains(raw, []byte(id.Access)) {
		t.Fatal("plain or missing access key")
	}
	if e = store(ph.cachePath(), savedImage{"today", []byte("test")}); e != nil {
		t.Fatal(e)
	}
	a := &app{}
	w := httptest.NewRecorder()
	ph.route(a, w, httptest.NewRequest("POST", "/api/phone-cache", nil))
	var image savedImage
	if json.Unmarshal(w.Body.Bytes(), &image) != nil || string(image.PNG) != "test" {
		t.Fatal("missing cache")
	}
	cache := ph.cachePath()
	if _, e = ph.choose(input{Action: "forget"}, a); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(cache); !os.IsNotExist(e) || ph.pref.Server.Access != "" {
		t.Fatal("did not forget")
	}
}
func TestMobileAPI(t *testing.T) {
	a := &app{host: "localhost", key: "web", dir: t.TempDir()}
	srv := httptest.NewTLSServer(a.mobileHandler("test-access"))
	defer srv.Close()
	s := endpoint{strings.TrimPrefix(srv.URL, "https://"), fingerprint(srv.Certificate().Raw), "test-access"}
	c := pinnedClient(s.Pin)
	defer c.CloseIdleConnections()
	check := func(c *http.Client, s endpoint, path string, want int) {
		t.Helper()
		res, e := sendPhone(context.Background(), c, s, path, strings.NewReader("{}"))
		if want == 0 && e != nil {
			return
		}
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatal(path, res.StatusCode)
		}
		if want == 200 {
			b, _ := io.ReadAll(res.Body)
			if !json.Valid(b) {
				t.Fatal("bad response")
			}
		}
	}
	check(c, s, "/api/hello", 200)
	check(c, s, "/api/state", 200)
	check(c, s, "/api/pair", 403)
	check(c, s, "/api/discover", 403)
	check(c, s, "/api/phone", 403)
	check(pinnedClient("wrong pin"), s, "/api/hello", 0)
	s.Access = "wrong"
	check(c, s, "/api/hello", 401)
}
