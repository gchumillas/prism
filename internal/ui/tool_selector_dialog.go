package ui

import (
	"image"

	"github.com/gchumillas/prism/internal/core"
	prism "github.com/gchumillas/prism/ui"
)

var availStyles = []string{
	"icons/pencil.png",
	"icons/felt_pen.png",
	"icons/fountain_pen.png",
	"icons/highlighter.png",
}

type ToolSelectorContent struct {
	ctx            *core.Context
	wrapper        *prism.Stack
	onClose        func(*ToolSelectorContent)
	closeId        int
	selectStyleIds []int
	CurStyle       string
}

func NewToolSelectorDialog(ctx *core.Context, onClose func(*ToolSelectorContent)) *Modal[*ToolSelectorContent] {
	tsc := &ToolSelectorContent{ctx: ctx, onClose: onClose}
	tsc.wrapper = prism.NewVStack()
	tsc.wrapper.PaddingX = 25
	tsc.wrapper.PaddingY = 25
	tsc.wrapper.Gap = 25
	return NewModal(ctx, tsc)
}

func (tsc *ToolSelectorContent) Mount() {
	styles := prism.NewHStack()
	styles.Gap = 25
	for _, style := range availStyles {
		btn := NewToolButton(tsc.ctx, style)
		id := tsc.ctx.Touch.AddTapHandler(btn, func() { tsc.CurStyle = style })
		tsc.selectStyleIds = append(tsc.selectStyleIds, id)
		_ = btn.AttachTo(styles)
	}
	_ = styles.AttachTo(tsc.wrapper)

	closeBtn := NewLabelButton(tsc.ctx.Canvas, "Apply", 10)
	tsc.closeId = tsc.ctx.Touch.AddTapHandler(closeBtn, func() {
		tsc.onClose(tsc)
	})
	_ = closeBtn.AttachTo(tsc.wrapper)
}

func (tsc *ToolSelectorContent) Unmount() {
	for _, id := range tsc.selectStyleIds {
		_ = tsc.ctx.Touch.RemoveTapHandler(id)
	}
	tsc.selectStyleIds = tsc.selectStyleIds[:0]

	_ = tsc.ctx.Touch.RemoveTapHandler(tsc.closeId)
	tsc.wrapper.Clear()
}

func (tsc *ToolSelectorContent) Render(x, y int) []image.Rectangle {
	return tsc.wrapper.Render(x, y)
}

func (tsc *ToolSelectorContent) Size() image.Point {
	return tsc.wrapper.Size()
}
