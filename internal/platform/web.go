//go:build js

package platform

import (
	"errors"
	"image"
	"image/draw"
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
	Touch    *Touch
	Display  *Display
	Canvas   draw.Image
	FontSize float64
}

func LoadRuntime() (*Env, error) {
	env := make(chan *Env)

	canvas := image.NewRGBA(image.Rect(0, 0, canvasWidth, canvasHeight))
	t := &Touch{}
	d := &Display{canvas: canvas}

	syncCanvas = js.FuncOf(func(this js.Value, args []js.Value) any {
		js.CopyBytesToGo(canvas.Pix, args[0])
		d.RefreshCb = args[1]
		env <- &Env{
			Touch:    t,
			Display:  d,
			Canvas:   canvas,
			FontSize: 10,
		}
		return nil
	})

	tapCanvas = js.FuncOf(func(this js.Value, args []js.Value) any {
		x, y := args[0], args[1]
		t.Tap(x.Int(), y.Int())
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
	canvas    *image.RGBA
	RefreshCb js.Value
}

func (d *Display) Image() *image.RGBA {
	return d.canvas
}

func (d *Display) Refresh(rects []image.Rectangle) error {
	buf := js.Global().Get("Uint8Array").New(len(d.canvas.Pix))
	js.CopyBytesToJS(buf, d.canvas.Pix)
	size := d.canvas.Bounds().Size()
	for _, r := range rects {
		minX, minY := max(0, r.Min.X), max(0, r.Min.Y)
		maxX, maxY := min(size.X, r.Max.X), min(size.Y, r.Max.Y)
		if minX >= maxX || minY >= maxY {
			continue
		}
		x0, y0 := js.ValueOf(minX), js.ValueOf(minY)
		x1, y1 := js.ValueOf(maxX), js.ValueOf(maxY)
		d.RefreshCb.Invoke(buf, x0, y0, x1, y1)
	}
	return nil
}

// ---- Touch ---- //
type handler struct {
	id     int
	btn    Button
	action func()
}

type Touch struct {
	handlers []handler
	count    int
}

type TapHandlers struct {
	t          *Touch
	handlerIDs []int
}

func (t *Touch) NewTapHandlers() *TapHandlers {
	return &TapHandlers{t: t}
}

func (th *TapHandlers) AddHandler(btn Button, action func()) (handlerID int) {
	handlerID = th.t.addHandler(btn, action)
	th.handlerIDs = append(th.handlerIDs, handlerID)
	return handlerID
}

func (th *TapHandlers) RemoveHandler(handlerID int) error {
	if i := slices.Index(th.handlerIDs, handlerID); i > -1 {
		th.handlerIDs = slices.Delete(th.handlerIDs, i, i+1)
		return th.t.removeHandler(handlerID)
	}
	return errors.New("handler ID not found")
}

func (th *TapHandlers) Clear() {
	for _, id := range th.handlerIDs {
		_ = th.t.removeHandler(id)
	}
	th.handlerIDs = th.handlerIDs[:0]
}

func (t *Touch) Tap(x, y int) {
	order := -1
	var actions []func()
	for _, h := range t.handlers {
		ord, ok := h.btn.Contains(x, y)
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

func (t *Touch) addHandler(btn Button, action func()) int {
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
	select {}
}
