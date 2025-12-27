package maze

import (
	"fmt"
	"io"
)

const (
	cellSize = 20
	padding  = 10
	stroke   = 2
)

// WriteSVG writes the maze board as an SVG to the provided writer.
func WriteSVG(w io.Writer, b *Board) error {
	canvasWidth := b.Width*cellSize + 2*padding
	canvasHeight := b.Height*cellSize + 2*padding

	if _, err := fmt.Fprintf(w, `<svg width="%d" height="%d" viewBox="0 0 %d %d" xmlns="http://www.w3.org/2000/svg">
	<rect width="100%%" height="100%%" fill="white" />
	<g stroke="black" stroke-width="%d" stroke-linecap="round">
`, canvasWidth, canvasHeight, canvasWidth, canvasHeight, stroke); err != nil {
		return err
	}

	// Draw the outer border first (North)
	if _, err := fmt.Fprintf(w, "\t\t<line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" />\n", padding, padding, padding+b.Width*cellSize, padding); err != nil {
		return err
	}

	for y := 0; y < b.Height; y++ {
		for x := 0; x < b.Width; x++ {
			cell := b.Cells[y][x]
			x1 := padding + x*cellSize
			y1 := padding + y*cellSize
			x2 := x1 + cellSize
			y2 := y1 + cellSize

			// West wall: Draw only if it's the left edge AND NOT the first cell (entrance)
			if x == 0 && y != 0 {
				if _, err := fmt.Fprintf(w, "\t\t<line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" />\n", x1, y1, x1, y2); err != nil {
					return err
				}
			}

			// East wall: Draw if WallStatus OR if it's the right edge AND NOT the last cell (exit)
			isLastCell := x == b.Width-1 && y == b.Height-1
			if cell.Side[1] == WallStatus && !isLastCell {
				if _, err := fmt.Fprintf(w, "\t\t<line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" />\n", x2, y1, x2, y2); err != nil {
					return err
				}
			}
			// South wall
			if cell.Side[2] == WallStatus {
				if _, err := fmt.Fprintf(w, "\t\t<line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" />\n", x1, y2, x2, y2); err != nil {
					return err
				}
			}
		}
	}

	_, err := fmt.Fprint(w, "\t</g>\n</svg>")
	return err
}
