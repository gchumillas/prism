package layout

import (
	"fmt"
	"image"
	"slices"
)

type direction int

const (
	horizontal direction = iota
	vertical
)

// Stack places widgets horizontally or vertically.
//
// Note that a stack is not a [Widget] since it does not implement [Widget.Footprint](). For this reason,
// to add a stack to another stack or canvas, we must use [Stack.AttachToStack]() and [Stack.AttachToCanvas]()
// respectively. Additionally, a stack can only be added to a single parent:
//
//	s.AttachToStack(stack1)
//	s.AttachToStack(stack2)  // panic!
type Stack struct {
	typ             direction
	Padding         image.Point
	Gap             int
	children        []entry
	prevChildStates []childState
	outdated        bool
	attached        bool
}

func newStack(typ direction) *Stack {
	return &Stack{typ: typ}
}

func (s *Stack) Add(w Widget) (remove func() bool) {
	widgetId := s.add(w)
	return func() bool {
		return s.remove(widgetId)
	}
}

func (s *Stack) add(w Widget) (widgetId int) {
	widgetId = nextId()
	s.children = append(s.children, entry{sizer: w, id: widgetId})
	return widgetId
}

func (s *Stack) remove(widgetId int) bool {
	oldLen := len(s.children)
	s.children = slices.DeleteFunc(s.children, func(x entry) bool {
		return x.id == widgetId
	})
	return oldLen-len(s.children) > 0
}

func (s *Stack) diff(ctx *diffContext, x, y int, commit bool) ([]image.Rectangle, image.Point) {
	switch s.typ {
	case horizontal:
		return s.horizontalDiff(ctx, x, y, true)
	case vertical:
		return s.verticalDiff(ctx, x, y, true)
	default:
		panic("unknown direction")
	}
}

func (s *Stack) Render(x, y int) {
	if s.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: s.prevChildStates}
	s.diff(ctx, x, y, true)

	// clear discarded children
	clear(ctx.childStates[ctx.index:])
	ctx.childStates = ctx.childStates[:ctx.index]
	s.prevChildStates = ctx.childStates
}

func (s *Stack) Dirty(x, y int) []image.Rectangle {
	if s.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: slices.Clone(s.prevChildStates)}
	dirtyRegs, _ := s.diff(ctx, x, y, false)

	// discarded regions must be refreshed
	for _, child := range ctx.childStates[ctx.index:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	return CombineRegions(dirtyRegs)
}

func (s *Stack) Size() image.Point {
	switch s.typ {
	case horizontal:
		return s.horizontalSize()
	case vertical:
		return s.verticalSize()
	default:
		panic("unknown type")
	}
}

func (s *Stack) AttachToCanvas(parent *Canvas, x, y int) (detach func() bool) {
	switch {
	case s.attached:
		panic(ErrAlreadyAttached)
	case parent.outdated:
		panic(ErrNeedsRender)
	case s.isAncestorOf(parent):
		panic(ErrCircularRef)
	}
	s.reset()
	parent.children = append(parent.children, entryWithPos{sizer: s, id: -1, pos: image.Pt(x, y)})
	s.attached = true

	return func() bool {
		if i := slices.IndexFunc(parent.children, func(x entryWithPos) bool {
			return x.sizer == s
		}); i > -1 {
			parent.children = slices.Delete(parent.children, i, i+1)
			s.reset()
			s.attached = false
			parent.outdated = true
			return true
		}
		return false
	}
}

func (s *Stack) AttachToStack(parent *Stack) (detach func() bool) {
	switch {
	case s.attached:
		panic(ErrAlreadyAttached)
	case parent.outdated:
		panic(ErrNeedsRender)
	case parent == s || s.isAncestorOf(parent):
		panic(ErrCircularRef)
	}
	s.reset()
	parent.children = append(parent.children, entry{sizer: s, id: -1})
	s.attached = true
	return func() bool {
		if i := slices.IndexFunc(parent.children, func(x entry) bool {
			return x.sizer == s
		}); i > -1 {
			parent.children = slices.Delete(parent.children, i, i+1)
			s.reset()
			s.attached = false
			parent.outdated = true
			return true
		}
		return false
	}
}

func (s *Stack) isAncestorOf(p container) bool {
	for _, child := range s.children {
		if v, ok := child.sizer.(container); ok {
			if v == p || v.isAncestorOf(p) {
				return true
			}
		}
	}
	return false
}

// reset restores the layout to the state before Render() was executed
func (s *Stack) reset() {
	s.outdated = false
	s.prevChildStates = nil
	for _, child := range s.children {
		switch v := child.sizer.(type) {
		case *Stack:
			v.reset()
		case button:
			v.place(0, 0, -1)
		}
	}
}
