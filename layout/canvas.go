package layout

import (
	"fmt"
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
		return c.remove(widgetId)
	}
}

func (c *Canvas) add(w Widget, x, y int) (widgetId int) {
	widgetId = nextId()
	c.children = append(c.children, entryWithPos{sizer: w, id: widgetId, pos: image.Pt(x, y)})
	return widgetId
}

func (c *Canvas) remove(widgetId int) bool {
	oldLen := len(c.children)
	c.children = slices.DeleteFunc(c.children, func(x entryWithPos) bool {
		return x.id == widgetId
	})
	return oldLen-len(c.children) > 0
}

func (c *Canvas) Render() {
	if c.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: c.prevChildStates}
	dirtyRegs := c.diff(ctx, true)

	// discarded regions must be refreshed
	for _, child := range ctx.childStates[ctx.index:] {
		dirtyRegs = append(dirtyRegs, child.regs...)
	}

	// clear discarded children
	clear(ctx.childStates[ctx.index:])
	ctx.childStates = ctx.childStates[:ctx.index]
	c.prevChildStates = ctx.childStates
}

func (c *Canvas) Dirty() []image.Rectangle {
	if c.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: slices.Clone(c.prevChildStates)}
	dirtyRegs := c.diff(ctx, false)

	// discarded regions must be refreshed
	for _, child := range ctx.childStates[ctx.index:] {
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

func (c *Canvas) diff(ctx *diffContext, commit bool) (dirtyRegs []image.Rectangle) {
	for _, child := range c.children {
		pos := child.pos
		switch v := child.sizer.(type) {
		case *Canvas:
			childRegs := v.diff(ctx, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case *Stack:
			childRegs, _ := v.diff(ctx, pos.X, pos.Y, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case Widget:
			if w, ok := v.(button); ok && commit {
				w.place(pos.X, pos.Y, ctx.index)
			}
			typ := reflect.TypeOf(v)
			if ctx.index < len(ctx.childStates) {
				footprint := v.Footprint()
				prev := &ctx.childStates[ctx.index]
				hasChanged := prev.needsRepaint || prev.pos != pos || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					childRegs := v.Dirty(pos.X, pos.Y)
					if commit {
						v.Render(pos.X, pos.Y)
					}
					for i := ctx.index + 1; i < len(ctx.childStates); i++ {
						x := &ctx.childStates[i]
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
				if commit {
					v.Render(pos.X, pos.Y)
				}
				ctx.childStates = append(ctx.childStates, childState{
					pos:       pos,
					typ:       typ,
					footprint: v.Footprint(),
					regs:      childRegs,
				})
				dirtyRegs = append(dirtyRegs, childRegs...)
			}
			ctx.index++
		default:
			panic("unsupported type")
		}
	}
	if commit {
		c.outdated = false
	}
	return
}

func (c *Canvas) AttachToCanvas(parent *Canvas, x, y int) (detach func() bool) {
	switch {
	case c.attached:
		panic(ErrAlreadyAttached)
	case parent.outdated:
		panic(ErrNeedsRender)
	case parent == c || c.isAncestorOf(parent):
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

func (c *Canvas) isAncestorOf(p container) bool {
	for _, child := range c.children {
		if v, ok := child.sizer.(container); ok {
			if v == p || v.isAncestorOf(p) {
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
