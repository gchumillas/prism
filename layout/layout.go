package layout

import (
	"errors"
	"image"
)

var (
	ErrAttached    = errors.New("already attached to another stack")
	ErrNotAttached = errors.New("not found or already detached from the stack")
	ErrCircularRef = errors.New("circular reference")
	ErrNeedsRender = errors.New("call Render() first")
)

type Widget interface {
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
	Footprint() []uint64
}

type Layout interface {
	Size() image.Point
	attachedTo(Layout) (Layout, error)
	isOutdated() bool
	hasDescendant(Layout) bool
}
