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
	env      Env
	handlers *platform.TapHandlers
	wrapper  *prism.Stack
	onClose  func(*ToolSelectorDialog)
	CurStyle string
}

func NewToolSelectorDialog(e Env, onClose func(*ToolSelectorDialog)) *Modal[*ToolSelectorDialog] {
	tsd := &ToolSelectorDialog{env: e, onClose: onClose}
	tsd.wrapper = prism.NewVStack()
	tsd.wrapper.PaddingX = 25
	tsd.wrapper.PaddingY = 25
	tsd.wrapper.Gap = 25
	tsd.handlers = e.Touch().NewTapHandlers()
	return NewModal(e, tsd)
}

func (tsd *ToolSelectorDialog) mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := NewToolButton(tsd.env, style)
		tsd.handlers.AddHandler(btn, func() { tsd.CurStyle = style })
		_ = btn.AttachTo(styles)
	}
	_ = styles.AttachTo(tsd.wrapper)

	closeBtn := ui.NewLabelButton(tsd.env.Canvas(), "Apply", 10)
	tsd.handlers.AddHandler(closeBtn, func() { tsd.onClose(tsd) })
	_ = closeBtn.AttachTo(tsd.wrapper)
}

func (tsd *ToolSelectorDialog) unmount() {
	tsd.handlers.Clear()
	tsd.wrapper.Clear()
}

func (tsd *ToolSelectorDialog) Render(x, y int) []image.Rectangle {
	return tsd.wrapper.Render(x, y)
}

func (tsd *ToolSelectorDialog) Size() image.Point {
	return tsd.wrapper.Size()
}
