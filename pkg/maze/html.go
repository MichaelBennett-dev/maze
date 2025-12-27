package maze

import (
	"fmt"
	"io"
)

// WriteHTML writes the maze as an SVG embedded within an HTML document.
func WriteHTML(w io.Writer, b *Board) error {
	header := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Maze Visualization</title>
    <style>
        body {
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            background-color: #f0f0f0;
        }
        svg {
            background-color: white;
            box-shadow: 0 4px 10px rgba(0,0,0,0.1);
        }
    </style>
</head>
<body>
`
	if _, err := fmt.Fprint(w, header); err != nil {
		return err
	}

	// Embed the SVG directly using the renamed function
	if err := WriteSVG(w, b); err != nil {
		return err
	}

	footer := `
</body>
</html>`
	_, err := fmt.Fprint(w, footer)
	return err
}
