package app

import (
	"image"

	"github.com/gchumillas/prism/internal/ui"
	prism "github.com/gchumillas/prism/ui"
)

type AlertDialog struct {
	app     *App
	text    string
	content *prism.Stack
	closeId int
	onClose func()
}

func (adc *AlertDialog) Mount() {
	adc.content.Add(prism.NewText(adc.app.Canvas, adc.text, adc.app.FontSize, 600))
	btn := ui.NewLabelButton(adc.app.Canvas, "Close", adc.app.FontSize)
	adc.closeId = adc.app.Touch.AddTapHandler(btn, adc.onClose)
	btn.Content().Width = adc.content.Size().X - 2*adc.content.PaddingX
	_ = btn.AttachTo(adc.content)
}

func (adc *AlertDialog) Unmount() {
	adc.content.Clear()
	_ = adc.app.Touch.RemoveTapHandler(adc.closeId)
}

func (adc *AlertDialog) Render(x, y int) []image.Rectangle {
	return adc.content.Render(x, y)
}

func (adc *AlertDialog) Size() image.Point {
	return adc.content.Size()
}

func (a *App) NewAlertDialog(text string, onClose func()) *Modal[*AlertDialog] {
	content := prism.NewVStack()
	content.PaddingX = 25
	content.PaddingY = 25
	content.Gap = 25
	ad := &AlertDialog{app: a, text: text, content: content, onClose: onClose}
	return NewModal(a, ad)
}
