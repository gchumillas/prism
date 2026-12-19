package layout

import (
	"fmt"
	"image"
)

type buttonWrapper[T Widget] struct {
	*Button[T]
}

func (bw *buttonWrapper[T]) Render(x, y int) {
	pos := image.Pt(x, y)
	bw.bounds = image.Rectangle{Min: pos, Max: pos.Add(bw.Size())}
	bw.content.Render(x, y)
}

func (bw *buttonWrapper[T]) Damage(x, y int) []image.Rectangle {
	dirtyRegs := bw.content.Damage(x, y)
	return dirtyRegs
}

func (bw *buttonWrapper[T]) Size() image.Point {
	return bw.content.Size()
}

func (bw *buttonWrapper[T]) Footprint() []uint64 {
	return bw.content.Footprint()
}

func (bw *buttonWrapper[T]) place(x, y, order int) {
	pos := image.Pt(x, y)
	bw.bounds = image.Rectangle{Min: pos, Max: pos.Add(bw.Size())}
	bw.order = order
}

type Button[T Widget] struct {
	wrapper   Widget
	wrapperId int
	content   T
	bounds    image.Rectangle
	order     int
}

func NewButton[T Widget](w T) *Button[T] {
	return &Button[T]{content: w}
}

func (b *Button[T]) Contains(x, y int) (order int, ok bool) {
	if image.Pt(x, y).In(b.bounds) {
		return b.order, true
	}
	return -1, false
}

func (b *Button[T]) Content() T {
	return b.content
}

func (b *Button[T]) AttachToStack(parent *Stack) (detach func() bool, _ error) {
	if b.wrapper != nil {
		return nil, fmt.Errorf("button: %w", ErrAlreadyAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.add(b.wrapper)
	return func() bool {
		if parent.remove(b.wrapperId) > 0 {
			parent.outdated = true
			b.wrapper = nil
			return true
		}
		return false
	}, nil
}

func (b *Button[T]) AttachToCanvas(parent *Canvas, x, y int) (detach func() bool, _ error) {
	if b.wrapper != nil {
		return nil, fmt.Errorf("button: %w", ErrAlreadyAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.add(b.wrapper, x, y)

	return func() bool {
		if parent.remove(b.wrapperId) > 0 {
			parent.outdated = true
			b.wrapper = nil
			return true
		}
		return false
	}, nil
}
