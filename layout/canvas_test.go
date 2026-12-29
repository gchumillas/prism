package layout_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

type rect struct {
	width     int
	height    int
	fillColor color.Color
}

func newRect(w, h int, c ...color.Color) *rect {
	r := &rect{width: w, height: h, fillColor: color.Transparent}
	for _, fillColor := range c {
		r.fillColor = fillColor
	}
	return r
}

func (r *rect) Dirty(x, y int) []image.Rectangle {
	return []image.Rectangle{image.Rect(x, y, x+r.width, y+r.height)}
}

func (r *rect) Render(x, y int) {}

func (r *rect) Size() image.Point {
	return image.Pt(r.width, r.height)
}

func (r *rect) Footprint() []uint64 {
	red, green, blue, alpha := r.fillColor.RGBA()
	return []uint64{uint64(r.width), uint64(r.height), uint64(red), uint64(green), uint64(blue), uint64(alpha)}
}

type renderSpy[T layout.Widget] struct {
	content  T
	rendered bool
}

func spy[T layout.Widget](w T) *renderSpy[T]              { return &renderSpy[T]{content: w} }
func (rs *renderSpy[T]) Dirty(x, y int) []image.Rectangle { return rs.content.Dirty(x, y) }
func (rs *renderSpy[T]) Render(x, y int)                  { rs.rendered = true }
func (rs *renderSpy[T]) Size() image.Point                { return rs.content.Size() }
func (rs *renderSpy[T]) Footprint() []uint64              { return rs.content.Footprint() }

func (rs *renderSpy[T]) wasRendered() bool {
	rendered := rs.rendered
	rs.rendered = false
	return rendered
}

func TestCanvas_Size(t *testing.T) {
	type rectangleWithPos struct {
		*test.Rectangle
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
				{test.NewRectangle(i, 100, 100, color.White), image.Pt(0, 0)},
				{test.NewRectangle(i, 150, 100, color.White), image.Pt(50, 50)},
			},
			image.Pt(200, 150),
		},
		{
			"disjoint rectangles",
			[]rectangleWithPos{
				{test.NewRectangle(i, 50, 50, color.White), image.Pt(0, 0)},
				{test.NewRectangle(i, 100, 100, color.White), image.Pt(100, 100)},
			},
			image.Pt(200, 200),
		},
		{
			"adjacent rectangles",
			[]rectangleWithPos{
				{test.NewRectangle(i, 100, 50, color.White), image.Pt(0, 0)},
				{test.NewRectangle(i, 50, 50, color.White), image.Pt(100, 50)},
			},
			image.Pt(150, 100),
		},
		{
			"mixed rectangles",
			[]rectangleWithPos{
				{test.NewRectangle(i, 100, 100, color.White), image.Pt(0, 0)},
				{test.NewRectangle(i, 150, 100, color.White), image.Pt(50, 50)},
				{test.NewRectangle(i, 150, 50, color.White), image.Pt(200, 150)},
				{test.NewRectangle(i, 50, 50, color.White), image.Pt(250, -50)},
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
		c2.AttachToCanvas(c1, 0, 0)
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { c2.AttachToCanvas(c1, 0, 0) })
	})
	t.Run("self reference", func(t *testing.T) {
		c := layout.NewCanvas()
		test.PanicsWithErrorIs(t, layout.ErrCircularRef, func() { c.AttachToCanvas(c, 0, 0) })
	})
	t.Run("circular reference 1", func(t *testing.T) {
		c1 := layout.NewCanvas()
		c2 := layout.NewCanvas()
		c2.AttachToCanvas(c1, 0, 0)
		test.PanicsWithErrorIs(t, layout.ErrCircularRef, func() { c1.AttachToCanvas(c2, 0, 0) })
	})

	t.Run("circular reference 2", func(t *testing.T) {
		c1 := layout.NewCanvas()
		c2 := layout.NewCanvas()
		c3 := layout.NewCanvas()
		c3.AttachToCanvas(c2, 0, 0)
		c2.AttachToCanvas(c1, 0, 0)
		test.PanicsWithErrorIs(t, layout.ErrCircularRef, func() { c1.AttachToCanvas(c3, 0, 0) })
	})
}

func TestCanvas_DetachFromCanvas(t *testing.T) {
	c1 := layout.NewCanvas()
	c2 := layout.NewCanvas()

	c2Detach := c2.AttachToCanvas(c1, 0, 0)
	require.True(t, c2Detach())
	require.False(t, c2Detach())
}

func TestCanvas_Add(t *testing.T) {
	t.Run("remove twice", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		remove := c.Add(test.NewRectangle(i, 50, 50, color.White), 0, 0)
		require.True(t, remove())
		require.False(t, remove())
	})
}

