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
	black       = uint32(0x000000_ff)
	white       = uint32(0xffffff_ff)
	transparent = uint32(0x000000_00)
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
	touch    TapDispatcher
	screen   Renderer
	canvas   *image.RGBA
	fontSize float64

	vs *prism.Stack
	ts *modal[*toolSelectorContent]
}

func NewApp(trackpad TapDispatcher, screen Renderer, canvas *image.RGBA, fontSize float64) *App {
	a := &App{
		touch:    trackpad,
		screen:   screen,
		canvas:   canvas,
		fontSize: fontSize,
	}

	a.vs = prism.NewVStack()
	a.vs.PaddingX = 100
	a.vs.PaddingY = 50

	btn := a.newToolButton("icons/pencil.png")
	_ = btn.AttachTo(a.vs)
	a.touch.AddTapHandler(btn, func() {
		a.ts.open()
		_ = a.Refresh()
	})

	a.ts = a.newToolSelectorDialog(func(tsc *toolSelectorContent) {
		if tsc.curStyle != "" {
			btn.setStyle(tsc.curStyle)
		}
		a.ts.close()
		_ = a.Refresh()
	})

	return a
}

func (a *App) Refresh() error {
	// clear the canvas
	b := a.canvas.Bounds()
	bg := ui.NewRectangle(a.canvas, b.Dx(), b.Dy(), ui.WithFillColor(white))
	bg.Render(0, 0)

	var dirtyRegs []image.Rectangle
	regs := a.vs.Render(50, 100)
	dirtyRegs = append(dirtyRegs, regs...)

	regs = a.ts.render()
	dirtyRegs = append(dirtyRegs, regs...)

	dirtyRegs = prism.CombineRegions(dirtyRegs)
	return a.screen.Refresh(dirtyRegs)
}
