package app

import (
	"embed"
	"image"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
)

//go:embed icons/*.png
var fs embed.FS

const (
	black       = uint32(0x000000_ff)
	white       = uint32(0xffffff_ff)
	transparent = uint32(0x000000_00)
)

type App struct {
	display  *platform.Display
	touch    *platform.Touch
	canvas   *image.RGBA
	fontSize float64
	vs       *prism.Stack
	ts       *modal[*toolSelectorDialog]
}

func NewApp(touch *platform.Touch, display *platform.Display, canvas *image.RGBA, fontSize float64) *App {
	a := &App{touch: touch, canvas: canvas, display: display, fontSize: fontSize}
	th := touch.NewTapHandlers()

	a.vs = prism.NewVStack()
	a.vs.PaddingX = 100
	a.vs.PaddingY = 50

	btn := a.newToolButton("icons/pencil.png")
	_ = btn.attachTo(a.vs)
	th.AddHandler(btn, func() {
		a.ts.open()
		_ = a.Refresh()
	})

	a.ts = a.newToolSelectorDialog(func(tsc *toolSelectorDialog) {
		if tsc.CurStyle != "" {
			btn.setStyle(tsc.CurStyle)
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
	return a.display.Refresh(dirtyRegs)
}
