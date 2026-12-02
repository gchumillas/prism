package app

import (
	"bytes"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/ui"
)

type toolButton struct {
	a       *App
	wrapper *prism.Stack
	btn     *prism.Button[*ui.ImageButtonContent]
}

func (a *App) newToolButton(name string) *toolButton {
	tb := &toolButton{a: a}
	tb.wrapper = prism.NewVStack()
	// TODO: check for errors (affect others)
	dat, _ := fs.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(a.canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.wrapper)
	return tb
}

func (tb *toolButton) setStyle(name string) {
	_ = tb.btn.DetachFrom(tb.wrapper)
	dat, _ := fs.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(tb.a.canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.wrapper)
}

func (tb *toolButton) attachTo(parent *prism.Stack) error {
	return tb.wrapper.AttachTo(parent)
}

func (tb *toolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
