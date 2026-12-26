package layout

import (
	"image"
	"reflect"
	"slices"
)

// NewHStack returns a horizontal stack.
func NewHStack() *Stack {
	return newStack(horizontalDiff, horizontalLayoutSize)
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

func horizontalDiff(stx *stackContext, st *Stack, x, y int, commit bool) (dirtyRegs []image.Rectangle, size image.Point) {
	size.X = st.Padding.X
	for i, child := range st.children {
		if i > 0 {
			size.X += st.Gap
		}
		pos := image.Pt(x+size.X, y+st.Padding.Y)
		switch v := child.sizer.(type) {
		case *Stack:
			childRegs, childSize := v.diff(stx, v, pos.X, pos.Y, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
		case Widget:
			if w, ok := v.(button); ok && commit {
				w.place(pos.X, pos.Y, stx.prevChildStatesIdx)
			}
			childSize := v.Size()
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
			typ := reflect.TypeOf(v)
			prev, index := stx.childStateAt(pos.X, pos.Y)
			if prev != nil {
				stx.traversedIndices = append(stx.traversedIndices, index)
				footprint := v.Footprint()
				hasChanged := prev.needsRepaint || prev.typ != typ || !slices.Equal(prev.footprint, footprint)
				if hasChanged {
					childRegs := v.Dirty(pos.X, pos.Y)
					if commit {
						v.Render(pos.X, pos.Y)
					}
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
				if commit {
					v.Render(pos.X, pos.Y)
				}
				stx.traversedIndices = append(stx.traversedIndices, len(stx.prevChildStates))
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
	if commit {
		st.outdated = false
	}
	return
}
