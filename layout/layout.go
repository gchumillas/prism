package layout

import (
	"errors"
	"image"
	"reflect"
	"sync/atomic"
)

var (
	ErrAlreadyAttached = errors.New("already attached")
	ErrNeedsRender     = errors.New("call Render() first")
)

type Widget interface {
	Damage(x, y int) []image.Rectangle
	Render(x, y int)
	Size() image.Point
	Footprint() []uint64
}

type layout interface {
	hasDescendant(layout) bool
}

type CanvasAttacher interface {
	AttachToCanvas(parent *Canvas, x, y int) (detach func() bool, _ error)
}

type StackAttacher interface {
	AttachToStack(parent *Stack) (detach func() bool, _ error)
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
}

var curId atomic.Uint64

func nextId() int {
	return int(curId.Add(1))
}
