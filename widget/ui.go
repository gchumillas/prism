package widget

import (
	"hash/maphash"
	"image/color"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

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
