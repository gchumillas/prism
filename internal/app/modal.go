package app

import (
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type ModalContent interface {
	Mount()
	Unmount()
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
}

type Modal[T ModalContent] struct {
	app        *App
	backdrop   *prism.Stack
	panel      *prism.Stack
	content    T
	backdropId int
	contentPos image.Point
}

func NewModal[T ModalContent](a *App, content T) *Modal[T] {
	return &Modal[T]{
		app:      a,
		backdrop: prism.NewVStack(),
		panel:    prism.NewVStack(),
		content:  content,
	}
}

func (m *Modal[T]) Content() T {
	return m.content
}

func (m *Modal[T]) Open() {
	b := m.app.Canvas.Bounds()
	backdropBtn := prism.NewButton(ui.NewRectangle(m.app.Canvas, b.Dx(), b.Dy(), ui.WithFillColor(Transparent)))
	m.backdropId = m.app.Touch.AddTapHandler(backdropBtn, func() {})
	_ = backdropBtn.AttachTo(m.backdrop)

	m.content.Mount()

	size := m.content.Size()
	m.contentPos = image.Pt((b.Dx()-size.X)/2, (b.Dy()-size.Y)/2)
	m.panel.Add(ui.NewRectangle(m.app.Canvas, size.X, size.Y, ui.WithFillColor(White), ui.WithStrokeColor(Black)))
}

func (m *Modal[T]) Close() {
	m.backdrop.Clear()
	_ = m.app.Touch.RemoveTapHandler(m.backdropId)
	m.panel.Clear()
	m.content.Unmount()
}

func (m *Modal[T]) Render() []image.Rectangle {
	x, y := m.contentPos.X, m.contentPos.Y
	m.backdrop.Render(0, 0)
	dirtyRegs := m.panel.Render(x, y)
	dirtyRegs = append(dirtyRegs, m.content.Render(x, y)...)
	return prism.CombineRegions(dirtyRegs)
}
