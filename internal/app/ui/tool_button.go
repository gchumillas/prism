package ui

import (
	"bytes"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/ui"
)

type toolButton struct {
	env     Env
	wrapper *prism.Stack
	btn     *prism.Button[*ui.ImageButtonContent]
}

func NewToolButton(e Env, name string) *toolButton {
	tb := &toolButton{env: e}
	tb.wrapper = prism.NewVStack()
	// TODO: check for errors (affect others)
	dat, _ := fs.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(e.Canvas(), bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.wrapper)
	return tb
}

func (tb *toolButton) SetStyle(name string) {
	_ = tb.btn.DetachFrom(tb.wrapper)
	dat, _ := fs.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(tb.env.Canvas(), bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.wrapper)
}

func (tb *toolButton) AttachTo(parent *prism.Stack) error {
	return tb.wrapper.AttachTo(parent)
}

func (tb *toolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
