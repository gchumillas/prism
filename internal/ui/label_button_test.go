package ui_test

import (
	"image"
	"testing"

	appui "github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestLabelButton(t *testing.T) {
	t.Run("size", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()
		btn := appui.NewLabelButton(c, "Hello, World!", 10)
		_, _ = btn.AttachToStack(vs)
		size := vs.Size()
		require.Equal(t, image.Pt(257, 75), size)
	})

	t.Run("Contains", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 240))
		vs := layout.NewVStack()
		btn := appui.NewLabelButton(c, "Click me!", 10)
		_, _ = btn.AttachToStack(vs)
		vs.Render(100, 50)

		_, ok := btn.Contains(0, 0)
		require.False(t, ok) // outside
		_, ok = btn.Contains(100, 50)
		require.True(t, ok) // inside (left-top corner)
		_, ok = btn.Contains(110, 60)
		require.True(t, ok) // inside
	})
}
