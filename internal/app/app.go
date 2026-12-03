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
	toolbar  *prism.Stack
	curPen   *appui.ToolButton
	tsd      *appui.Modal[*appui.ToolSelectorDialog]
}

func NewApp(touch *platform.Touch, display *platform.Display, canvas *image.RGBA, fontSize float64) *App {
	a := &App{touch: touch, canvas: canvas, display: display, fontSize: fontSize}
	th := touch.NewTapHandlers()

	a.toolbar = prism.NewVStack()
	a.curPen = appui.NewToolButton(a, "icons/pencil.png")
	_ = a.curPen.AttachTo(a.toolbar)
	th.AddHandler(a.curPen, func() {
		a.tsd.Open()
		_ = a.Refresh()
	})

	a.tsd = appui.NewToolSelectorDialog(a, func() {
		a.tsd.Close()
		_ = a.Refresh()
	})

	return a
}

func (a *App) Canvas() *image.RGBA    { return a.canvas }
func (a *App) Touch() *platform.Touch { return a.touch }

func (a *App) PenStyle() string         { return a.curPen.Style() }
func (a *App) SetPenStyle(style string) { _ = a.curPen.LoadStyle(style) }

func (a *App) Refresh() error {
	// clear the canvas
	b := a.canvas.Bounds()
	bg := ui.NewRectangle(a.canvas, b.Dx(), b.Dy())
	bg.FillColor = color.White
	bg.Render(0, 0)

	var dirtyRegs []image.Rectangle
	regs := a.toolbar.Render(50, 100)
	dirtyRegs = append(dirtyRegs, regs...)

	regs = a.tsd.Render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.display.Refresh(dirtyRegs)
}
