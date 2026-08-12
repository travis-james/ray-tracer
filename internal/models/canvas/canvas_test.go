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

func TestCreateHeader(t *testing.T) {
	c := NewCanvas(5, 3)
	expected := "P3\n5 3\n255\n"
	got := c.createHeader()
	if got != expected {
		t.Fatalf("got: %v\nexpected: %v", got, expected)
	}
}

func TestCreatePPMPixelData(t *testing.T) {
	c := NewCanvas(5, 3)
	var (
		c1 = color.Color{Red: 1.5, Green: 0, Blue: 0}
		c2 = color.Color{Red: 0, Green: 0.5, Blue: 0}
		c3 = color.Color{Red: -0.5, Green: 0, Blue: 1}
	)
	c.WritePixel(0, 0, c1)
	c.WritePixel(2, 1, c2)
	c.WritePixel(4, 2, c3)

	expected := `255 0 0 0 0 0 0 0 0 0 0 0 0 0 0
0 0 0 0 0 0 0 128 0 0 0 0 0 0 0
0 0 0 0 0 0 0 0 0 0 0 0 0 0 255
`

	got := c.createPPMPixelData()
	if got != expected {
		t.Fatalf("got: %q\nexpected: %q", got, expected)
	}
}

// no line in a PPM file should be more than 70 characters long.
func TestCreatePPMPixelData_LengthLimit(t *testing.T) {
	w, h := 10, 2
	c := NewCanvas(w, h)
	color := color.Color{Red: 1, Green: 0.8, Blue: 0.6}
	for y := range h {
		for x := range w {
			c.WritePixel(x, y, color)
		}
	}

	expected := `255 204 153 255 204 153 255 204 153 255 204 153 255 204 153 255 204
153 255 204 153 255 204 153 255 204 153 255 204 153
255 204 153 255 204 153 255 204 153 255 204 153 255 204 153 255 204
153 255 204 153 255 204 153 255 204 153 255 204 153
`

	got := c.createPPMPixelData()
	if got != expected {
		t.Fatalf("got: %q\nexpected: %q", got, expected)
	}
}

func TestRoundFloat(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		expected int
	}{
		{
			name:     "clamp to zero",
			value:    -0.5,
			expected: 0,
		},
		{
			name:     "clamp to 255",
			value:    1.0,
			expected: 255,
		},
		{
			name:     "normal",
			value:    0.5,
			expected: 128,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := roundFloat(test.value)
			if got != test.expected {
				t.Fatalf("got: %d, expected: %d", got, test.expected)
			}
		})
	}
}
