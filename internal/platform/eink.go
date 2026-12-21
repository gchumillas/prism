//go:build !js

package platform

import (
	"errors"
	"image"
	"slices"

	"github.com/gchumillas/prism/internal/device/display"
	"github.com/gchumillas/prism/internal/device/touch"
)

type Env struct {
	Touch    *Touch
	Display  *Display
	FontSize float64
}

func LoadRuntime() (_ *Env, err error) {
	d, err := OpenDisplay()
	if err != nil {
		return nil, err
	}

	t, err := OpenTouch()
	if err != nil {
		return nil, err
	}

	return &Env{
		Touch:    t,
		Display:  d,
		FontSize: 10,
	}, nil
}

// ---- Display ----
type Display struct {
	display *display.Display
}

func OpenDisplay() (d *Display, err error) {
	d = &Display{}
	if d.display, err = display.Open(); err != nil {
		return
	}
	return
}

func (d *Display) Image() *image.RGBA {
	return d.display.Canvas()
}

func (d *Display) Refresh(rects []image.Rectangle) error {
	var regions []display.Region
	for _, r := range rects {
		regions = append(regions, display.Region{
			X0: int(r.Min.X), Y0: int(r.Min.Y), X1: int(r.Max.X), Y1: int(r.Max.Y),
			Waveform: display.WaveformGC16,
		})
	}
	return d.display.RefreshRegions(regions)
}

// ---- Touch ----
type handler struct {
	id     int
	btn    Button
	action func()
}

type Touch struct {
	touch    *touch.Touch
	handlers []handler
	count    int
}

type Handlers struct {
	t          *Touch
	handlerIDs []int
}

func (t *Touch) NewHandlers() *Handlers {
	return &Handlers{t: t}
}

func (h *Handlers) AddHandler(btn Button, action func()) (handlerID int) {
	handlerID = h.t.addHandler(btn, action)
	h.handlerIDs = append(h.handlerIDs, handlerID)
	return handlerID
}

func (h *Handlers) RemoveHandler(handlerID int) error {
	if i := slices.Index(h.handlerIDs, handlerID); i > -1 {
		h.handlerIDs = slices.Delete(h.handlerIDs, i, i+1)
		return h.t.removeHandler(handlerID)
	}
	return errors.New("handler ID not found")
}

func (h *Handlers) Clear() {
	for _, id := range h.handlerIDs {
		_ = h.t.removeHandler(id)
	}
	h.handlerIDs = h.handlerIDs[:0]
}

func OpenTouch() (t *Touch, err error) {
	t = &Touch{}
	if t.touch, err = touch.Open(); err != nil {
		return
	}
	return
}

func (t *Touch) addHandler(btn Button, action func()) (id int) {
	t.count++
	t.handlers = append(t.handlers, handler{
		id:     t.count,
		btn:    btn,
		action: action,
	})
	return t.count
}

func (t *Touch) removeHandler(id int) error {
	for i, h := range t.handlers {
		if h.id == id {
			t.handlers = slices.Delete(t.handlers, i, i+1)
			return nil
		}
	}
	return errors.New("handler ID not found")
}

func (t *Touch) Listen() {
	ts := &touch.TouchState{}
	var curPoint, prevPoint touch.TouchPoint
	for {
		if err := t.touch.Read(ts); err != nil {
			panic(err)
		}

		curPoint = ts.Points[0]
		if curPoint.ID < 0 && prevPoint.ID > 0 {
			handlers := slices.Clone(t.handlers)
			order := -1
			var actions []func()
			for _, h := range handlers {
				ord, ok := h.btn.Contains(int(prevPoint.X), int(display.Height-prevPoint.Y))
				if !ok {
					continue
				}
				switch {
				case ord > order:
					order = ord
					actions = []func(){h.action}
				case ord == order:
					actions = append(actions, h.action)
				}
			}
			for _, action := range actions {
				action()
			}
		}

		prevPoint = curPoint
	}
}
