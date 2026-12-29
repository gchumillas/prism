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

	_ "embed"
	_ "image/png"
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
		regs := vs.Dirty(0, 0)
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
