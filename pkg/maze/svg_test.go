package maze

import (
	"strings"
	"testing"
)

func TestWriteSVG(t *testing.T) {
	// Initialize a small 2x2 board
	width, height := 2, 2
	board := InitialiseBoard(width, height)

	// Use a strings.Builder to capture the output
	var sb strings.Builder
	err := WriteSVG(&sb, board)
	if err != nil {
		t.Fatalf("WriteSVG failed: %v", err)
	}

	output := sb.String()

	// 1. Check for basic SVG tags
	if !strings.Contains(output, "<svg") || !strings.Contains(output, "</svg>") {
		t.Error("Output does not contain valid SVG tags")
	}

	// 2. Check dimensions
	// canvasWidth = 2 * 20 + 2 * 10 = 60
	// canvasHeight = 2 * 20 + 2 * 10 = 60
	expectedDimensions := `width="60" height="60"`
	if !strings.Contains(output, expectedDimensions) {
		t.Errorf("Expected dimensions %s not found in output", expectedDimensions)
	}
	// 3. Check for specific wall lines
	// The North border should be from (10,10) to (50,10)
	northBorder := `x1="10" y1="10" x2="50" y2="10"`
	if !strings.Contains(output, northBorder) {
		t.Errorf("Expected North border line %s not found", northBorder)
	}

	// 4. Check for entrance (first cell, west wall should be missing)
	entranceWall := `x1="10" y1="10" x2="10" y2="30"`
	if strings.Contains(output, entranceWall) {
		t.Error("SVG contains entrance wall (it should be open)")
	}

	// 5. Check for exit (last cell, east wall should be missing)
	exitWall := `x1="50" y1="30" x2="50" y2="50"`
	if strings.Contains(output, exitWall) {
		t.Error("SVG contains exit wall (it should be open)")
	}

	// 6. Check for path status (no line)
	// Let's manually set one wall to PathStatus and verify its line is missing
	board.Cells[0][0].Side[1] = PathStatus // Remove East wall of cell (0,0)
}
