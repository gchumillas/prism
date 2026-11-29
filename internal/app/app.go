package app

import (
	"embed"
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

//go:embed icons/*.png
var FS embed.FS

const (
	Black       = uint32(0x000000_ff)
	White       = uint32(0xffffff_ff)
	Transparent = uint32(0x000000_00)
)

const (
	Pencil = iota
	FeltPen
	FountainPen
	Highlighter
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
	ts *Modal[*toolSelectorContent]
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

	btn := a.NewToolButton("icons/pencil.png")
	_ = btn.AttachTo(a.vs)
	a.Touch.AddTapHandler(btn, func() {
		a.ts.Open()
		_ = a.Refresh()
	})

	a.ts = a.newToolSelectorDialog(func(tsc *toolSelectorContent) {
		if tsc.curStyle != "" {
			btn.SetStyle(tsc.curStyle)
		}
		a.ts.Close()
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

	regs = a.ts.Render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.Screen.Refresh(dirtyRegs)
}
