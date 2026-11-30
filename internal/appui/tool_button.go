package appui

import (
	"bytes"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type ToolButton struct {
	*prism.Stack
	env *Env
	btn *prism.Button[*ui.ImageButtonContent]
}

func NewToolButton(env *Env, name string) *ToolButton {
	tb := &ToolButton{env: env}
	tb.Stack = prism.NewVStack()
	// TODO: check for errors (affect others)
	dat, _ := FS.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(env.Canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.Stack)
	return tb
}

func (tb *ToolButton) SetStyle(name string) {
	_ = tb.btn.DetachFrom(tb.Stack)
	dat, _ := FS.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(tb.env.Canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.Stack)
}

func (tb *ToolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
