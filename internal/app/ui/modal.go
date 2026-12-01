package ui

import (
	"image"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type ModalContent interface {
	mount()
	unmount()
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
}

type Modal[T ModalContent] struct {
	env        *Env
	th         *platform.TapHandlers
	backdrop   *prism.Stack
	panel      *prism.Stack
	content    T
	contentPos image.Point
}

func NewModal[T ModalContent](env *Env, content T) *Modal[T] {
	return &Modal[T]{
		env:      env,
		th:       env.Trackpad.NewTapHandlers(),
		backdrop: prism.NewVStack(),
		panel:    prism.NewVStack(),
		content:  content,
	}
}

func (m *Modal[T]) Open() {
	b := m.env.Canvas.Bounds()
	backdropBtn := prism.NewButton(ui.NewRectangle(m.env.Canvas, b.Dx(), b.Dy(), ui.WithFillColor(transparent)))
	m.th.AddHandler(backdropBtn, func() {})
	_ = backdropBtn.AttachTo(m.backdrop)

	m.content.mount()

	size := m.content.Size()
	m.contentPos = image.Pt((b.Dx()-size.X)/2, (b.Dy()-size.Y)/2)
	m.panel.Add(ui.NewRectangle(m.env.Canvas, size.X, size.Y, ui.WithFillColor(white), ui.WithStrokeColor(black)))
}

func (m *Modal[T]) Close() {
	m.backdrop.Clear()
	m.th.Clear()
	m.panel.Clear()
	m.content.unmount()
}

func (m *Modal[T]) Render() []image.Rectangle {
	x, y := m.contentPos.X, m.contentPos.Y
	m.backdrop.Render(0, 0)
	dirtyRegs := m.panel.Render(x, y)
	dirtyRegs = append(dirtyRegs, m.content.Render(x, y)...)
	return prism.CombineRegions(dirtyRegs)
}
