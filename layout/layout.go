package layout

import (
	"errors"
	"image"
	"reflect"
	"slices"
)

var (
	ErrAlreadyAttached = errors.New("already attached")
	ErrCircularRef     = errors.New("circular reference")
	ErrNeedsRender     = errors.New("call Render() first")
)

// Widget is used by [Canvas] and [Stack].
type Widget interface {
	// Dirty returns the "dirty regions" at (x, y).
	//
	// Used to clear the regions on which the widget will be painted.
	Dirty(x, y int) []image.Rectangle

	// Render paints the widget at (x, y).
	Render(x, y int)

	// Size returns the size of the widget.
	//
	// Used to stack widgets vertically and horizontally.
	Size() image.Point

	// Footprint returns the signature of the widget state.
	//
	// Two widgets of the same type with identical footprints are visually
	// identical and interchangeable. This method is used to determine whether a
	// widget needs to be repainted.
	Footprint() []uint64
}

type container interface {
	isAncestorOf(container) bool
}

type button interface {
	place(x, y, order int)
}

type sizer interface {
	Size() image.Point
}

type child struct {
	target sizer
	id     int
}

type positionedChild struct {
	target sizer
	id     int
	pos    image.Point
}

type childState struct {
	id           int
	pos          image.Point
	regs         []image.Rectangle
	typ          reflect.Type
	footprint    []uint64
	needsRepaint bool
	zPath        []int
}

type diffContext struct {
	childStates      []childState
	traversedIndices []int
	index            int
}

func (ctx *diffContext) findItemById(id int) (_ *childState, index int) {
	for i := range ctx.childStates {
		ch := &ctx.childStates[i]
		if ch.id == id {
			return ch, i
		}
	}
	return nil, -1
}

func (ctx *diffContext) childStateAt(pos image.Point) (_ *childState, index int) {
	index = -1
	for i := range ctx.childStates {
		ch := &ctx.childStates[i]
		if ch.pos != pos {
			continue
		}
		if index < 0 || compareZ(ctx.childStates[index].zPath, ch.zPath) <= 0 {
			index = i
		}
	}
	if index >= 0 {
		return &ctx.childStates[index], index
	}
	return nil, -1
}

func (ctx *diffContext) resetChildStates() {
	for i := range ctx.childStates {
		ch := &ctx.childStates[i]
		ch.needsRepaint = false
	}
}

func (ctx *diffContext) removeDiscarded() {
	for i := range slices.Backward(ctx.childStates) {
		if !slices.Contains(ctx.traversedIndices, i) {
			ctx.childStates = slices.Delete(ctx.childStates, i, i+1)
		}
	}
}

func (ctx *diffContext) discardedRegs() (dirtyRegs []image.Rectangle) {
	for i, child := range ctx.childStates {
		if !slices.Contains(ctx.traversedIndices, i) {
			dirtyRegs = append(dirtyRegs, child.regs...)
		}
	}
	return
}

func compareZ(a, b []int) int {
	for i, j := 0, 0; i < len(a) && i < len(b); i, j = i+1, j+1 {
		if diff := a[i] - b[i]; diff != 0 {
			return diff
		}
	}
	return len(a) - len(b)
}
