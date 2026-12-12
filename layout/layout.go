package layout

import (
	"errors"
	"image"
	"sync/atomic"
)

var (
	ErrAttached     = errors.New("already attached to another stack")
	ErrNotAttached  = errors.New("not found or already detached from the stack")
	ErrCircularRef  = errors.New("circular reference")
	ErrNeedsRender  = errors.New("call Render() first")
	ErrNotStackable = errors.New("cannot be stacked")
)

type Widget interface {
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
	Footprint() []uint64
}

type layout interface {
	hasDescendant(layout) bool
}

type Attachable interface {
	attachToCanvas(parent *Canvas, x, y int) error
	attachToStack(parent *Stack) error
}

type Detachable interface {
	detachFromCanvas(parent *Canvas) error
	detachFromStack(parent *Stack) error
}

type entry struct {
	sized
	id int
}

var curId atomic.Uint64

func nextId() int {
	return int(curId.Add(1))
}
