package app

import (
	"bytes"

	prism "github.com/gchumillas/prism/ui"
)

type toolButton struct {
	*prism.Stack
	app *App
	btn *prism.Button[*prism.Image]
}

func (a *App) newToolButton(name string) *toolButton {
	tb := &toolButton{app: a}
	tb.Stack = prism.NewVStack()
	dat, _ := FS.ReadFile(name)
	img, _ := prism.LoadImageFromPNG(a.canvas, bytes.NewReader(dat))
	tb.btn = prism.NewButton(img)
	_ = tb.btn.AttachTo(tb.Stack)
	return tb
}

func (tb *toolButton) setStyle(name string) {
	_ = tb.btn.DetachFrom(tb.Stack)
	dat, _ := FS.ReadFile(name)
	img, _ := prism.LoadImageFromPNG(tb.app.canvas, bytes.NewReader(dat))
	tb.btn = prism.NewButton(img)
	_ = tb.btn.AttachTo(tb.Stack)
}

func (tb *toolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
