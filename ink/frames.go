package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

type slot struct{ x, y, w, h int }

var slots = map[string][2]slot{"640": {{480, 97, 206, 132}, {480, 284, 184, 138}}, "720": {{540, 152, 282, 236}, {540, 442, 304, 228}}}
var heights = map[string]int{"640": 380, "720": 596}
var dims = map[string]string{"640": "640x480", "720": "720x720"}

func (s slot) fit(w, h int) slot {
	z := min(float32(s.w)/float32(w), float32(s.h)/float32(h))
	s.w = int(float32(w) * z)
	s.h = int(float32(h) * z)
	return s
}
func inside(x, y, w, h, r int) bool {
	dx := max(0, r-x, x-w+r+1)
	dy := max(0, r-y, y-h+r+1)
	return dx*dx+dy*dy <= r*r
}
func (s slot) rim(im *image.NRGBA, m int) {
	w, h := s.w+2*m, s.h+2*m
	for _, shadow := range []bool{true, false} {
		ox, oy := s.x-w/2, s.y-h/2
		c := color.NRGBA{24, 26, 25, 255}
		if shadow {
			ox += 2
			oy += 3
			c = color.NRGBA{0, 0, 0, 46}
		}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if shadow && inside(x+2, y+3, w, h, m) {
					continue
				}
				if inside(x, y, w, h, m) && !inside(x-2, y-2, w-4, h-4, m-2) {
					im.SetNRGBA(ox+x, oy+y, c)
				}
			}
		}
	}
}
func makeFrame(w string, sizes [2]image.Point, visible image.Rectangle) ([]byte, error) {
	im := image.NewNRGBA(image.Rect(0, 0, slots[w][0].x*4/3, heights[w]))
	for i, s := range slots[w] {
		if sizes[i].X == 0 {
			f, e := os.Open(join(app, fmt.Sprintf("missing%d.png", i)))
			if e != nil {
				return nil, e
			}
			icon, e := png.Decode(f)
			f.Close()
			if e != nil {
				return nil, e
			}
			r := icon.Bounds()
			draw.Draw(im, r.Add(image.Pt(s.x-r.Dx()/2, s.y-r.Dy()/2)), icon, r.Min, draw.Over)
			if i == 0 {
				s.w = s.h
			}
		} else if i == 0 {
			p := sizes[i]
			s = s.fit(p.X, p.Y)
			if !visible.Empty() {
				x0, y0 := visible.Min.X*s.w/p.X, visible.Min.Y*s.h/p.Y
				x1, y1 := (visible.Max.X*s.w+p.X-1)/p.X, (visible.Max.Y*s.h+p.Y-1)/p.Y
				s.x += x0 - s.w/2 + (x1-x0)/2
				s.y += y0 - s.h/2 + (y1-y0)/2
				s.w, s.h = x1-x0, y1-y0
			}
		}
		s.rim(im, 5)
		if i == 1 {
			s.rim(im, 12)
		}
	}
	var b bytes.Buffer
	e := png.Encode(&b, im)
	return b.Bytes(), e
}

type frameStamp [2][2]int64

var checked = map[string]frameStamp{}
var patterns = map[string][]byte{}
var trigger = func() []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 2, 2)))
	return b.Bytes()
}()

// A distinct path forces muOS to refresh even between consecutive missing covers.
// Keep it outside Scrappy's flat file namespace and never replace user artwork.
func syncTrigger(path string, missing bool) error {
	if missing {
		return put(path, trigger, true)
	}
	if b, e := os.ReadFile(path); e == nil && bytes.Equal(b, trigger) {
		return os.Remove(path)
	}
	return nil
}
func (g game) frame(w string) error {
	if heights[w] == 0 {
		return nil
	}
	out := g.dest("InkFrame_" + w)
	var stamp frameStamp
	paths := [2]string{g.dest("box"), g.dest("preview")}
	for i, p := range paths {
		if st, e := os.Stat(p); e == nil {
			stamp[i] = [2]int64{st.Size(), st.ModTime().UnixNano()}
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	if old, ok := checked[out]; ok && old == stamp && exists(out) {
		return nil
	}
	var visible image.Rectangle
	var sizes [2]image.Point
	for i, p := range paths {
		if stamp[i][0] == 0 {
			continue
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		cfg, e := png.DecodeConfig(f)
		if i == 0 && e == nil && cfg.Width <= 2048 && cfg.Height <= 2048 {
			f.Seek(0, 0)
			if im, err := png.Decode(f); err == nil {
				visible = coverBounds(im)
			}
		}
		f.Close()
		if e == nil {
			sizes[i] = image.Pt(cfg.Width, cfg.Height)
		}
	}
	key := fmt.Sprint(w, sizes, visible)
	data := patterns[key]
	if data == nil {
		var e error
		data, e = makeFrame(w, sizes, visible)
		if e != nil {
			return e
		}
		if len(patterns) < 128 {
			patterns[key] = data
		}
	}
	if e := put(out, data, false); e != nil {
		return e
	}
	if e := syncTrigger(join(filepath.Dir(paths[0]), dims[w], filepath.Base(out)), stamp[0][0] == 0); e != nil {
		return e
	}
	checked[out] = stamp
	return nil
}

// Ignore Scrappy's translucent cast shadow. Retain translucent-only artwork.
func coverBounds(im image.Image) image.Rectangle {
	var all, solid image.Rectangle
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := im.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			pixel := image.Rect(x, y, x+1, y+1)
			all = all.Union(pixel)
			if a >= 230*257 {
				solid = solid.Union(pixel)
			}
		}
	}
	if solid.Empty() {
		return all
	}
	return solid
}
