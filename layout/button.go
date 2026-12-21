package layout

import (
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

func (bw *buttonWrapper[T]) Dirty(x, y int) []image.Rectangle {
	dirtyRegs := bw.content.Dirty(x, y)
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

// Button transforms any widget into a clickable surface.
//
// Note that a button is not a [Widget] since it does not implement [Widget.Footprint](). For this reason, to add a
// button to another stack or canvas, we must use [Button.AttachToStack]() or [Button.AttachToCanvas]() respectively.
// Additionally, a button can only be added to a single parent:
//
//	b.AttachToStack(s1)
//	b.AttachToStack(s2) // panic!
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
	if b.order > -1 && image.Pt(x, y).In(b.bounds) {
		return b.order, true
	}
	return -1, false
}

func (b *Button[T]) Content() T {
	return b.content
}

func (b *Button[T]) AttachToStack(parent *Stack) (detach func() bool) {
	if b.wrapper != nil {
		panic(ErrAlreadyAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.add(b.wrapper)
	return func() bool {
		if parent.remove(b.wrapperId) > 0 {
			parent.outdated = true
			b.wrapper = nil
			b.order = -1
			return true
		}
		return false
	}
}

func (b *Button[T]) AttachToCanvas(parent *Canvas, x, y int) (detach func() bool) {
	if b.wrapper != nil {
		panic(ErrAlreadyAttached)
	}
	b.wrapper = &buttonWrapper[T]{Button: b}
	b.wrapperId = parent.add(b.wrapper, x, y)

	return func() bool {
		if parent.remove(b.wrapperId) > 0 {
			parent.outdated = true
			b.wrapper = nil
			b.order = -1
			return true
		}
		return false
	}
}
