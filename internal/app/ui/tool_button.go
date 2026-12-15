package ui

import (
	"bytes"
	"image"
	"image/color"

	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
	"github.com/gchumillas/prism/widget"
)

type ToolButton struct {
	env       Env
	wrapper   *layout.Stack
	btn       *layout.Button[*toolButtonContent]
	btnDetach func() error
}

func NewToolButton(e Env, style string) *ToolButton {
	tb := &ToolButton{env: e}
	tb.wrapper = layout.NewVStack()
	tbc, _ := loadToolButtonContentFromPNG(e, style)
	tb.btn = layout.NewButton(tbc)
	tb.btnDetach, _ = tb.wrapper.Attach(tb.btn)
	return tb
}

func (tb *ToolButton) Style() string {
	return tb.Content().style
}

func (tb *ToolButton) LoadStyle(style string) (err error) {
	_ = tb.btnDetach()
	var tbc *toolButtonContent
	if tbc, err = loadToolButtonContentFromPNG(tb.env, style); err != nil {
		return
	}
	tb.btn = layout.NewButton(tbc)
	tb.btnDetach, _ = tb.wrapper.Attach(tb.btn)
	return
}

func (tb *ToolButton) AttachToStack(parent *layout.Stack) error {
	_, err := parent.Attach(tb.wrapper)
	return err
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
	img    *widget.Image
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
	if tbc.img, err = widget.LoadImageFromPNG(e.Image(), bytes.NewReader(dat)); err != nil {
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

func (tbc *toolButtonContent) DirtyRegions(x, y int) (dirtyRegs []image.Rectangle) {
	tbc.border.StrokeColor = color.Transparent
	if tbc.Outlined {
		tbc.border.StrokeColor = color.Black
	}
	dirtyRegs = tbc.border.DirtyRegions(x, y)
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
