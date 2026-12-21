package ui

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/layout"
)

type ModalContent interface {
	AttachToCanvas(parent *layout.Canvas, x, y int) (detach func() bool)
	Size() image.Point
}

type Modal[T ModalContent] struct {
	img     draw.Image
	th      *platform.TapHandlers
	window  *layout.Canvas
	content T
	Close   func()
}

func NewModal[T ModalContent](e Env, content T) *Modal[T] {
	m := &Modal[T]{
		img:     e.Image(),
		th:      e.Touch().NewTapHandlers(),
		window:  layout.NewCanvas(),
		content: content,
	}
	return m
}

func (m *Modal[T]) Content() T {
	return m.content
}

func (m *Modal[T]) Open(c *layout.Canvas) {
	ib := m.img.Bounds()
	ws, cs := ib.Size(), m.content.Size()
	pos := ws.Sub(cs).Div(2)

	detachWindow := m.window.AttachToCanvas(c, 0, 0)

	backgropBtn := newTransparentBtn(ib.Dx(), ib.Dy())
	detachBackdrop := backgropBtn.AttachToCanvas(m.window, 0, 0)
	m.th.AddHandler(backgropBtn, func() {})

	panelBg := NewRectangle(m.img, cs.X, cs.Y)
	panelBg.FillColor = color.White
	panelBg.StrokeColor = color.Black
	removePanel := m.window.Add(panelBg, pos.X, pos.Y)

	removeContent := m.content.AttachToCanvas(m.window, pos.X, pos.Y)

	m.Close = func() {
		m.th.Clear()
		removeContent()
		removePanel()
		detachBackdrop()
		detachWindow()
	}
}

type transparentContent struct{ w, h int }

func (tb *transparentContent) Dirty(x, y int) []image.Rectangle { return nil }
func (tb *transparentContent) Render(x, y int)                  {}
func (tb *transparentContent) Size() image.Point                { return image.Pt(tb.w, tb.h) }
func (tb *transparentContent) Footprint() []uint64              { return []uint64{uint64(tb.w), uint64(tb.h)} }

func newTransparentBtn(w, h int) *layout.Button[*transparentContent] {
	return layout.NewButton(&transparentContent{w: w, h: h})
}
