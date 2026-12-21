//go:build issues

package prism_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

// https://github.com/gchumillas/prism/issues/257
func TestIssue257(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	firstRemove := c.Add(NewRectangle(i, 50, 50, color.Black), 0, 0)
	c.Add(NewRectangle(i, 50, 50, color.White), 50, 50)
	c.Render()
	firstRemove() // remove first square
	regs := c.Dirty()
	require.Equal(t, []image.Rectangle{image.Rect(0, 0, 50, 50)}, regs)
}

// https://github.com/gchumillas/prism/issues/280#issuecomment-7918878933
func TestIssue280_1(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	vs := layout.NewVStack()
	btn := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
	btn.AttachToStack(vs)
	detachVs := vs.AttachToCanvas(c, 0, 0)

	// btn is clickable
	c.Render()
	_, ok := btn.Contains(50, 50)
	require.True(t, ok)
	detachVs()

	// btn is no longer clickable, since the parent stack was detached
	_, ok = btn.Contains(50, 50)
	require.False(t, ok)
}
