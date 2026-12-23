package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMegaCD(t *testing.T) {
	app, _ = filepath.Abs("../theme/build/Indexer/MUOS/application/Ink Index")
	if !exists(app) {
		app, _ = filepath.Abs("../build/Indexer/MUOS/application/Ink Index")
	}
	if e := load(); e != nil {
		t.Fatal(e)
	}
	for _, w := range []string{"640", "720"} {
		cat = t.TempDir()
		roms = t.TempDir()
		put(join(cat, "Folder.ini"), []byte("FOLDER=InkV3_"+w), false)
		for _, k := range []string{"GBA", "MCD"} {
			poster := join(cat, "Folder", "InkV3_"+w, k+".png")
			os.MkdirAll(join(cat, "Folder", "InkV3_"+w), 0755)
			f, _ := os.Create(poster)
			png.Encode(f, image.NewRGBA(image.Rect(0, 0, 640, 380)))
			f.Close()
		}
		for _, n := range []string{"Sega Mega-CD/Disc.chd", "Sega Mega-CD/track.bin", "ZZZ/other.bin"} {
			put(join(roms, n), []byte("x"), false)
		}
		l, e := scan()
		if e != nil || len(l.games) != 1 || l.games[0].sys != "MCD" || !strings.Contains(strings.Join(command(l.games[0], app, true), " "), "-p segacd") {
			t.Fatal(l, e)
		}
		if e = l.render(library{}); e != nil || !exists(join(cat, "Folder", "InkV3_"+w, "ZZZ.png")) {
			t.Fatal("fallback", e)
		}
	}
}
