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
	children        []entry
	positions       []image.Point
	prevChildStates []childState
	attached        bool
	outdated        bool
	nextWidgetId    uint64
}

func NewCanvas() *Canvas {
	return &Canvas{}
}

func (c *Canvas) Add(w Widget, x, y int) (remove func() error) {
	widgetId := c.add(w, x, y)
	return func() error {
		if i := slices.IndexFunc(c.children, func(x entry) bool {
			return x.id == widgetId
		}); i > -1 {
			c.children = slices.Delete(c.children, i, i+1)
			c.positions = slices.Delete(c.positions, i, i+1)
			return nil
		}
		return fmt.Errorf("remove: %w", ErrNotAttached)
	}
}

func (c *Canvas) add(w Widget, x, y int) (widgetId uint64) {
	c.nextWidgetId++
	widgetId = c.nextWidgetId
	c.children = append(c.children, entry{sized: w, id: widgetId})
	c.positions = append(c.positions, image.Pt(x, y))
	return widgetId
}

func (c *Canvas) remove(widgetId uint64) (n int) {
	oldLen := len(c.children)
	kept := 0
	for i, child := range c.children {
		if child.id == widgetId {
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

func (c *Canvas) Attach(a attacher, x, y int) (detach func() error, err error) {
	return func() error { return c.detach(a) }, a.attachToCanvas(c, x, y)
}

func (c *Canvas) detach(d attacher) error {
	return d.detachFromCanvas(c)
}

func (c *Canvas) detachFromCanvas(parent *Canvas) error {
	if i := slices.IndexFunc(parent.children, func(x entry) bool {
		return x.sized == c
	}); i > -1 {
		parent.children = slices.Delete(parent.children, i, i+1)
		parent.positions = slices.Delete(parent.positions, i, i+1)
		c.attached = false
		parent.outdated = true
		return nil
	}
	return ErrNotAttached
}

func (c *Canvas) detachFromStack(parent *Stack) error {
	return fmt.Errorf("canvas: %w", ErrNotStackable)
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
		switch v := child.sized.(type) {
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

func (c *Canvas) attachToCanvas(parent *Canvas, x, y int) error {
	if c.attached {
		return fmt.Errorf("stack: %w", ErrAttached)
	}
	if parent == c || c.hasDescendant(parent) {
		return fmt.Errorf("stack: %w", ErrCircularRef)
	}
	if parent.outdated {
		return fmt.Errorf("stack: %w", ErrNeedsRender)
	}
	c.reset()
	parent.children = append(parent.children, entry{sized: c})
	parent.positions = append(parent.positions, image.Pt(x, y))
	c.attached = true
	return nil
}

func (c *Canvas) attachToStack(parent *Stack) error {
	return fmt.Errorf("canvas: %w", ErrNotStackable)
}

func (c *Canvas) hasDescendant(p layout) bool {
	for _, child := range c.children {
		if v, ok := child.sized.(layout); ok {
			if v == p || v.hasDescendant(p) {
				return true
			}
		}
	}
	return false
}

func (c *Canvas) reset() {
	c.prevChildStates = nil
	for _, child := range c.children {
		switch v := child.sized.(type) {
		case *Stack:
			v.reset()
		case *Canvas:
			v.reset()
		}
	}
}
