package layout_test

import (
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestButton_AttachToStack(t *testing.T) {
	env := NewEnv()
	hs := layout.NewHStack()
	btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
	require.NoError(t, btn.AttachToStack(hs))
	require.ErrorIs(t, btn.AttachToStack(hs), layout.ErrAttached)
}

func TestButton_AttachToCanvas(t *testing.T) {
	env := NewEnv()
	c := layout.NewCanvas()
	btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
	require.NoError(t, btn.AttachToCanvas(c, 0, 0))
	require.ErrorIs(t, btn.AttachToCanvas(c, 0, 0), layout.ErrAttached)
}

func TestButton_DetachFromStack(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		hs := layout.NewHStack()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachToStack(vs)
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromStack(hs))
	})

	t.Run("one button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachToStack(vs)
		require.NoError(t, btn.DetachFromStack(vs))
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromStack(vs))
	})
}

func TestButton_DetachFromCanvas(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachToStack(vs)
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromCanvas(c))
	})

	t.Run("one button", func(t *testing.T) {
		env := NewEnv()
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachToCanvas(c, 0, 0)
		require.NoError(t, btn.DetachFromCanvas(c))
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromCanvas(c))
	})
}
