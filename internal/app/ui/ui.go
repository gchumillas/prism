package ui

import (
	"embed"
	"image"

	"github.com/gchumillas/prism/internal/platform"
)

//go:embed icons/*.png
var FS embed.FS

const (
	black       = uint32(0x000000_ff)
	white       = uint32(0xffffff_ff)
	transparent = uint32(0x000000_00)
)

type Env struct {
	Touch  *platform.TouchDispatcher
	Canvas *image.RGBA
}
