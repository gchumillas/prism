package app

import (
	"image/color"
	"image/draw"

	appui "github.com/gchumillas/prism/internal/app/ui"
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
)

type App struct {
	display  *platform.Display
	touch    *platform.Touch
	fontSize float64
	toolbar  *layout.Stack
	curPen   *appui.ToolButton
	canvas   *layout.Canvas

	// modal
	backdropBtn       *layout.Button[*ui.Rectangle]
	backdropBtnDetach func() error
	panelBg           *ui.Rectangle
	panelBgRemove     func() error
	content           *appui.ToolSelectorDialog
	contentDetach     func() error
}

func NewApp(touch *platform.Touch, display *platform.Display, fontSize float64) *App {
	a := &App{touch: touch, display: display, fontSize: fontSize, canvas: layout.NewCanvas()}
	th := touch.NewTapHandlers()

	a.toolbar = layout.NewVStack()
	a.curPen = appui.NewToolButton(a, "icons/pencil.png")
	_ = a.curPen.AttachToStack(a.toolbar)
	_, _ = a.canvas.Attach(a.toolbar, 50, 100)
	th.AddHandler(a.curPen, func() {
		a.backdropBtnDetach, _ = a.canvas.Attach(a.backdropBtn, 0, 0)

		cs := a.content.Size()
		i := a.Image()
		is := i.Bounds().Size()
		cp := is.Sub(cs).Div(2)
		a.panelBgRemove = a.canvas.Add(a.panelBg, cp.X, cp.Y)
		a.contentDetach, _ = a.content.AttachToCanvas(a.canvas, cp.X, cp.Y)

		_ = a.Refresh()
	})

	i := a.Image()
	is := i.Bounds().Size()
	a.backdropBtn = layout.NewButton(ui.NewRectangle(i, is.X, is.Y))
	backdropId := th.AddHandler(a.backdropBtn, func() {})
	a.content = appui.NewToolSelectorDialog(a, func() {
		_ = a.contentDetach()
		_ = a.panelBgRemove()
		_ = a.backdropBtnDetach()
		_ = th.RemoveHandler(backdropId)
		_ = a.Refresh()
	})
	cs := a.content.Size()
	a.panelBg = ui.NewRectangle(a.Image(), cs.X, cs.Y)
	a.panelBg.FillColor = color.White
	a.panelBg.StrokeColor = color.Black

	return a
}

func (a *App) Image() draw.Image      { return a.display.Image() }
func (a *App) Touch() *platform.Touch { return a.touch }

func (a *App) PenStyle() string         { return a.curPen.Style() }
func (a *App) SetPenStyle(style string) { _ = a.curPen.LoadStyle(style) }

func (a *App) clearPage() {
	i := a.display.Image()
	fillSlice(i.Pix, 0xff)
}

func (a *App) Refresh() error {
	a.clearPage()
	regs, _ := a.canvas.Render()
	dirtyRegs := layout.CombineRegions(regs)
	return a.display.Refresh(dirtyRegs)
}
