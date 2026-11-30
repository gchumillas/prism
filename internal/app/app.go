package app

import (
	"image"

	"github.com/gchumillas/prism/internal/core"
	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

const (
	black       = uint32(0x000000_ff)
	white       = uint32(0xffffff_ff)
	transparent = uint32(0x000000_00)
)

type Renderer interface {
	Refresh([]image.Rectangle) error
}

type App struct {
	core.Context
	screen   Renderer
	fontSize float64
	vs       *prism.Stack
	ts       *ui.Modal[*ui.ToolSelectorContent]
}

func NewApp(trackpad core.TapDispatcher, screen Renderer, canvas *image.RGBA, fontSize float64) *App {
	a := &App{screen: screen, fontSize: fontSize}
	a.Context = core.Context{Touch: trackpad, Canvas: canvas}

	a.vs = prism.NewVStack()
	a.vs.PaddingX = 100
	a.vs.PaddingY = 50

	btn := ui.NewToolButton(&a.Context, "icons/pencil.png")
	_ = btn.AttachTo(a.vs)
	a.Touch.AddTapHandler(btn, func() {
		a.ts.Open()
		_ = a.Refresh()
	})

	a.ts = ui.NewToolSelectorDialog(&a.Context, func(tsc *ui.ToolSelectorContent) {
		if tsc.CurStyle != "" {
			btn.SetStyle(tsc.CurStyle)
		}
		a.ts.Close()
		_ = a.Refresh()
	})

	return a
}

func (a *App) Refresh() error {
	// clear the canvas
	b := a.Canvas.Bounds()
	bg := ui.NewRectangle(a.Canvas, b.Dx(), b.Dy(), ui.WithFillColor(white))
	bg.Render(0, 0)

	var dirtyRegs []image.Rectangle
	regs := a.vs.Render(50, 100)
	dirtyRegs = append(dirtyRegs, regs...)

	regs = a.ts.Render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.screen.Refresh(dirtyRegs)
}