func TestCanvas_Dirty(t *testing.T) {
	t.Run("do not change the button position", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		c := layout.NewCanvas()
		btn := layout.NewButton(NewBox(i, 0, 0, 50, 50, color.White))
		btn.AttachToCanvas(c, 200, 200)
		c.Dirty() // does not change the button position
		_, ok := btn.Contains(250, 225)
		require.False(t, ok)
	})
	t.Run("is idempotent", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		root := layout.NewCanvas()
		root.Add(test.NewRectangle(i, 50, 50, color.Black), 0, 0)
		inner := layout.NewVStack()
		inner.Add(test.NewRectangle(i, 50, 50, color.Black))
		inner.AttachToCanvas(root, 50, 0)

		// produces the same result after calling multiple times
		for range 2 {
			regs := root.Dirty()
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
		root.Render()
		regs := root.Dirty()
		require.Empty(t, regs)
	})
}

func TestCanvas_Render(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		r0 := spy(newRect(100, 100))
		r1 := spy(newRect(100, 100))
		r2 := spy(newRect(100, 100))

		// the three rectangles partially overlaps
		c := layout.NewCanvas()
		c.Add(r0, 0, 0)
		c.Add(r1, 50, 50)
		c.Add(r2, 100, 100)
		c.Render()

		// make sure all rectangles are rendered the first time
		require.True(t, r0.wasRendered())
		require.True(t, r1.wasRendered())
		require.True(t, r2.wasRendered())

		// changing r0 re-render r1 and r2
		// since r1 overlaps r0 and r2 overlaps r1
		r0.content.fillColor = color.Black
		c.Render()
		require.True(t, r0.wasRendered()) // re-rendered, since it was modified
		require.True(t, r1.wasRendered()) // re-rendered, since it overlaps r0
		require.True(t, r2.wasRendered()) // re-rendered, since it overlaps r1 wich in turn overlaps r0
	})
	t.Run("case 2", func(t *testing.T) {
		r0 := spy(newRect(100, 100))
		r1 := spy(newRect(100, 100))
		r2 := spy(newRect(100, 100))

		// the three rectangles partially overlaps
		c := layout.NewCanvas()
		c.Add(r0, 0, 0)
		c.Add(r1, 50, 50)
		c.Add(r2, 100, 100)
		c.Render()

		// make sure all rectangles are rendered the first time
		require.True(t, r0.wasRendered())
		require.True(t, r1.wasRendered())
		require.True(t, r2.wasRendered())

		// changing r1 re-render r2, since it oeverlaps r1
		// but it isn't necessary to re-render r0
		r1.content.fillColor = color.Black
		c.Render()
		require.False(t, r0.wasRendered()) // no need to re-render
		require.True(t, r1.wasRendered())  // re-rendered, since it was modified
		require.True(t, r2.wasRendered())  // re-rendered, since it overlaps r1
	})
	t.Run("case 3", func(t *testing.T) {
		r0 := spy(newRect(100, 100))
		r1 := spy(newRect(100, 100))
		r2 := spy(newRect(100, 100))

		// the three rectangles partially overlaps
		c := layout.NewCanvas()
		c.Add(r0, 0, 0)
		c.Add(r1, 50, 50)
		c.Add(r2, 100, 100)
		c.Render()

		// make sure all rectangles are rendered the first time
		require.True(t, r0.wasRendered())
		require.True(t, r1.wasRendered())
		require.True(t, r2.wasRendered())

		// chaning r2 doesn't re-render nor r0 nor r1
		r2.content.fillColor = color.Black
		c.Render()
		require.False(t, r0.wasRendered()) // no need to re-render
		require.False(t, r1.wasRendered()) // no need to re-render
		require.True(t, r2.wasRendered())  // re-rendered, since it was modified
	})
	t.Run("all at once", func(t *testing.T) {
		pos := []image.Point{
			{0, 0}, {50, 50}, // top left rectangles
			{200, 0}, {150, 50}, // top-right rectangle
			{100, 100},          // center rectangle
			{50, 150}, {0, 200}, // bottom-left rectangles
			{150, 150}, {200, 200}, // bottom-right rectangles
		}

		c := layout.NewCanvas()
		var recs []*renderSpy[*rect]
		for _, pos := range pos {
			r := spy(newRect(100, 100))
			c.Add(r, pos.X, pos.Y)
			recs = append(recs, r)
		}
		c.Render()

		for _, r := range recs {
			require.True(t, r.wasRendered())
		}

		// change the rectangle in the center
		recs[4].content.fillColor = color.Black
		c.Render()

		// not re-rendered top-left rectangles
		require.False(t, recs[0].wasRendered())
		require.False(t, recs[1].wasRendered())
		// not re-rendered top-right rectangles
		require.False(t, recs[2].wasRendered())
		require.False(t, recs[3].wasRendered())
		// re-rendered middle rectangle
		require.True(t, recs[4].wasRendered())
		// re-rendered bottom-left rectangles
		require.True(t, recs[5].wasRendered())
		require.True(t, recs[6].wasRendered())
		// re-rendered bottom-right rectangles
		require.True(t, recs[7].wasRendered())
		require.True(t, recs[8].wasRendered())
	})
}
