package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestButton_AttachToStack(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 640, 480))
	hs := layout.NewHStack()
	btn := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
	btn.AttachToStack(hs)
	test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { btn.AttachToStack(hs) })
}

func TestButton_AttachToCanvas(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 640, 480))
	c := layout.NewCanvas()
	btn := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
	btn.AttachToCanvas(c, 0, 0)
	test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { btn.AttachToCanvas(c, 0, 0) })
}

func TestButton_DetachFromStack(t *testing.T) {
	t.Run("one button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		btn := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
		btnDetach := btn.AttachToStack(vs)
		require.True(t, btnDetach())
		require.False(t, btnDetach())
	})
}

func TestButton_DetachFromCanvas(t *testing.T) {
	t.Run("one button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		c := layout.NewCanvas()
		btn := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
		btnDetach := btn.AttachToCanvas(c, 0, 0)
		require.True(t, btnDetach())
		require.False(t, btnDetach())
	})
}
