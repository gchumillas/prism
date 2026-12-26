//go:build regression

package prism_test

import (
	"hash/maphash"
	"image"
	"image/color"
	"image/draw"
	"testing"

	// TODO: remove this library
	"github.com/fogleman/gg"
	"github.com/gchumillas/prism/internal/test"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

var seed = maphash.MakeSeed()

type Square struct {
	ctx   *gg.Context
	width int
	bSize int
}

func NewSquare(canvas *image.RGBA, width, bSize int) *Square {
	ctx := gg.NewContextForRGBA(canvas)
	return &Square{ctx: ctx, width: width, bSize: bSize}
}

func (sq *Square) Footprint() []uint64 {
	var h maphash.Hash
	h.SetSeed(seed)
	maphash.WriteComparable(&h, sq.width)
	maphash.WriteComparable(&h, sq.bSize)
	return []uint64{h.Sum64()}
}

func (sq *Square) Render(x, y int) {
	sq.ctx.SetColor(color.White)
	sq.ctx.SetLineWidth(float64(sq.bSize))
	sq.ctx.DrawLine(float64(x), float64(y), float64(x+sq.width), float64(y))
	sq.ctx.DrawLine(float64(x), float64(y+sq.width), float64(x+sq.width), float64(y+sq.width))
	sq.ctx.DrawLine(float64(x), float64(y), float64(x), float64(y+sq.width))
	sq.ctx.DrawLine(float64(x+sq.width), float64(y), float64(x+sq.width), float64(y+sq.width))
	sq.ctx.Stroke()
}

func (sq *Square) Dirty(x, y int) []image.Rectangle {
	safeMargin := sq.bSize/2 + 1
	dirtyReg := image.Rectangle{
		Min: image.Pt(x-safeMargin, y-safeMargin),
		Max: image.Pt(x+sq.width+safeMargin, y+sq.width+safeMargin),
	}
	return []image.Rectangle{dirtyReg}
}

func (sq *Square) Size() image.Point {
	return image.Pt(sq.width, sq.width)
}

type BleedRect struct {
	Rectangle
	width, height, bleed int
}

func NewBleedRect(i *image.RGBA, width, height, bleed int, c color.Color) *BleedRect {
	r := &BleedRect{width: width, height: height, bleed: bleed}
	// internally it contains a rectangle larger than the widget's dimensions
	// that is, the widget's content "overflows" on the sides
	r.Rectangle = *NewRectangle(i, width+2*bleed, height+2*bleed, c)
	return r
}

func (r *BleedRect) Render(x, y int) {
	r.Rectangle.Render(x-r.bleed, y-r.bleed)
}

func (r *BleedRect) Dirty(x, y int) []image.Rectangle {
	return r.Rectangle.Dirty(x-r.bleed, y-r.bleed)
}

func (r *BleedRect) Size() image.Point {
	return image.Pt(r.width, r.height)
}

func (r *BleedRect) Footprint() []uint64 {
	return r.Rectangle.Footprint()
}

// https://github.com/gchumillas/prism/issues/110
func TestIssue110(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))

	t.Run("horizontal", func(t *testing.T) {
		innerStack := layout.NewHStack()
		innerStack.Add(NewRectangle(i, 50, 50, color.White))

		// render a external stack that contains a inner stack
		hs := layout.NewHStack()
		innerStackDetach := innerStack.AttachToStack(hs)
		hs.Render(100, 50)

		// remove the inner stack, render and clear "dirty regions"
		innerStackDetach()
		dirtyRegs := hs.Dirty(100, 50)
		hs.Render(100, 50)
		for _, reg := range dirtyRegs {
			draw.Draw(i, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, i, 100, 50, 150, 100, color.Transparent) // has been cleared correctly

		// add the inner stack again and render
		innerStack.AttachToStack(hs)
		hs.Render(100, 50)
		test.RectIsColor(t, i, 110, 60, 140, 90, color.White) // has been rendered correctly

		// remove the inner stack again, repaint and clear "dirty regions"
		innerStackDetach()
		dirtyRegs = hs.Dirty(100, 50)
		hs.Render(100, 50)
		for _, reg := range dirtyRegs {
			draw.Draw(i, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, i, 100, 50, 150, 100, color.Transparent) // has been cleared correctly
	})
	t.Run("vertical", func(t *testing.T) {
		innerStack := layout.NewHStack()
		innerStack.Add(NewRectangle(i, 50, 50, color.White))

		// render a external stack that contains a inner stack
		vs := layout.NewVStack()
		hs1Detach := innerStack.AttachToStack(vs)
		vs.Render(100, 50)

		// remove the inner stack, render and clear "dirty regions"
		hs1Detach()
		dirtyRegs := vs.Dirty(100, 50)
		vs.Render(100, 50)
		for _, reg := range dirtyRegs {
			draw.Draw(i, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, i, 100, 50, 150, 100, color.Transparent) // has been cleared correctly

		// add the inner stack again and render
		innerStack.AttachToStack(vs)
		vs.Render(100, 50)
		test.RectIsColor(t, i, 110, 60, 140, 90, color.White) // has been rendered correctly

		// remove the inner stack again, repaint and clear "dirty regions"
		hs1Detach()
		dirtyRegs = vs.Dirty(100, 50)
		vs.Render(100, 50)
		for _, reg := range dirtyRegs {
			draw.Draw(i, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, i, 100, 50, 150, 100, color.Transparent) // has been cleared correctly
	})
	t.Run("canvas", func(t *testing.T) {
		innerStack := layout.NewHStack()
		innerStack.Add(NewRectangle(i, 50, 50, color.White))

		// render a external stack that contains a inner stack
		c := layout.NewCanvas()
		hs1Detach := innerStack.AttachToCanvas(c, 100, 50)
		c.Render()

		// remove the inner stack, render and clear "dirty regions"
		hs1Detach()
		dirtyRegs := c.Dirty()
		c.Render()
		for _, reg := range dirtyRegs {
			draw.Draw(i, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, i, 100, 50, 150, 100, color.Transparent) // has been cleared correctly

		// add the inner stack again and render
		innerStack.AttachToCanvas(c, 100, 50)
		c.Render()
		test.RectIsColor(t, i, 110, 60, 140, 90, color.White) // has been rendered correctly

		// remove the inner stack again, repaint and clear "dirty regions"
		hs1Detach()
		dirtyRegs = c.Dirty()
		c.Render()
		for _, reg := range dirtyRegs {
			draw.Draw(i, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, i, 100, 50, 150, 100, color.Transparent) // has been cleared correctly
	})
}

// https://github.com/gchumillas/prism/issues/73
func TestIssue73(t *testing.T) {
	t.Run("dirty regions cover all pixels", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		sq1 := NewSquare(c, 50, 10) // square with a border
		sq2 := NewSquare(c, 50, 0)  // square without a border
		hs := layout.NewHStack()
		hs.Gap = 50
		sq1Remove := hs.Add(sq1)
		sq2Remove := hs.Add(sq2)
		hs.Render(10, 10)

		// clear the squares and repaint
		sq1Remove()
		sq2Remove()
		dirtyRegs := hs.Dirty(10, 10)
		hs.Render(10, 10)

		// clear "dirty regions"
		for _, reg := range dirtyRegs {
			draw.Draw(c, reg, image.NewUniform(color.Transparent), image.Pt(0, 0), draw.Src)
		}

		// the canvas should be completely clean
		b := c.Bounds()
		test.RectIsColor(t, c, b.Min.X, b.Min.Y, b.Max.X, b.Max.Y, color.Transparent)
	})

	t.Run("prev regions are preserved", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()

		square := NewRectangle(c, 20, 20, color.White)
		squareRemove := hs.Add(square)
		dirtyRegs := hs.Dirty(0, 0)
		hs.Render(0, 0)
		// "dirtyRegs" contains the square and only it
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 20, 20),
		}, dirtyRegs)

		squareRemove()
		landscape := NewRectangle(c, 30, 10, color.White)
		landscapeRemove := hs.Add(landscape)
		dirtyRegs = hs.Dirty(0, 0)
		hs.Render(0, 0)
		// "dirtyRegs" contains the square and the landscape and only them
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 30, 10),
			image.Rect(0, 10, 20, 20),
		}, dirtyRegs)

		landscapeRemove()
		portrait := NewRectangle(c, 10, 30, color.Black)
		hs.Add(portrait)
		// "dirtyRegs" contains the landscape and the portrait and only them
		// it doesn't contain the square
		dirtyRegs = hs.Dirty(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 30, 10),
			image.Rect(0, 10, 10, 30),
		}, dirtyRegs)
	})
}

