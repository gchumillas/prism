package ui

import "image/color"

func isTransparent(c color.Color) bool {
	_, _, _, a := c.RGBA()
	return a == 0
}
