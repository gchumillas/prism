package ui

import (
	"embed"
	"image"
	"image/draw"

	"github.com/gchumillas/prism/internal/platform"
)

//go:embed icons/*.png
var fs embed.FS

// minimal padding
var pad = image.Pt(8, 8)

type Env interface {
	Canvas() draw.Image
	Touch() *platform.Touch
	Refresh() error

	// current pen style
	PenStyle() string
	SetPenStyle(file string)
}
