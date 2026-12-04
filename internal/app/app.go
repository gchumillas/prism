package app

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/gchumillas/prism"
	appui "github.com/gchumillas/prism/internal/app/ui"
	"github.com/gchumillas/prism/internal/platform"
)

type App struct {
	display  *platform.Display
	touch    *platform.Touch
	fontSize float64
	toolbar  *prism.Stack
	curPen   *appui.ToolButton
	tsd      *appui.Modal[*appui.ToolSelectorDialog]
	bg       *prism.Stack
}

func NewApp(touch *platform.Touch, display *platform.Display, fontSize float64) *App {
	a := &App{touch: touch, display: display, fontSize: fontSize}
	th := touch.NewTapHandlers()

	canvas := a.display.Canvas()
	a.bg = prism.NewVStack()
	a.bg.Add(newBackground(canvas))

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

func (a *App) Canvas() *image.RGBA    { return a.display.Canvas() }
func (a *App) Touch() *platform.Touch { return a.touch }

func (a *App) PenStyle() string         { return a.curPen.Style() }
func (a *App) SetPenStyle(style string) { _ = a.curPen.LoadStyle(style) }

func (a *App) clearPage() []image.Rectangle { return a.bg.Render(0, 0) }

func (a *App) Refresh() error {
	dirtyRegs := a.clearPage()

	regs := a.toolbar.Render(50, 100)
	dirtyRegs = append(dirtyRegs, regs...)

	regs = a.tsd.Render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.display.Refresh(dirtyRegs)
}

type background struct {
	canvas *image.RGBA
}

func newBackground(canvas *image.RGBA) *background {
	return &background{canvas: canvas}
}

func (bg *background) Render(x, y int) []image.Rectangle {
	b := bg.canvas.Bounds()
	draw.Draw(bg.canvas, bg.canvas.Bounds(), image.NewUniform(color.White), image.Pt(0, 0), draw.Over)
	return []image.Rectangle{b}
}

func (bg *background) Size() image.Point {
	return bg.canvas.Bounds().Size()
}

func (bg *background) Footprint() []uint64 {
	return nil
}
