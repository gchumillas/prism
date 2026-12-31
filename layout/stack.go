package layout

import (
	"fmt"
	"image"
	"reflect"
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
	typ         direction
	Padding     image.Point
	Gap         int
	children    []child
	childStates []childState
	attached    bool
	outdated    bool
}

// NewHStack returns a horizontal stack.
func NewHStack() *Stack {
	return newStack(horizontal)
}

// NewVStack returns a vertical stack.
func NewVStack() *Stack {
	return newStack(vertical)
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
	s.children = append(s.children, child{target: w, id: widgetId})
	return widgetId
}

func (s *Stack) remove(widgetId int) bool {
	oldLen := len(s.children)
	s.children = slices.DeleteFunc(s.children, func(x child) bool {
		return x.id == widgetId
	})
	return oldLen-len(s.children) > 0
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
	parent.children = append(parent.children, positionedChild{target: s, id: -1, pos: image.Pt(x, y)})
	s.attached = true

	return func() bool {
		if i := slices.IndexFunc(parent.children, func(x positionedChild) bool {
			return x.target == s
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
	parent.children = append(parent.children, child{target: s, id: -1})
	s.attached = true
	return func() bool {
		if i := slices.IndexFunc(parent.children, func(x child) bool {
			return x.target == s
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
	for _, ch := range s.children {
		if v, ok := ch.target.(container); ok {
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
	s.childStates = nil
	for _, ch := range s.children {
		switch v := ch.target.(type) {
		case *Stack:
			v.reset()
		case button:
			v.place(0, 0, -1)
		}
	}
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

func (s *Stack) horizontalSize() (size image.Point) {
	size.X = s.Padding.X
	for i, ch := range s.children {
		if i > 0 {
			size.X += s.Gap
		}
		childSize := ch.target.Size()
		size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
	}
	size.X += s.Padding.X
	size.Y += 2 * s.Padding.Y
	return
}

func (s *Stack) verticalSize() (size image.Point) {
	size.Y += s.Padding.Y
	for i, ch := range s.children {
		if i > 0 {
			size.Y += s.Gap
		}
		childSize := ch.target.Size()
		size.X, size.Y = max(size.X, childSize.X), size.Y+childSize.Y
	}
	size.X += 2 * s.Padding.X
	size.Y += s.Padding.Y
	return
}

func (s *Stack) Render(x, y int) {
	if s.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: s.childStates}
	s.diff(ctx, x, y, nil, true)
	ctx.removeDiscarded()
	ctx.resetChildStates()
	s.childStates = ctx.childStates
}

// See [CombineRegions].
func (s *Stack) Dirty(x, y int) []image.Rectangle {
	if s.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: slices.Clone(s.childStates)}
	dirtyRegs, _ := s.diff(ctx, x, y, nil, false)
	return append(dirtyRegs, ctx.discardedRegs()...)
}

func (s *Stack) diff(ctx *diffContext, x, y int, zPath []int, commit bool) ([]image.Rectangle, image.Point) {
	switch s.typ {
	case horizontal:
		return s.horizontalDiff(ctx, x, y, zPath, commit)
	case vertical:
		return s.verticalDiff(ctx, x, y, zPath, commit)
	default:
		panic("unknown direction")
	}
}

func (s *Stack) horizontalDiff(ctx *diffContext, x, y int, zPathPrefix []int, commit bool) (dirtyRegs []image.Rectangle, size image.Point) {
	size.X = s.Padding.X
	for i, ch := range s.children {
		if i > 0 {
			size.X += s.Gap
		}
		pos := image.Pt(x+size.X, y+s.Padding.Y)
		zPath := append(slices.Clip(zPathPrefix), i)
		switch v := ch.target.(type) {
		case *Stack:
			childRegs, childSize := v.diff(ctx, pos.X, pos.Y, zPath, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
		case Widget:
			if w, ok := v.(button); ok && commit {
				w.place(pos.X, pos.Y, ctx.index)
			}
			childSize := v.Size()
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
			typ := reflect.TypeOf(v)
			childRegs := v.Dirty(pos.X, pos.Y)
			footprint := v.Footprint()
			prev, index := ctx.childStateAt(pos)
			changed := prev == nil || prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
			if prev == nil {
				index = len(ctx.childStates)
				ctx.childStates = append(ctx.childStates, childState{})
				prev = &ctx.childStates[index]
			}
			ctx.traversedIndices = append(ctx.traversedIndices, index)

			if changed {
				if commit {
					v.Render(pos.X, pos.Y)
				}
				dirtyRegs = append(dirtyRegs, prev.regs...)
				dirtyRegs = append(dirtyRegs, childRegs...)
				*prev = childState{pos: pos, typ: typ, zPath: zPath, footprint: footprint, regs: childRegs}
			}

			// a repainted widget invalidates all states that overlap it (both above and below)
			// otherwise, only the states that overlap it from below are invalidated
			for i := range ctx.childStates {
				x := &ctx.childStates[i]
				if x == prev || (!changed && compareZ(x.zPath, zPath) > 0) {
					continue
				}
				x.needsRepaint = x.needsRepaint || overlap(x.regs, childRegs)
			}
			ctx.index++
		default:
			panic("unsupported type")
		}
	}
	size.X += s.Padding.X
	size.Y += 2 * s.Padding.Y
	if commit {
		s.outdated = false
	}
	return
}

func (s *Stack) verticalDiff(ctx *diffContext, x, y int, zPathPrefix []int, commit bool) (dirtyRegs []image.Rectangle, size image.Point) {
	size.Y += s.Padding.Y
	for i, ch := range s.children {
		if i > 0 {
			size.Y += s.Gap
		}
		pos := image.Pt(x+s.Padding.X, y+size.Y)
		zPath := append(zPathPrefix, i)
		switch v := ch.target.(type) {
		case *Stack:
			childRegs, childSize := v.diff(ctx, pos.X, pos.Y, zPath, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
			size.X, size.Y = max(size.X, childSize.X), size.Y+childSize.Y
		case Widget:
			if w, ok := v.(button); ok && commit {
				w.place(pos.X, pos.Y, ctx.index)
			}
			childSize := v.Size()
			size.X, size.Y = max(size.X, childSize.X), size.Y+childSize.Y
			typ := reflect.TypeOf(v)
			childRegs := v.Dirty(pos.X, pos.Y)
			footprint := v.Footprint()
			prev, index := ctx.childStateAt(pos)
			changed := prev == nil || prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
			if prev == nil {
				index = len(ctx.childStates)
				ctx.childStates = append(ctx.childStates, childState{})
				prev = &ctx.childStates[index]
			}
			ctx.traversedIndices = append(ctx.traversedIndices, index)

			if changed {
				if commit {
					v.Render(pos.X, pos.Y)
				}
				dirtyRegs = append(dirtyRegs, prev.regs...)
				dirtyRegs = append(dirtyRegs, childRegs...)
				*prev = childState{pos: pos, typ: typ, zPath: zPath, footprint: footprint, regs: childRegs}
			}

			// a repainted widget invalidates all states that overlap it (both above and below)
			// otherwise, only the states that overlap it from below are invalidated
			for i := range ctx.childStates {
				x := &ctx.childStates[i]
				if x == prev || (!changed && compareZ(x.zPath, zPath) > 0) {
					continue
				}
				x.needsRepaint = x.needsRepaint || overlap(x.regs, childRegs)
			}
			ctx.index++
		default:
			panic("unsupported type")
		}
	}
	size.X += 2 * s.Padding.X
	size.Y += s.Padding.Y
	if commit {
		s.outdated = false
	}
	return
}
