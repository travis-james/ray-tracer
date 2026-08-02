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

func (t Tuple) Equals(ot Tuple) bool {
	return floatsAreEqual(t.X, ot.X) &&
		floatsAreEqual(t.Y, ot.Y) &&
		floatsAreEqual(t.Z, ot.Z) &&
		floatsAreEqual(t.W, ot.W)
}

func floatsAreEqual(a, b float64) bool {
	return math.Abs(a-b) < EPSILON
}

func (t Tuple) IsVector() bool {
	return t.W == 0.0
}

func (t Tuple) Add(ot Tuple) Tuple {
	if t.W == 1 && ot.W == 1 {
		log.Printf("WARNING: adding two points: %+v + %+v", t, ot)
	}
	return Tuple{
		X: t.X + ot.X,
		Y: t.Y + ot.Y,
		Z: t.Z + ot.Z,
		W: t.W + ot.W,
	}
}

func (t Tuple) Subtract(ot Tuple) Tuple {
	if t.IsVector() && !ot.IsVector() {
		log.Printf("WARNING: adding two points: %+v + %+v", t, ot)
	}
	return Tuple{
		X: t.X - ot.X,
		Y: t.Y - ot.Y,
		Z: t.Z - ot.Z,
		W: t.W - ot.W,
	}
}

func (t Tuple) Negate() Tuple {
	return Tuple{
		X: -t.X,
		Y: -t.Y,
		Z: -t.Z,
		W: -t.W,
	}
}

func (t Tuple) Multiply(f float64) Tuple {
	return Tuple{t.X * f, t.Y * f, t.Z * f, t.W * f}
}

func (t Tuple) Divide(f float64) Tuple {
	return Tuple{t.X / f, t.Y / f, t.Z / f, t.W / f}
}

func (t Tuple) Magnitude() float64 {
	return math.Sqrt((t.X * t.X) + (t.Y * t.Y) + (t.Z * t.Z) + (t.W * t.W))
}

func (t Tuple) Normalize() Tuple {
	mag := t.Magnitude()
	if mag == 0 {
		log.Printf("WARNING: magnitude is zero, divide by zero error incoming...")
	}
	return Vector(t.X/mag, t.Y/mag, t.Z/mag)
}

func (t Tuple) DotProduct(ot Tuple) float64 {
	return t.X*ot.X +
		t.Y*ot.Y +
		t.Z*ot.Z +
		t.W*ot.Z
}
