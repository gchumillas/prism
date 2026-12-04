//go:build !js

package app

import (
	"testing"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/stretchr/testify/require"
)

func BenchmarkApp_clearPage(b *testing.B) {
	t, err := platform.OpenTouch()
	require.NoError(b, err)

	d, err := platform.OpenDisplay()
	require.NoError(b, err)

	a := NewApp(t, d, d.Canvas(), 10)
	for b.Loop() {
		a.clearPage()
	}
}
