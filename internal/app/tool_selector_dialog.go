package app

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

type toolSelectorDialog struct {
	a        *App
	wrapper  *prism.Stack
	th       *platform.TapHandlers
	onClose  func(*toolSelectorDialog)
	CurStyle string
}

func (a *App) newToolSelectorDialog(onClose func(*toolSelectorDialog)) *modal[*toolSelectorDialog] {
	tsd := &toolSelectorDialog{a: a, onClose: onClose}
	tsd.wrapper = prism.NewVStack()
	tsd.wrapper.PaddingX = 25
	tsd.wrapper.PaddingY = 25
	tsd.wrapper.Gap = 25
	tsd.th = a.touch.NewTapHandlers()
	return newModal(a, tsd)
}

func (tsd *toolSelectorDialog) mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := tsd.a.newToolButton(style)
		tsd.th.AddHandler(btn, func() { tsd.CurStyle = style })
		_ = btn.attachTo(styles)
	}
	_ = styles.AttachTo(tsd.wrapper)

	closeBtn := ui.NewLabelButton(tsd.a.canvas, "Apply", 10)
	tsd.th.AddHandler(closeBtn, func() { tsd.onClose(tsd) })
	_ = closeBtn.AttachTo(tsd.wrapper)
}

func (tsd *toolSelectorDialog) unmount() {
	tsd.th.Clear()
	tsd.wrapper.Clear()
}

func (tsd *toolSelectorDialog) Render(x, y int) []image.Rectangle {
	return tsd.wrapper.Render(x, y)
}

func (tsd *toolSelectorDialog) Size() image.Point {
	return tsd.wrapper.Size()
}
