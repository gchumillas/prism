//go:build !js

package platform

import (
	"errors"
	"image"
	"slices"

	"github.com/gchumillas/prism/display"
	"github.com/gchumillas/prism/touch"
)

type Env struct {
	Trackpad *Trackpad
	Display  *Display
	Canvas   *image.RGBA
	FontSize float64
}

func LoadRuntime() (_ *Env, err error) {
	s, err := OpenDisplay()
	if err != nil {
		return nil, err
	}

	td, err := OpenTrackpad()
	if err != nil {
		return nil, err
	}

	return &Env{
		Trackpad: td,
		Display:  s,
		Canvas:   s.Canvas(),
		FontSize: 10,
	}, nil
}

// ---- Display ----
type Display struct {
	display *display.Display
}

func OpenDisplay() (s *Display, err error) {
	s = &Display{}
	if s.display, err = display.Open(); err != nil {
		return
	}
	return
}

func (s *Display) Canvas() *image.RGBA {
	return s.display.Canvas()
}

func (s *Display) Refresh(regs []image.Rectangle) error {
	var rs []display.Region
	for _, reg := range regs {
		rs = append(rs, display.Region{
			X0: int(reg.Min.X), Y0: int(reg.Min.Y), X1: int(reg.Max.X), Y1: int(reg.Max.Y),
			Waveform: display.WaveformGC16,
		})
	}
	return s.display.RefreshRegions(rs)
}

// ---- Trackpad ----
type handler struct {
	id     int
	btn    Button
	action func()
}

type Trackpad struct {
	touch    *touch.Touch
	handlers []handler
	count    int
}

type TapHandlers struct {
	td         *Trackpad
	handlerIds []int
}

func (td *Trackpad) NewTapHandlers() *TapHandlers {
	return &TapHandlers{td: td}
}

func (th *TapHandlers) AddHandler(btn Button, handler func()) (handlerId int) {
	handlerId = th.td.addHandler(btn, handler)
	th.handlerIds = append(th.handlerIds, handlerId)
	return handlerId
}

func (th *TapHandlers) RemoveHandler(handlerId int) error {
	if i := slices.Index(th.handlerIds, handlerId); i > -1 {
		th.handlerIds = slices.Delete(th.handlerIds, i, i+1)
		return th.td.removeHandler(handlerId)
	}
	return errors.New("handler ID not found")
}

func (th *TapHandlers) Clear() {
	for _, id := range th.handlerIds {
		_ = th.td.removeHandler(id)
	}
	th.handlerIds = th.handlerIds[:0]
}

func OpenTrackpad() (td *Trackpad, err error) {
	td = &Trackpad{}
	if td.touch, err = touch.Open(); err != nil {
		return
	}
	return
}

func (td *Trackpad) addHandler(btn Button, action func()) (id int) {
	td.count++
	td.handlers = append(td.handlers, handler{
		id:     td.count,
		btn:    btn,
		action: action,
	})
	return td.count
}

func (td *Trackpad) removeHandler(id int) error {
	for i, h := range td.handlers {
		if h.id == id {
			td.handlers = slices.Delete(td.handlers, i, i+1)
			return nil
		}
	}
	return errors.New("handler ID not found")
}

func (td *Trackpad) Listen() {
	ts := &touch.TouchState{}
	var curPoint, prevPoint touch.TouchPoint
	for {
		if err := td.touch.Read(ts); err != nil {
			panic(err)
		}

		curPoint = ts.Points[0]
		if curPoint.ID < 0 && prevPoint.ID > 0 {
			handlers := slices.Clone(td.handlers)
			for i := len(handlers) - 1; i >= 0; i-- {
				handler := &handlers[i]
				if handler.btn.Contains(int(prevPoint.X), int(display.Height-prevPoint.Y)) {
					handler.action()
					break
				}
			}
		}

		prevPoint = curPoint
	}
}
