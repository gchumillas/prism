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
	require.NoError(t, hs.Attach(btn))
	require.ErrorIs(t, hs.Attach(btn), layout.ErrAttached)
}

func TestButton_AttachToCanvas(t *testing.T) {
	env := NewEnv()
	c := layout.NewCanvas()
	btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
	require.NoError(t, c.Attach(btn, 0, 0))
	require.ErrorIs(t, c.Attach(btn, 0, 0), layout.ErrAttached)
}

func TestButton_DetachFromStack(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		hs := layout.NewHStack()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = vs.Attach(btn)
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromStack(hs))
	})

	t.Run("one button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = vs.Attach(btn)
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
		_ = vs.Attach(btn)
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromCanvas(c))
	})

	t.Run("one button", func(t *testing.T) {
		env := NewEnv()
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = c.Attach(btn, 0, 0)
		require.NoError(t, btn.DetachFromCanvas(c))
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFromCanvas(c))
	})
}
