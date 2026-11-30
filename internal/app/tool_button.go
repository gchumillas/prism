package app

import (
	"bytes"

	prism "github.com/gchumillas/prism/ui"
)

type ToolButton struct {
	*prism.Stack
	app *App
	btn *prism.Button[*prism.Image]
}

func (a *App) NewToolButton(name string) *ToolButton {
	tb := &ToolButton{app: a}
	tb.Stack = prism.NewVStack()
	dat, _ := FS.ReadFile(name)
	img, _ := prism.LoadImageFromPNG(a.Canvas, bytes.NewReader(dat))
	tb.btn = prism.NewButton(img)
	_ = tb.btn.AttachTo(tb.Stack)
	return tb
}

func (tb *ToolButton) SetStyle(name string) {
	_ = tb.btn.DetachFrom(tb.Stack)
	dat, _ := FS.ReadFile(name)
	img, _ := prism.LoadImageFromPNG(tb.app.Canvas, bytes.NewReader(dat))
	tb.btn = prism.NewButton(img)
	_ = tb.btn.AttachTo(tb.Stack)
}

func (tb *ToolButton) Contains(x, y int) bool {
	return tb.btn.Contains(x, y)
}
