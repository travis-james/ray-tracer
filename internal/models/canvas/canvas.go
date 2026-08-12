package canvas

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/travis-james/ray-tracer/internal/models/color"
)

const MAX_LINE_LENGTH = 70

// Width is columns, number of pixels horizontally, x-axis.
// Height is rows, number of pixels vertically, y-axis.
// pixels[y][x]
type Canvas struct {
	Width  int
	Height int
	Pixels [][]color.Color
}

func NewCanvas(w, h int) Canvas {
	pixels := make([][]color.Color, h)
	for i := range pixels {
		pixels[i] = make([]color.Color, w)
	}
	return Canvas{
		Width:  w,
		Height: h,
		Pixels: pixels,
	}
}

func (c *Canvas) WritePixel(x, y int, d color.Color) {
	if x < 0 || y < 0 || x >= c.Width || y >= c.Height {
		log.Printf("WARNING: WritePixel, coordinates are out of bounds, no action taken")
		return
	}
	c.Pixels[y][x] = d
}

func (c Canvas) CanvasToPPM(fileName string) (string, error) {
	header := c.createHeader()

	return header, nil
}

func (c Canvas) createHeader() string {
	return fmt.Sprintf("P3\n%d %d\n255\n", c.Width, c.Height)
}

func (c Canvas) createPPMPixelData() string {
	var retval strings.Builder
	currentLineLen := 0

	writeValue := func(s string) {
		needed := len(s)
		if currentLineLen > 0 {
			needed++
		}
		if currentLineLen+needed > MAX_LINE_LENGTH {
			retval.WriteString("\n")
			currentLineLen = 0
		}
		if currentLineLen > 0 {
			retval.WriteString(" ")
			currentLineLen++
		}
		retval.WriteString(s)
		currentLineLen += len(s)
	}

	for y := range c.Height {
		for x := range c.Width {
			writeValue(fmt.Sprintf("%d", roundFloat(c.Pixels[y][x].Red)))
			writeValue(fmt.Sprintf("%d", roundFloat(c.Pixels[y][x].Green)))
			writeValue(fmt.Sprintf("%d", roundFloat(c.Pixels[y][x].Blue)))

		}
		retval.WriteString("\n")
		currentLineLen = 0
	}

	return retval.String()
}

func roundFloat(f float64) int {
	v := int(math.Round(f * 255))
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return v
}
