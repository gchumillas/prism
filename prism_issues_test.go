//go:build issues

package prism_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
)

// https://github.com/gchumillas/prism/issues/315
func TestIssue315(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	root := layout.NewCanvas()
	root.Add(test.NewFilledRect(i, 100, 100, color.Black), 0, 0)
	removeSecond := root.Add(test.NewFilledRect(i, 100, 100, color.White), 50, 50)
	root.Render()

	removeSecond()
	regs := layout.CombineRegions(root.Dirty())
	test.ClearRegs(i, regs)
	root.Render()
	// the first block is repainted
	test.PointIsColor(t, i, 75, 75, color.Black)
}
