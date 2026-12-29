package layout_test

import (
	"hash/maphash"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

var seed = maphash.MakeSeed()

type Box struct {
	canvas draw.Image
	image.Rectangle
	color color.Color
}

func NewBox(canvas draw.Image, x0, y0, x1, y1 int, c color.Color) *Box {
	return &Box{
		canvas:    canvas,
		Rectangle: image.Rect(x0, y0, x1, y1),
		color:     c,
	}
}

func (r *Box) Footprint() []uint64 {
	return []uint64{uint64(r.Dx()), uint64(r.Dy()), maphash.Comparable(seed, r.color)}
}

func (r *Box) Render(x, y int) {
	pos := image.Pt(x, y)
	r.Rectangle = image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	draw.Draw(r.canvas, r.Rectangle, image.NewUniform(r.color), image.Pt(0, 0), draw.Src)
}

func (r *Box) Dirty(x, y int) (dirtyRegs []image.Rectangle) {
	pos := image.Pt(x, y)
	r.Rectangle = image.Rectangle{Min: pos, Max: pos.Add(r.Size())}
	return []image.Rectangle{r.Rectangle}
}

func (r *Box) Size() image.Point {
	return r.Rectangle.Size()
}

type SuperBox struct {
	*Box
}

func NewSuperBox(canvas draw.Image, x0, y0, x1, y1 int, c color.Color) *SuperBox {
	return &SuperBox{Box: NewBox(canvas, x0, y0, x1, y1, c)}
}

func BenchmarkStack_Render(b *testing.B) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	hs := layout.NewHStack()
	btn := layout.NewButton(test.NewFilledRect(i, 200, 100, color.Black))

	// attach the button and verify that the area occupied by it needs to be refreshed
	btnDetach := btn.AttachToStack(hs)
	regs := layout.CombineRegions(hs.Dirty(0, 0))
	hs.Render(0, 0)
	require.Equal(b, []image.Rectangle{image.Rect(0, 0, 200, 100)}, regs)

	// re-attach the button and verify that the area occupied by it does not need to be refreshed,
	// since it is the same button in the same position
	btnDetach()
	btnDetach = btn.AttachToStack(hs)
	regs = hs.Dirty(0, 0)
	hs.Render(0, 0)
	require.Empty(b, regs)

	// even if the area occupied by the button does not need to be refreshed,
	// the `Render()` method might still repaint it, which is unnecessary
	for b.Loop() {
		btnDetach()
		btnDetach = btn.AttachToStack(hs)
		hs.Render(0, 0)
	}
}

func BenchmarkCanvas_Render(b *testing.B) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	c.Add(test.NewFilledRect(i, 200, 100, color.Black), 0, 0)

	// render and verify that the area occupied by the rectangle needs to be refreshed
	regs := layout.CombineRegions(c.Dirty())
	c.Render()
	require.Equal(b, []image.Rectangle{image.Rect(0, 0, 200, 100)}, regs)

	// re-render and verify that the area occupied by the rectangle does not need to be refreshed,
	// since it is the same rectangle in the same position
	regs = layout.CombineRegions(c.Dirty())
	c.Render()
	require.Empty(b, regs)

	// even if the area occupied by the rectangle does not need to be refreshed,
	// the `Render()` method might still repaint it, which is unnecessary
	for b.Loop() {
		c.Render()
	}
}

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

func TestHStack_DetachFromStack(t *testing.T) {
	vs := layout.NewVStack()
	hs := layout.NewHStack()
	hsDetach := hs.AttachToStack(vs)
	require.True(t, hsDetach())
	require.False(t, hsDetach())
}

