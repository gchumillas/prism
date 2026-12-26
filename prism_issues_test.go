//go:build issues

package prism_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

// https://github.com/gchumillas/prism/issues/257
func TestIssue257(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		removeFirst := c.Add(NewRectangle(i, 50, 50, color.Black), 0, 0)
		c.Add(NewRectangle(i, 50, 50, color.White), 50, 50)
		c.Render()
		removeFirst()
		regs := c.Dirty()
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 50),
		}, regs) // fails here
	})
	t.Run("case 2", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()
		vs.Add(NewRectangle(i, 50, 50, color.Black))
		hs := layout.NewHStack()
		removeWhite := hs.Add(NewRectangle(i, 50, 50, color.White))
		hs.AttachToStack(vs)
		vs.Add(NewRectangle(i, 50, 50, color.Black))
		vs.Render(0, 0)

		removeWhite()
		regs := vs.Dirty(0, 0)
		fmt.Println(regs)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 50, 50, 100),
		}, regs) // fails here
	})
}
