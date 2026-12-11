package widget_test

import "image"

type Env struct {
	canvas *image.RGBA
}

// TODO: remove this
func NewEnv() *Env {
	c := image.NewRGBA(image.Rect(0, 0, 640, 480))
	return &Env{canvas: c}
}
