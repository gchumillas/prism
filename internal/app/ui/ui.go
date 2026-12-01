package ui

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

type TapHandler interface {
	AddHandler(btn Tappable, handler func()) (handlerId int)
	RemoveHandler(handlerId int) error
	Clear()
}

type TapDispatcher interface {
	NewTapHandler() TapHandler
	Listen()
}

type Env struct {
	Touch  TapDispatcher
	Canvas *image.RGBA
}
