# Maze Generator

A robust, publication-ready maze generator written in Go. This tool uses Kruskal's algorithm and Disjoint Set data structures to create perfect mazes (every cell is reachable with no loops) and exports them in various formats.

## Features

- **Multiple Output Formats**: Generate mazes as ASCII, SVG, PDF, or HTML.
- **Perfect Mazes**: Guaranteed connectivity using Kruskal's algorithm.
- **Customizable Dimensions**: Control the width and height of your maze.
- **Publication Ready**: 
    - **PDF**: Scaled to standard paper sizes (A3-A6, Letter) with margins.
    - **SVG**: Vector graphics for infinite scaling.
    - **Entrance/Exit**: Automatically creates an entrance at the top-left and an exit at the bottom-right.

## Installation

Ensure you have Go installed. Clone the repository and install dependencies:

*Note: PDF generation requires `github.com/jung-kurt/gofpdf`.*

### All Flags

| Flag        | Default  | Description                                      |
|:------------|:---------|:-------------------------------------------------|
| `-width`    | 20       | Width of the maze in cells                       |
| `-height`   | 20       | Height of the maze in cells                      |
| `-format`   | ascii    | Output format: `ascii`, `svg`, `pdf`, or `html`  |
| `-file`     | maze.svg | Output filename for file-based formats           |
| `-pagesize` | A4       | PDF paper size: `A3`, `A4`, `A5`, `A6`, `Letter` |

## Technical Details

### Algorithm
The project implements a randomized version of **Kruskal's Algorithm**. 
1. It treats every cell as a separate set.
2. It gathers all possible walls and shuffles them.
3. For each wall, it checks if the two divided cells belong to the same set using a **Disjoint Set (Union-Find)** data structure.
4. If they are independent, the wall is removed, and the sets are joined.

### Project Structure
- `pkg/maze`: Core logic for board initialization and maze generation.
- `internal/dset`: Optimized Disjoint Set implementation with path compression.
- `internal/svg`, `pdf`, `html`: Visualization modules for different output formats.
- `cmd/main.go`: CLI entry point.



