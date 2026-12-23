package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestMonitor(t *testing.T) {
	cat = t.TempDir()
	a := game{file: "A.nds", sys: "NDS"}
	b := game{file: "B.nds", sys: "NDS"}
	l := library{dirs: []folder{{"Nintendo DS", "NDS", 2}, {"Ports", "PORTS", 1}}, games: []game{a, b}}
	put(a.dest("box"), []byte("existing"), true)
	fail := map[string]retry{b.file: {300, 1}}
	r := summarize(l, fail)
	if r.Total != (stats{3, 2, 1, 0, 0, 1}) || len(r.Queue) != 2 {
		t.Fatal(r.data())
	}
	retryAll(fail)
	if fail[b.file].After != 0 {
		t.Fatal("retry")
	}
	put(a.dest("preview"), []byte("ok"), true)
	r.update(a, fail)
	if r.Total.Complete != 1 || r.By["NDS"].Preview != 1 {
		t.Fatal(r.data())
	}
	f := join(cat, "errors.tsv")
	for i := 0; i < 103; i++ {
		if e := record(f, a, "fetch failed", time.Now()); e != nil {
			t.Fatal(e)
		}
	}
	d, _ := os.ReadFile(f)
	if strings.Count(strings.TrimSpace(string(d)), "\n") != 99 {
		t.Fatal("history")
	}
	put(join(cat, "test"), nil, false)
	if !consume(cat, "test") || consume(cat, "test") {
		t.Fatal("command")
	}
}