func TestHStack_Render(t *testing.T) {
	t.Run("full paint", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 150, color.Gray{Y: 100}),
			test.NewFilledRect(i, 150, 50, color.Gray{Y: 150}),
			test.NewFilledRect(i, 100, 100, color.Gray{Y: 200}),
		}

		hs := layout.NewHStack()
		hs.Gap = 10
		for _, r := range recs {
			hs.Add(r)
		}

		regs := layout.CombineRegions(hs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 150),
			image.Rect(60, 0, 210, 50),
			image.Rect(220, 0, 320, 100),
		}, regs)
		size := hs.Size()
		require.Equal(t, image.Pt(320, 150), size)
	})

	t.Run("nested items", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))

		r := test.NewFilledRect(i, 50, 100, color.Gray{Y: 100})
		hs1 := layout.NewHStack()
		hs2 := layout.NewHStack()
		hs2.AttachToStack(hs1)
		hs2.Add(r)

		regs := layout.CombineRegions(hs1.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 100),
		}, regs)
	})

	// diff painting
	// deleting an item returns the ghost regions to the right
	t.Run("diff/remove item", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 100, color.Gray{Y: 100}),
		}

		hs := layout.NewHStack()
		var recs0Remove func() bool
		for i, r := range recs {
			if i > 0 {
				hs.Add(r)
			} else {
				recs0Remove = hs.Add(r)
			}
		}

		hs.Render(0, 0)
		recs0Remove()
		regs := layout.CombineRegions(hs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 100),
		}, regs)
	})

	// calling Render() twice returns an empty slice
	t.Run("diff/call twice", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 150, color.Gray{Y: 100}),
			test.NewFilledRect(i, 150, 50, color.Gray{Y: 150}),
			test.NewFilledRect(i, 100, 100, color.Gray{Y: 200}),
		}

		hs := layout.NewHStack()
		hs.Gap = 10
		for _, r := range recs {
			hs.Add(r)
		}

		hs.Render(0, 0)
		regs := layout.CombineRegions(hs.Dirty(0, 0)) // call Render() without changes
		require.Empty(t, regs)
	})

	// changing item height only returns the region of that item
	t.Run("diff/change item height", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 150, color.Gray{Y: 100}),
			test.NewFilledRect(i, 150, 50, color.Gray{Y: 150}),
			test.NewFilledRect(i, 100, 100, color.Gray{Y: 200}),
		}

		hs := layout.NewHStack()
		for _, r := range recs {
			hs.Add(r)
		}

		hs.Render(0, 0)
		recs[1].Height += 50 // changing the height does'n affect others
		regs := layout.CombineRegions(hs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(50, 0, 200, 100)}, regs)
	})

	// changing the item width returns the region of that item and the others
	t.Run("diff/change item width", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 150, color.Gray{Y: 100}),
			test.NewFilledRect(i, 150, 50, color.Gray{Y: 150}),
			test.NewFilledRect(i, 100, 100, color.Gray{Y: 200}),
		}

		hs := layout.NewHStack()
		for _, r := range recs {
			hs.Add(r)
		}

		hs.Render(0, 0)
		recs[1].Width -= 50 // changing the width shift the rest of the items
		regs := layout.CombineRegions(hs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 300, 50),
			image.Rect(150, 50, 300, 100),
		}, regs)
	})

	// deleting an item return the regions of the remaining items and the ghost region
	t.Run("diff/delete item", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 150, color.Gray{Y: 100}),
			test.NewFilledRect(i, 150, 50, color.Gray{Y: 150}),
			test.NewFilledRect(i, 100, 100, color.Gray{Y: 200}),
		}

		hs := layout.NewHStack()
		var recs0Remove func() bool
		for i, r := range recs {
			if i > 0 {
				hs.Add(r)
			} else {
				recs0Remove = hs.Add(r)
			}
		}

		hs.Render(0, 0)
		recs0Remove()
		regs := layout.CombineRegions(hs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 300, 50),
			image.Rect(0, 50, 50, 150),
			image.Rect(150, 50, 300, 100),
		}, regs)
	})

	// items with the same footprint are not repainted
	t.Run("diff/same footprint", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 100, color.Gray{Y: 100}),
			test.NewFilledRect(i, 50, 100, color.Gray{Y: 100}),
		}

		hs := layout.NewHStack()
		var recs0Remove func() bool
		for i, r := range recs {
			if i > 0 {
				hs.Add(r)
			} else {
				recs0Remove = hs.Add(r)
			}
		}

		hs.Render(0, 0)
		recs0Remove()
		regs := layout.CombineRegions(hs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 100), // only the ghost region is repainted
		}, regs)
	})

	// changing the stack position repaint all items
	t.Run("diff/change position", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*test.FilledRect{
			test.NewFilledRect(i, 50, 150, color.Gray{Y: 100}),
			test.NewFilledRect(i, 150, 50, color.Gray{Y: 150}),
			test.NewFilledRect(i, 100, 100, color.Gray{Y: 200}),
		}

		hs := layout.NewHStack()
		for _, r := range recs {
			hs.Add(r)
		}

		hs.Render(0, 0)
		regs := layout.CombineRegions(hs.Dirty(100, 50))
		// covers the ghost regions and the new ones
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 300, 50),
			image.Rect(0, 50, 50, 150),
			image.Rect(100, 50, 400, 100),
			image.Rect(100, 100, 150, 200),
			image.Rect(300, 100, 400, 150),
		}, regs)
	})

	// hit area follows widget after sibling removal
	t.Run("remove button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		hs := layout.NewHStack()
		btn1 := layout.NewButton(test.NewFilledRect(i, 200, 100, color.Gray{Y: 100}))
		btn2 := layout.NewButton(test.NewFilledRect(i, 200, 100, color.Gray{Y: 200}))
		btn1Detach := btn1.AttachToStack(hs)
		btn2.AttachToStack(hs)

		// btn2 is clickable at position p
		p := image.Pt(300, 50)
		hs.Render(0, 0)
		_, ok := btn2.Contains(p.X, p.Y)
		require.True(t, ok)

		// btn2 is no longer clickable at position p
		// because removing btn1 shifts btn2 upward
		btn1Detach()
		hs.Render(0, 0)
		_, ok = btn2.Contains(p.X, p.Y)
		require.False(t, ok)
	})
}

