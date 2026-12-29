package prism_test

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	_ "image/png"
)

// ---- Rectangle ----

type Rectangle struct {
	img         draw.Image
	width       int
	height      int
	LineWidth   float64
	FillColor   color.Color
	StrokeColor color.Color
}

func NewRectangle(img draw.Image, width, height int, fillColor color.Color) *Rectangle {
	s := &Rectangle{
		img:         img,
		width:       width,
		height:      height,
		LineWidth:   4,
		FillColor:   fillColor,
		StrokeColor: color.Transparent,
	}
	return s
}

func (r *Rectangle) Footprint() []uint64 {
	r1, g1, b1, a1 := r.FillColor.RGBA()
	r2, g2, b2, a2 := r.StrokeColor.RGBA()
	return []uint64{
		uint64(r.width), uint64(r.height), math.Float64bits(r.LineWidth),
		uint64(r1), uint64(g1), uint64(b1), uint64(a1),
		uint64(r2), uint64(g2), uint64(b2), uint64(a2),
	}
}

func (r *Rectangle) Render(x, y int) {
	pos := image.Pt(x, y)
	lw := max(0, min(int(math.Round(r.LineWidth)), r.width, r.height))
	rec := image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	x0, y0, x1, y1 := rec.Min.X, rec.Min.Y, rec.Max.X, rec.Max.Y
	src := image.NewUniform(r.StrokeColor)
	draw.Draw(r.img, image.Rect(x0, y0, x1, y1), image.NewUniform(r.FillColor), image.Point{}, draw.Over)
	draw.Draw(r.img, image.Rect(x0+lw, y0, x1, y0+lw), src, image.Point{}, draw.Over)
	draw.Draw(r.img, image.Rect(x1-lw, y0+lw, x1, y1), src, image.Point{}, draw.Over)
	draw.Draw(r.img, image.Rect(x0, y1-lw, x1-lw, y1), src, image.Point{}, draw.Over)
	draw.Draw(r.img, image.Rect(x0, y0+lw, x0+lw, y1-lw), src, image.Point{}, draw.Over)
}

func (r *Rectangle) Dirty(x, y int) []image.Rectangle {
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
