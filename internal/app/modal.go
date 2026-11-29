package app

import (
	"image"

	"github.com/gchumillas/prism/ui"
)

type ModalContent interface {
	Mount()
	Unmount()
	Render(x, y int) (dirtyRegs []image.Rectangle)
	Size() image.Point
}

type Modal struct {
	app        *App
	backdrop   *ui.Stack
	panel      *ui.Stack
	content    ModalContent
	backdropId int

	contentPos image.Point
}

func (a *App) NewModal(content ModalContent) *Modal {
	return &Modal{
		app:      a,
		backdrop: ui.NewVStack(),
		panel:    ui.NewVStack(),
		content:  content,
	}
}

func (m *Modal) Open() {
	b := m.app.Canvas.Bounds()
	backdropBtn := ui.NewButton(NewRectangle(m.app.Canvas, b.Dx(), b.Dy(), WithFillColor(Transparent)))
	m.backdropId = m.app.Touch.AddTapHandler(backdropBtn, func() {})
	_ = backdropBtn.AttachTo(m.backdrop)

	m.content.Mount()

	size := m.content.Size()
	m.contentPos = image.Pt((b.Dx()-size.X)/2, (b.Dy()-size.Y)/2)
	m.panel.Add(NewRectangle(m.app.Canvas, size.X, size.Y, WithFillColor(White), WithStrokeColor(Black)))
}

func (m *Modal) Close() {
	m.backdrop.Clear()
	_ = m.app.Touch.RemoveTapHandler(m.backdropId)
	m.panel.Clear()
	m.content.Unmount()
}

func (m *Modal) Render() []image.Rectangle {
	x, y := m.contentPos.X, m.contentPos.Y
	m.backdrop.Render(0, 0)
	dirtyRegs := m.panel.Render(x, y)
	dirtyRegs = append(dirtyRegs, m.content.Render(x, y)...)
	return ui.CombineRegions(dirtyRegs)
}
