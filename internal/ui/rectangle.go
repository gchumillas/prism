package ui

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type Rectangle struct {
	canvas      draw.Image
	width       int
	height      int
	LineWidth   float64
	FillColor   color.Color
	StrokeColor color.Color
}

func NewRectangle(c draw.Image, width, height int) *Rectangle {
	s := &Rectangle{
		canvas:      c,
		width:       width,
		height:      height,
		LineWidth:   4,
		FillColor:   color.Transparent,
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

func (r *Rectangle) Render(x, y int) (dirtyRegs []image.Rectangle) {
	if isTransparent(r.FillColor) && isTransparent(r.StrokeColor) {
		return nil
	}

	pos := image.Pt(x, y)
	lw := max(0, min(int(math.Round(r.LineWidth)), r.width, r.height))
	rec := image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	x0, y0, x1, y1 := rec.Min.X, rec.Min.Y, rec.Max.X, rec.Max.Y
	src := image.NewUniform(r.StrokeColor)
	draw.Draw(r.canvas, image.Rect(x0, y0, x1, y1), image.NewUniform(r.FillColor), image.Point{}, draw.Over)
	draw.Draw(r.canvas, image.Rect(x0+lw, y0, x1, y0+lw), src, image.Point{}, draw.Over)
	draw.Draw(r.canvas, image.Rect(x1, y0+lw, x1-lw, y1), src, image.Point{}, draw.Over)
	draw.Draw(r.canvas, image.Rect(x1-lw, y1, x0, y1-lw), src, image.Point{}, draw.Over)
	draw.Draw(r.canvas, image.Rect(x1-lw, y1, x0, y1-lw), src, image.Point{}, draw.Over)
	draw.Draw(r.canvas, image.Rect(x0, y1-lw, x0+lw, y0), src, image.Point{}, draw.Over)
	return []image.Rectangle{rec}
}

func (r *Rectangle) DirtyRegions(x, y int) []image.Rectangle {
	if isTransparent(r.FillColor) && isTransparent(r.StrokeColor) {
		return nil
	}

	pos := image.Pt(x, y)
	rec := image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	return []image.Rectangle{rec}
}

func (r *Rectangle) Size() image.Point {
	return image.Pt(r.width, r.height)
}