// https://github.com/gchumillas/prism/issues/113
func TestIssue113(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs1 := layout.NewHStack()
		hs2 := layout.NewHStack()
		a := NewRectangle(i, 50, 50, color.Gray{Y: 75})
		b := NewRectangle(i, 50, 50, color.Gray{Y: 150})
		hs2.Add(a)
		bRemove := hs2.Add(b)
		hs2Detach := hs2.AttachToStack(hs1)

		// An inner HStack contains rectangles A and B.
		// The first render returns the regions of A and B, which are cached.
		regs := hs1.Dirty(0, 0)
		hs1.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),
		}, regs)

		// B is removed and rendered again. The inner HStack returns only B's old
		// region, because that's the only thing that changed. Only that is cached.
		bRemove()
		regs = hs1.Dirty(0, 0)
		hs1.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 50),
		}, regs)

		// The inner HStack is detached. prev.regs is cleared, and contains only B.
		hs2Detach()
		regs = hs1.Dirty(0, 0)
		hs1.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 50),
		}, regs)
	})
	t.Run("case 2", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		hs := layout.NewHStack()
		a := NewRectangle(i, 50, 50, color.Gray{Y: 75})
		b := NewRectangle(i, 50, 50, color.Gray{Y: 150})
		hs.Add(a)
		bRemove := hs.Add(b)
		hs2Detach := hs.AttachToCanvas(c, 0, 0)

		// An inner HStack contains rectangles A and B.
		// The first render returns the regions of A and B, which are cached.
		regs := c.Dirty()
		c.Render()
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),
		}, regs)

		// B is removed and rendered again. The inner HStack returns only B's old
		// region, because that's the only thing that changed. Only that is cached.
		bRemove()
		regs = c.Dirty()
		c.Render()
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 50),
		}, regs)

		// The inner HStack is detached. prev.regs is cleared, and contains only B.
		hs2Detach()
		regs = c.Dirty()
		c.Render()
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 50),
		}, regs)
	})
}

