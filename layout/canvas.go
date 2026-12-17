package layout

import (
	"fmt"
	"image"
	"reflect"
	"slices"
)

type Canvas struct {
	children        []entryWithPos
	prevChildStates []childState
	attached        bool
	outdated        bool
}

func NewCanvas() *Canvas {
	return &Canvas{}
}

func (c *Canvas) Add(w Widget, x, y int) (remove func() bool) {
	widgetId := c.add(w, x, y)
	return func() bool {
		if i := slices.IndexFunc(c.children, func(x entryWithPos) bool {
			return x.id == widgetId
		}); i > -1 {
			c.children = slices.Delete(c.children, i, i+1)
			return true
		}
		return false
	}
}

func (c *Canvas) add(w Widget, x, y int) (widgetId int) {
	widgetId = nextId()
	c.children = append(c.children, entryWithPos{sizer: w, id: widgetId, pos: image.Pt(x, y)})
	return widgetId
}

func (c *Canvas) remove(widgetId int) (n int) {
	if widgetId < 0 {
		return 0
	}
	oldLen := len(c.children)
	kept := 0
	for _, child := range c.children {
		if child.id == widgetId {
			continue
		}
		c.children[kept] = child
		kept++
	}
	c.children = slices.Delete(c.children, kept, len(c.children))
	return oldLen - len(c.children)
}

func (c *Canvas) Attach(a attacher, x, y int) (detach func() bool, err error) {
	return func() bool { return c.detach(a) }, a.attachToCanvas(c, x, y)
}

func (c *Canvas) detach(d attacher) bool {
	return d.detachFromCanvas(c)
}

func (c *Canvas) detachFromCanvas(parent *Canvas) bool {
	if i := slices.IndexFunc(parent.children, func(x entryWithPos) bool {
		return x.sizer == c
	}); i > -1 {
		parent.children = slices.Delete(parent.children, i, i+1)
		c.attached = false
		parent.outdated = true
		return true
	}
	return false
}

func (c *Canvas) detachFromStack(parent *Stack) bool {
	return false
}

func (c *Canvas) Render() (dirtyRegs []image.Rectangle) {
	if c.attached {
		panic("layout: attached; render root parent instead")
	}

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

func (c *Canvas) DirtyRegions() []image.Rectangle {
	if c.attached {
		panic("layout: attached; render root parent instead")
	}

	stx := &stackContext{prevChildStates: slices.Clone(c.prevChildStates)}
	dirtyRegs := c.dirtyRegions(stx)

	// discarded regions must be refreshed
	for _, child := range stx.prevChildStates[stx.prevChildStatesIdx:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	return CombineRegions(dirtyRegs)
}

func (c *Canvas) Size() image.Point {
	var bounds image.Rectangle
	for _, child := range c.children {
		pos := child.pos
		size := child.Size()
		childBounds := image.Rectangle{Min: pos, Max: pos.Add(size)}
		bounds = bounds.Union(childBounds)
	}
	return bounds.Size()
}

func (c *Canvas) dirtyRegions(stx *stackContext) (dirtyRegs []image.Rectangle) {
	for _, child := range c.children {
		pos := child.pos
		switch v := child.sizer.(type) {
		case *Canvas:
			childRegs := v.dirtyRegions(stx)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case *Stack:
			childRegs, _ := v.dirtyRegions(stx, v, pos.X, pos.Y)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case Widget:
			typ := reflect.TypeOf(v)
			if stx.prevChildStatesIdx < len(stx.prevChildStates) {
				footprint := v.Footprint()
				prev := &stx.prevChildStates[stx.prevChildStatesIdx]
				hasChanged := prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					childRegs := v.DirtyRegions(pos.X, pos.Y)
					for i := stx.prevChildStatesIdx + 1; i < len(stx.prevChildStates); i++ {
						x := &stx.prevChildStates[i]
						x.needsRepaint = x.needsRepaint || overlap(x.regs, childRegs)
					}
					prev.needsRepaint = false
					prev.pos = pos
					prev.typ = typ
					prev.footprint = footprint
					dirtyRegs = append(dirtyRegs, prev.regs...)
					dirtyRegs = append(dirtyRegs, childRegs...)
					prev.regs = childRegs
				}
			} else {
				childRegs := v.DirtyRegions(pos.X, pos.Y)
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
	return
}

func (c *Canvas) layout(stx *stackContext) (dirtyRegs []image.Rectangle) {
	for _, child := range c.children {
		pos := child.pos
		switch v := child.sizer.(type) {
		case *Canvas:
			childRegs := v.layout(stx)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case *Stack:
			childRegs, _ := v.layout(stx, v, pos.X, pos.Y)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case Widget:
			if w, ok := v.(button); ok {
				w.place(pos.X, pos.Y)
			}
			typ := reflect.TypeOf(v)
			if stx.prevChildStatesIdx < len(stx.prevChildStates) {
				footprint := v.Footprint()
				prev := &stx.prevChildStates[stx.prevChildStatesIdx]
				hasChanged := prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					childRegs := v.DirtyRegions(pos.X, pos.Y)
					v.Render(pos.X, pos.Y)
					for i := stx.prevChildStatesIdx + 1; i < len(stx.prevChildStates); i++ {
						x := &stx.prevChildStates[i]
						x.needsRepaint = x.needsRepaint || overlap(x.regs, childRegs)
					}
					prev.needsRepaint = false
					prev.pos = pos
					prev.typ = typ
					prev.footprint = footprint
					dirtyRegs = append(dirtyRegs, prev.regs...)
					dirtyRegs = append(dirtyRegs, childRegs...)
					prev.regs = childRegs
				}
			} else {
				childRegs := v.DirtyRegions(pos.X, pos.Y)
				v.Render(pos.X, pos.Y)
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
	c.outdated = false
	return
}

func (c *Canvas) attachToCanvas(parent *Canvas, x, y int) error {
	if c.attached {
		return fmt.Errorf("stack: %w", ErrAlreadyAttached)
	}
	if parent.outdated {
		return fmt.Errorf("stack: %w", ErrNeedsRender)
	}
	if parent == c || c.hasDescendant(parent) {
		panic("stack: circular reference")
	}
	c.reset()
	parent.children = append(parent.children, entryWithPos{sizer: c, id: -1, pos: image.Pt(x, y)})
	c.attached = true
	return nil
}

func (c *Canvas) attachToStack(parent *Stack) error {
	panic("layout: canvas cannot be stacked")
}

func (c *Canvas) hasDescendant(p layout) bool {
	for _, child := range c.children {
		if v, ok := child.sizer.(layout); ok {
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
		switch v := child.sizer.(type) {
		case *Stack:
			v.reset()
		case *Canvas:
			v.reset()
		}
	}
}
