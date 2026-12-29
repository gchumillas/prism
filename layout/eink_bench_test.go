package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func BenchmarkStack_Render(b *testing.B) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	hs := layout.NewHStack()
	btn := layout.NewButton(test.NewFilledRect(i, 200, 100, color.Black))

	// attach the button and verify that the area occupied by it needs to be refreshed
	btnDetach := btn.AttachToStack(hs)
	regs := hs.Dirty(0, 0)
	hs.Render(0, 0)
	require.Equal(b, []image.Rectangle{image.Rect(0, 0, 200, 100)}, regs)

	// re-attach the button and verify that the area occupied by it does not need to be refreshed,
	// since it is the same button in the same position
	btnDetach()
	btnDetach = btn.AttachToStack(hs)
	regs = hs.Dirty(0, 0)
	hs.Render(0, 0)
	require.Empty(b, regs)

	// even if the area occupied by the button does not need to be refreshed,
	// the `Render()` method might still repaint it, which is unnecessary
	for b.Loop() {
		btnDetach()
		btnDetach = btn.AttachToStack(hs)
		hs.Render(0, 0)
	}
}

func BenchmarkCanvas_Render(b *testing.B) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	c.Add(test.NewFilledRect(i, 200, 100, color.Black), 0, 0)

	// render and verify that the area occupied by the rectangle needs to be refreshed
	regs := c.Dirty()
	c.Render()
	require.Equal(b, []image.Rectangle{image.Rect(0, 0, 200, 100)}, regs)

	// re-render and verify that the area occupied by the rectangle does not need to be refreshed,
	// since it is the same rectangle in the same position
	regs = c.Dirty()
	c.Render()
	require.Empty(b, regs)

	// even if the area occupied by the rectangle does not need to be refreshed,
	// the `Render()` method might still repaint it, which is unnecessary
	for b.Loop() {
		c.Render()
	}
}
