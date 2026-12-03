package ui

import (
	"image"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
)

var availStyles = []string{
	"icons/pencil.png",
	"icons/felt_pen.png",
	"icons/fountain_pen.png",
	"icons/highlighter.png",
}

type ToolSelectorDialog struct {
	env       Env
	handlers  *platform.TapHandlers
	wrapper   *prism.Stack
	style     string
	styleBtns []*ToolButton
	onClose   func()
}

func NewToolSelectorDialog(e Env, onClose func()) *Modal[*ToolSelectorDialog] {
	tsd := &ToolSelectorDialog{env: e, onClose: onClose}
	tsd.wrapper = prism.NewVStack()
	tsd.wrapper.PaddingX = 25
	tsd.wrapper.PaddingY = 25
	tsd.wrapper.Gap = 25
	tsd.handlers = e.Touch().NewTapHandlers()
	return NewModal(e, tsd)
}

func (tsd *ToolSelectorDialog) mount() {
	tsd.style = tsd.env.PenStyle()
	styles := prism.NewHStack()
	styles.Gap = 25
	tsd.styleBtns = tsd.styleBtns[:0]
	for _, style := range availStyles {
		btn := NewToolButton(tsd.env, style)
		tsd.handlers.AddHandler(btn, func() {
			tsd.style = style
			_ = tsd.env.Refresh()
		})
		_ = btn.AttachTo(styles)
		tsd.styleBtns = append(tsd.styleBtns, btn)
	}
	_ = styles.AttachTo(tsd.wrapper)

	closeBtn := ui.NewLabelButton(tsd.env.Canvas(), "Apply", 10)
	tsd.handlers.AddHandler(closeBtn, func() {
		tsd.env.SetPenStyle(tsd.style)
		tsd.onClose()
	})
	_ = closeBtn.AttachTo(tsd.wrapper)
}

func (tsd *ToolSelectorDialog) unmount() {
	tsd.handlers.Clear()
	tsd.wrapper.Clear()
}

func (tsd *ToolSelectorDialog) Render(x, y int) []image.Rectangle {
	for _, tb := range tsd.styleBtns {
		tbc := tb.Content()
		tbc.Outlined = tbc.style == tsd.style
	}
	return tsd.wrapper.Render(x, y)
}

func (tsd *ToolSelectorDialog) Size() image.Point {
	return tsd.wrapper.Size()
}
