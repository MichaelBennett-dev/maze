package maze

import (
	"fmt"
	"io"

	"github.com/jung-kurt/gofpdf"
)

const margin = 10.0 // mm

// WritePDF writes the maze board as a PDF to the provided writer.
func WritePDF(w io.Writer, b *Board, pageSize string) error {
	// gofpdf.New expects "P" (Portrait) or "L" (Landscape), unit "mm", size, and font dir
	pdf := gofpdf.New("P", "mm", pageSize, "")
	pdf.AddPage()

	// Get page dimensions
	pw, ph := pdf.GetPageSize()
	usableWidth := pw - (2 * margin)
	usableHeight := ph - (2 * margin)

	// Calculate cell size to scale maze to fit both width and height
	scaleX := usableWidth / float64(b.Width)
	scaleY := usableHeight / float64(b.Height)

	pdfCellSize := scaleX
	if scaleY < scaleX {
		pdfCellSize = scaleY
	}

	pdf.SetLineCapStyle("round")
	pdf.SetLineWidth(0.5)
	pdf.SetHeaderFunc(nil)

	for y := 0; y < b.Height; y++ {
		for x := 0; x < b.Width; x++ {
			cell := b.Cells[y][x]
			x1 := margin + float64(x)*pdfCellSize
			y1 := margin + float64(y)*pdfCellSize
			x2 := x1 + pdfCellSize
			y2 := y1 + pdfCellSize

			// North wall: Draw for all cells in the first row
			if y == 0 {
				pdf.Line(x1, y1, x2, y1)
			}

			// West wall: Draw if left edge and not the first cell (entrance)
			if x == 0 && y != 0 {
				pdf.Line(x1, y1, x1, y2)
			}

			// East wall: Draw if WallStatus and not the last cell (exit)
			isLastCell := x == b.Width-1 && y == b.Height-1
			if cell.Side[1] == WallStatus && !isLastCell {
				pdf.Line(x2, y1, x2, y2)
			}
			// South wall
			if cell.Side[2] == WallStatus {
				pdf.Line(x1, y2, x2, y2)
			}
		}
	}

	return pdf.Output(w)
}

// GetValidPageSize normalizes the input string to gofpdf supported types.
func GetValidPageSize(input string) (string, error) {
	switch input {
	case "A3", "A4", "A5", "A6", "Letter":
		return input, nil
	default:
		return "", fmt.Errorf("unsupported page size: %s", input)
	}
}
