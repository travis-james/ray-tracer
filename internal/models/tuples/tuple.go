package models

import (
	"log"
	"math"
)

type Tuple struct {
	X float64
	Y float64
	Z float64
	W float64
}

const EPSILON float64 = 0.00001

func Point(x, y, z float64) Tuple {
	return Tuple{x, y, z, 1}
}

func Vector(x, y, z float64) Tuple {
	return Tuple{x, y, z, 0}
}

func (a Tuple) Equals(ot Tuple) bool {
	return floatsAreEqual(a.X, ot.X) &&
		floatsAreEqual(a.Y, ot.Y) &&
		floatsAreEqual(a.Z, ot.Z) &&
		floatsAreEqual(a.W, ot.W)
}

func floatsAreEqual(a, b float64) bool {
	return math.Abs(a-b) < EPSILON
}

func (a Tuple) IsVector() bool {
	return a.W == 0.0
}

func (a Tuple) Add(b Tuple) Tuple {
	if a.W == 1 && b.W == 1 {
		log.Printf("WARNING: adding two points: %+v + %+v", a, b)
	}
	return Tuple{
		X: a.X + b.X,
		Y: a.Y + b.Y,
		Z: a.Z + b.Z,
		W: a.W + b.W,
	}
}

func (a Tuple) Subtract(ot Tuple) Tuple {
	if a.IsVector() && !ot.IsVector() {
		log.Printf("WARNING: adding two points: %+v + %+v", a, ot)
	}
	return Tuple{
		X: a.X - ot.X,
		Y: a.Y - ot.Y,
		Z: a.Z - ot.Z,
		W: a.W - ot.W,
	}
}

func (a Tuple) Negate() Tuple {
	return Tuple{
		X: -a.X,
		Y: -a.Y,
		Z: -a.Z,
		W: -a.W,
	}
}

func (a Tuple) Multiply(f float64) Tuple {
	return Tuple{a.X * f, a.Y * f, a.Z * f, a.W * f}
}

func (a Tuple) Divide(f float64) Tuple {
	return Tuple{a.X / f, a.Y / f, a.Z / f, a.W / f}
}

func (a Tuple) Magnitude() float64 {
	return math.Sqrt((a.X * a.X) + (a.Y * a.Y) + (a.Z * a.Z) + (a.W * a.W))
}

func (a Tuple) Normalize() Tuple {
	mag := a.Magnitude()
	if mag == 0 {
		log.Printf("WARNING: magnitude is zero, divide by zero error incoming...")
	}
	return Vector(a.X/mag, a.Y/mag, a.Z/mag)
}

func (a Tuple) DotProduct(b Tuple) float64 {
	return a.X*b.X +
		a.Y*b.Y +
		a.Z*b.Z +
		a.W*b.Z
}

func (a Tuple) CrossProduct(b Tuple) Tuple {
	return Vector(
		a.Y*b.Z-a.Z*b.Y,
		a.Z*b.X-a.X*b.Z,
		a.X*b.Y-a.Y*b.X,
	)
}
