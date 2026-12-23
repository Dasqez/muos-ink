package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func setup(t *testing.T) {
	base = t.TempDir()
	sd = t.TempDir()
	tmp = t.TempDir()
	data = join(base, "InkData")
	os.MkdirAll(data, 0700)
	space = true
	present = true
}
func TestTransfer(t *testing.T) {
	for _, mode := range []string{"resume", "restart", "invalid", "etag", "checksum", "html", "no-card", "full", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			setup(t)
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") != "bytes=2-" {
					t.Error("missing range")
				}
				w.Header().Set("ETag", "v1")
				switch mode {
				case "restart", "checksum":
					fmt.Fprint(w, "abcd")
					return
				case "html":
					w.Header().Set("Content-Type", "text/html")
					fmt.Fprint(w, "abcd")
					return
				case "etag":
					w.Header().Set("ETag", "v2")
				}
				w.Header().Set("Content-Range", "bytes 2-3/4")
				if mode == "invalid" {
					w.Header().Set("Content-Range", "bytes 1-3/4")
				}
				w.WriteHeader(206)
				fmt.Fprint(w, "cd")
			}))
			defer s.Close()
			g := Game{File: "a.gb", URL: s.URL, System: "GB", Size: 4}
			if mode == "checksum" {
				g.SHA256 = "bad"
			}
			os.Mkdir(join(sd, ".ink"), 0700)
			p := join(sd, ".ink", g.id()+".part")
			atomic(p, []byte("ab"))
			atomic(p+".tag", []byte(hash(strings.NewReader(g.URL+g.SHA256))+"\nv1"))
			present = mode != "no-card"
			space = mode != "full"
			ctx, c := context.WithCancel(context.Background())
			defer c()
			if mode == "cancel" {
				c()
			}
			e := transfer(ctx, g, func(int64, int64) {})
			if mode == "restart" || mode == "resume" {
				if e != nil || read(g.dest()) != "abcd" {
					t.Fatal(e)
				}
				if !errors.Is(transfer(ctx, g, nil), os.ErrExist) {
					t.Fatal("duplicate")
				}
			} else if e == nil || exists(g.dest()) {
				t.Fatal(mode)
			}
		})
	}
}
func TestCatalog(t *testing.T) {
	setup(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("entity") == "platforms" {
			fmt.Fprint(w, "{\"items\":[{\"id\":1,\"folder\":\"GB\"}]}")
			return
		}
		if q.Get("after") == "0" {
			fmt.Fprint(w, "{\"items\":[{\"name\":\"a.gb\",\"size\":\"1 MB\",\"platform_id\":1,\"url\":\"/a.gb\"}],\"has_more\":true,\"next_after\":1}")
			return
		}
		fmt.Fprint(w, "{\"items\":[{\"name\":\"b.gb\",\"platform_id\":1,\"url\":\"/b.gb\"}]}")
	}))
	defer s.Close()
	atomic(join(data, "sources.txt"), []byte("rgsx "+s.URL))
	g, e := catalog()
	if e != nil || len(g) != 2 || g[0].System != "GB" {
		t.Fatal(g, e)
	}
	for _, s := range []string{"../a.gb", "evil.sh", "a/b.gb", "C:\\v.gb"} {
		g[0].File = s
		if g[0].ok() {
			t.Fatal(s)
		}
	}
}
func TestRestore(t *testing.T) {
	setup(t)
	p := join(base, "application", "Ink Library", "main.lua")
	os.MkdirAll(join(base, "application", "Ink Library"), 0700)
	atomic(p, []byte("old"))
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("MUOS/application/Ink Library/main.lua")
	fmt.Fprint(f, "new")
	z.Close()
	if e := deploy("Tools", b.Bytes()); e != nil || read(p) != "new" {
		t.Fatal(e)
	}
	if !strings.Contains(update("restore", ""), "Restored") || read(p) != "old" {
		t.Fatal("rollback")
	}
	if newer("v4.2.0", "4.3.0") || !newer("v4.3.1", "4.3.0") || target("Tools", "MUOS/application/Ink Index/../../bad") != "" {
		t.Fatal("guard")
	}
}
func TestLive(t *testing.T) {
	if os.Getenv("INK_LIVE") == "" {
		t.Skip()
	}
	setup(t)
	atomic(join(data, "sources.txt"), []byte("demo"))
	g, e := catalog()
	if e != nil {
		t.Fatal(e)
	}
	if e = transfer(context.Background(), g[0], func(int64, int64) {}); e != nil {
		t.Fatal(reason(e))
	}
	art(g[0])
	if !exists(join(data, g[0].id()+"-1.img")) {
		t.Fatal("art")
	}
	if e = check(); e != nil {
		t.Fatal(reason(e))
	}
	t.Log(len(read(join(data, "versions"))), time.Now())
}
