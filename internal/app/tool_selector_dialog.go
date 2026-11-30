package app

import (
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

var availStyles = []string{
	"icons/pencil.png",
	"icons/felt_pen.png",
	"icons/fountain_pen.png",
	"icons/highlighter.png",
}

type toolSelectorContent struct {
	app            *App
	wrapper        *prism.Stack
	onClose        func(*toolSelectorContent)
	closeId        int
	selectStyleIds []int
	curStyle       string
}

func (a *App) newToolSelectorDialog(onClose func(*toolSelectorContent)) *modal[*toolSelectorContent] {
	tsc := &toolSelectorContent{app: a, onClose: onClose}
	tsc.wrapper = prism.NewVStack()
	tsc.wrapper.PaddingX = 25
	tsc.wrapper.PaddingY = 25
	tsc.wrapper.Gap = 25
	return newModal(a, tsc)
}

func (tsc *toolSelectorContent) mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := tsc.app.newToolButton(style)
		id := tsc.app.touch.AddTapHandler(btn, func() { tsc.curStyle = style })
		tsc.selectStyleIds = append(tsc.selectStyleIds, id)
		_ = btn.AttachTo(styles)
	}
	_ = styles.AttachTo(tsc.wrapper)

	closeBtn := ui.NewLabelButton(tsc.app.canvas, "Apply", 10)
	tsc.closeId = tsc.app.touch.AddTapHandler(closeBtn, func() {
		tsc.onClose(tsc)
	})
	_ = closeBtn.AttachTo(tsc.wrapper)
}

func (tsc *toolSelectorContent) unmount() {
	for _, id := range tsc.selectStyleIds {
		_ = tsc.app.touch.RemoveTapHandler(id)
	}
	tsc.selectStyleIds = tsc.selectStyleIds[:0]

	_ = tsc.app.touch.RemoveTapHandler(tsc.closeId)
	tsc.wrapper.Clear()
}

func (tsc *toolSelectorContent) render(x, y int) []image.Rectangle {
	return tsc.wrapper.Render(x, y)
}

func (tsc *toolSelectorContent) size() image.Point {
	return tsc.wrapper.Size()
}
