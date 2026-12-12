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
	require.NoError(t, hs.Attach(btn))
	require.ErrorIs(t, hs.Attach(btn), layout.ErrAttached)
}

func TestButton_AttachToCanvas(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 640, 480))
	c := layout.NewCanvas()
	btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
	require.NoError(t, c.Attach(btn, 0, 0))
	require.ErrorIs(t, c.Attach(btn, 0, 0), layout.ErrAttached)
}

func TestButton_DetachFromStack(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		hs := layout.NewHStack()
		btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
		_ = vs.Attach(btn)
		require.ErrorIs(t, layout.ErrNotAttached, hs.Detach(btn))
	})

	t.Run("one button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
		_ = vs.Attach(btn)
		require.NoError(t, vs.Detach(btn))
		require.ErrorIs(t, layout.ErrNotAttached, vs.Detach(btn))
	})
}

func TestButton_DetachFromCanvas(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
		_ = vs.Attach(btn)
		require.ErrorIs(t, layout.ErrNotAttached, c.Detach(btn))
	})

	t.Run("one button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(i, 100, 50, color.White))
		_ = c.Attach(btn, 0, 0)
		require.NoError(t, c.Detach(btn))
		require.ErrorIs(t, layout.ErrNotAttached, c.Detach(btn))
	})
}
