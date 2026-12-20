package ui

import (
	"image"
	"image/color"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
)

type ModalContent interface {
	AttachToCanvas(parent *layout.Canvas, x, y int) (detach func() bool, _ error)
	Size() image.Point
}

type Modal[T ModalContent] struct {
	env     Env
	th      *platform.TapHandlers
	window  *layout.Canvas
	content T
}

func NewModal[T ModalContent](e Env, content T) *Modal[T] {
	m := &Modal[T]{
		env:     e,
		th:      e.Touch().NewTapHandlers(),
		window:  layout.NewCanvas(),
		content: content,
	}
	return m
}

func (m *Modal[T]) Content() T {
	return m.content
}

func (m *Modal[T]) AttachToCanvas(c *layout.Canvas) (detach func() bool, _ error) {
	i := m.env.Image()
	ib := i.Bounds()
	ws, cs := ib.Size(), m.content.Size()
	pos := ws.Sub(cs).Div(2)

	detachWindow, err := m.window.AttachToCanvas(c, 0, 0)
	if err != nil {
		return nil, err
	}

	backgropBtn := newTransparentBtn(ib.Dx(), ib.Dy())
	detachBackdrop, _ := backgropBtn.AttachToCanvas(m.window, 0, 0)
	m.th.AddHandler(backgropBtn, func() {})

	panelBg := ui.NewRectangle(i, cs.X, cs.Y)
	panelBg.FillColor = color.White
	panelBg.StrokeColor = color.Black
	removePanel := m.window.Add(panelBg, pos.X, pos.Y)

	removeContent, _ := m.content.AttachToCanvas(m.window, pos.X, pos.Y)

	return func() bool {
		m.th.Clear()
		removeContent()
		removePanel()
		detachBackdrop()
		return detachWindow()
	}, nil
}

type transparentContent struct{ w, h int }

func (tb *transparentContent) Damage(x, y int) []image.Rectangle { return nil }
func (tb *transparentContent) Render(x, y int)                   {}
func (tb *transparentContent) Size() image.Point                 { return image.Pt(tb.w, tb.h) }
func (tb *transparentContent) Footprint() []uint64               { return []uint64{uint64(tb.w), uint64(tb.h)} }

func newTransparentBtn(w, h int) *layout.Button[*transparentContent] {
	return layout.NewButton(&transparentContent{w: w, h: h})
}
