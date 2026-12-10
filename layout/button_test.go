package layout_test

import (
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestButton_AttachTo(t *testing.T) {
	env := NewEnv()
	hs := layout.NewHStack()
	btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
	require.NoError(t, btn.AttachTo(hs))
	require.ErrorIs(t, btn.AttachTo(hs), layout.ErrAttached)
}

func TestButton_DetachFrom(t *testing.T) {
	t.Run("zero button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		hs := layout.NewHStack()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachTo(vs)
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFrom(hs))
	})

	t.Run("one button", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(env.canvas, 100, 50, color.White))
		_ = btn.AttachTo(vs)
		require.NoError(t, btn.DetachFrom(vs))
		require.ErrorIs(t, layout.ErrNotAttached, btn.DetachFrom(vs))
	})
}
