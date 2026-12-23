package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"
)

//go:embed type.png
var letters []byte

func fallback(root, w, name string) error {
	target := join(root, "InkV3_"+w, name+".png")
	if exists(target) {
		return nil
	}
	b, e := os.ReadFile(join(root, "InkV3_"+w, "GBA.png"))
	if e != nil {
		return nil
	}
	base, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return e
	}
	mask, e := png.Decode(bytes.NewReader(letters))
	if e != nil {
		return e
	}
	m := image.NewRGBA(base.Bounds())
	draw.Draw(m, m.Bounds(), image.NewUniform(base.At(0, 0)), image.Point{}, draw.Src)
	x, y := m.Bounds().Dx()/2, m.Bounds().Dy()/2
	ink := image.NewUniform(color.RGBA{24, 26, 25, 255})
	for _, r := range []image.Rectangle{image.Rect(x-80, y-60, x+80, y+30), image.Rect(x-80, y-72, x-6, y-59)} {
		draw.Draw(m, r, ink, image.Point{}, draw.Src)
	}
	draw.Draw(m, image.Rect(x-76, y-48, x+76, y+26), image.NewUniform(base.At(0, 0)), image.Point{}, draw.Src)
	a := []rune(strings.ToUpper(name))
	if len(a) > 36 {
		a = append(a[:33], '.', '.', '.')
	}
	for i, c := range a {
		if c < 32 || c > 126 {
			c = '?'
		}
		left := x - 8*len(a) + 16*i
		draw.DrawMask(m, image.Rect(left, y+47, left+16, y+79), ink, image.Point{}, mask, image.Pt(int(c-32)*16, 0), draw.Over)
	}
	var out bytes.Buffer
	if e = png.Encode(&out, m); e != nil {
		return e
	}
	if e = put(target, out.Bytes(), true); e != nil {
		return e
	}
	blank, e := os.ReadFile(join(app, "blank.png"))
	if e != nil {
		return e
	}
	return put(join(root, "box", name+".png"), blank, true)
}
