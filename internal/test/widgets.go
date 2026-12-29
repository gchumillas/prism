package test

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type Box struct {
	Width     int
	Height    int
	FillColor color.Color
}

func NewBox(w, h int, c ...color.Color) *Box {
	r := &Box{Width: w, Height: h, FillColor: color.Transparent}
	for _, fillColor := range c {
		r.FillColor = fillColor
	}
	return r
}

func (r *Box) Dirty(x, y int) []image.Rectangle {
	return []image.Rectangle{image.Rect(x, y, x+r.Width, y+r.Height)}
}

func (r *Box) Render(x, y int) {}

func (r *Box) Size() image.Point {
	return image.Pt(r.Width, r.Height)
}

func (r *Box) Footprint() []uint64 {
	red, green, blue, alpha := r.FillColor.RGBA()
	return []uint64{uint64(r.Width), uint64(r.Height), uint64(red), uint64(green), uint64(blue), uint64(alpha)}
}

type Rectangle struct {
	img         draw.Image
	Width       int
	Height      int
	LineWidth   float64
	FillColor   color.Color
	StrokeColor color.Color
}

func NewRectangle(img draw.Image, width, height int, fillColor color.Color) *Rectangle {
	s := &Rectangle{
		img:         img,
		Width:       width,
		Height:      height,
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
		uint64(r.Width), uint64(r.Height), math.Float64bits(r.LineWidth),
		uint64(r1), uint64(g1), uint64(b1), uint64(a1),
		uint64(r2), uint64(g2), uint64(b2), uint64(a2),
	}
}

func (r *Rectangle) Render(x, y int) {
	pos := image.Pt(x, y)
	lw := max(0, min(int(math.Round(r.LineWidth)), r.Width, r.Height))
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
	return image.Pt(r.Width, r.Height)
}
