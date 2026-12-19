package platform

type Button interface {
	Contains(x, y int) (order int, ok bool)
}
