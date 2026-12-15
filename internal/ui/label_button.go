package ui

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/gchumillas/prism/layout"
	"github.com/gchumillas/prism/widget"
)

var labelBtnPad = image.Point{38, 19}

type LabelButtonContent struct {
	label *widget.Label
	size  image.Point
	bg    *Rectangle
	Width int
}

func NewLabelButton(c draw.Image, text string, fontSize float64) *layout.Button[*LabelButtonContent] {
	lbw := &LabelButtonContent{}
	lbw.label = widget.NewLabel(c, text, fontSize)
	lbw.size = lbw.label.Size().Add(labelBtnPad.Mul(2))
	lbw.bg = NewRectangle(c, lbw.size.X, lbw.size.Y)
	lbw.bg.FillColor = color.White
	lbw.bg.StrokeColor = color.Black
	lbw.bg.LineWidth = 3
	return layout.NewButton(lbw)
}

func (lbw *LabelButtonContent) Footprint() []uint64 {
	return append([]uint64{uint64(lbw.Width)}, lbw.label.Footprint()...)
}

func (lbw *LabelButtonContent) Render(x, y int) (dirtyRegs []image.Rectangle) {
	lbw.bg.width = lbw.Size().X
	dirtyRegs = lbw.bg.Render(x, y)
	return append(dirtyRegs, lbw.label.Render(x+labelBtnPad.X, y+labelBtnPad.Y)...)
}

func (lbw *LabelButtonContent) DirtyRegions(x, y int) (dirtyRegs []image.Rectangle) {
	lbw.bg.width = lbw.Size().X
	dirtyRegs = lbw.bg.DirtyRegions(x, y)
	return append(dirtyRegs, lbw.label.DirtyRegions(x+labelBtnPad.X, y+labelBtnPad.Y)...)
}

func (lbw *LabelButtonContent) Size() image.Point {
	size := lbw.size
	size.X = max(lbw.Width, lbw.size.X)
	return size
}
