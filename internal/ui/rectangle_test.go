package ui_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	appui "github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestRectangle_Size(t *testing.T) {
	c := image.NewRGBA(image.Rect(0, 0, 320, 240))
	r := appui.NewRectangle(c, 100, 50)
	r.FillColor = color.White
	size := r.Size()
	require.Equal(t, image.Pt(100, 50), size)
}

func TestRectangle_Footprint(t *testing.T) {
	type shape = struct {
		width, height int
		fill, stroke  color.Color
		lineWidth     int
	}
	tests := []struct {
		name   string
		shapes [2]shape
	}{
		{"change fill color", [2]shape{{100, 50, color.White, color.Black, 3}, {100, 50, color.Black, color.Black, 3}}},
		{"change stroke color", [2]shape{{100, 50, color.White, color.Black, 3}, {100, 50, color.White, color.White, 3}}},
		{"change line width", [2]shape{{100, 50, color.White, color.Black, 3}, {100, 50, color.White, color.Black, 5}}},
		{"change width", [2]shape{{100, 50, color.White, color.Black, 3}, {50, 50, color.White, color.Black, 3}}},
		{"change height", [2]shape{{100, 50, color.White, color.Black, 3}, {100, 100, color.White, color.Black, 3}}},
		{"change all", [2]shape{{50, 100, color.White, color.Black, 3}, {100, 50, color.Black, color.Black, 3}}},
	}

	c := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s0, s1 := test.shapes[0], test.shapes[1]
			r0 := appui.NewRectangle(c, s0.width, s0.height)
			r0.FillColor = s0.fill
			r0.StrokeColor = s0.stroke
			r0.LineWidth = float64(s0.lineWidth)
			r1 := appui.NewRectangle(c, s1.width, s1.height)
			r1.FillColor = s1.fill
			r1.StrokeColor = s1.stroke
			r1.LineWidth = float64(s1.lineWidth)
			require.False(t, slices.Equal(r0.Footprint(), r1.Footprint()))
		})
	}
}

func TestRectangle_Render(t *testing.T) {
	t.Run("transparent button", func(t *testing.T) {
		i := image.NewRGBA(image.Rect(0, 0, 320, 240))
		r := appui.NewRectangle(i, 50, 50)
		btn := layout.NewButton(r)
		s := layout.NewHStack()
		_, _ = btn.AttachToStack(s)
		regs := s.Damage(0, 0)
		s.Render(0, 0)

		// the button doesn't need to be painted,
		// but the region it bounds is still clickable
		require.Empty(t, regs)
		_, ok := btn.Contains(25, 25)
		require.True(t, ok)
	})
}
