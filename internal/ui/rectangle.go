package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/fogleman/gg"
)

type Rectangle struct {
	canvas      *gg.Context
	width       int
	height      int
	LineWidth   float64
	FillColor   color.Color
	StrokeColor color.Color
}

func NewRectangle(c *image.RGBA, width, height int) *Rectangle {
	s := &Rectangle{
		canvas:      gg.NewContextForRGBA(c),
		width:       width,
		height:      height,
		LineWidth:   3,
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
	pos := image.Pt(x, y)
	rec := image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	r.canvas.DrawRectangle(
		float64(rec.Min.X), float64(rec.Min.Y),
		float64(rec.Dx()), float64(rec.Dy()),
	)
	r.canvas.SetColor(r.FillColor)
	r.canvas.FillPreserve()
	r.canvas.SetLineWidth(r.LineWidth)
	r.canvas.SetColor(r.StrokeColor)
	r.canvas.Stroke()
	pad := int(math.Ceil(r.LineWidth/2 + 1))
	return []image.Rectangle{rec.Inset(-pad)}
}

func (r *Rectangle) Size() image.Point {
	return image.Pt(r.width, r.height)
}
