package appui

import (
	"embed"
	"image"
)

//go:embed icons/*.png
var FS embed.FS

const (
	black       = uint32(0x000000_ff)
	white       = uint32(0xffffff_ff)
	transparent = uint32(0x000000_00)
)

type Tappable interface {
	Contains(x, y int) bool
}

type TapDispatcher interface {
	AddTapHandler(btn Tappable, action func()) (id int)
	RemoveTapHandler(id int) error
	Listen()
}

type Context struct {
	Touch  TapDispatcher
	Canvas *image.RGBA
}
