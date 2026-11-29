package app

import (
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

const (
	Black       = uint32(0x000000_ff)
	White       = uint32(0xffffff_ff)
	Transparent = uint32(0x000000_00)
)

type Renderer interface {
	Refresh([]image.Rectangle) error
}

type Tappable interface {
	Contains(x, y int) bool
}

type TapDispatcher interface {
	AddTapHandler(btn Tappable, action func()) (id int)
	RemoveTapHandler(id int) error
	Listen()
}

type App struct {
	Touch    TapDispatcher
	Screen   Renderer
	Canvas   *image.RGBA
	FontSize float64

	vs *prism.Stack
	ad *Modal[*AlertDialog]
}

func NewApp(trackpad TapDispatcher, screen Renderer, canvas *image.RGBA, fontSize float64) *App {
	a := &App{
		Touch:    trackpad,
		Screen:   screen,
		Canvas:   canvas,
		FontSize: fontSize,
	}

	a.vs = prism.NewVStack()
	a.vs.PaddingX = 100
	a.vs.PaddingY = 50
	btn := ui.NewLabelButton(canvas, "Click me!", a.FontSize)
	_ = btn.AttachTo(a.vs)

	a.ad = a.NewAlertDialog("Hi there!", func() {
		a.ad.Close()
		_ = a.Refresh()
	})

	a.Touch.AddTapHandler(btn, func() {
		a.ad.Open()
		_ = a.Refresh()
	})

	return a
}

func (a *App) Refresh() error {
	// clear the canvas
	b := a.Canvas.Bounds()
	bg := ui.NewRectangle(a.Canvas, b.Dx(), b.Dy(), ui.WithFillColor(White))
	bg.Render(0, 0)

	var dirtyRegs []image.Rectangle
	regs := a.vs.Render(50, 100)
	dirtyRegs = append(dirtyRegs, regs...)

	regs = a.ad.Render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.Screen.Refresh(dirtyRegs)
}
