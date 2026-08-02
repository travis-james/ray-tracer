package models

type Tuple struct {
	X float32
	Y float32
	Z float32
	W float32
}

func (t Tuple) isVector() bool {
	return t.W == 0.0
}
