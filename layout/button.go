package layout

import (
	"fmt"
	"image"
)

type buttonWrapper[T Widget] struct {
	*Button[T]
}

func (cb *buttonWrapper[T]) Render(x, y int) []image.Rectangle {
	dirtyRegs := cb.content.Render(x, y)
	pos := image.Pt(x, y)
	cb.bounds = image.Rectangle{Min: pos, Max: pos.Add(cb.Size())}
	return dirtyRegs
}

func (cb *buttonWrapper[T]) Size() image.Point {
	return cb.content.Size()
}

func (cb *buttonWrapper[T]) Footprint() []uint64 {
	return cb.content.Footprint()
}

type Button[T Widget] struct {
	wrapper   Widget
	wrapperId int
	content   T
	bounds    image.Rectangle
}

func NewButton[T Widget](w T) *Button[T] {
	return &Button[T]{content: w}
}

func (b *Button[T]) Contains(x, y int) bool {
	return image.Pt(x, y).In(b.bounds)
}

func (b *Button[T]) Content() T {
	return b.content
}

func (b *Button[T]) attachToStack(parent *Stack) error {
	if b.wrapper != nil {
		return fmt.Errorf("button: %w", ErrAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.Add(b.wrapper)
	return nil
}

func (b *Button[T]) detachFromStack(parent *Stack) error {
	if parent.Remove(b.wrapperId) > 0 {
		parent.outdated = true
		b.wrapper = nil
		return nil
	}
	return ErrNotAttached
}

func (b *Button[T]) attachToCanvas(parent *Canvas, x, y int) error {
	if b.wrapper != nil {
		return fmt.Errorf("button: %w", ErrAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.Add(b.wrapper, x, y)
	return nil
}

func (b *Button[T]) detachFromCanvas(parent *Canvas) error {
	if parent.Remove(b.wrapperId) > 0 {
		// parent.outdated = true
		b.wrapper = nil
		return nil
	}
	return ErrNotAttached
}
