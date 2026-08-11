package canvas

import (
	"fmt"
	"log"
	"strings"

	"github.com/travis-james/ray-tracer/internal/models/color"
)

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
	if x < 0 || y < 0 || x >= c.Width || y >= c.Width {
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
	for i := range c.Height {
		for j := range c.Width {
			if j == 0 {
				retval.WriteString(c.Pixels[i][j].ToString())
			} else {
				retval.WriteString(" " + c.Pixels[i][j].ToString())
			}
		}
		retval.WriteString("\n")
	}
	return retval.String()
}
