package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestStack_AttachToStack(t *testing.T) {
	t.Run("self reference", func(t *testing.T) {
		s := layout.NewHStack()
		_, err := s.Attach(s)
		require.ErrorIs(t, err, layout.ErrCircularRef)
	})
	t.Run("circular reference 1", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		_, err := s1.Attach(s2)
		require.NoError(t, err)
		_, err = s2.Attach(s1)
		require.ErrorIs(t, err, layout.ErrCircularRef)
	})

	t.Run("circular reference 2", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		s3 := layout.NewHStack()
		_, err := s2.Attach(s3)
		require.NoError(t, err)
		_, err = s1.Attach(s2)
		require.NoError(t, err)
		_, err = s3.Attach(s1)
		require.ErrorIs(t, err, layout.ErrCircularRef)
	})
}

func TestStack_AttachToCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewHStack()

	_, err := c1.Attach(s2, 0, 0)
	require.NoError(t, err)
	_, err = c1.Attach(s2, 0, 0)
	require.ErrorIs(t, err, layout.ErrAlreadyAttached)
}

func TestStack_DetachFromCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewVStack()

	s2Detach, err := c1.Attach(s2, 0, 0)
	require.NoError(t, err)
	require.NoError(t, s2Detach())
	require.ErrorIs(t, s2Detach(), layout.ErrNotAttached)
}

func TestStack_Add(t *testing.T) {
	t.Run("remove twice", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		s := layout.NewHStack()
		remove := s.Add(NewRectangle(i, 50, 50, color.White))
		require.NoError(t, remove())
		require.ErrorIs(t, remove(), layout.ErrNotAttached)
	})
}
