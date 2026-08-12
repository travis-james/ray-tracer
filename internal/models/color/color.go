package color

import (
	"github.com/travis-james/ray-tracer/internal/utils"
)

type Color struct {
	Red   float64
	Green float64
	Blue  float64
}

func (c Color) Add(d Color) Color {
	return Color{c.Red + d.Red, c.Green + d.Green, c.Blue + d.Blue}
}

func (c Color) Subtract(d Color) Color {
	return Color{c.Red - d.Red, c.Green - d.Green, c.Blue - d.Blue}
}

func (c Color) Equals(d Color) bool {
	return utils.FloatsAreEqual(c.Red, d.Red) &&
		utils.FloatsAreEqual(c.Green, d.Green) &&
		utils.FloatsAreEqual(c.Blue, d.Blue)
}

func (c Color) MultiplyScalar(f float64) Color {
	return Color{c.Red * f, c.Green * 2, c.Blue * 2}
}

func (c Color) MultiplyColor(d Color) Color {
	return Color{c.Red * d.Red, c.Green * d.Green, c.Blue * d.Blue}
}
