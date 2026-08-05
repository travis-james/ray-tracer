package main

import (
	"fmt"

	"github.com/travis-james/ray-tracer/internal/models/tuple"
)

type Projectile struct {
	Position tuple.Tuple // Point
	Velocity tuple.Tuple // Vector
}

type Environment struct {
	Gravity tuple.Tuple // Vector
	Wind    tuple.Tuple // Vector
}

func main() {
	p := Projectile{
		Position: tuple.Point(0, 1, 0),
		Velocity: tuple.Vector(1, 1, 0).Normalize(),
	}
	e := Environment{
		Gravity: tuple.Vector(0, -0.1, 0),
		Wind:    tuple.Vector(-0.01, 0, 0),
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
