package app

import (
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type modalContent interface {
	mount()
	unmount()
	render(x, y int) (dirtyRegs []image.Rectangle)
	size() image.Point
}

type modal[T modalContent] struct {
	app        *App
	backdrop   *prism.Stack
	panel      *prism.Stack
	content    T
	backdropId int
	contentPos image.Point
}

func newModal[T modalContent](a *App, content T) *modal[T] {
	return &modal[T]{
		app:      a,
		backdrop: prism.NewVStack(),
		panel:    prism.NewVStack(),
		content:  content,
	}
}

func (m *modal[T]) open() {
	b := m.app.canvas.Bounds()
	backdropBtn := prism.NewButton(ui.NewRectangle(m.app.canvas, b.Dx(), b.Dy(), ui.WithFillColor(transparent)))
	m.backdropId = m.app.touch.AddTapHandler(backdropBtn, func() {})
	_ = backdropBtn.AttachTo(m.backdrop)

	m.content.mount()

	size := m.content.size()
	m.contentPos = image.Pt((b.Dx()-size.X)/2, (b.Dy()-size.Y)/2)
	m.panel.Add(ui.NewRectangle(m.app.canvas, size.X, size.Y, ui.WithFillColor(white), ui.WithStrokeColor(black)))
}

func (m *modal[T]) close() {
	m.backdrop.Clear()
	_ = m.app.touch.RemoveTapHandler(m.backdropId)
	m.panel.Clear()
	m.content.unmount()
}

func (m *modal[T]) render() []image.Rectangle {
	x, y := m.contentPos.X, m.contentPos.Y
	m.backdrop.Render(0, 0)
	dirtyRegs := m.panel.Render(x, y)
	dirtyRegs = append(dirtyRegs, m.content.render(x, y)...)
	return prism.CombineRegions(dirtyRegs)
}
