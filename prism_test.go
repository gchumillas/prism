package prism_test

import (
	"image"
	"image/color"

	"github.com/fogleman/gg"

	_ "image/png"
)

// ---- Rectangle ----

type Rectangle struct {
	width, height int
	fillColor     color.Color

	canvas *gg.Context
}

func NewRectangle(c *image.RGBA, width, height int, fillColor color.Color) *Rectangle {
	s := &Rectangle{
		canvas:    gg.NewContextForRGBA(c),
		width:     width,
		height:    height,
		fillColor: fillColor,
	}
	return s
}

func (r *Rectangle) Footprint() []uint64 {
	red, green, blue, alpha := r.fillColor.RGBA()
	return []uint64{uint64(r.width), uint64(r.height), uint64(red), uint64(green), uint64(blue), uint64(alpha)}
}

func (r *Rectangle) Render(x, y int) {
	pos := image.Pt(x, y)
	rec := image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	r.canvas.DrawRectangle(
		float64(rec.Min.X), float64(rec.Min.Y),
		float64(rec.Dx()), float64(rec.Dy()),
	)
	r.canvas.SetColor(r.fillColor)
	r.canvas.Fill()
}

func (r *Rectangle) Dirty(x, y int) (dirtyRegs []image.Rectangle) {
	pos := image.Pt(x, y)
	rec := image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	return []image.Rectangle{rec}
}

func (r *Rectangle) Size() image.Point {
	return image.Pt(r.width, r.height)
}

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
