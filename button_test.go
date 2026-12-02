package prism_test

import (
	"image/color"
	"testing"

	"github.com/gchumillas/prism"
	"github.com/stretchr/testify/require"
)

func TestButton_AttachTo(t *testing.T) {
	env := NewEnv()
	hs := prism.NewHStack()
	btn := prism.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
	require.NoError(t, btn.AttachTo(hs))
	require.ErrorIs(t, btn.AttachTo(hs), prism.ErrAttached)
}

func TestButton_DetachFrom(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		env := NewEnv()
		vs := prism.NewVStack()
		hs := prism.NewHStack()
		btn := prism.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachTo(vs)
		require.ErrorIs(t, prism.ErrNotAttached, btn.DetachFrom(hs))
	})

	t.Run("one button", func(t *testing.T) {
		env := NewEnv()
		vs := prism.NewVStack()
		btn := prism.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachTo(vs)
		require.NoError(t, btn.DetachFrom(vs))
		require.ErrorIs(t, prism.ErrNotAttached, btn.DetachFrom(vs))
	})
}
