package app

import (
	"image"

	appui "github.com/gchumillas/prism/internal/app/ui"
	"github.com/gchumillas/prism/internal/platform"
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
	*appui.Env
	display  Renderer
	fontSize float64
	vs       *prism.Stack
	ts       *appui.Modal[*appui.ToolSelectorContent]
}

func NewApp(trackpad *platform.Trackpad, display Renderer, canvas *image.RGBA, fontSize float64) *App {
	a := &App{display: display, fontSize: fontSize}
	a.Env = &appui.Env{Trackpad: trackpad, Canvas: canvas}
	th := trackpad.NewTapHandlers()

	a.vs = prism.NewVStack()
	a.vs.PaddingX = 100
	a.vs.PaddingY = 50

	btn := a.NewToolButton("icons/pencil.png")
	_ = btn.AttachTo(a.vs)
	th.AddHandler(btn, func() {
		a.ts.Open()
		_ = a.Refresh()
	})

	a.ts = a.NewToolSelectorDialog(func(tsc *appui.ToolSelectorContent) {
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
	return a.display.Refresh(dirtyRegs)
}
