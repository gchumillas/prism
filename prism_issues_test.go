//go:build issues

package prism_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

// https://github.com/gchumillas/prism/issues/257
func TestIssue257(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	removeFirst := c.Add(test.NewFilledRect(i, 50, 50, color.Black), 0, 0)
	c.Add(test.NewFilledRect(i, 50, 50, color.White), 50, 50)
	c.Render()
	removeFirst()
	regs := layout.CombineRegions(c.Dirty())
	require.Equal(t, []image.Rectangle{
		image.Rect(0, 0, 50, 50),
	}, regs) // fails here
}

// https://github.com/gchumillas/prism/issues/296
func TestIssue296(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	root := layout.NewCanvas()
	removeFirst := root.Add(test.NewFilledRect(i, 50, 50, color.Black), 0, 0)
	removeSecond := root.Add(test.NewFilledRect(i, 50, 50, color.Black), 50, 50)
	root.Render()

	removeFirst()
	regs := layout.CombineRegions(root.Dirty())
	root.Render()
	require.Equal(t, []image.Rectangle{
		image.Rect(0, 0, 50, 50),
	}, regs)

	removeSecond()
	regs = layout.CombineRegions(root.Dirty())
	require.Equal(t, []image.Rectangle{
		image.Rect(50, 50, 100, 100),
	}, regs)
}
