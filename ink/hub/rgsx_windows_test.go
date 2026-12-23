package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPublicIndex(t *testing.T) {
	if os.Getenv("INK_CATALOG_TEST") != "1" {
		t.Skip()
	}
	setup(t)
	data = join("..", "..", "..", "..", "work", "metadata44")
	if e := os.MkdirAll(data, 0700); e != nil {
		t.Fatal(e)
	}
	atomic(join(data, "sources.txt"), []byte("demo\nrgsx\n"))
	start := time.Now()
	gs, e := catalog()
	if e != nil {
		t.Fatal(e)
	}
	m := map[string]int{}
	for _, g := range gs {
		m[g.System]++
	}
	t.Log(len(gs), m, time.Since(start))
	if len(m) < 10 || len(gs) < 1000 {
		t.Fatal("missing platforms")
	}
	offline, err := catalogMode(true)
	if err != nil || len(offline) != len(gs) {
		t.Fatal("offline", len(offline), err)
	}
	publish(gs)
	if !strings.Contains(read(join(tmp, "games")), "uCity") {
		t.Fatal("demo")
	}
}
func TestPreset(t *testing.T) {
	setup(t)
	old := publicAPI
	defer func() { publicAPI = old }()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("action") == "manifest" {
			fmt.Fprint(w, "{\"success\":true,\"sequence\":1}")
			return
		}
		if q.Get("entity") == "platforms" {
			fmt.Fprint(w, "{\"items\":[{\"id\":1,\"folder\":\"gb\",\"platform_name\":\"RomHacks\"},{\"id\":2,\"folder\":\"gb\"},{\"id\":3,\"folder\":\"gb\"},{\"id\":4,\"folder\":\"ps3\"}]}")
			return
		}
		if q.Get("platform_id") != "2" {
			t.Error("wrong platform")
		}
		fmt.Fprint(w, "{\"items\":[{\"platform_id\":2,\"name\":\"Sub/A (USA).zip\",\"url\":\"https://example.org/a.zip\",\"size_bytes\":5},{\"platform_id\":2,\"name\":\"../evil.zip\",\"url\":\"https://example.org/b.zip\"}]}")
	}))
	defer s.Close()
	publicAPI = s.URL
	atomic(join(data, "sources.txt"), []byte("demo\nrgsx\n"))
	gs, e := catalog()
	if e != nil || len(gs) != 2 || gs[1].Region != "USA" || gs[1].File != "A (USA).zip" || gs[1].Size != 5 {
		t.Fatal(e, gs)
	}
	s.Close()
	gs, e = catalogMode(true)
	if e != nil || len(gs) != 2 || gs[1].Region != "USA" {
		t.Fatal(e, gs)
	}
}