// https://github.com/gchumillas/prism/issues/114
func TestIssue114(t *testing.T) {
	t.Run("partially change nested stack", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs1 := layout.NewHStack()
		hs2 := layout.NewHStack()
		var recs []*Rectangle
		for i := range uint8(3) {
			r := NewRectangle(c, 50, 50, color.Gray{Y: 50 + 50*i})
			recs = append(recs, r)
			hs2.Add(r)
		}
		hs2.AttachToStack(hs1)
		hs1.Render(0, 0)

		recs[1].height = 100
		regs := hs1.Dirty(0, 0)
		// only recs[1] needs to be refreshed
		// however regs is [(0,0)-(150,50) (50,50)-(100,100)]
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 100),
		}, regs)
	})

	// https://github.com/gchumillas/prism/pull/119#discussion_r4364201290
	t.Run("replace widget with stack", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs1 := layout.NewHStack()
		big := NewRectangle(c, 50, 50, color.White)
		bigRemove := hs1.Add(big)
		hs1.Render(0, 0)

		// replace the rectangle with a nested stack that has a smaller content
		bigRemove()
		hs2 := layout.NewHStack()
		hs2.Add(NewRectangle(c, 20, 20, color.White))
		hs2.AttachToStack(hs1)
		regs := hs1.Dirty(0, 0)
		hs1.Render(0, 0)

		// the old 50x50 region must be refreshed, otherwise stale pixels remain
		for _, reg := range regs {
			draw.Draw(c, reg, image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		}
		test.RectIsColor(t, c, 0, 0, 50, 50, color.Transparent)
	})
}

// https://github.com/gchumillas/prism/pull/120#discussion_r4368093650
func TestPull120(t *testing.T) {
	c := image.NewRGBA(image.Rect(0, 0, 320, 240))
	hs := layout.NewHStack()
	hs1 := layout.NewHStack()
	hs1Detach := hs1.AttachToStack(hs)

	regs := hs.Dirty(0, 0)
	hs.Render(0, 0)
	require.Empty(t, regs)

	r := NewRectangle(c, 50, 50, color.White)
	hs1.Add(r)
	regs = hs.Dirty(0, 0)
	hs.Render(0, 0)
	require.Equal(t, []image.Rectangle{
		image.Rect(0, 0, 50, 50),
	}, regs)

	hs1Detach()
	regs = hs.Dirty(0, 0)
	require.Equal(t, []image.Rectangle{
		image.Rect(0, 0, 50, 50),
	}, regs)
}

// https://github.com/gchumillas/prism/issues/124
func TestIssue124(t *testing.T) {
	t.Run("vertical", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()

		vs1 := layout.NewVStack()
		vs1.Add(NewRectangle(c, 100, 100, color.White))

		vs2 := layout.NewVStack()
		vs2.Add(NewRectangle(c, 20, 20, color.White))

		vs1Detach := vs1.AttachToStack(vs)
		regs := vs.Dirty(0, 0)
		vs.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 100),
		}, regs)

		vs1Detach()
		test.PanicsWithErrorIs(t, layout.ErrNeedsRender, func() { vs2.AttachToStack(vs) })
	})
	t.Run("horizontal", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()

		hs1 := layout.NewHStack()
		hs1.Add(NewRectangle(c, 100, 100, color.White))

		hs2 := layout.NewHStack()
		hs2.Add(NewRectangle(c, 20, 20, color.White))

		hs1Detach := hs1.AttachToStack(hs)
		regs := hs.Dirty(0, 0)
		hs.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 100),
		}, regs)

		hs1Detach()
		test.PanicsWithErrorIs(t, layout.ErrNeedsRender, func() { hs2.AttachToStack(hs) })
	})
	t.Run("detached button from stack", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()

		btn := layout.NewButton(NewRectangle(c, 100, 100, color.White))
		vs2 := layout.NewVStack()
		vs2.Add(NewRectangle(c, 20, 20, color.White))

		btnDetach := btn.AttachToStack(vs)
		regs := vs.Dirty(0, 0)
		vs.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 100),
		}, regs)

		btnDetach()
		test.PanicsWithErrorIs(t, layout.ErrNeedsRender, func() { vs2.AttachToStack(vs) })
	})

	t.Run("detached button from canvas", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewCanvas()

		btn := layout.NewButton(NewRectangle(c, 100, 100, color.White))
		vs2 := layout.NewVStack()
		vs2.Add(NewRectangle(c, 20, 20, color.White))

		btnDetach := btn.AttachToCanvas(vs, 0, 0)
		regs := vs.Dirty()
		vs.Render()
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 100),
		}, regs)

		btnDetach()
		test.PanicsWithErrorIs(t, layout.ErrNeedsRender, func() { vs2.AttachToCanvas(vs, 0, 0) })
	})

	t.Run("needs render after detaching a canvas", func(t *testing.T) {
		parent, child, other := layout.NewCanvas(), layout.NewCanvas(), layout.NewCanvas()

		detach := child.AttachToCanvas(parent, 0, 0)
		parent.Dirty()
		parent.Render()

		require.True(t, detach())
		test.PanicsWithErrorIs(t, layout.ErrNeedsRender, func() { other.AttachToCanvas(parent, 0, 0) })
		test.PanicsWithErrorIs(t, layout.ErrNeedsRender, func() { child.AttachToCanvas(parent, 0, 0) })

		parent.Dirty()
		parent.Render()
		require.NotPanics(t, func() { child.AttachToCanvas(parent, 0, 0) })
	})
}

