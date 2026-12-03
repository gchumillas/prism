package app

import (
	"image"
	"image/color"

	"github.com/gchumillas/prism"
	appui "github.com/gchumillas/prism/internal/app/ui"
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
)

type App struct {
	display  *platform.Display
	touch    *platform.Touch
	canvas   *image.RGBA
	fontSize float64
	vs       *prism.Stack
	ts       *appui.Modal[*appui.ToolSelectorDialog]
}

func NewApp(touch *platform.Touch, display *platform.Display, canvas *image.RGBA, fontSize float64) *App {
	a := &App{touch: touch, canvas: canvas, display: display, fontSize: fontSize}
	th := touch.NewTapHandlers()

	a.vs = prism.NewVStack()
	a.vs.PaddingX = 100
	a.vs.PaddingY = 50

	btn := appui.NewToolButton(a, "icons/pencil.png")
	_ = btn.AttachTo(a.vs)
	th.AddHandler(btn, func() {
		a.ts.Open()
		_ = a.Refresh()
	})

	a.ts = appui.NewToolSelectorDialog(a, func(tsd *appui.ToolSelectorDialog) {
		if tsd.CurStyle != "" {
			btn.SetStyle(tsd.CurStyle)
		}
		a.ts.Close()
		_ = a.Refresh()
	})

	return a
}

func (a *App) Canvas() *image.RGBA    { return a.canvas }
func (a *App) Touch() *platform.Touch { return a.touch }

func (a *App) Refresh() error {
	// clear the canvas
	b := a.canvas.Bounds()
	bg := ui.NewRectangle(a.canvas, b.Dx(), b.Dy())
	bg.FillColor = color.White
	bg.Render(0, 0)

	var dirtyRegs []image.Rectangle
	regs := a.vs.Render(50, 100)
	dirtyRegs = append(dirtyRegs, regs...)

	regs = a.ts.Render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.display.Refresh(dirtyRegs)
}
