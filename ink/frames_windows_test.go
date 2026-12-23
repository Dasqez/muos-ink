package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	old, base := cat, app
	defer func() { cat, app = old, base }()
	cat = t.TempDir()
	app = cat
	for _, n := range []string{"missing0.png", "missing1.png"} {
		if put(join(app, n), trigger, false) != nil {
			t.Fatal(n)
		}
	}
	for w, v := range slots {
		g := game{file: "Demo.rom", sys: "GBA"}
		if e := g.frame(w); e != nil {
			t.Fatal(e)
		}
		f := g.dest("InkFrame_" + w)
		marker := join(filepath.Dir(g.dest("box")), dims[w], "Demo.png")
		if !exists(marker) {
			t.Fatal("no refresh")
		}
		os.Chtimes(f, time.Unix(100, 0), time.Unix(100, 0))
		if e := g.frame(w); e != nil {
			t.Fatal(e)
		}
		if st, _ := os.Stat(f); st.ModTime().Unix() != 100 {
			t.Fatal("cache")
		}
		for _, size := range []image.Point{{220, 302}, {220, 220}, {220, 161}, {220, 399}} {
			var b bytes.Buffer
			png.Encode(&b, image.NewRGBA(image.Rectangle{Max: size}))
			if e := put(g.dest("box"), b.Bytes(), false); e != nil {
				t.Fatal(e)
			}
			if e := g.frame(w); e != nil {
				t.Fatal(e)
			}
			data, _ := os.ReadFile(f)
			im, e := png.Decode(bytes.NewReader(data))
			if e != nil {
				t.Fatal(e)
			}
			s := v[0].fit(size.X, size.Y)
			for off := 0; off <= 5; off++ {
				_, _, _, a := im.At(s.x-s.w/2-off, s.y).RGBA()
				if (a > 0) != (off > 3) {
					t.Fatal(size, off)
				}
			}
			if exists(marker) {
				t.Fatal("stale marker")
			}
		}
		os.Remove(g.dest("box"))
	}
}
func TestLocalStage(t *testing.T) {
	root := os.Getenv("INK_STAGE")
	if root == "" {
		t.Skip()
	}
	old, base := cat, app
	defer func() { cat, app = old, base }()
	cat, app = root, root
	for k, p := range systems {
		for _, kind := range []string{"box", "preview"} {
			entries, _ := os.ReadDir(join(cat, p.name, kind))
			for _, f := range entries {
				if !strings.HasSuffix(f.Name(), ".png") {
					continue
				}
				g := game{file: f.Name(), sys: k}
				for w := range slots {
					if e := g.frame(w); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
}

func TestShadowBounds(t *testing.T) {
	im := image.NewAlpha(image.Rect(0, 0, 220, 197))
	for y := 0; y < 188; y++ {
		for x := 0; x < 210; x++ {
			im.Pix[y*im.Stride+x] = 130
		}
	}
	if coverBounds(im) != image.Rect(0, 0, 210, 188) {
		t.Fatal("translucent fallback")
	}
	for y := 0; y < 178; y++ {
		for x := 0; x < 200; x++ {
			im.Pix[y*im.Stride+x] = 255
		}
	}
	if coverBounds(im) != image.Rect(0, 0, 200, 178) {
		t.Fatal("shadow counted")
	}
}
