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

// https://github.com/gchumillas/prism/issues/259
func TestIssue259(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	btn1 := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
	btn2 := layout.NewButton(NewRectangle(i, 100, 100, color.White))
	_, _ = c.Attach(btn1, 0, 0)
	_, _ = c.Attach(btn2, 0, 0)
	c.Render()

	// btn1 shouldn't be clickable, since it is covered by btn2
	require.False(t, btn1.Contains(50, 50))
}