// https://github.com/gchumillas/prism/issues/126
func TestIssue126(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()

		r := NewRectangle(c, 50, 50, color.White)

		hs1 := layout.NewHStack()
		hs1.Add(r)
		hs1Detach := hs1.AttachToStack(hs)

		hs2 := layout.NewHStack()
		hs2.Add(r)
		hs2.AttachToStack(hs)

		hs.Render(0, 0)
		hs1Detach()
		regs := hs.Dirty(0, 0)
		// only the missing square needs to be refreshed
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 50),
		}, regs)
	})

	// https://github.com/gchumillas/prism/pull/127#discussion_r4372638791
	t.Run("case 2", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		stacks := []*layout.Stack{layout.NewHStack()}
		for _, st := range stacks {
			r := NewRectangle(c, 50, 50, color.White)
			rRemove := st.Add(r)

			regs := st.Dirty(0, 0)
			st.Render(0, 0)
			require.Equal(t, []image.Rectangle{
				image.Rect(0, 0, 50, 50),
			}, regs)

			rRemove()
			regs = st.Dirty(100, 100)
			require.Equal(t, []image.Rectangle{
				image.Rect(0, 0, 50, 50),
			}, regs)
		}
	})

	// https://github.com/gchumillas/prism/pull/127#discussion_r4372638811
	t.Run("case 3", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		st := layout.NewHStack()

		st1 := layout.NewHStack()
		red := NewRectangle(c, 50, 50, color.RGBA{R: 255})
		st1.Add(red)
		st1Detach := st1.AttachToStack(st)

		st2 := layout.NewHStack()
		blue := NewRectangle(c, 50, 50, color.RGBA{B: 255})
		st2.Add(blue)
		st2.AttachToStack(st)

		regs := st.Dirty(0, 0)
		st.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),
		}, regs)

		st1Detach()
		regs = st.Dirty(0, 0)
		// should return the joint shadow of st1 and st2,
		// since they contain squares of different colors
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 50),
		}, regs)
	})

	// https://github.com/gchumillas/prism/pull/127#discussion_r4372638832
	t.Run("case 4", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		st := layout.NewHStack()
		r := NewRectangle(c, 50, 50, color.Black)
		st.Add(r)
		st1 := layout.NewHStack()
		st1.Add(NewRectangle(c, 50, 50, color.White))
		st1.AttachToStack(st)
		st.Render(0, 0)
		r.width = 100
		regs := st.Dirty(0, 0)
		st.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 150, 50),
		}, regs)
	})

	// https://github.com/gchumillas/prism/pull/129#discussion_r4579982636
	t.Run("case 5", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()
		vs := layout.NewVStack()
		vs.Add(NewRectangle(c, 50, 50, color.White))
		vs.Add(NewRectangle(c, 50, 50, color.Black))
		vs.AttachToStack(hs)
		regs := hs.Dirty(0, 0)
		hs.Render(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 50, 100),
		}, regs)
	})

	// https://github.com/gchumillas/prism/pull/129#discussion_r4579982654
	t.Run("case 6", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()
		hs1 := layout.NewHStack()
		hs1.Padding.Y = 5
		hs1.Add(NewRectangle(c, 50, 50, color.Black))
		hs1.AttachToStack(hs)
		hs2 := layout.NewHStack()
		hs2.Padding.Y = 5
		hs2.Add(NewRectangle(c, 50, 50, color.Black))
		hs2.AttachToStack(hs)
		size := hs.Size()
		require.Equal(t, image.Pt(100, 60), size)

		vs := layout.NewVStack()
		vs1 := layout.NewVStack()
		vs1.Padding.X = 5
		vs1.Add(NewRectangle(c, 50, 50, color.Black))
		vs1.AttachToStack(vs)
		vs2 := layout.NewVStack()
		vs2.Padding.X = 5
		vs2.Add(NewRectangle(c, 50, 50, color.Black))
		vs2.AttachToStack(vs)
		size1 := vs.Size()
		require.Equal(t, image.Pt(60, 100), size1)
	})

	// https://github.com/gchumillas/prism/pull/129#discussion_r4598996061
	t.Run("case 7", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()
		hs1 := layout.NewHStack()
		hs1.Add(NewRectangle(c, 50, 50, color.White))
		hs1.AttachToStack(hs)
		vs1 := layout.NewVStack()
		vs1.Add(NewRectangle(c, 50, 50, color.White))
		vs1.AttachToStack(hs)
		size := hs.Size()
		require.Equal(t, image.Pt(100, 50), size)

		vs := layout.NewVStack()
		vs2 := layout.NewVStack()
		vs2.Add(NewRectangle(c, 50, 50, color.White))
		vs2.AttachToStack(vs)
		hs2 := layout.NewHStack()
		hs2.Add(NewRectangle(c, 50, 50, color.White))
		hs2.AttachToStack(vs)
		size1 := vs.Size()
		require.Equal(t, image.Pt(50, 100), size1)
	})
}

