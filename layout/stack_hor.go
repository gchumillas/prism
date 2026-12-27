package layout

import (
	"image"
	"reflect"
	"slices"
)

// NewHStack returns a horizontal stack.
func NewHStack() *Stack {
	return newStack(horizontal)
}

func (s *Stack) horizontalSize() (size image.Point) {
	size.X = s.Padding.X
	for i, child := range s.children {
		if i > 0 {
			size.X += s.Gap
		}
		childSize := child.Size()
		size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
	}
	size.X += s.Padding.X
	size.Y += 2 * s.Padding.Y
	return
}

func (s *Stack) horizontalDiff(ctx *diffContext, x, y int, commit bool) (dirtyRegs []image.Rectangle, size image.Point) {
	size.X = s.Padding.X
	for i, child := range s.children {
		if i > 0 {
			size.X += s.Gap
		}
		pos := image.Pt(x+size.X, y+s.Padding.Y)
		switch v := child.sizer.(type) {
		case *Stack:
			childRegs, childSize := v.diff(ctx, pos.X, pos.Y, commit)
			dirtyRegs = append(dirtyRegs, childRegs...)
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
		case Widget:
			if w, ok := v.(button); ok && commit {
				w.place(pos.X, pos.Y, ctx.index)
			}
			childSize := v.Size()
			size.X, size.Y = size.X+childSize.X, max(size.Y, childSize.Y)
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
	size.X += s.Padding.X
	size.Y += 2 * s.Padding.Y
	if commit {
		s.outdated = false
	}
	return
}
