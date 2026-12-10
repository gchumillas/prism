//go:build issues

package prism_test

import (
	"image"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

type UncomparableWidget []int // slices are not comparable

func (csw UncomparableWidget) Render(x, y int) []image.Rectangle { return nil }
func (csw UncomparableWidget) Size() image.Point                 { return image.Point{} }
func (csw UncomparableWidget) Footprint() []uint64               { return nil }

// https://github.com/gchumillas/prism/issues/146
func Test146(t *testing.T) {
	s := layout.NewHStack()
	csw := UncomparableWidget{}
	s.Add(csw)
	require.NotPanics(t, func() { s.Remove(csw) })
}
