package ui_test

import (
	"bytes"
	"image"
	"os"
	"testing"

	appui "github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
	"github.com/stretchr/testify/require"
)

func TestLoadImageButton(t *testing.T) {
	t.Run("load png", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 230))
		vs := layout.NewVStack()
		dat, err := os.ReadFile("testdata/icon1.png")
		require.NoError(t, err)
		btn, err := appui.LoadImageButtonFromPNG(c, bytes.NewReader(dat))
		require.NoError(t, err)
		_, _ = btn.AttachToStack(vs)
		size := vs.Size()
		require.Equal(t, image.Pt(34, 34), size)
	})

	t.Run("load jpeg", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 230))
		vs := layout.NewVStack()
		dat, err := os.ReadFile("testdata/icon1.jpg")
		require.NoError(t, err)
		btn, err := appui.LoadImageButtonFromJPEG(c, bytes.NewReader(dat))
		require.NoError(t, err)
		_, _ = btn.AttachToStack(vs)
		size := vs.Size()
		require.Equal(t, image.Pt(34, 34), size)
	})

	t.Run("Contains", func(t *testing.T) {
		c := image.NewRGBA(image.Rect(0, 0, 320, 230))
		vs := layout.NewVStack()
		dat, err := os.ReadFile("testdata/icon1.png")
		require.NoError(t, err)
		btn, err := appui.LoadImageButtonFromPNG(c, bytes.NewReader(dat))
		require.NoError(t, err)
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
