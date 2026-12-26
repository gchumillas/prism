package layout

import (
	"errors"
	"image"
	"reflect"
	"slices"
	"sync/atomic"
)

var (
	// TODO: rename to ErrAttached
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
	// Used to determine whether a widget needs to be repainted.
	Footprint() []uint64
}

type layout interface {
	hasDescendant(layout) bool
}

type button interface {
	place(x, y, order int)
}

type sizer interface {
	Size() image.Point
}

type entry struct {
	sizer
	id int
}

type entryWithPos struct {
	sizer
	id  int
	pos image.Point
}

type childState struct {
	pos          image.Point
	regs         []image.Rectangle
	typ          reflect.Type
	footprint    []uint64
	needsRepaint bool
}

type stackContext struct {
	prevChildStatesIdx int
	prevChildStates    []childState
	traversedIndices   []int
}

func (sc *stackContext) childStateAt(x, y int) (_ *childState, index int) {
	pos := image.Pt(x, y)
	for i := range sc.prevChildStates {
		cs := &sc.prevChildStates[i]
		if cs.pos == pos {
			return cs, i
		}
	}
	return nil, -1
}

func (sc *stackContext) removeDiscarded() {
	for i := 0; i < len(sc.prevChildStates); {
		if !slices.Contains(sc.traversedIndices, i) {
			sc.prevChildStates = slices.Delete(sc.prevChildStates, i, i+1)
			continue
		}
		i++
	}
}

func (sc *stackContext) discardedRegs() (dirtyRegs []image.Rectangle) {
	for i, child := range sc.prevChildStates {
		if !slices.Contains(sc.traversedIndices, i) {
			dirtyRegs = append(dirtyRegs, child.regs...)
		}
	}
	return
}

var curId atomic.Uint64

func nextId() int {
	return int(curId.Add(1))
}
