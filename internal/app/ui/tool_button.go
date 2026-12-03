package ui

import (
	"bytes"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/ui"
)

type ToolButton struct {
	env     Env
	wrapper *prism.Stack
	btn     *prism.Button[*ui.ImageButtonContent]
}

func NewToolButton(e Env, name string) *ToolButton {
	tb := &ToolButton{env: e}
	tb.wrapper = prism.NewVStack()
	// TODO: check for errors (affect others)
	dat, _ := fs.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(e.Canvas(), bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.wrapper)
	return tb
}

func (tb *ToolButton) LoadStyle(name string) (err error) {
	_ = tb.btn.DetachFrom(tb.wrapper)
	var dat []byte
	if dat, err = fs.ReadFile(name); err != nil {
		return
	}
	if tb.btn, err = ui.LoadImageButtonFromPNG(tb.env.Canvas(), bytes.NewReader(dat)); err != nil {
		return
	}
	_ = tb.btn.AttachTo(tb.wrapper)
	return
}

func (tb *ToolButton) AttachTo(parent *prism.Stack) error {
	return tb.wrapper.AttachTo(parent)
}

func (tb *ToolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