// https://github.com/gchumillas/prism/pull/132
func TestPull132(t *testing.T) {
	// https://github.com/gchumillas/prism/pull/132#discussion_r4621777577
	t.Run("case 1", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()
		hs.Padding.X = 5
		hs.Add(NewRectangle(c, 50, 50, color.Black))
		size := hs.Size()
		require.Equal(t, image.Pt(60, 50), size)
	})

	// https://github.com/gchumillas/prism/pull/132#discussion_r4621777666
	t.Run("case 2", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()
		vs.Padding.Y = 5
		vs.Add(NewRectangle(c, 50, 50, color.Black))
		size1 := vs.Size()
		require.Equal(t, image.Pt(50, 60), size1)
	})
}

// https://github.com/gchumillas/prism/issues/130
func TestIssue130(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()
		hs1 := layout.NewHStack()
		previous := NewRectangle(c, 50, 50, color.Gray{Y: 100})
		removed := NewRectangle(c, 50, 50, color.Black)
		hs.Add(previous)
		removedRemove := hs1.Add(removed)
		hs1.AttachToStack(hs)
		hs.Render(0, 0)

		removedRemove()
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { hs1.Render(50, 0) })

		regs := hs.Dirty(0, 0)
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 50),
		}, regs)
	})
	t.Run("case 2", func(t *testing.T) {
		c := layout.NewCanvas()
		c1 := layout.NewCanvas()
		c1.AttachToCanvas(c, 0, 0)
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { c1.Render() })
	})
	t.Run("case 3", func(t *testing.T) {
		vs := layout.NewVStack()
		vs1 := layout.NewVStack()
		vs1.AttachToStack(vs)
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { vs1.Render(0, 0) })
	})

	t.Run("case 4", func(t *testing.T) {
		c := layout.NewCanvas()
		c1 := layout.NewCanvas()
		c1.AttachToCanvas(c, 0, 0)
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { c1.Dirty() })
	})
	t.Run("case 5", func(t *testing.T) {
		vs := layout.NewVStack()
		vs1 := layout.NewVStack()
		vs1.AttachToStack(vs)
		test.PanicsWithErrorIs(t, layout.ErrAlreadyAttached, func() { vs1.Dirty(0, 0) })
	})
}

// https://github.com/gchumillas/prism/pull/220
func TestPull220(t *testing.T) {
	// https://github.com/gchumillas/prism/pull/220#discussion_r4890691616
	t.Run("Prevent attached Canvas from causing stack render panic", func(t *testing.T) {
		t.Run("Canvas can attach both HStack and VStack", func(t *testing.T) {
			c := layout.NewCanvas()
			hs := layout.NewHStack()
			vs := layout.NewVStack()
			hs.AttachToCanvas(c, 0, 0)
			vs.AttachToCanvas(c, 0, 0)
			require.NotPanics(t, func() { c.Render() })
		})
	})
}

type UncomparableWidget []int // slices are not comparable

func (csw UncomparableWidget) Render(x, y int)                  {}
func (csw UncomparableWidget) Dirty(x, y int) []image.Rectangle { return nil }
func (csw UncomparableWidget) Size() image.Point                { return image.Point{} }
func (csw UncomparableWidget) Footprint() []uint64              { return nil }

// https://github.com/gchumillas/prism/issues/146
func TestIssue146(t *testing.T) {
	t.Run("stack", func(t *testing.T) {
		s := layout.NewHStack()
		csw := UncomparableWidget{}
		cswRemove := s.Add(csw)
		require.True(t, cswRemove())
		require.False(t, cswRemove()) // the widget was successfully removed
	})
	t.Run("canvas", func(t *testing.T) {
		c := layout.NewCanvas()
		csw := UncomparableWidget{}
		cswRemove := c.Add(csw, 0, 0)
		require.True(t, cswRemove())
		require.False(t, cswRemove()) // the widget was successfully removed
	})
}

