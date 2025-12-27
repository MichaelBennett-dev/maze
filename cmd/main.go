package main

import (
	"flag"
	"fmt"
	"log"
	"maze/pkg/maze"
	"os"
)

func main() {
	width := flag.Int("width", 20, "width of the maze in cells")
	height := flag.Int("height", 20, "height of the maze in cells")
	format := flag.String("format", "ascii", "output format: ascii, svg, pdf, or html")
	filename := flag.String("file", "maze.svg", "output filename")
	pageSize := flag.String("pagesize", "A4", "PDF page size (A3, A4, A5, A6, Letter)")
	flag.Parse()

	board := maze.InitialiseBoard(*width, *height)
	board.GenerateMaze()

	switch *format {
	case "html":
		if *filename == "maze.svg" {
			*filename = "maze.html"
		}

		f, err := os.Create(*filename)
		if err != nil {
			log.Fatalf("failed to create file: %v", err)
		}
		defer func() {
			if err := f.Close(); err != nil {
				log.Printf("warning: error closing file: %v", err)
			}
		}()

		err = maze.WriteHTML(f, board)
		if err != nil {
			log.Fatalf("failed to write HTML: %v", err)
		}
		fmt.Printf("Successfully generated %dx%d maze HTML in %s\n", *width, *height, *filename)

	case "pdf":
		size, err := maze.GetValidPageSize(*pageSize)
		if err != nil {
			log.Fatal(err)
		}

		if *filename == "maze.svg" {
			*filename = "maze.pdf"
		}

		f, err := os.Create(*filename)
		if err != nil {
			log.Fatalf("failed to create file: %v", err)
		}
		defer func() {
			if err := f.Close(); err != nil {
				log.Printf("warning: error closing file: %v", err)
			}
		}()

		err = maze.WritePDF(f, board, size)
		if err != nil {
			log.Fatalf("failed to write PDF: %v", err)
		}
		fmt.Printf("Successfully generated %dx%d maze PDF in %s (Size: %s)\n", *width, *height, *filename, size)

	case "svg":
		f, err := os.Create(*filename)
		if err != nil {
			log.Fatalf("failed to create file: %v", err)
		}
		defer func() {
			if err := f.Close(); err != nil {
				log.Printf("warning: error closing file: %v", err)
			}
		}()

		err = maze.WriteSVG(f, board)
		if err != nil {
			log.Fatalf("failed to write SVG: %v", err)
		}
		fmt.Printf("Successfully generated %dx%d maze in %s\n", *width, *height, *filename)

	case "ascii":
		if _, err := fmt.Print(board.String()); err != nil {
			log.Fatalf("failed to print ASCII maze: %v", err)
		}

	default:
		log.Fatalf("unknown format: %s. Use 'ascii', 'svg', 'pdf', or 'html'", *format)
	}
}
