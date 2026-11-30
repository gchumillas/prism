package appui

import (
	"bytes"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type ToolButton struct {
	*prism.Stack
	ctx *Context
	btn *prism.Button[*ui.ImageButtonContent]
}

func NewToolButton(ctx *Context, name string) *ToolButton {
	tb := &ToolButton{ctx: ctx}
	tb.Stack = prism.NewVStack()
	// TODO: check for errors (affect others)
	dat, _ := FS.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(ctx.Canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.Stack)
	return tb
}

func (tb *ToolButton) SetStyle(name string) {
	_ = tb.btn.DetachFrom(tb.Stack)
	dat, _ := FS.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(tb.ctx.Canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.Stack)
}

func (tb *ToolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
