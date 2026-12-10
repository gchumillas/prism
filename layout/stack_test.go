package layout_test

import (
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestStack_AttachToStack(t *testing.T) {
	t.Run("self reference", func(t *testing.T) {
		s := layout.NewHStack()
		require.ErrorIs(t, s.AttachToStack(s), layout.ErrCircularRef)
	})
	t.Run("circular reference 1", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		require.NoError(t, s2.AttachToStack(s1))
		require.ErrorIs(t, s1.AttachToStack(s2), layout.ErrCircularRef)
	})

	t.Run("circular reference 2", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		s3 := layout.NewHStack()
		require.NoError(t, s3.AttachToStack(s2))
		require.NoError(t, s2.AttachToStack(s1))
		require.ErrorIs(t, s1.AttachToStack(s3), layout.ErrCircularRef)
	})
}

func TestVStack_Remove(t *testing.T) {
	t.Run("zero items", func(t *testing.T) {
		vs := layout.NewVStack()
		require.Equal(t, vs.Remove(nil), 0)
	})

	t.Run("one item", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		r := NewRectangle(env.canvas, 100, 50, color.White)
		vs.Add(r)
		require.Equal(t, vs.Remove(r), 1)
	})

	t.Run("two items", func(t *testing.T) {
		env := NewEnv()
		vs := layout.NewVStack()
		r := NewRectangle(env.canvas, 100, 50, color.White)
		vs.Add(r)
		vs.Add(r)
		require.Equal(t, vs.Remove(r), 2)
	})
}

func TestStack_AttachToCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewHStack()

	require.NoError(t, s2.AttachToCanvas(c1, 0, 0))
	require.ErrorIs(t, s2.AttachToCanvas(c1, 0, 0), layout.ErrAttached)
}

func TestStack_DetachFromCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewVStack()

	require.ErrorIs(t, s2.DetachFromCanvas(c1), layout.ErrNotAttached)
	require.NoError(t, s2.AttachToCanvas(c1, 0, 0))
	require.NoError(t, s2.DetachFromCanvas(c1))
	require.ErrorIs(t, s2.DetachFromCanvas(c1), layout.ErrNotAttached)
}
