package platform

type Button interface {
	Contains(x, y int) bool
}
