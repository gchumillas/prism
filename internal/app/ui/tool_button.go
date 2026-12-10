package ui

import (
	"bytes"
	"image"
	"image/color"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
)

type ToolButton struct {
	env     Env
	wrapper *layout.Stack
	btn     *layout.Button[*toolButtonContent]
}

func NewToolButton(e Env, style string) *ToolButton {
	tb := &ToolButton{env: e}
	tb.wrapper = layout.NewVStack()
	// TODO: check for errors (affect others)
	tbc, _ := loadToolButtonContentFromPNG(e, style)
	tb.btn = layout.NewButton(tbc)
	_ = tb.btn.AttachToStack(tb.wrapper)
	return tb
}

func (tb *ToolButton) Style() string {
	return tb.Content().style
}

func (tb *ToolButton) LoadStyle(style string) (err error) {
	_ = tb.btn.DetachFromStack(tb.wrapper)
	var tbc *toolButtonContent
	if tbc, err = loadToolButtonContentFromPNG(tb.env, style); err != nil {
		return
	}
	tb.btn = layout.NewButton(tbc)
	_ = tb.btn.AttachToStack(tb.wrapper)
	return
}

func (tb *ToolButton) AttachToStack(parent *layout.Stack) error {
	return tb.wrapper.AttachToStack(parent)
}

func (tb *ToolButton) Content() *toolButtonContent {
	return tb.btn.Content()
}

func (tb *ToolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}

type toolButtonContent struct {
	env    Env
	border *ui.Rectangle
	img    *prism.Image
	size   image.Point
	style  string

	Outlined bool
}

func loadToolButtonContentFromPNG(e Env, style string) (tbc *toolButtonContent, err error) {
	tbc = &toolButtonContent{env: e, style: style}
	var dat []byte
	if dat, err = fs.ReadFile(style); err != nil {
		return
	}
	if tbc.img, err = prism.LoadImageFromPNG(e.Image(), bytes.NewReader(dat)); err != nil {
		return
	}
	tbc.size = tbc.img.Size().Add(pad.Mul(2))
	tbc.border = ui.NewRectangle(e.Image(), tbc.size.X, tbc.size.Y)
	tbc.border.FillColor = color.White
	tbc.border.StrokeColor = color.Transparent
	return tbc, nil
}

func (tbc *toolButtonContent) Render(x, y int) (dirtyRegs []image.Rectangle) {
	tbc.border.StrokeColor = color.Transparent
	if tbc.Outlined {
		tbc.border.StrokeColor = color.Black
	}
	dirtyRegs = tbc.border.Render(x, y)
	dirtyRegs = append(dirtyRegs, tbc.img.Render(x+pad.X, y+pad.Y)...)
	return layout.CombineRegions(dirtyRegs)
}

func (tbc *toolButtonContent) Size() image.Point {
	return tbc.size
}

func (tbc *toolButtonContent) Footprint() (result []uint64) {
	var outlined uint64
	if tbc.Outlined {
		outlined = 1
	}
	return append(tbc.img.Footprint(), outlined)
}
