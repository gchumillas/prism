package prism_test

import (
	"image"
	"image/color"

	_ "image/png"
)

// ---- Invisible Rectangle ----
type rect struct {
	width     int
	height    int
	fillColor color.Color
}

func newRect(w, h int, c ...color.Color) *rect {
	r := &rect{width: w, height: h, fillColor: color.Transparent}
	for _, fillColor := range c {
		r.fillColor = fillColor
	}
	return r
}

func (r *rect) Dirty(x, y int) []image.Rectangle {
	return []image.Rectangle{image.Rect(x, y, x+r.width, y+r.height)}
}

func (r *rect) Render(x, y int) {}

func (r *rect) Size() image.Point {
	return image.Pt(r.width, r.height)
}

func (r *rect) Footprint() []uint64 {
	red, green, blue, alpha := r.fillColor.RGBA()
	return []uint64{uint64(r.width), uint64(r.height), uint64(red), uint64(green), uint64(blue), uint64(alpha)}
}