func TestVStack_DetachFromStack(t *testing.T) {
	hs := layout.NewHStack()
	vs := layout.NewVStack()
	vsDetach := vs.AttachToStack(hs)
	require.True(t, vsDetach())
	require.False(t, vsDetach())
}

func TestVStack_AddButton(t *testing.T) {
	t.Run("add button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		btn := layout.NewButton(NewBox(i, 0, 0, 100, 50, color.White))
		btn.AttachToStack(vs)
		vs.Render(200, 200)
		_, ok := btn.Contains(250, 225)
		require.True(t, ok)
	})

	t.Run("repaint stacker in a different position", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		btn := layout.NewButton(NewBox(i, 0, 0, 100, 50, color.White))
		btn.AttachToStack(vs)
		vs.Render(0, 0)
		vs.Render(100, 50)
		_, ok := btn.Contains(150, 75)
		require.True(t, ok)
	})

	t.Run("remove item", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		r := NewBox(i, 0, 0, 100, 50, color.Black)
		rRemove := vs.Add(r)
		btn := layout.NewButton(NewBox(i, 0, 0, 100, 50, color.White))
		btn.AttachToStack(vs)
		vs.Render(0, 0)
		_, ok := btn.Contains(50, 75)
		require.True(t, ok)

		// When an item is removed, the button moves up.
		// Verify that it is clickable in its new position and not in its old position.
		rRemove()
		vs.Render(0, 0)
		_, ok = btn.Contains(50, 25)
		require.True(t, ok)
		_, ok = btn.Contains(50, 75)
		require.False(t, ok)
	})

	t.Run("change item height", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		r := NewBox(i, 0, 0, 100, 50, color.Black)
		vs.Add(r)
		btn := layout.NewButton(NewBox(i, 0, 0, 100, 50, color.White))
		btn.AttachToStack(vs)
		vs.Render(0, 0)
		_, ok := btn.Contains(50, 75)
		require.True(t, ok)

		// When an item's height changes, the button moves vertically.
		// Verify that it is clickable in its new position and not in its old position.
		r.Max.Y += 50
		vs.Render(0, 0)
		_, ok = btn.Contains(50, 125)
		require.True(t, ok)
		_, ok = btn.Contains(50, 75)
		require.False(t, ok)
	})
}

