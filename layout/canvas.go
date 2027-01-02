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
	children    []positionedChild
	childStates []childState
	attached    bool
	outdated    bool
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
	c.children = append(c.children, positionedChild{target: w, id: widgetId, pos: image.Pt(x, y)})
	return widgetId
}

func (c *Canvas) remove(widgetId int) bool {
	oldLen := len(c.children)
	c.children = slices.DeleteFunc(c.children, func(x positionedChild) bool {
		return x.id == widgetId
	})
	return oldLen-len(c.children) > 0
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
	parent.children = append(parent.children, positionedChild{target: c, id: -1, pos: image.Pt(x, y)})
	c.attached = true
	return func() bool {
		if i := slices.IndexFunc(parent.children, func(x positionedChild) bool {
			return x.target == c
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
	for _, ch := range c.children {
		if v, ok := ch.target.(container); ok {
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
	c.childStates = nil
	for _, ch := range c.children {
		switch v := ch.target.(type) {
		case *Stack:
			v.reset()
		case *Canvas:
			v.reset()
		case button:
			v.place(0, 0, -1)
		}
	}
}

func (c *Canvas) Size() image.Point {
	var bounds image.Rectangle
	for _, ch := range c.children {
		pos := ch.pos
		size := ch.target.Size()
		childBounds := image.Rectangle{Min: pos, Max: pos.Add(size)}
		bounds = bounds.Union(childBounds)
	}
	return bounds.Size()
}

func (c *Canvas) Render() {
	if c.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: c.childStates}
	c.diff(ctx, nil, true)
	ctx.removeDiscarded()
	ctx.resetChildStates()
	c.childStates = ctx.childStates
}

// See [CombineRegions].
func (c *Canvas) Dirty() []image.Rectangle {
	if c.attached {
		panic(fmt.Errorf("layout: %w; call root Render() instead", ErrAlreadyAttached))
	}

	ctx := &diffContext{childStates: slices.Clone(c.childStates)}
	dirtyRegs := c.diff(ctx, nil, false)
	return append(dirtyRegs, ctx.discardedRegs()...)
}

func (c *Canvas) diff(ctx *diffContext, zPathPrefix []int, commit bool) (dirtyRegs []image.Rectangle) {
	for i, ch := range c.children {
		pos := ch.pos
		zPath := append(slices.Clip(zPathPrefix), i)
		switch v := ch.target.(type) {
		case *Canvas:
			childRegs := v.diff(ctx, zPath, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case *Stack:
			childRegs, _ := v.diff(ctx, pos.X, pos.Y, zPath, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
		case Widget:
			if w, ok := v.(button); ok && commit {
				// TODO: Do not use ctx.index to determine the elevation of a button (affects others)
				w.place(pos.X, pos.Y, ctx.index)
			}
			typ := reflect.TypeOf(v)
			childRegs := v.Dirty(pos.X, pos.Y)
			footprint := v.Footprint()
			prev, index := ctx.findItemById(ch.id)
			changed := prev == nil || prev.needsRepaint || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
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
				*prev = childState{id: ch.id, pos: pos, typ: typ, zPath: zPath, footprint: footprint, regs: childRegs}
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
	if commit {
		c.outdated = false
	}
	return
}
