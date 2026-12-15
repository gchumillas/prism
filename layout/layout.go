package layout

import (
	"errors"
	"image"
	"reflect"
	"sync/atomic"
)

var (
	ErrAlreadyAttached = errors.New("already attached")
	ErrNotAttached     = errors.New("not attached")
	ErrCircularRef     = errors.New("circular reference")
	ErrNeedsRender     = errors.New("call Render() first")
	ErrNotStackable    = errors.New("cannot be stacked")
)

type Widget interface {
	DirtyRegions(x, y int) []image.Rectangle
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
	Footprint() []uint64
}

type layout interface {
	hasDescendant(layout) bool
}

type attacher interface {
	attachToCanvas(parent *Canvas, x, y int) error
	attachToStack(parent *Stack) error
	detachFromCanvas(parent *Canvas) error
	detachFromStack(parent *Stack) error
}

type button interface {
	place(x, y int)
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
}

var curId atomic.Uint64

func nextId() int {
	return int(curId.Add(1))
}
