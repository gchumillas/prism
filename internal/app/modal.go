package app

import (
	"image"

	"github.com/gchumillas/prism"
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
)

type modalContent interface {
	mount()
	unmount()
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
}

type modal[T modalContent] struct {
	a          *App
	th         *platform.TapHandlers
	backdrop   *prism.Stack
	panel      *prism.Stack
	content    T
	contentPos image.Point
}

func newModal[T modalContent](a *App, content T) *modal[T] {
	return &modal[T]{
		a:        a,
		th:       a.touch.NewTapHandlers(),
		backdrop: prism.NewVStack(),
		panel:    prism.NewVStack(),
		content:  content,
	}
}

func (m *modal[T]) open() {
	b := m.a.canvas.Bounds()
	backdropBtn := prism.NewButton(ui.NewRectangle(m.a.canvas, b.Dx(), b.Dy(), ui.WithFillColor(transparent)))
	m.th.AddHandler(backdropBtn, func() {})
	_ = backdropBtn.AttachTo(m.backdrop)

	m.content.mount()

	size := m.content.Size()
	m.contentPos = image.Pt((b.Dx()-size.X)/2, (b.Dy()-size.Y)/2)
	m.panel.Add(ui.NewRectangle(m.a.canvas, size.X, size.Y, ui.WithFillColor(white), ui.WithStrokeColor(black)))
}

func (m *modal[T]) close() {
	m.backdrop.Clear()
	m.th.Clear()
	m.panel.Clear()
	m.content.unmount()
}

func (m *modal[T]) render() []image.Rectangle {
	x, y := m.contentPos.X, m.contentPos.Y
	m.backdrop.Render(0, 0)
	dirtyRegs := m.panel.Render(x, y)
	dirtyRegs = append(dirtyRegs, m.content.Render(x, y)...)
	return prism.CombineRegions(dirtyRegs)
}
