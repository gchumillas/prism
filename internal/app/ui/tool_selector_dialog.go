package ui

import (
	"image"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

var availStyles = []string{
	"icons/pencil.png",
	"icons/felt_pen.png",
	"icons/fountain_pen.png",
	"icons/highlighter.png",
}

type ToolSelectorContent struct {
	env      *Env
	wrapper  *prism.Stack
	th       *platform.TapHandlers
	onClose  func(*ToolSelectorContent)
	CurStyle string
}

func (e *Env) NewToolSelectorDialog(onClose func(*ToolSelectorContent)) *Modal[*ToolSelectorContent] {
	tsc := &ToolSelectorContent{env: e, onClose: onClose}
	tsc.wrapper = prism.NewVStack()
	tsc.wrapper.PaddingX = 25
	tsc.wrapper.PaddingY = 25
	tsc.wrapper.Gap = 25
	tsc.th = e.Trackpad.NewTapHandlers()
	return NewModal(e, tsc)
}

func (tsc *ToolSelectorContent) mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := tsc.env.NewToolButton(style)
		tsc.th.AddHandler(btn, func() { tsc.CurStyle = style })
		_ = btn.AttachTo(styles)
	}
	_ = styles.AttachTo(tsc.wrapper)

	closeBtn := ui.NewLabelButton(tsc.env.Canvas, "Apply", 10)
	tsc.th.AddHandler(closeBtn, func() { tsc.onClose(tsc) })
	_ = closeBtn.AttachTo(tsc.wrapper)
}

func (tsc *ToolSelectorContent) unmount() {
	tsc.th.Clear()
	tsc.wrapper.Clear()
}

func (tsc *ToolSelectorContent) Render(x, y int) []image.Rectangle {
	return tsc.wrapper.Render(x, y)
}

func (tsc *ToolSelectorContent) Size() image.Point {
	return tsc.wrapper.Size()
}