// https://github.com/gchumillas/prism/issues/238
func TestIssue238(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()

		// background and foreground rectangles
		bgRec := NewRectangle(i, 100, 100, color.Black)
		fgRec := NewRectangle(i, 100, 100, color.Black)

		// both rectangles overlaps at (50, 50)-(100, 100)
		c.Add(bgRec, 0, 0)
		c.Add(fgRec, 50, 50)
		c.Render()

		// changes the background rectangle color
		bgRec.fillColor = color.White
		c.Render()

		// the rectangle (55, 55) - (90, 90) is inside the foreground rectangle
		// therefore it should be black
		test.RectIsColor(t, i, 55, 55, 90, 90, color.Black)
	})
	t.Run("case 2", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()

		// background and foreground rectangles
		bgRec := NewRectangle(i, 100, 100, color.Black)
		fgRec := NewRectangle(i, 100, 100, color.Black)

		// both rectangles overlaps at (50, 50)-(100, 100)
		c.Add(bgRec, 0, 0)
		hs := layout.NewHStack()
		hs.Add(fgRec)
		hs.AttachToCanvas(c, 50, 50)
		c.Render()

		// changes the background rectangle color
		bgRec.fillColor = color.White
		c.Render()

		// the rectangle (55, 55) - (90, 90) is inside the foreground rectangle
		// therefore it should be black
		test.RectIsColor(t, i, 55, 55, 90, 90, color.Black)
	})
	t.Run("case 3", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()

		var cls []color.Color
		var recs []*Rectangle
		for i := range 3 {
			cl := color.Gray{85 * uint8(i)}
			rec := NewRectangle(img, 100, 100, cl)
			c.Add(rec, 50*i, 50*i)
			cls = append(cls, cl)
			recs = append(recs, rec)
		}
		c.Render()

		recs[0].fillColor = color.RGBA{R: 255, A: 255}
		c.Render()

		test.RectIsColor(t, img, 55, 55, 95, 95, cls[1])
		test.RectIsColor(t, img, 105, 105, 145, 145, cls[2])
	})
	t.Run("case 4", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()

		bigRec := NewRectangle(i, 150, 150, color.Gray{85})
		rec1 := NewRectangle(i, 50, 50, color.Gray{170})
		rec2 := NewRectangle(i, 50, 50, color.Gray{255})

		c.Add(bigRec, 0, 0)
		c.Add(rec1, 50, 50)
		c.Add(rec2, 100, 100)
		c.Render()

		bigRec.fillColor = color.RGBA{255, 0, 0, 255}
		rec1.fillColor = color.RGBA{0, 255, 0, 255}
		c.Render()

		// (105, 105) - (145, 145) is inside rec2
		test.RectIsColor(t, i, 105, 105, 145, 145, color.Gray{255})
	})
	t.Run("case 5", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewVStack()

		r0 := NewBleedRect(i, 100, 100, 50, color.Gray{85})
		r1 := NewRectangle(i, 100, 100, color.Gray{170})
		hs.Add(r0)
		hs.Add(r1)
		hs.Render(50, 50)

		r0.fillColor = color.RGBA{R: 255, A: 255}
		hs.Render(50, 50)

		// (55, 155) - (95, 195) is inside r1
		test.RectIsColor(t, i, 55, 155, 95, 195, color.Gray{170})
	})
	t.Run("case 6", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()

		r0 := NewBleedRect(i, 100, 100, 50, color.Gray{85})
		r1 := NewRectangle(i, 100, 100, color.Gray{170})
		hs.Add(r0)
		hs.Add(r1)
		hs.Render(50, 50)

		r0.fillColor = color.RGBA{R: 255, A: 255}
		hs.Render(50, 50)

		// (155, 55) - (195, 95) is inside r1
		test.RectIsColor(t, i, 155, 55, 195, 95, color.Gray{170})
	})
}

// https://github.com/gchumillas/prism/pull/245#pullrequestreview-6368033502
func TestPull245(t *testing.T) {
	t.Run("horizontal", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		hs := layout.NewHStack()
		hs1 := layout.NewHStack()
		hs.Add(NewRectangle(c, 50, 50, color.Gray{Y: 100}))
		remove := hs1.Add(NewRectangle(c, 50, 50, color.Black))
		detach := hs1.AttachToStack(hs)
		hs.Render(0, 0)

		detach()
		hs1.Render(50, 0) // necessary to save a modification history
		remove()
		require.Equal(t, []image.Rectangle{
			image.Rect(50, 0, 100, 50),
		}, hs1.Dirty(50, 0))
	})
	t.Run("vertical", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()
		vs1 := layout.NewVStack()
		vs.Add(NewRectangle(c, 50, 50, color.Gray{Y: 100}))
		remove := vs1.Add(NewRectangle(c, 50, 50, color.Black))
		detach := vs1.AttachToStack(vs)
		vs.Render(0, 0)

		detach()
		vs1.Render(0, 50) // necessary to save a modification history
		remove()
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 50, 50, 100),
		}, vs1.Dirty(0, 50))
	})
}

// https://github.com/gchumillas/prism/pull/252#discussion_r4965186954
func TestPull252(t *testing.T) {
	// rendering the root must also clear the outdated flag of attached descendants
	t.Run("reattach after rendering root (hstack)", func(t *testing.T) {
		root, inner, leaf := layout.NewHStack(), layout.NewHStack(), layout.NewHStack()
		inner.AttachToStack(root)
		leafDetach := leaf.AttachToStack(inner)
		root.Render(0, 0)
		leafDetach()
		root.Render(0, 0)
		require.NotPanics(t, func() { leaf.AttachToStack(inner) })
	})
	t.Run("reattach after rendering root (vstack)", func(t *testing.T) {
		root, inner, leaf := layout.NewVStack(), layout.NewVStack(), layout.NewVStack()
		inner.AttachToStack(root)
		leafDetach := leaf.AttachToStack(inner)
		root.Render(0, 0)
		leafDetach()
		root.Render(0, 0)
		require.NotPanics(t, func() { leaf.AttachToStack(inner) })
	})
	t.Run("reattach after rendering root (canvas)", func(t *testing.T) {
		root, inner, leaf := layout.NewCanvas(), layout.NewHStack(), layout.NewHStack()
		inner.AttachToCanvas(root, 0, 0)
		leafDetach := leaf.AttachToStack(inner)
		root.Render()
		leafDetach()
		root.Render()
		require.NotPanics(t, func() { leaf.AttachToStack(inner) })
	})
}

