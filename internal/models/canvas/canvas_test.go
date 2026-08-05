package canvas

import (
	"testing"

	"github.com/travis-james/ray-tracer/internal/models/color"
)

func TestNewCanvas(t *testing.T) {
	width := 10
	height := 20
	canvas := NewCanvas(width, height)
	if canvas.Width != width {
		t.Fatalf("got: %d, expected: %d", canvas.Width, width)
	}
	if canvas.Height != height {
		t.Fatalf("got: %d, expected: %d", canvas.Height, height)
	}
	c := color.Color{}
	for y := range canvas.Pixels {
		for x := range canvas.Pixels[y] {
			if !canvas.Pixels[y][x].Equals(c) {
				t.Fatalf("got: %+v, expected: %+v", canvas.Pixels[y][x], c)
			}
		}
	}
}

func TestWritePixel(t *testing.T) {
	c := NewCanvas(10, 20)
	col := color.Color{Red: 1, Green: 0, Blue: 0}
	x := 2
	y := 3
	c.WritePixel(x, y, col)
	got := c.Pixels[y][x]
	if !got.Equals(col) {
		t.Fatalf("got: %+v, expected: %+v", got, col)
	}
}
