package core

import "image"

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
