package ui

import (
	"image"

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

type ToolDialog struct {
	st        *layout.Stack
	env       Env
	handlers  *platform.TapHandlers
	styleBtns []*ToolButton
	Style     string
	CloseBtn  *layout.Button[*ui.LabelButtonContent]
}

func NewToolDialog(e Env) *Modal[*ToolDialog] {
	td := &ToolDialog{
		env:      e,
		handlers: e.Touch().NewTapHandlers(),
	}

	td.st = layout.NewVStack()
	td.st.PaddingX, td.st.PaddingY = 25, 25
	td.st.Gap = 25

	styles := layout.NewHStack()
	styles.Gap = 25
	td.styleBtns = td.styleBtns[:0]
	for _, style := range availStyles {
		btn := NewToolButton(td.env, style)
		td.handlers.AddHandler(btn, func() {
			td.Style = style
			for _, b := range td.styleBtns {
				b.Content().Outlined = b == btn
			}
			_ = td.env.Refresh()
		})
		_, _ = btn.AttachToStack(styles)
		td.styleBtns = append(td.styleBtns, btn)
	}
	_, _ = styles.AttachToStack(td.st)

	td.CloseBtn = ui.NewLabelButton(td.env.Image(), "Apply", 10)
	_, _ = td.CloseBtn.AttachToStack(td.st)

	return NewModal(e, td)
}

func (td *ToolDialog) AttachToCanvas(c *layout.Canvas, x, y int) (detach func() bool, err error) {
	td.Style = td.env.PenStyle()
	for _, b := range td.styleBtns {
		c := b.Content()
		c.Outlined = c.style == td.env.PenStyle()
	}

	return td.st.AttachToCanvas(c, x, y)
}

func (td *ToolDialog) Size() image.Point {
	return td.st.Size()
}
