package ui

import (
	"embed"
	"image"

	"github.com/gchumillas/prism/internal/platform"
)

//go:embed icons/*.png
var fs embed.FS

const (
	Black       = uint32(0x000000_ff)
	White       = uint32(0xffffff_ff)
	Transparent = uint32(0x000000_00)
)

type Env interface {
	Canvas() *image.RGBA
	Touch() *platform.Touch
}
