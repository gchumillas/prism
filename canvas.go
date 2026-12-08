package prism

import (
	"image"
	"reflect"
	"slices"
)

type childWithPos struct {
	drawable
	pos image.Point
}

type Canvas struct {
	children        []childWithPos
	prevChildStates []childState
}

func NewCanvas() *Canvas {
	return &Canvas{}
}

func (c *Canvas) Add(w Widget, x, y int) {
	c.children = append(c.children, childWithPos{drawable: w, pos: image.Pt(x, y)})
}

func (c *Canvas) Remove(w Widget) (n int) {
	oldLen := len(c.children)
	c.children = slices.DeleteFunc(c.children, func(c childWithPos) bool {
		return c.drawable == w
	})
	return oldLen - len(c.children)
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
	for _, child := range c.children {
		size := child.Size()
		childBounds := image.Rectangle{Min: child.pos, Max: child.pos.Add(size)}
		bounds = bounds.Union(childBounds)
	}
	return bounds.Size()
}

func (c *Canvas) layout(stx *stackContext) (dirtyRegs []image.Rectangle) {
	childStatesStartIdx := stx.prevChildStatesIdx
	for _, child := range c.children {
		pos := child.pos
		switch v := child.drawable.(type) {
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
		}
	}
	c.prevChildStates = slices.Clone(stx.prevChildStates[childStatesStartIdx:stx.prevChildStatesIdx])
	return
}
