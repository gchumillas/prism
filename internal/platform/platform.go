package platform

import "image"

type Refresher interface {
	Refresh([]image.Rectangle) error
}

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
