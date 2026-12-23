package main

import (
	"bytes"
	"os"
	p "path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSD(t *testing.T) {
	app, _ = p.Abs("../theme/build/Indexer/MUOS/application/Ink Index")
	if !exists(app) {
		app, _ = p.Abs("../build/Indexer/MUOS/application/Ink Index")
	}
	if !exists(app) {
		app, _ = p.Abs("../MUOS/application/Ink Index")
	}
	if e := load(); e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, k := range alias {
		seen[k] = true
	}
	if len(seen) != 16 {
		t.Fatal(seen)
	}
	for _, w := range []string{"640", "720"} {
		t.Run(w, func(t *testing.T) {
			cat = t.TempDir()
			roms = join(t.TempDir(), "ROMS")
			save := func(f string, b []byte) {
				t.Helper()
				if e := put(f, b, false); e != nil {
					t.Fatal(e)
				}
			}
			read := func(f string) []byte {
				t.Helper()
				b, e := os.ReadFile(f)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			blank := read(join(app, "blank.png"))
			save(join(cat, "Folder.ini"), []byte("FOLDER=InkV3_"+w))
			for _, k := range []string{"NDS", "NES"} {
				save(join(cat, "Folder", "InkV3_"+w, k+".png"), blank)
			}
			if _, e := scan(); e == nil {
				t.Fatal("missing SD2")
			}
			for _, f := range []string{"Nintendo DS/sub/A & B.nds", "NES/A.nes", "NES/.tmp.nes", "NES/doc.txt"} {
				save(join(roms, f), blank)
			}
			save(join(roms, "NES", "zero.nes"), nil)
			l, e := scan()
			if e != nil || len(l.games) != 2 || l.dirs[1].count != 1 {
				t.Fatal(l, e)
			}
			if e = l.render(library{}); e != nil {
				t.Fatal(e)
			}
			low := join(cat, "Folder", "InkLow_"+w, "Nintendo DS.png")
			stamp := time.Unix(1600000000, 0)
			if e = os.Chtimes(low, stamp, stamp); e != nil {
				t.Fatal(e)
			}
			if e = l.render(library{}); e != nil {
				t.Fatal(e)
			}
			if i, _ := os.Stat(low); !i.ModTime().Equal(stamp) {
				t.Fatal("repeated write")
			}
			save(join(roms, "Nintendo DS", "B.nds"), blank)
			n, e := scan()
			if e != nil || n.render(l) != nil || !bytes.Equal(read(low), read(join(app, w, "Low2.png"))) {
				t.Fatal("count", e)
			}
			g := l.games[1]
			dir := t.TempDir()
			if !g.valid() || !g.missing() || !slices.Contains(command(g, dir, true), g.file) {
				t.Fatal(g)
			}
			save(g.dest("box"), []byte("keep"))
			shot := join(dir, "media", "screenshots", "A & B.png")
			save(shot, []byte("bad"))
			if collect(g, dir) {
				t.Fatal("invalid")
			}
			save(shot, blank)
			if !collect(g, dir) || string(read(g.dest("box"))) != "keep" {
				t.Fatal("media")
			}
			save(g.file, []byte("growing"))
			if g.valid() {
				t.Fatal("unstable")
			}
			os.Remove(join(roms, "Nintendo DS", "B.nds"))
			last, e := scan()
			if e != nil || last.render(n) != nil || !bytes.Equal(read(low), read(join(app, w, "Low1.png"))) {
				t.Fatal("delete")
			}
		})
	}
}
func TestRetry(t *testing.T) {
	now := time.Unix(0, 0)
	r := retry{}.fail(now)
	if r.After != 300 || r.fail(now).After != 600 {
		t.Fatal(r)
	}
}