// https://github.com/gchumillas/prism/pull/254
func TestPull254(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	// https://github.com/gchumillas/prism/pull/254#discussion_r4969265725
	t.Run("case1 ", func(t *testing.T) {
		c := layout.NewCanvas()
		r := NewRectangle(i, 50, 50, color.White)
		c.Add(r, 0, 0)
		c.Render()
		r.width = 100
		c.Dirty()
		c.Render()
		test.RectIsColor(t, i, 5, 5, 95, 45, color.White)
	})
	// https://github.com/gchumillas/prism/pull/254#discussion_r4969265788
	t.Run("case2 ", func(t *testing.T) {
		c := layout.NewHStack()
		r := NewRectangle(i, 50, 50, color.White)
		c.Add(r)
		c.Render(0, 0)
		r.width = 100
		c.Dirty(0, 0)
		c.Render(0, 0)
		test.RectIsColor(t, i, 5, 5, 95, 45, color.White)
	})
}

// https://github.com/gchumillas/prism/issues/259
func TestIssue259(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	c := layout.NewCanvas()
	btn1 := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
	btn2 := layout.NewButton(NewRectangle(i, 100, 100, color.White))
	// btn2 overlaps btn1
	btn1.AttachToCanvas(c, 0, 0)
	btn2.AttachToCanvas(c, 0, 0)
	c.Render()

	ord1, ok1 := btn1.Contains(50, 50)
	ord2, ok2 := btn2.Contains(50, 50)
	// both buttons are clickable
	require.True(t, ok1)
	require.True(t, ok2)
	// but btn2 "wins" over btn1
	require.Greater(t, ord2, ord1)
}

// https://github.com/gchumillas/prism/issues/262
func TestIssue262(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		root, inner, leaf := layout.NewCanvas(), layout.NewCanvas(), layout.NewCanvas()

		detachLeaf := leaf.AttachToCanvas(inner, 0, 0)
		detachLeaf() // inner is now outdated

		inner.AttachToCanvas(root, 0, 0)
		require.NotPanics(t, func() { leaf.AttachToCanvas(inner, 0, 0) })
	})
	t.Run("case 2", func(t *testing.T) {
		root, inner, leaf := layout.NewCanvas(), layout.NewHStack(), layout.NewVStack()

		detachLeaf := leaf.AttachToStack(inner)
		detachLeaf() // inner is now outdated

		inner.AttachToCanvas(root, 0, 0)
		require.NotPanics(t, func() { leaf.AttachToStack(inner) })
	})
}

// https://github.com/gchumillas/prism/issues/264
func Test264(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		root, inner, leaf := layout.NewCanvas(), layout.NewCanvas(), layout.NewVStack()

		detachLeaf := leaf.AttachToCanvas(inner, 0, 0)
		detachInner := inner.AttachToCanvas(root, 0, 0)

		detachLeaf()  // inner is now outdated
		detachInner() // detaching inner also restart it, so inner is no longer outdated

		require.NotPanics(t, func() { leaf.AttachToCanvas(inner, 0, 0) })
	})
	t.Run("case 2", func(t *testing.T) {
		root, inner, leaf := layout.NewCanvas(), layout.NewHStack(), layout.NewVStack()

		detachLeaf := leaf.AttachToStack(inner)
		detachInner := inner.AttachToCanvas(root, 0, 0)

		detachLeaf()  // inner is now outdated
		detachInner() // detaching inner also restart it, so inner is no longer outdated

		require.NotPanics(t, func() { leaf.AttachToStack(inner) })
	})
	t.Run("case 3", func(t *testing.T) {
		root, inner, leaf := layout.NewVStack(), layout.NewHStack(), layout.NewVStack()

		detachLeaf := leaf.AttachToStack(inner)
		detachInner := inner.AttachToStack(root)

		detachLeaf()  // inner is now outdated
		detachInner() // detaching inner also restart it, so inner is no longer outdated

		require.NotPanics(t, func() { leaf.AttachToStack(inner) })
	})
}

