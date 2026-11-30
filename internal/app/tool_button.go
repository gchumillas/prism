package app

import (
	"bytes"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type toolButton struct {
	*prism.Stack
	app *App
	btn *prism.Button[*ui.ImageButtonContent]
}

func (a *App) newToolButton(name string) *toolButton {
	tb := &toolButton{app: a}
	tb.Stack = prism.NewVStack()
	// TODO: check for errors (affect others)
	dat, _ := FS.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(a.Canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.Stack)
	return tb
}

func (tb *toolButton) setStyle(name string) {
	_ = tb.btn.DetachFrom(tb.Stack)
	dat, _ := FS.ReadFile(name)
	tb.btn, _ = ui.LoadImageButtonFromPNG(tb.app.Canvas, bytes.NewReader(dat))
	_ = tb.btn.AttachTo(tb.Stack)
}

func (tb *toolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
