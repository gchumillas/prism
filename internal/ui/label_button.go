package ui

import (
	"image"
	"image/color"

	"github.com/fogleman/gg"
	"github.com/gchumillas/prism"
)

var labelBtnPad = image.Point{38, 19}

type LabelButtonContent struct {
	canvas *gg.Context
	label  *prism.Label
	size   image.Point
	Width  int
}

func NewLabelButton(c *image.RGBA, text string, fontSize float64) *prism.Button[*LabelButtonContent] {
	lbw := &LabelButtonContent{canvas: gg.NewContextForRGBA(c)}
	lbw.label = prism.NewLabel(c, text, fontSize)
	lbw.size = lbw.label.Size().Add(labelBtnPad.Mul(2))
	return prism.NewButton(lbw)
}

func (lbw *LabelButtonContent) Footprint() []uint64 {
	return append([]uint64{uint64(lbw.Width)}, lbw.label.Footprint()...)
}

func (lbw *LabelButtonContent) Render(x, y int) (dirtyRegs []image.Rectangle) {
	pos := image.Pt(x, y)
	hb := image.Rectangle{Min: pos, Max: pos.Add(lbw.Size())}
	lineWidth := 3
	lbw.canvas.SetLineWidth(float64(lineWidth))
	lbw.canvas.DrawRectangle(
		float64(hb.Min.X), float64(hb.Min.Y),
		float64(hb.Dx()), float64(hb.Dy()))
	lbw.canvas.SetColor(color.White)
	lbw.canvas.FillPreserve()
	lbw.canvas.SetColor(color.Black)
	lbw.canvas.Stroke()

	dirtyReg := image.Rectangle{Min: hb.Min, Max: hb.Max}.Inset(-lineWidth/2 - 1)
	dr := lbw.label.Render(x+labelBtnPad.X, y+labelBtnPad.Y)
	return append(dr, dirtyReg)
}

func (lbw *LabelButtonContent) Size() image.Point {
	size := lbw.size
	size.X = max(lbw.Width, lbw.size.X)
	return size
}
