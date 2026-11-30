package ui

type (
	WithFillColor   uint32
	WithStrokeColor uint32
	WithLineWidth   float64
)

const (
	black       = uint32(0x000000_ff)
	white       = uint32(0xffffff_ff)
	transparent = uint32(0x000000_00)
)
