package app

func fillSlice[T uint8](slice []T, value T) {
	slice[0] = value
	for j := 1; j < len(slice); j *= 2 {
		copy(slice[j:], slice[:j])
	}
}
