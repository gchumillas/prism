//go:build eink

package display

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func BenchmarkDisplay_RefreshRegions(b *testing.B) {
	d, err := Open()
	require.NoError(b, err)

	regs := []Region{{X0: 0, Y0: 0, X1: Width, Y1: Height, Waveform: WaveformDU}}
	for b.Loop() {
		err = d.RefreshRegions(regs)
		require.NoError(b, err)
	}
}
