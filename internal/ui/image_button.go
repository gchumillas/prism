package ui

import (
	"image"
	"image/draw"
	"io"

	"github.com/gchumillas/prism/layout"
	"github.com/gchumillas/prism/widget"
)

var imgBtnPad = image.Pt(5, 5)

type ImageButtonContent struct {
	img  *widget.Image
	size image.Point
}

func LoadImageButtonFromPNG(c draw.Image, r io.Reader) (_ *layout.Button[*ImageButtonContent], err error) {
	ib := &ImageButtonContent{}
	if ib.img, err = widget.LoadImageFromPNG(c, r); err != nil {
		return
	}
	ib.size = ib.img.Size().Add(imgBtnPad.Mul(2))
	return layout.NewButton(ib), nil
}

func LoadImageButtonFromJPEG(c draw.Image, r io.Reader) (_ *layout.Button[*ImageButtonContent], err error) {
	ib := &ImageButtonContent{}
	if ib.img, err = widget.LoadImageFromJPEG(c, r); err != nil {
		return
	}
	ib.size = ib.img.Size().Add(imgBtnPad.Mul(2))
	return layout.NewButton(ib), nil
}

func (ib *ImageButtonContent) Footprint() []uint64 {
	return ib.img.Footprint()
}

func (ib *ImageButtonContent) Render(x, y int) (dirtyRegs []image.Rectangle) {
	return ib.img.Render(x+imgBtnPad.X, y+imgBtnPad.Y)
}

func (ib *ImageButtonContent) DirtyRegions(x, y int) (dirtyRegs []image.Rectangle) {
	return ib.img.DirtyRegions(x+imgBtnPad.X, y+imgBtnPad.Y)
}

func (ib *ImageButtonContent) Size() image.Point {
	return ib.size
}
