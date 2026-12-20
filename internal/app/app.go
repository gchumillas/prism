package app

import (
	"image"
	"image/draw"

	appui "github.com/gchumillas/prism/internal/app/ui"
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/layout"
)

type App struct {
	display    *platform.Display
	touch      *platform.Touch
	fontSize   float64
	toolbar    *layout.Stack
	curPen     *appui.ToolButton
	canvas     *layout.Canvas
	toolDialog *appui.Modal[*appui.ToolDialog]
}

func NewApp(touch *platform.Touch, display *platform.Display, fontSize float64) *App {
	a := &App{touch: touch, display: display, fontSize: fontSize, canvas: layout.NewCanvas()}
	th := touch.NewTapHandlers()

	a.toolbar = layout.NewVStack()
	a.curPen = appui.NewToolButton(a, "icons/pencil.png")
	_, _ = a.curPen.AttachToStack(a.toolbar)
	_, _ = a.toolbar.AttachToCanvas(a.canvas, 50, 100)

	a.toolDialog = appui.NewToolDialog(a)
	th.AddHandler(a.curPen, func() {
		detach, _ := a.toolDialog.AttachToCanvas(a.canvas)
		td := a.toolDialog.Content()
		var handleId int
		handleId = th.AddHandler(td.CloseBtn, func() {
			_ = th.RemoveHandler(handleId)
			a.SetPenStyle(td.Style)
			detach()
			_ = a.Refresh()
		})
		_ = a.Refresh()
	})

	return a
}

func (a *App) Image() draw.Image      { return a.display.Image() }
func (a *App) Touch() *platform.Touch { return a.touch }

func (a *App) PenStyle() string         { return a.curPen.Style() }
func (a *App) SetPenStyle(style string) { _ = a.curPen.LoadStyle(style) }

func (a *App) clearRegs(regs []image.Rectangle) {
	i := a.display.Image()
	for _, reg := range regs {
		reg = reg.Intersect(i.Rect)
		if reg.Empty() {
			continue
		}
		for y := reg.Min.Y; y < reg.Max.Y; y++ {
			x0 := i.PixOffset(reg.Min.X, y)
			x1 := i.PixOffset(reg.Max.X, y)
			fillSlice(i.Pix[x0:x1], 0xff)
		}
	}
}

func (a *App) Refresh() error {
	regs := layout.CombineRegions(a.canvas.Damage())
	a.clearRegs(regs)
	a.canvas.Render()
	return a.display.Refresh(regs)
}
