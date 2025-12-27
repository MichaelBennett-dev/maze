package maze

import (
	"maze/internal/dset"
	"testing"
)

func TestInitialiseBoard(t *testing.T) {
	width, height := 3, 4
	board := InitialiseBoard(width, height)

	if board.Width != width {
		t.Errorf("Expected width %d, got %d", width, board.Width)
	}
	if board.Height != height {
		t.Errorf("Expected height %d, got %d", height, board.Height)
	}

	// Total cells should be width * height
	expectedCells := width * height
	actualCells := 0
	for _, row := range board.Cells {
		actualCells += len(row)
	}
	if actualCells != expectedCells {
		t.Errorf("Expected %d total cells, got %d", expectedCells, actualCells)
	}

	// Verify IDs are unique and sequential
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			expectedID := i*width + j
			if board.Cells[i][j].ID != expectedID {
				t.Errorf("Cell at [%d][%d] expected ID %d, got %d", i, j, expectedID, board.Cells[i][j].ID)
			}
		}
	}

	// Verify the number of internal walls
	// Vertical walls (East-West): height * (width - 1)
	// Horizontal walls (North-South): (height - 1) * width
	expectedWalls := height*(width-1) + (height-1)*width
	if len(board.Walls) != expectedWalls {
		t.Errorf("Expected %d internal walls, got %d", expectedWalls, len(board.Walls))
	}
}

func TestGenerateMaze(t *testing.T) {
	width, height := 5, 5
	board := InitialiseBoard(width, height)
	board.GenerateMaze()

	// In a perfect maze (no loops, all cells reachable):
	// Number of removed walls should be (Total Cells - 1)
	removedWallsCount := 0

	// Count paths in one direction to avoid double-counting across cells
	// We'll iterate through the Walls list and check if they were turned into Paths
	for _, wall := range board.Walls {
		if wall.Cell1.Side[wall.Direction] == PathStatus {
			removedWallsCount++
		}
	}

	expectedRemoved := (width * height) - 1
	if removedWallsCount != expectedRemoved {
		t.Errorf("Expected %d removed walls for a perfect maze, got %d", expectedRemoved, removedWallsCount)
	}

	// Verify that the disjoint set logic resulted in all cells belonging to the same set
	ds := dset.NewSet(width * height)
	// Re-run the path connections through a disjoint set to verify connectivity
	for _, wall := range board.Walls {
		if wall.Cell1.Side[wall.Direction] == PathStatus {
			ds.Join(wall.Cell1.ID, wall.Cell2.ID)
		}
	}

	root := ds.FindRepresentative(0)
	for i := 1; i < width*height; i++ {
		if ds.FindRepresentative(i) != root {
			t.Errorf("Cell %d is not connected to the rest of the maze", i)
		}
	}
}
