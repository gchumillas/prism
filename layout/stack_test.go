package layout_test

import (
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestStack_AttachToStack(t *testing.T) {
	t.Run("self reference", func(t *testing.T) {
		s := layout.NewHStack()
		require.ErrorIs(t, s.Attach(s), layout.ErrCircularRef)
	})
	t.Run("circular reference 1", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		require.NoError(t, s1.Attach(s2))
		require.ErrorIs(t, s2.Attach(s1), layout.ErrCircularRef)
	})

	t.Run("circular reference 2", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		s3 := layout.NewHStack()
		require.NoError(t, s2.Attach(s3))
		require.NoError(t, s1.Attach(s2))
		require.ErrorIs(t, s3.Attach(s1), layout.ErrCircularRef)
	})
}

// TODO: refactor this test
// func TestVStack_Remove(t *testing.T) {
// 	t.Run("zero items", func(t *testing.T) {
// 		vs := layout.NewVStack()
// 		require.Equal(t, vs.Remove(nil), 0)
// 	})

// 	t.Run("one item", func(t *testing.T) {
// 		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
// 		vs := layout.NewVStack()
// 		r := NewRectangle(i, 100, 50, color.White)
// 		vs.Add(r)
// 		require.Equal(t, vs.Remove(r), 1)
// 	})

// 	t.Run("two items", func(t *testing.T) {
// 		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
// 		vs := layout.NewVStack()
// 		r := NewRectangle(i, 100, 50, color.White)
// 		vs.Add(r)
// 		vs.Add(r)
// 		require.Equal(t, vs.Remove(r), 2)
// 	})
// }

func TestStack_AttachToCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewHStack()

	require.NoError(t, c1.Attach(s2, 0, 0))
	require.ErrorIs(t, c1.Attach(s2, 0, 0), layout.ErrAttached)
}

func TestStack_DetachFromCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewVStack()

	require.ErrorIs(t, c1.Detach(s2), layout.ErrNotAttached)
	require.NoError(t, c1.Attach(s2, 0, 0))
	require.NoError(t, c1.Detach(s2))
	require.ErrorIs(t, c1.Detach(s2), layout.ErrNotAttached)
}
