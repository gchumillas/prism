package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestStack_AttachToStack(t *testing.T) {
	t.Run("self reference", func(t *testing.T) {
		s := layout.NewHStack()
		test.PanicsWithErrorIs(t, layout.ErrCircularRef, func() { s.AttachToStack(s) })
	})
	t.Run("circular reference 1", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		s2.AttachToStack(s1)
		test.PanicsWithErrorIs(t, layout.ErrCircularRef, func() { s1.AttachToStack(s2) })
	})

	t.Run("circular reference 2", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		s3 := layout.NewHStack()
		s3.AttachToStack(s2)
		s2.AttachToStack(s1)
		test.PanicsWithErrorIs(t, layout.ErrCircularRef, func() { s1.AttachToStack(s3) })
	})
	t.Run("duplicate stack attachment", func(t *testing.T) {
		s1 := layout.NewHStack()
		s2 := layout.NewVStack()
		s2.AttachToStack(s1)
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { s2.AttachToStack(s1) })
	})
}

func TestStack_AttachToCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewHStack()

	s2.AttachToCanvas(c1, 0, 0)
	test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { s2.AttachToCanvas(c1, 0, 0) })
}

func TestStack_DetachFromCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	s2 := layout.NewVStack()

	s2Detach := s2.AttachToCanvas(c1, 0, 0)
	require.True(t, s2Detach())
	require.False(t, s2Detach())
}

func TestStack_Add(t *testing.T) {
	t.Run("remove twice", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		s := layout.NewHStack()
		remove := s.Add(test.NewFilledRect(i, 50, 50, color.White))
		require.True(t, remove())
		require.False(t, remove())
	})
}

func TestStack_Dirty(t *testing.T) {
	t.Run("do not change the button position", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		tests := []struct {
			stack *layout.Stack
		}{
			{layout.NewHStack()},
			{layout.NewVStack()},
		}
		for _, test := range tests {
			btn := layout.NewButton(NewBox(i, 0, 0, 50, 50, color.White))
			btn.AttachToStack(test.stack)
			test.stack.Dirty(200, 200) // does not change the button position
			_, ok := btn.Contains(250, 225)
			require.False(t, ok)
		}
	})
	t.Run("is idempotent", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		root := layout.NewHStack()
		root.Add(test.NewFilledRect(i, 50, 50, color.Black))
		inner := layout.NewVStack()
		inner.Add(test.NewFilledRect(i, 50, 50, color.Black))
		inner.AttachToStack(root)

		// produces the same result after calling multiple times
		for range 2 {
			regs := root.Dirty(0, 0)
			require.Equal(t, []image.Rectangle{
				image.Rect(0, 0, 50, 50),
				image.Rect(50, 0, 100, 50),
			}, regs)
			regs = layout.CombineRegions(regs)
			require.Equal(t, []image.Rectangle{
				image.Rect(0, 0, 100, 50),
			}, regs)
		}

		// Render is not a pure function
		root.Render(0, 0)
		regs := root.Dirty(0, 0)
		require.Empty(t, regs)
	})
}
