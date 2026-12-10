package ui

import (
	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
)

var availStyles = []string{
	"icons/pencil.png",
	"icons/felt_pen.png",
	"icons/fountain_pen.png",
	"icons/highlighter.png",
}

type ToolSelectorDialog struct {
	*layout.Stack
	env       Env
	handlers  *platform.TapHandlers
	style     string
	styleBtns []*ToolButton
	onClose   func()
}

func NewToolSelectorDialog(e Env, onClose func()) *ToolSelectorDialog {
	tsd := &ToolSelectorDialog{env: e, onClose: onClose}
	tsd.Stack = layout.NewVStack()
	tsd.PaddingX = 25
	tsd.PaddingY = 25
	tsd.Gap = 25
	tsd.handlers = e.Touch().NewTapHandlers()
	tsd.mount()
	return tsd
}

func (tsd *ToolSelectorDialog) mount() {
	tsd.style = tsd.env.PenStyle()
	styles := layout.NewHStack()
	styles.Gap = 25
	tsd.styleBtns = tsd.styleBtns[:0]
	for _, style := range availStyles {
		btn := NewToolButton(tsd.env, style)
		tsd.handlers.AddHandler(btn, func() {
			tsd.style = style
			for _, b := range tsd.styleBtns {
				b.Content().Outlined = b == btn
			}
			_ = tsd.env.Refresh()
		})
		_ = btn.AttachToStack(styles)
		tsd.styleBtns = append(tsd.styleBtns, btn)
	}
	_ = styles.AttachToStack(tsd.Stack)

	closeBtn := ui.NewLabelButton(tsd.env.Image(), "Apply", 10)
	tsd.handlers.AddHandler(closeBtn, func() {
		tsd.env.SetPenStyle(tsd.style)
		tsd.onClose()
	})
	_ = closeBtn.AttachToStack(tsd.Stack)
}

func (tsd *ToolSelectorDialog) AttachToCanvas(parent *layout.Canvas, x, y int) error {
	for _, b := range tsd.styleBtns {
		c := b.Content()
		c.Outlined = c.style == tsd.env.PenStyle()
	}
	return tsd.Stack.AttachToCanvas(parent, x, y)
}
