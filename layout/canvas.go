package layout

import (
	"fmt"
	"image"
	"reflect"
	"slices"
)

type sized interface {
	Size() image.Point
}

type Canvas struct {
	children        []sized
	positions       []image.Point
	prevChildStates []childState
	attached        bool
	outdated        bool
}

func NewCanvas() *Canvas {
	return &Canvas{}
}

func (c *Canvas) Add(w Widget, x, y int) {
	c.children = append(c.children, w)
	c.positions = append(c.positions, image.Pt(x, y))
}

func (c *Canvas) Remove(w Widget) (n int) {
	oldLen := len(c.children)
	kept := 0
	for i, child := range c.children {
		if child == w {
			continue
		}
		c.children[kept] = child
		c.positions[kept] = c.positions[i]
		kept++
	}
	c.children = slices.Delete(c.children, kept, len(c.children))
	c.positions = slices.Delete(c.positions, kept, len(c.positions))
	return oldLen - len(c.children)
}

func (c *Canvas) Attach(l Layout, x, y int) error {
	child, err := l.attachedTo(c)
	if err != nil {
		return err
	}
	c.children = append(c.children, child)
	c.positions = append(c.positions, image.Pt(x, y))
	return nil
}

func (c *Canvas) attachedTo(parent Layout) (Layout, error) {
	if c.attached {
		return nil, fmt.Errorf("stack: %w", ErrAttached)
	}
	if parent == c || c.hasDescendant(parent) {
		return nil, fmt.Errorf("stack: %w", ErrCircularRef)
	}
	if parent.isOutdated() {
		return nil, fmt.Errorf("stack: %w", ErrNeedsRender)
	}
	c.reset()
	c.attached = true
	return c, nil
}

func (c *Canvas) isOutdated() bool {
	return c.outdated
}

func (c *Canvas) hasDescendant(p Layout) bool {
	for _, child := range c.children {
		if v, ok := child.(Layout); ok {
			if v == p || v.hasDescendant(p) {
				return true
			}
		}
	}
	return false
}

func (c *Canvas) DetachFromCanvas(parent *Canvas) error {
	if i := slices.IndexFunc(parent.children, func(x sized) bool {
		return x == c
	}); i > -1 {
		parent.children = slices.Delete(parent.children, i, i+1)
		parent.positions = slices.Delete(parent.positions, i, i+1)
		c.attached = false
		parent.outdated = true
		return nil
	}
	return ErrNotAttached
}

func (c *Canvas) Render() (dirtyRegs []image.Rectangle) {
	stx := &stackContext{prevChildStates: c.prevChildStates}
	dirtyRegs = c.layout(stx)

	// discarded regions must be refreshed
	for _, child := range stx.prevChildStates[stx.prevChildStatesIdx:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	// clear discarded childs
	clear(stx.prevChildStates[stx.prevChildStatesIdx:])
	stx.prevChildStates = stx.prevChildStates[:stx.prevChildStatesIdx]

	dirtyRegs = CombineRegions(dirtyRegs)
	c.prevChildStates = stx.prevChildStates
	return
}

func (c *Canvas) Size() image.Point {
	var bounds image.Rectangle
	for i, child := range c.children {
		pos := c.positions[i]
		size := child.Size()
		childBounds := image.Rectangle{Min: pos, Max: pos.Add(size)}
		bounds = bounds.Union(childBounds)
	}
	return bounds.Size()
}

func (c *Canvas) layout(stx *stackContext) (dirtyRegs []image.Rectangle) {
	childStatesStartIdx := stx.prevChildStatesIdx
	for i, child := range c.children {
		pos := c.positions[i]
		switch v := child.(type) {
		case *Canvas:
			childRegs := v.layout(stx)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case *Stack:
			childRegs, _ := v.layout(stx, v, pos.X, pos.Y)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case Widget:
			childRegs := v.Render(pos.X, pos.Y)
			typ := reflect.TypeOf(v)
			if stx.prevChildStatesIdx < len(stx.prevChildStates) {
				footprint := v.Footprint()
				prev := &stx.prevChildStates[stx.prevChildStatesIdx]
				hasChanged := prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					prev.pos = pos
					prev.typ = typ
					prev.footprint = footprint
					dirtyRegs = append(dirtyRegs, prev.regs...)
					dirtyRegs = append(dirtyRegs, childRegs...)
					prev.regs = childRegs
				}
			} else {
				stx.prevChildStates = append(stx.prevChildStates, childState{
					pos:       pos,
					typ:       typ,
					footprint: v.Footprint(),
					regs:      childRegs,
				})
				dirtyRegs = append(dirtyRegs, childRegs...)
			}
			stx.prevChildStatesIdx++
		default:
			panic("unsupported type")
		}
	}
	c.prevChildStates = slices.Clone(stx.prevChildStates[childStatesStartIdx:stx.prevChildStatesIdx])
	c.outdated = false
	return
}

// TODO: reset no debería formar parte de Layout?
func (c *Canvas) reset() {
	c.prevChildStates = nil
	for _, child := range c.children {
		switch v := child.(type) {
		case *Stack:
			v.reset()
		case *Canvas:
			v.reset()
		}
	}
}
