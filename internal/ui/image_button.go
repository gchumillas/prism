package ui

import (
	"image"
	"io"

	"github.com/fogleman/gg"
	"github.com/gchumillas/prism"
)

var imgBtnPad = image.Pt(5, 5)

type ImageButtonContent struct {
	canvas *gg.Context
	img    *prism.Image
	size   image.Point
}

func LoadImageButtonFromPNG(c *image.RGBA, r io.Reader) (_ *prism.Button[*ImageButtonContent], err error) {
	ib := &ImageButtonContent{canvas: gg.NewContextForRGBA(c)}
	if ib.img, err = prism.LoadImageFromPNG(c, r); err != nil {
		return
	}
	ib.size = ib.img.Size().Add(imgBtnPad.Mul(2))
	return prism.NewButton(ib), nil
}

func LoadImageButtonFromJPEG(c *image.RGBA, r io.Reader) (_ *prism.Button[*ImageButtonContent], err error) {
	ib := &ImageButtonContent{canvas: gg.NewContextForRGBA(c)}
	if ib.img, err = prism.LoadImageFromJPEG(c, r); err != nil {
		return
	}
	ib.size = ib.img.Size().Add(imgBtnPad.Mul(2))
	return prism.NewButton(ib), nil
}

func (ib *ImageButtonContent) Footprint() []uint64 {
	return ib.img.Footprint()
}

func (ib *ImageButtonContent) Render(x, y int) (dirtyRegs []image.Rectangle) {
	return ib.img.Render(x+imgBtnPad.X, y+imgBtnPad.Y)
}

func (ib *ImageButtonContent) Size() image.Point {
	return ib.size
}
