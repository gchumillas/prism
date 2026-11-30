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

func (a *App) newToolSelectorDialog(onClose func(*toolSelectorContent)) *ui.Modal[*toolSelectorContent] {
	tsc := &toolSelectorContent{app: a, onClose: onClose}
	tsc.wrapper = prism.NewVStack()
	tsc.wrapper.PaddingX = 25
	tsc.wrapper.PaddingY = 25
	tsc.wrapper.Gap = 25
	return ui.NewModal(&a.Context, tsc)
}

func (tsc *toolSelectorContent) Mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := tsc.app.newToolButton(style)
		id := tsc.app.Touch.AddTapHandler(btn, func() { tsc.curStyle = style })
		tsc.selectStyleIds = append(tsc.selectStyleIds, id)
		_ = btn.AttachTo(styles)
	}
	_ = styles.AttachTo(tsc.wrapper)

	closeBtn := ui.NewLabelButton(tsc.app.Canvas, "Apply", 10)
	tsc.closeId = tsc.app.Touch.AddTapHandler(closeBtn, func() {
		tsc.onClose(tsc)
	})
	_ = closeBtn.AttachTo(tsc.wrapper)
}

func (tsc *toolSelectorContent) Unmount() {
	for _, id := range tsc.selectStyleIds {
		_ = tsc.app.Touch.RemoveTapHandler(id)
	}
	tsc.selectStyleIds = tsc.selectStyleIds[:0]

	_ = tsc.app.Touch.RemoveTapHandler(tsc.closeId)
	tsc.wrapper.Clear()
}

func (tsc *toolSelectorContent) Render(x, y int) []image.Rectangle {
	return tsc.wrapper.Render(x, y)
}

func (tsc *toolSelectorContent) Size() image.Point {
	return tsc.wrapper.Size()
}
