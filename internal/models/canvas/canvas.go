package canvas

import (
	"fmt"
	"log"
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
	currentLineLen := 0
	for y := range c.Height {
		for x := range c.Width {
			pixelStr := c.Pixels[y][x].ToString()
			pixelStrLen := len(pixelStr)
			spaceLen := 0

			if currentLineLen > 0 {
				spaceLen++
			}

			if pixelStrLen+spaceLen+currentLineLen > 70 {
				retval.WriteString("\n")
				currentLineLen = 0
				spaceLen = 0
			}

			if spaceLen > 0 {
				retval.WriteString(" ")
				currentLineLen++
			}
			retval.WriteString(pixelStr)
			currentLineLen += pixelStrLen
		}

	}
	retval.WriteString("\n")

	return retval.String()
}
