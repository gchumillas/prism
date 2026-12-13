package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestButton_AttachToStack(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 640, 480))
	hs := layout.NewHStack()
	btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
	_, err := hs.Attach(btn)
	require.NoError(t, err)
	_, err = hs.Attach(btn)
	require.ErrorIs(t, err, layout.ErrAlreadyAttached)
}

func TestButton_AttachToCanvas(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 640, 480))
	c := layout.NewCanvas()
	btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
	_, err := c.Attach(btn, 0, 0)
	require.NoError(t, err)
	_, err = c.Attach(btn, 0, 0)
	require.ErrorIs(t, err, layout.ErrAlreadyAttached)
}

func TestButton_DetachFromStack(t *testing.T) {
	t.Run("one button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
		btnDetach, _ := vs.Attach(btn)
		require.NoError(t, btnDetach())
		require.ErrorIs(t, btnDetach(), layout.ErrNotAttached)
	})
}

func TestButton_DetachFromCanvas(t *testing.T) {
	t.Run("one button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
		btnDetach, _ := c.Attach(btn, 0, 0)
		require.NoError(t, btnDetach())
		require.ErrorIs(t, btnDetach(), layout.ErrNotAttached)
	})
}
