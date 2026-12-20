package layout

import (
	"fmt"
	"image"
	"slices"
)

type Stack struct {
	PaddingX        int
	PaddingY        int
	Gap             int
	children        []entry
	prevChildStates []childState
	damage          func(*stackContext, *Stack, int, int) ([]image.Rectangle, image.Point)
	layout          func(*stackContext, *Stack, int, int) ([]image.Rectangle, image.Point)
	layoutSize      func(*Stack) image.Point
	outdated        bool
	attached        bool
}

func newStack(
	dirtyRegs func(*stackContext, *Stack, int, int) ([]image.Rectangle, image.Point),
	layout func(*stackContext, *Stack, int, int) ([]image.Rectangle, image.Point),
	layoutSize func(*Stack) image.Point,
) *Stack {
	return &Stack{damage: dirtyRegs, layout: layout, layoutSize: layoutSize}
}

func (s *Stack) Add(w Widget) (remove func() bool) {
	widgetId := s.add(w)
	return func() bool {
		if i := slices.IndexFunc(s.children, func(x entry) bool {
			return x.id == widgetId
		}); i > -1 {
			s.children = slices.Delete(s.children, i, i+1)
			return true
		}
		return false
	}
}

func (s *Stack) add(w Widget) (widgetId int) {
	widgetId = nextId()
	s.children = append(s.children, entry{sizer: w, id: widgetId})
	return widgetId
}

func (s *Stack) remove(widgetId int) (n int) {
	if widgetId < 0 {
		return 0
	}
	oldLen := len(s.children)
	s.children = slices.DeleteFunc(s.children, func(x entry) bool {
		return x.id == widgetId
	})
	return oldLen - len(s.children)
}

func (s *Stack) Attach(a StackAttacher) (detach func() bool, _ error) {
	return a.AttachToStack(s)
}

func (s *Stack) Render(x, y int) {
	if s.attached {
		panic("layout: attached; render root parent instead")
	}
	stx := &stackContext{prevChildStates: s.prevChildStates}
	dirtyRegs, _ := s.layout(stx, s, x, y)

	// discarded regions must be refreshed
	for _, child := range stx.prevChildStates[stx.prevChildStatesIdx:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	// clear discarded childs
	clear(stx.prevChildStates[stx.prevChildStatesIdx:])
	stx.prevChildStates = stx.prevChildStates[:stx.prevChildStatesIdx]
	s.prevChildStates = stx.prevChildStates
}

func (s *Stack) Damage(x, y int) []image.Rectangle {
	if s.attached {
		panic("layout: attached; render root parent instead")
	}
	stx := &stackContext{prevChildStates: slices.Clone(s.prevChildStates)}
	dirtyRegs, _ := s.damage(stx, s, x, y)

	// discarded regions must be refreshed
	for _, child := range stx.prevChildStates[stx.prevChildStatesIdx:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	return CombineRegions(dirtyRegs)
}

func (s *Stack) Size() image.Point {
	return s.layoutSize(s)
}

func (s *Stack) AttachToCanvas(parent *Canvas, x, y int) (detach func() bool, _ error) {
	if s.attached {
		return nil, fmt.Errorf("stack: %w", ErrAlreadyAttached)
	}
	if parent.outdated {
		return nil, fmt.Errorf("stack: %w", ErrNeedsRender)
	}
	if s.hasDescendant(parent) {
		panic("stack: circular reference")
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
	}, nil
}

func (s *Stack) AttachToStack(parent *Stack) (detach func() bool, _ error) {
	if s.attached {
		return nil, fmt.Errorf("stack: %w", ErrAlreadyAttached)
	}
	if parent.outdated {
		return nil, fmt.Errorf("stack: %w", ErrNeedsRender)
	}
	if parent == s || s.hasDescendant(parent) {
		panic("stack: circular reference")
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
	}, nil
}

func (s *Stack) hasDescendant(p layout) bool {
	for _, child := range s.children {
		if v, ok := child.sizer.(layout); ok {
			if v == p || v.hasDescendant(p) {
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
		if v, ok := child.sizer.(*Stack); ok {
			v.reset()
		}
	}
}
