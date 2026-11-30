package appui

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

type ToolSelectorContent struct {
	env            *Env
	wrapper        *prism.Stack
	onClose        func(*ToolSelectorContent)
	closeId        int
	selectStyleIds []int
	CurStyle       string
}

func NewToolSelectorDialog(env *Env, onClose func(*ToolSelectorContent)) *Modal[*ToolSelectorContent] {
	tsc := &ToolSelectorContent{env: env, onClose: onClose}
	tsc.wrapper = prism.NewVStack()
	tsc.wrapper.PaddingX = 25
	tsc.wrapper.PaddingY = 25
	tsc.wrapper.Gap = 25
	return NewModal(env, tsc)
}

func (tsc *ToolSelectorContent) Mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := NewToolButton(tsc.env, style)
		id := tsc.env.Touch.AddTapHandler(btn, func() { tsc.CurStyle = style })
		tsc.selectStyleIds = append(tsc.selectStyleIds, id)
		_ = btn.AttachTo(styles)
	}
	_ = styles.AttachTo(tsc.wrapper)

	closeBtn := ui.NewLabelButton(tsc.env.Canvas, "Apply", 10)
	tsc.closeId = tsc.env.Touch.AddTapHandler(closeBtn, func() {
		tsc.onClose(tsc)
	})
	_ = closeBtn.AttachTo(tsc.wrapper)
}

func (tsc *ToolSelectorContent) Unmount() {
	for _, id := range tsc.selectStyleIds {
		_ = tsc.env.Touch.RemoveTapHandler(id)
	}
	tsc.selectStyleIds = tsc.selectStyleIds[:0]

	_ = tsc.env.Touch.RemoveTapHandler(tsc.closeId)
	tsc.wrapper.Clear()
}

func (tsc *ToolSelectorContent) Render(x, y int) []image.Rectangle {
	return tsc.wrapper.Render(x, y)
}

func (tsc *ToolSelectorContent) Size() image.Point {
	return tsc.wrapper.Size()
}
