package layout

import (
	"image"
	"reflect"
	"slices"
)

// Canvas places widgets in free positions.
//
// Note that a canvas is not a [Widget] since it does not implement [Widget.Footprint](). For this reason,
// to add a canvas to another canvas, we must use [Canvas.AttachToCanvas](). Additionally, a canvas can only
// be added to a single parent:
//
//	c.AttachToCanvas(canvas1)
//	c.AttachToCanvas(canvas2) // panic!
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

func (c *Canvas) Render() {
	if c.attached {
		panic("layout: attached; render root parent instead")
	}

	stx := &stackContext{prevChildStates: c.prevChildStates}
	dirtyRegs := c.layout(stx)

	// discarded regions must be refreshed
	for _, child := range stx.prevChildStates[stx.prevChildStatesIdx:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	// clear discarded childs
	clear(stx.prevChildStates[stx.prevChildStatesIdx:])
	stx.prevChildStates = stx.prevChildStates[:stx.prevChildStatesIdx]
	c.prevChildStates = stx.prevChildStates
}

func (c *Canvas) Dirty() []image.Rectangle {
	if c.attached {
		panic("layout: attached; render root parent instead")
	}

	stx := &stackContext{prevChildStates: slices.Clone(c.prevChildStates)}
	dirtyRegs := c.damage(stx)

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

func (c *Canvas) damage(stx *stackContext) (dirtyRegs []image.Rectangle) {
	for _, child := range c.children {
		pos := child.pos
		switch v := child.sizer.(type) {
		case *Canvas:
			childRegs := v.damage(stx)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case *Stack:
			childRegs, _ := v.damage(stx, v, pos.X, pos.Y)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case Widget:
			typ := reflect.TypeOf(v)
			if stx.prevChildStatesIdx < len(stx.prevChildStates) {
				footprint := v.Footprint()
				prev := &stx.prevChildStates[stx.prevChildStatesIdx]
				hasChanged := prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					childRegs := v.Dirty(pos.X, pos.Y)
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
				childRegs := v.Dirty(pos.X, pos.Y)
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
				w.place(pos.X, pos.Y, stx.prevChildStatesIdx)
			}
			typ := reflect.TypeOf(v)
			if stx.prevChildStatesIdx < len(stx.prevChildStates) {
				footprint := v.Footprint()
				prev := &stx.prevChildStates[stx.prevChildStatesIdx]
				hasChanged := prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					childRegs := v.Dirty(pos.X, pos.Y)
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
				childRegs := v.Dirty(pos.X, pos.Y)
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

func (c *Canvas) AttachToCanvas(parent *Canvas, x, y int) (detach func() bool) {
	switch {
	case c.attached:
		panic(ErrAlreadyAttached)
	case parent.outdated:
		panic(ErrNeedsRender)
	case parent == c || c.hasDescendant(parent):
		panic(ErrCircularRef)
	}
	c.reset()
	parent.children = append(parent.children, entryWithPos{sizer: c, id: -1, pos: image.Pt(x, y)})
	c.attached = true
	return func() bool {
		if i := slices.IndexFunc(parent.children, func(x entryWithPos) bool {
			return x.sizer == c
		}); i > -1 {
			parent.children = slices.Delete(parent.children, i, i+1)
			c.reset()
			c.attached = false
			parent.outdated = true
			return true
		}
		return false
	}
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

// reset restores the layout to the state before Render() was executed
func (c *Canvas) reset() {
	c.outdated = false
	c.prevChildStates = nil
	for _, child := range c.children {
		switch v := child.sizer.(type) {
		case *Stack:
			v.reset()
		case *Canvas:
			v.reset()
		case button:
			v.place(0, 0, -1)
		}
	}
}
