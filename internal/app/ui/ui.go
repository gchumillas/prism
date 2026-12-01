package ui

import (
	"embed"
	"errors"
	"image"
	"slices"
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

type Env struct {
	Touch  TapDispatcher
	Canvas *image.RGBA
}

type TapHandler struct {
	td         TapDispatcher
	handlerIds []int
}

func NewTapHandler(td TapDispatcher) *TapHandler {
	return &TapHandler{td: td}
}

func (th *TapHandler) AddHandler(btn Tappable, handler func()) (handlerId int) {
	handlerId = th.td.AddTapHandler(btn, handler)
	th.handlerIds = append(th.handlerIds, handlerId)
	return handlerId
}

func (th *TapHandler) RemoveHandler(handlerId int) error {
	if i := slices.Index(th.handlerIds, handlerId); i > -1 {
		th.handlerIds = slices.Delete(th.handlerIds, i, i+1)
		return th.td.RemoveTapHandler(handlerId)
	}
	return errors.New("handler ID not found")
}

func (th *TapHandler) Clear() {
	for _, id := range th.handlerIds {
		_ = th.td.RemoveTapHandler(id)
	}
	th.handlerIds = th.handlerIds[:0]
}
