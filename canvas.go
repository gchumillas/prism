package prism

import (
	"image"
	"reflect"
	"slices"
)

type widgetWithPos struct {
	Widget
	pos image.Point
}

type Canvas struct {
	children        []*widgetWithPos
	prevChildStates []childState
}

func NewCanvas() *Canvas {
	return &Canvas{}
}

func (c *Canvas) Add(w Widget, x, y int) {
	c.children = append(c.children, &widgetWithPos{Widget: w, pos: image.Pt(x, y)})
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
		childRegs := child.Render(pos.X, pos.Y)
		typ := reflect.TypeOf(child)
		if stx.prevChildStatesIdx < len(stx.prevChildStates) {
			footprint := child.Footprint()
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
				footprint: child.Footprint(),
				regs:      childRegs,
			})
			dirtyRegs = append(dirtyRegs, childRegs...)
		}
	}
	c.prevChildStates = slices.Clone(stx.prevChildStates[childStatesStartIdx:stx.prevChildStatesIdx])
	return
}
