package main

import (
	"fmt"

	models "github.com/travis-james/ray-tracer/internal/models/tuples"
)

type Projectile struct {
	Position models.Tuple // Point
	Velocity models.Tuple // Vector
}

type Environment struct {
	Gravity models.Tuple // Vector
	Wind    models.Tuple // Vector
}

func main() {
	p := Projectile{
		Position: models.Point(0, 1, 0),
		Velocity: models.Vector(1, 1, 0).Normalize(),
	}
	e := Environment{
		Gravity: models.Vector(0, -0.1, 0),
		Wind:    models.Vector(-0.01, 0, 0),
	}

	for p.Position.Y > 0 {
		p = tick(e, p)
		fmt.Printf("position: %+v\n", p.Position)
	}
}

func tick(env Environment, p Projectile) Projectile {
	return Projectile{
		Position: p.Position.Add(p.Velocity),
		Velocity: p.Velocity.Add(env.Gravity.Add(env.Wind)),
	}
}