// https://github.com/gchumillas/prism/issues/280
func TestIssue280(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
		detachBtn := btn.AttachToCanvas(c, 0, 0)

		// btn is not clickable, since c hasn't been rendered
		_, ok := btn.Contains(50, 50)
		require.False(t, ok)

		// btn is clickable
		c.Render()
		_, ok = btn.Contains(50, 50)
		require.True(t, ok)
		detachBtn()

		// btn is no longer clickable, since it was detached
		_, ok = btn.Contains(50, 50)
		require.False(t, ok)
	})
	// https://github.com/gchumillas/prism/issues/280#issuecomment-7918878933
	t.Run("case 2", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
		btn.AttachToStack(vs)
		detachVs := vs.AttachToCanvas(c, 0, 0)

		// btn is not clickable, since c hasn't been rendered
		_, ok := btn.Contains(50, 50)
		require.False(t, ok)

		// btn is clickable
		c.Render()
		_, ok = btn.Contains(50, 50)
		require.True(t, ok)
		detachVs()

		// btn is no longer clickable, since the parent stack was detached
		_, ok = btn.Contains(50, 50)
		require.False(t, ok)

		// btn is clickable again
		c.Render() // render c, since it is outdated
		vs.AttachToCanvas(c, 0, 0)
		c.Render() // render c again to make the button visible and clickable
		_, ok = btn.Contains(50, 50)
		require.True(t, ok)
	})
	t.Run("case 3", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		c := layout.NewCanvas()
		c1 := layout.NewCanvas()
		btn := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
		btn.AttachToCanvas(c1, 0, 0)
		detachVs := c1.AttachToCanvas(c, 0, 0)

		// btn is not clickable, since c hasn't been rendered
		_, ok := btn.Contains(50, 50)
		require.False(t, ok)

		// btn is clickable
		c.Render()
		_, ok = btn.Contains(50, 50)
		require.True(t, ok)
		detachVs()

		// btn is no longer clickable, since the parent stack was detached
		_, ok = btn.Contains(50, 50)
		require.False(t, ok)

		// btn is clickable again
		c.Render() // render c, since it is outdated
		c1.AttachToCanvas(c, 0, 0)
		c.Render() // render c again to make the button visible and clickable
		_, ok = btn.Contains(50, 50)
		require.True(t, ok)
	})
	// https://github.com/gchumillas/prism/pull/282#discussion_r5005705283
	t.Run("case 4", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()
		btn := layout.NewButton(NewRectangle(i, 100, 100, color.Black))
		detachBtn := btn.AttachToStack(vs)
		vs.Render(0, 0)
		detachBtn()
		_, ok := btn.Contains(50, 50)
		require.False(t, ok)
	})
}

// https://github.com/gchumillas/prism/issues/297
func TestIssue297(t *testing.T) {
	i := image.NewRGBA(image.Rect(0, 0, 320, 240))
	vs := layout.NewVStack()
	vs.Add(NewRectangle(i, 50, 50, color.Black))
	hs := layout.NewHStack()
	removeWhite := hs.Add(NewRectangle(i, 50, 50, color.White))
	hs.AttachToStack(vs)
	vs.Add(NewRectangle(i, 50, 50, color.Black))
	vs.Render(0, 0)

	removeWhite()
	regs := vs.Dirty(0, 0)
	require.Equal(t, []image.Rectangle{
		image.Rect(0, 50, 50, 150),
	}, regs)
}

// https://github.com/gchumillas/prism/pull/291
func TestPull291(t *testing.T) {
	// https://github.com/gchumillas/prism/pull/291#discussion_r5063228475
	t.Run("case 1", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		a := NewRectangle(i, 50, 50, color.Black)
		b := NewRectangle(i, 50, 50, color.Black)
		f := NewRectangle(i, 50, 50, color.White)

		root := layout.NewCanvas()
		root.Add(a, 0, 0)

		inner := layout.NewCanvas()
		inner.Add(a, 0, 0)
		inner.AttachToCanvas(root, 0, 0)
		root.Add(f, 125, 0)
		root.Render()

		inner.Add(b, 50, 0)
		root.Render()

		b.width = 100
		root.Render()

		// square B overlaps square F
		// however, square F is not re-rendered, even though it is above rectangle B
		test.RectIsColor(t, i, 130, 5, 170, 45, color.White)
	})
	// https://github.com/gchumillas/prism/pull/291#discussion_r5063228497
	t.Run("case 2", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		black := NewRectangle(i, 100, 100, color.Black)
		white := NewRectangle(i, 100, 100, color.White)

		root := layout.NewCanvas()
		removeBlack := root.Add(black, 0, 0)
		root.Add(white, 50, 50)
		root.Render()

		// remove black and place it "above" white
		removeBlack()
		root.Add(black, 0, 0)
		root.Render()

		// now black overlaps white
		// however (75, 75), which belongs to black, is not black
		test.PointIsColor(t, i, 75, 75, color.Black)
	})
	// https://github.com/gchumillas/prism/pull/291#discussion_r5063228525
	t.Run("case 3", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		black1 := NewRectangle(i, 50, 50, color.Black)
		black2 := NewRectangle(i, 50, 50, color.Black)
		white := NewRectangle(i, 50, 50, color.White)

		root := layout.NewCanvas()

		inner := layout.NewCanvas()
		inner.Add(black1, 0, 0)
		inner.AttachToCanvas(root, 0, 0)

		root.Add(white, 75, 0)
		root.Render()

		inner.Add(black2, 50, 0)
		root.Render()

		test.TakeSnapshot(t, i)
		// white overlaps black1,
		// however (80, 25), which belongs to white, is not white
		test.PointIsColor(t, i, 80, 25, color.White)
	})
	// https://github.com/gchumillas/prism/pull/291#discussion_r5063228564
	t.Run("case 4", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		black := NewRectangle(i, 100, 100, color.Black)
		white := NewRectangle(i, 50, 50, color.Black)

		root := layout.NewCanvas()
		removeBlack := root.Add(black, 0, 0)
		root.Add(white, 0, 0)
		root.Render()

		removeBlack()
		regs := root.Dirty()
		require.Equal(t, []image.Rectangle{
			image.Rect(0, 0, 100, 100),
		}, regs)
	})
}
