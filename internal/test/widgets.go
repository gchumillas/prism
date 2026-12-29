package test

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type Rect struct {
	Width     int
	Height    int
	FillColor color.Color
}

func NewRect(w, h int, c ...color.Color) *Rect {
	r := &Rect{Width: w, Height: h, FillColor: color.Transparent}
	for _, fillColor := range c {
		r.FillColor = fillColor
	}
	return r
}

func (r *Rect) Dirty(x, y int) []image.Rectangle {
	return []image.Rectangle{image.Rect(x, y, x+r.Width, y+r.Height)}
}

func (r *Rect) Render(x, y int) {}

func (r *Rect) Size() image.Point {
	return image.Pt(r.Width, r.Height)
}

func (r *Rect) Footprint() []uint64 {
	red, green, blue, alpha := r.FillColor.RGBA()
	return []uint64{uint64(r.Width), uint64(r.Height), uint64(red), uint64(green), uint64(blue), uint64(alpha)}
}

type FilledRect struct {
	Rect
	img         draw.Image
	LineWidth   float64
	StrokeColor color.Color
}

func NewFilledRect(img draw.Image, width, height int, fillColor color.Color) *FilledRect {
	s := &FilledRect{
		img:         img,
		Rect:        *NewRect(width, height, fillColor),
		LineWidth:   4,
		StrokeColor: color.Transparent,
	}
	return s
}

func (r *FilledRect) Footprint() []uint64 {
	r2, g2, b2, a2 := r.StrokeColor.RGBA()
	return append(
		r.Rect.Footprint(),
		[]uint64{math.Float64bits(r.LineWidth), uint64(r2), uint64(g2), uint64(b2), uint64(a2)}...,
	)
}

func (r *FilledRect) Render(x, y int) {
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
