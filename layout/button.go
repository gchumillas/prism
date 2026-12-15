package layout

import (
	"fmt"
	"image"
)

type buttonWrapper[T Widget] struct {
	*Button[T]
}

func (bw *buttonWrapper[T]) Render(x, y int) []image.Rectangle {
	dirtyRegs := bw.content.Render(x, y)
	pos := image.Pt(x, y)
	bw.bounds = image.Rectangle{Min: pos, Max: pos.Add(bw.Size())}
	return dirtyRegs
}

func (bw *buttonWrapper[T]) DirtyRegions(x, y int) []image.Rectangle {
	dirtyRegs := bw.content.DirtyRegions(x, y)
	pos := image.Pt(x, y)
	bw.bounds = image.Rectangle{Min: pos, Max: pos.Add(bw.Size())}
	return dirtyRegs
}

func (bw *buttonWrapper[T]) Size() image.Point {
	return bw.content.Size()
}

func (bw *buttonWrapper[T]) Footprint() []uint64 {
	return bw.content.Footprint()
}

func (bw *buttonWrapper[T]) place(x, y int) {
	pos := image.Pt(x, y)
	bw.bounds = image.Rectangle{Min: pos, Max: pos.Add(bw.Size())}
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
		return fmt.Errorf("button: %w", ErrAlreadyAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.add(b.wrapper)
	return nil
}

func (b *Button[T]) detachFromStack(parent *Stack) error {
	if parent.remove(b.wrapperId) > 0 {
		parent.outdated = true
		b.wrapper = nil
		return nil
	}
	return ErrNotAttached
}

func (b *Button[T]) attachToCanvas(parent *Canvas, x, y int) error {
	if b.wrapper != nil {
		return fmt.Errorf("button: %w", ErrAlreadyAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.add(b.wrapper, x, y)
	return nil
}

func (b *Button[T]) detachFromCanvas(parent *Canvas) error {
	if parent.remove(b.wrapperId) > 0 {
		parent.outdated = true
		b.wrapper = nil
		return nil
	}
	return ErrNotAttached
}
