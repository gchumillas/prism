package app

import (
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type alertDialogContent struct {
	app     *App
	modal   *Modal[*alertDialogContent]
	text    string
	content *prism.Stack
	closeId int
}

func (adc *alertDialogContent) Mount() {
	adc.content.Add(prism.NewText(adc.app.Canvas, adc.text, adc.app.FontSize, 600))
	btn := ui.NewLabelButton(adc.app.Canvas, "Close", adc.app.FontSize)
	adc.closeId = adc.app.Touch.AddTapHandler(btn, func() {
		adc.modal.Close()
		_ = adc.app.Refresh()
	})
	btn.Widget().Width = adc.content.Size().X - 2*adc.content.PaddingX
	_ = btn.AttachTo(adc.content)
}

func (adc *alertDialogContent) Unmount() {
	adc.content.Clear()
	_ = adc.app.Touch.RemoveTapHandler(adc.closeId)
}

func (adc *alertDialogContent) Render(x, y int) []image.Rectangle {
	return adc.content.Render(x, y)
}

func (adc *alertDialogContent) Size() image.Point {
	return adc.content.Size()
}

func (a *App) NewAlertDialog(text string) *Modal[*alertDialogContent] {
	content := prism.NewVStack()
	content.PaddingX = 25
	content.PaddingY = 25
	content.Gap = 25
	ad := &alertDialogContent{
		app:     a,
		text:    text,
		content: content,
	}
	ad.modal = NewModal(a, ad)
	return ad.modal
}
