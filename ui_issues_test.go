//go:build issues

package prism_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
)

// https://github.com/gchumillas/prism/issues/238
func TestIssue238(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()

	// background and foreground rectangles
	bgRec := NewRectangle(i, 100, 100, color.Black)
	fgRec := NewRectangle(i, 100, 100, color.Black)

	// both rectangles overlaps at (50, 50)-(100, 100)
	c.Add(bgRec, 0, 0)
	c.Add(fgRec, 50, 50)
	c.Render()

	// changes the background rectangle color
	bgRec.fillColor = color.White
	c.Render()

	// the rectangle (55, 55) - (90, 90) is inside the foreground rectangle
	// therefore it should be black
	test.RectIsColor(t, i, 55, 55, 90, 90, color.Black) // fails here
}
