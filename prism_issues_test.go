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
	regs := c.Damage()
	require.Equal(t, []image.Rectangle{image.Rect(0, 0, 50, 50)}, regs)
}
