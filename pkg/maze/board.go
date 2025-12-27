package maze

import (
	"math/rand"
	"maze/internal/dset"
	"strings"
	"time"
)

type WallType int

const (
	WallStatus WallType = iota
	PathStatus
)

type Cell struct {
	ID   int
	Side [4]WallType
}

type Wall struct {
	Cell1     *Cell
	Cell2     *Cell
	Direction int // 0: North, 1: East, 2: South, 3: West (relative to Cell1)
}

type Board struct {
	Width  int
	Height int
	Cells  [][]Cell
	Walls  []Wall
}

func InitialiseBoard(width, height int) *Board {
	cells := make([][]Cell, height)
	idCounter := 0
	for i := 0; i < height; i++ {
		cells[i] = make([]Cell, width)
		for j := 0; j < width; j++ {
			cells[i][j] = Cell{
				ID:   idCounter,
				Side: [4]WallType{WallStatus, WallStatus, WallStatus, WallStatus},
			}
			idCounter++
		}
	}

	var walls []Wall
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			// Add the right wall (East) if not on the last column
			if j < width-1 {
				walls = append(walls, Wall{
					Cell1:     &cells[i][j],
					Cell2:     &cells[i][j+1],
					Direction: 1,
				})
			}
			// Add the bottom wall (South) if not on the last row
			if i < height-1 {
				walls = append(walls, Wall{
					Cell1:     &cells[i][j],
					Cell2:     &cells[i+1][j],
					Direction: 2,
				})
			}
		}
	}

	return &Board{
		Width:  width,
		Height: height,
		Cells:  cells,
		Walls:  walls,
	}
}

func (b *Board) GenerateMaze() {
	// Using the default source with a seed is fine,
	// but rand.Shuffle directly on the package-level rand is more common in modern Go
	// if fine-grained control isn't needed.
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Shuffle walls
	r.Shuffle(len(b.Walls), func(i, j int) {
		b.Walls[i], b.Walls[j] = b.Walls[j], b.Walls[i]
	})

	// Initialize Disjoint Set with the number of cells
	ds := dset.NewSet(b.Width * b.Height)

	for _, wall := range b.Walls {
		if ds.AreIndependent(wall.Cell1.ID, wall.Cell2.ID) {
			// Remove the wall by setting WallType to PathStatus
			// Update Cell1
			wall.Cell1.Side[wall.Direction] = PathStatus

			// Update Cell2 (opposite side)
			// Directions: 0:N, 1:E, 2:S, 3:W
			oppositeDir := (wall.Direction + 2) % 4
			wall.Cell2.Side[oppositeDir] = PathStatus

			// Union the sets
			ds.Join(wall.Cell1.ID, wall.Cell2.ID)
		}
	}
}

func (b *Board) String() string {
	var sb strings.Builder

	// Top boundary
	sb.WriteByte('+')
	sb.WriteString(strings.Repeat("---+", b.Width))
	sb.WriteByte('\n')

	for i := 0; i < b.Height; i++ {
		// First pass for the row: Vertical walls and cell space
		if i == 0 {
			sb.WriteByte(' ') // Entrance
		} else {
			sb.WriteByte('|')
		}

		for j := 0; j < b.Width; j++ {
			sb.WriteString("   ")
			isLastCell := i == b.Height-1 && j == b.Width-1
			if b.Cells[i][j].Side[1] == WallStatus && !isLastCell {
				sb.WriteByte('|')
			} else {
				sb.WriteByte(' ')
			}
		}
		sb.WriteByte('\n')

		// Second pass for the row: Horizontal walls
		sb.WriteByte('+')
		for j := 0; j < b.Width; j++ {
			if b.Cells[i][j].Side[2] == WallStatus {
				sb.WriteString("---")
			} else {
				sb.WriteString("   ")
			}
			sb.WriteByte('+')
		}
		sb.WriteByte('\n')
	}

	return sb.String()
}
