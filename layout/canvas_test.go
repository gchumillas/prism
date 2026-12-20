package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestCanvas_Size(t *testing.T) {
	type rectangleWithPos struct {
		*Rectangle
		image.Point
	}

	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	tests := []struct {
		name string
		recs []rectangleWithPos
		size image.Point
	}{
		{
			"overlapping rectangles",
			[]rectangleWithPos{
				{NewRectangle(i, 100, 100, color.White), image.Pt(0, 0)},
				{NewRectangle(i, 150, 100, color.White), image.Pt(50, 50)},
			},
			image.Pt(200, 150),
		},
		{
			"disjoint rectangles",
			[]rectangleWithPos{
				{NewRectangle(i, 50, 50, color.White), image.Pt(0, 0)},
				{NewRectangle(i, 100, 100, color.White), image.Pt(100, 100)},
			},
			image.Pt(200, 200),
		},
		{
			"adjacent rectangles",
			[]rectangleWithPos{
				{NewRectangle(i, 100, 50, color.White), image.Pt(0, 0)},
				{NewRectangle(i, 50, 50, color.White), image.Pt(100, 50)},
			},
			image.Pt(150, 100),
		},
		{
			"mixed rectangles",
			[]rectangleWithPos{
				{NewRectangle(i, 100, 100, color.White), image.Pt(0, 0)},
				{NewRectangle(i, 150, 100, color.White), image.Pt(50, 50)},
				{NewRectangle(i, 150, 50, color.White), image.Pt(200, 150)},
				{NewRectangle(i, 50, 50, color.White), image.Pt(250, -50)},
			},
			image.Pt(350, 250),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := layout.NewCanvas()
			for _, rec := range test.recs {
				c.Add(rec.Rectangle, rec.X, rec.Y)
			}
			require.Equal(t, test.size, c.Size())
		})
	}
}

func TestCanvas_AttachToCanvas(t *testing.T) {
	t.Run("already attached", func(t *testing.T) {
		c1 := layout.NewCanvas()
		c2 := layout.NewCanvas()
		_, err := c2.AttachToCanvas(c1, 0, 0)
		require.NoError(t, err)
		require.PanicsWithValue(t, layout.ErrAlreadyAttached, func() { _, _ = c2.AttachToCanvas(c1, 0, 0) })
	})
	t.Run("self reference", func(t *testing.T) {
		c := layout.NewCanvas()
		require.PanicsWithValue(t, layout.ErrCircularRef, func() { _, _ = c.AttachToCanvas(c, 0, 0) })
	})
	t.Run("circular reference 1", func(t *testing.T) {
		c1 := layout.NewCanvas()
		c2 := layout.NewCanvas()
		_, err := c2.AttachToCanvas(c1, 0, 0)
		require.NoError(t, err)
		require.PanicsWithValue(t, layout.ErrCircularRef, func() { _, _ = c1.AttachToCanvas(c2, 0, 0) })
	})

	t.Run("circular reference 2", func(t *testing.T) {
		c1 := layout.NewCanvas()
		c2 := layout.NewCanvas()
		c3 := layout.NewCanvas()
		_, err := c3.AttachToCanvas(c2, 0, 0)
		require.NoError(t, err)
		_, err = c2.AttachToCanvas(c1, 0, 0)
		require.NoError(t, err)
		require.PanicsWithValue(t, layout.ErrCircularRef, func() { _, _ = c1.AttachToCanvas(c3, 0, 0) })
	})
}

func TestCanvas_DetachFromCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	c2 := layout.NewCanvas()

	c2Detach, err := c2.AttachToCanvas(c1, 0, 0)
	require.NoError(t, err)
	require.True(t, c2Detach())
	require.False(t, c2Detach())
}

func TestCanvas_Add(t *testing.T) {
	t.Run("remove twice", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		remove := c.Add(NewRectangle(i, 50, 50, color.White), 0, 0)
		require.True(t, remove())
		require.False(t, remove())
	})
}

func TestCanvas_Damage(t *testing.T) {
	t.Run("do not change the button position", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		c := layout.NewCanvas()
		btn := layout.NewButton(NewBox(i, 0, 0, 50, 50, color.White))
		_, _ = btn.AttachToCanvas(c, 200, 200)
		c.Damage() // does not change the button position
		_, ok := btn.Contains(250, 225)
		require.False(t, ok)
	})
	t.Run("is idempotent", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		root := layout.NewCanvas()
		root.Add(NewRectangle(i, 50, 50, color.Black), 0, 0)
		inner := layout.NewVStack()
		inner.Add(NewRectangle(i, 50, 50, color.Black))
		_, _ = inner.AttachToCanvas(root, 50, 0)

		// produces the same result after calling multiple times
		for range 2 {
			regs := root.Damage()
			require.Equal(t, []image.Rectangle{
				image.Rect(0, 0, 100, 50),
			}, regs)
		}

		// Render is not a pure function
		root.Render()
		regs := root.Damage()
		require.Empty(t, regs)
	})
}
