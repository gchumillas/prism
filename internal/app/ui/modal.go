package ui

import (
	"image"
	"image/color"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
)

type ModalContent interface {
	mount()
	unmount()
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
}

type Modal[T ModalContent] struct {
	env        Env
	handlers   *platform.TapHandlers
	backdrop   *layout.Stack
	panel      *layout.Stack
	content    T
	contentPos image.Point
}

func NewModal[T ModalContent](e Env, content T) *Modal[T] {
	return &Modal[T]{
		env:      e,
		handlers: e.Touch().NewTapHandlers(),
		backdrop: layout.NewVStack(),
		panel:    layout.NewVStack(),
		content:  content,
	}
}

func (m *Modal[T]) Open() {
	canvas := m.env.Image()
	b := canvas.Bounds()
	backdropBtn := layout.NewButton(ui.NewRectangle(canvas, b.Dx(), b.Dy()))
	m.handlers.AddHandler(backdropBtn, func() {})
	_ = backdropBtn.AttachTo(m.backdrop)

	m.content.mount()

	size := m.content.Size()
	m.contentPos = image.Pt((b.Dx()-size.X)/2, (b.Dy()-size.Y)/2)
	panelBg := ui.NewRectangle(canvas, size.X, size.Y)
	panelBg.FillColor = color.White
	panelBg.StrokeColor = color.Black
	m.panel.Add(panelBg)
}

func (m *Modal[T]) Close() {
	m.backdrop.Clear()
	m.handlers.Clear()
	m.panel.Clear()
	m.content.unmount()
}

func (m *Modal[T]) Render() []image.Rectangle {
	x, y := m.contentPos.X, m.contentPos.Y
	m.backdrop.Render(0, 0)
	dirtyRegs := m.panel.Render(x, y)
	dirtyRegs = append(dirtyRegs, m.content.Render(x, y)...)
	return layout.CombineRegions(dirtyRegs)
}
