package ui

import (
	"image"
	"image/color"
	"io"

	"github.com/fogleman/gg"
	"github.com/gchumillas/prism/ui"
)

var imgBtnPad = image.Pt(5, 5)

type ImageButtonContent struct {
	canvas *gg.Context
	img    *ui.Image
	size   image.Point
}

func LoadImageButtonFromPNG(c *image.RGBA, r io.Reader) (_ *ui.Button[*ImageButtonContent], err error) {
	ib := &ImageButtonContent{canvas: gg.NewContextForRGBA(c)}
	if ib.img, err = ui.LoadImageFromPNG(c, r); err != nil {
		return
	}
	ib.size = ib.img.Size().Add(imgBtnPad.Mul(2))
	return ui.NewButton(ib), nil
}

func LoadImageButtonFromJPEG(c *image.RGBA, r io.Reader) (_ *ui.Button[*ImageButtonContent], err error) {
	ib := &ImageButtonContent{canvas: gg.NewContextForRGBA(c)}
	if ib.img, err = ui.LoadImageFromJPEG(c, r); err != nil {
		return
	}
	ib.size = ib.img.Size().Add(imgBtnPad.Mul(2))
	return ui.NewButton(ib), nil
}

func (ib *ImageButtonContent) Footprint() []uint64 {
	return ib.img.Footprint()
}

func (ib *ImageButtonContent) Render(x, y int) (dirtyRegs []image.Rectangle) {
	pos := image.Pt(x, y)
	hb := image.Rectangle{Min: pos, Max: pos.Add(ib.size)}
	lineWidth := 3
	ib.canvas.SetLineWidth(float64(lineWidth))
	ib.canvas.SetColor(color.Black)
	ib.canvas.DrawRectangle(
		float64(hb.Min.X), float64(hb.Min.Y),
		float64(hb.Dx()), float64(hb.Dy()))
	ib.canvas.Stroke()

	dirtyReg := image.Rectangle{Min: hb.Min, Max: hb.Max}.Inset(-lineWidth/2 - 1)
	dr := ib.img.Render(x+imgBtnPad.X, y+imgBtnPad.Y)
	return append(dr, dirtyReg)
}

func (ib *ImageButtonContent) Size() image.Point {
	return ib.size
}
