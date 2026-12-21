// Package widget provides basic building blocks.
//
// [Image], [Label], and [Text] implement [layout.Widget] and can be combined to create more complex widgets.
package widget

import (
	"hash/maphash"
	"image/color"

	"github.com/gchumillas/prism/layout"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

var _ layout.Widget

var (
	defaultColor = color.NRGBA{A: 0xff}
	defaultDPI   = 226.

	seed   = maphash.MakeSeed()
	uiFont = func() *opentype.Font {
		f, err := opentype.Parse(goregular.TTF)
		if err != nil {
			panic(err)
		}
		return f
	}()
)
