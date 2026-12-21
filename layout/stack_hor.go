package layout

import (
	"image"
	"reflect"
	"slices"
)

// NewHStack returns a horizontal stack.
func NewHStack() *Stack {
	return newStack(horizontalDirtyRegs, horizontalLayout, horizontalLayoutSize)
}

func horizontalLayoutSize(st *Stack) (size image.Point) {
	size.X = st.Padding.X
	for i, child := range st.children {
		if i > 0 {
			size.X += st.Gap
		}
		childSize := child.Size()
		size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
	}
	size.X += st.Padding.X
	size.Y += 2 * st.Padding.Y
	return
}

func horizontalDirtyRegs(stx *stackContext, st *Stack, x, y int) (dirtyRegs []image.Rectangle, size image.Point) {
	size.X = st.Padding.X
	for i, child := range st.children {
		if i > 0 {
			size.X += st.Gap
		}
		pos := image.Pt(x+size.X, y+st.Padding.Y)
		switch v := child.sizer.(type) {
		case *Stack:
			childRegs, childSize := v.damage(stx, v, pos.X, pos.Y)
			dirtyRegs = append(dirtyRegs, childRegs...)
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
		case Widget:
			childSize := v.Size()
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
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
	size.X += st.Padding.X
	size.Y += 2 * st.Padding.Y
	return
}

func horizontalLayout(stx *stackContext, st *Stack, x, y int) (dirtyRegs []image.Rectangle, size image.Point) {
	size.X = st.Padding.X
	for i, child := range st.children {
		if i > 0 {
			size.X += st.Gap
		}
		pos := image.Pt(x+size.X, y+st.Padding.Y)
		switch v := child.sizer.(type) {
		case *Stack:
			childRegs, childSize := v.layout(stx, v, pos.X, pos.Y)
			dirtyRegs = append(dirtyRegs, childRegs...)
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
		case Widget:
			if w, ok := v.(button); ok {
				w.place(pos.X, pos.Y, stx.prevChildStatesIdx)
			}
			childSize := v.Size()
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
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
	size.X += st.Padding.X
	size.Y += 2 * st.Padding.Y
	st.outdated = false
	return
}
