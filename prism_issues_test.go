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

func TestIssue314(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	black := test.NewFilledRect(i, 100, 100, color.Black)
	white := test.NewFilledRect(i, 50, 50, color.White)

	root := layout.NewCanvas()
	removeBlack := root.Add(black, 0, 0)
	root.Add(white, 0, 0)
	root.Render()

	removeBlack()
	regs := layout.CombineRegions(root.Dirty())
	require.Equal(t, []image.Rectangle{
		image.Rect(0, 0, 100, 100),
	}, regs)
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