func TestVStack_Render(t *testing.T) {
	t.Run("size", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		vs.Gap = 10
		vs.Add(NewBox(i, 0, 0, 100, 50, color.Black))
		vs.Add(NewBox(i, 0, 0, 50, 50, color.White))
		size := vs.Size()
		require.Equal(t, image.Pt(100, 110), size)
	})

	t.Run("render all widgets", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs := layout.NewVStack()
		for i := range 3 {
			shape := NewBox(img, 0, 0, 100, 50, color.Gray{Y: uint8(i)})
			vs.Add(shape)
		}

		// all shapes are rendered
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		vs.Render(0, 0)
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 150)}, regs)

		// no shape is rendered
		regs = vs.Dirty(0, 0)
		require.Empty(t, regs)
	})

	t.Run("render only affected widget", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs := layout.NewVStack()
		var shapes []*Box
		for i := range 3 {
			shape := NewBox(img, 0, 0, 100, 50, color.Gray{Y: uint8(i)})
			shapes = append(shapes, shape)
			vs.Add(shape)
		}

		vs.Render(0, 0)
		shapes[1].Max.X += 50
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 50, 150, 100)}, regs)
	})

	t.Run("render affected widget and below", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs := layout.NewVStack()
		var shapes []*Box
		for i := range 3 {
			shape := NewBox(img, 0, 0, 100, 50, color.Gray{Y: uint8(i)})
			shapes = append(shapes, shape)
			vs.Add(shape)
		}

		vs.Render(0, 0)
		shapes[1].Max.Y += 50
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 50, 100, 200)}, regs)
	})

	t.Run("render widgets below deleted", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs := layout.NewVStack()
		var shapes0Remove func() bool
		for i := range 3 {
			shape := NewBox(img, 0, 0, 100, 50, color.Gray{Y: uint8(i)})
			if i > 0 {
				vs.Add(shape)
			} else {
				shapes0Remove = vs.Add(shape)
			}
		}

		vs.Render(0, 0)
		shapes0Remove()
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 150)}, regs)
	})

	t.Run("render on change position", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs := layout.NewVStack()
		for i := range 3 {
			shape := NewBox(img, 0, 0, 100, 50, color.Gray{Y: uint8(i)})
			vs.Add(shape)
		}

		vs.Render(0, 0)
		regs := layout.CombineRegions(vs.Dirty(100, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 200, 150)}, regs)
	})

	t.Run("nested", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs1 := layout.NewVStack()
		vs2 := layout.NewVStack()
		vs2.AttachToStack(vs1)

		sh := NewBox(i, 0, 0, 100, 50, color.White)
		vs2.Add(sh)

		regs := vs1.Dirty(0, 0)
		vs1.Render(0, 0)
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 50)}, regs)

		sh.Max.X += 50
		regs = layout.CombineRegions(vs1.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 150, 50)}, regs)
	})

	t.Run("nested change after steady state", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs1 := layout.NewVStack()
		vs2 := layout.NewVStack()
		vs2.AttachToStack(vs1)

		sh := NewBox(i, 0, 0, 100, 50, color.White)
		vs2.Add(sh)

		regs := vs1.Dirty(0, 0)
		vs1.Render(0, 0)
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 50)}, regs)

		// render until no widget changes (steady state)
		vs1.Render(0, 0)
		vs1.Render(0, 0)

		// a nested change must still be detected by the outer stack
		sh.Max.X += 50
		regs = layout.CombineRegions(vs1.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 150, 50)}, regs)
	})

	t.Run("hit area follows widget after sibling removal", func(t *testing.T) {
		t.Run("vertical", func(t *testing.T) {
			i := image.NewRGBA(image.Rect(0, 0, 640, 480))
			vs := layout.NewVStack()
			btn1 := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
			btn2 := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
			btn1Detach := btn1.AttachToStack(vs)
			btn2.AttachToStack(vs)
			vs.Render(0, 0)

			// btn2 is clickable at position p
			p := image.Pt(45, 65)
			vs.Render(0, 0)
			_, ok := btn2.Contains(p.X, p.Y)
			require.True(t, ok)

			// btn2 is no longer clickable at position p
			// because removing btn1 shifts btn2 upward
			btn1Detach()
			vs.Render(0, 0)
			_, ok = btn2.Contains(p.X, p.Y)
			require.False(t, ok)
		})
		t.Run("horizontal", func(t *testing.T) {
			i := image.NewRGBA(image.Rect(0, 0, 640, 480))
			hs := layout.NewHStack()
			btn1 := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
			btn2 := layout.NewButton(test.NewFilledRect(i, 100, 50, color.White))
			btn1Detach := btn1.AttachToStack(hs)
			btn2.AttachToStack(hs)
			hs.Render(0, 0)

			// btn2 is clickable at position p
			p := image.Pt(105, 5)
			hs.Render(0, 0)
			_, ok := btn2.Contains(p.X, p.Y)
			require.True(t, ok)

			// btn2 is no longer clickable at position p
			// because removing btn1 shifts btn2 upward
			btn1Detach()
			hs.Render(0, 0)
			_, ok = btn2.Contains(p.X, p.Y)
			require.False(t, ok)
		})
	})

	t.Run("remove from list of different widgets", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		var shapes0Remove func() bool
		for i := range uint8(2) {
			r := NewBox(img, 0, 0, 100, 50, color.Gray{Y: i})
			if i > 0 {
				vs.Add(r)
			} else {
				shapes0Remove = vs.Add(r)
			}
		}
		vs.Render(0, 0)

		shapes0Remove()
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 100)}, regs)
	})

	t.Run("remove from list of identical widgets", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 640, 480))
		vs := layout.NewVStack()
		var shapes0Remove func() bool
		for i := range uint8(3) {
			r := NewBox(img, 0, 0, 100, 50, color.White)
			if i > 0 {
				vs.Add(r)
			} else {
				shapes0Remove = vs.Add(r)
			}
		}
		vs.Render(0, 0)

		shapes0Remove()
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		// only returns the region of the last rectangle
		// since the first rectangle is identical to the second and the third,
		// there is no need to repaint those regions
		require.Equal(t, []image.Rectangle{image.Rect(0, 100, 100, 150)}, regs)
	})

	t.Run("render different widget sizes", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []*Box{
			NewBox(i, 0, 0, 100, 50, color.Gray{Y: 25}),  // landscape
			NewBox(i, 0, 50, 50, 100, color.Gray{Y: 50}), // square
		}
		vs := layout.NewVStack()
		var recs0Remove func() bool
		for i, rec := range recs {
			if i > 0 {
				vs.Add(rec)
			} else {
				recs0Remove = vs.Add(rec)
			}
		}
		vs.Render(0, 0)
		recs0Remove()
		regs := layout.CombineRegions(vs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),
			image.Rect(0, 50, 50, 100),
		}, regs)
	})

	t.Run("different widget with the same footprint", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))
		recs := []layout.Widget{
			NewBox(i, 0, 0, 100, 50, color.White),
			NewSuperBox(i, 0, 50, 100, 100, color.White),
		}
		vs := layout.NewVStack()
		vs.Gap = 10
		var recs0Remove func() bool
		for i, rec := range recs {
			if i > 0 {
				vs.Add(rec)
			} else {
				recs0Remove = vs.Add(rec)
			}
		}
		regs := vs.Dirty(0, 0)
		vs.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),
			image.Rect(0, 60, 100, 110),
		}, regs)

		recs0Remove()
		regs = layout.CombineRegions(vs.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),   // must be repainted, since Rect1 and Rect are of different types
			image.Rect(0, 60, 100, 110), // and the abandoned region must also be repainted
		}, regs)
	})

	t.Run("nested vstack child replaced by different type", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 640, 480))

		vs1 := layout.NewVStack()
		vs2 := layout.NewVStack()
		vs2.AttachToStack(vs1)

		sh := NewBox(i, 0, 0, 100, 50, color.Black)
		shRemove := vs2.Add(sh)
		regs := vs1.Dirty(0, 0)
		vs1.Render(0, 0)
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 50)}, regs)

		// replace child with another one with identical footprint and different type
		shRemove()
		vs2.Add(NewSuperBox(i, 0, 0, 100, 50, color.Black))
		regs = layout.CombineRegions(vs1.Dirty(0, 0))
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 100, 50)}, regs)
	})
}
