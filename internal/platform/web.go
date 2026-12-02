//go:build js

package platform

import (
	"errors"
	"image"
	"slices"
	"syscall/js"
)

const (
	canvasWidth  = 1404
	canvasHeight = 1872
)

var (
	syncCanvas js.Func
	tapCanvas  js.Func
)

type Env struct {
	Trackpad *Trackpad
	Display  *Display
	Canvas   *image.RGBA
	FontSize float64
}

func LoadRuntime() (*Env, error) {
	env := make(chan *Env)

	canvas := image.NewRGBA(image.Rect(0, 0, canvasWidth, canvasHeight))
	td := &Trackpad{}
	ws := &Display{Canvas: canvas}

	syncCanvas = js.FuncOf(func(this js.Value, args []js.Value) any {
		js.CopyBytesToGo(canvas.Pix, args[0])
		ws.RefreshCb = args[1]
		env <- &Env{
			Trackpad: td,
			Display:  ws,
			Canvas:   canvas,
			FontSize: 10,
		}
		return nil
	})

	tapCanvas = js.FuncOf(func(this js.Value, args []js.Value) any {
		x, y := args[0], args[1]
		td.Tap(x.Int(), y.Int())
		return nil
	})

	js.Global().Set("prism", js.ValueOf(map[string]any{
		"syncCanvas": syncCanvas,
		"tapCanvas":  tapCanvas,
	}))

	return <-env, nil
}

// ---- Display ----
type Display struct {
	Canvas    *image.RGBA
	RefreshCb js.Value
}

func (s *Display) Refresh(regs []image.Rectangle) error {
	buf := js.Global().Get("Uint8Array").New(len(s.Canvas.Pix))
	js.CopyBytesToJS(buf, s.Canvas.Pix)
	size := s.Canvas.Bounds().Size()
	for _, r := range regs {
		minX, minY := max(0, r.Min.X), max(0, r.Min.Y)
		maxX, maxY := min(size.X, r.Max.X), min(size.Y, r.Max.Y)
		if minX >= maxX || minY >= maxY {
			continue
		}
		x0, y0 := js.ValueOf(minX), js.ValueOf(minY)
		x1, y1 := js.ValueOf(maxX), js.ValueOf(maxY)
		s.RefreshCb.Invoke(buf, x0, y0, x1, y1)
	}
	return nil
}

// ---- Trackpad ---- //
type handler struct {
	id     int
	btn    Button
	action func()
}

type Trackpad struct {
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

func (t *Trackpad) Tap(x, y int) {
	for i := len(t.handlers) - 1; i >= 0; i-- {
		h := &t.handlers[i]
		if h.btn.Contains(x, y) {
			h.action()
			break
		}
	}
}

func (t *Trackpad) addHandler(btn Button, action func()) int {
	t.count++
	t.handlers = append(t.handlers, handler{
		id:     t.count,
		btn:    btn,
		action: action,
	})
	return t.count
}

func (t *Trackpad) removeHandler(id int) error {
	for i, h := range t.handlers {
		if h.id == id {
			t.handlers = slices.Delete(t.handlers, i, i+1)
			return nil
		}
	}
	return errors.New("handler ID not found")
}

func (td *Trackpad) Listen() {
	select {}
}
