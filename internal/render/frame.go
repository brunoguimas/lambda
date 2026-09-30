package render

import (
	"github.com/brunoguimas/lambda.git/internal/core"
)

type Frame struct {
	Rect  Rect
	Lines [][]Cell
}

func NewFrame(buf *core.Buffer, bounds Rect) Frame {
	frame := Frame{
		Rect:  bounds,
		Lines: make([][]Cell, bounds.Height),
	}

	for y := range bounds.Height {
		line := make([]Cell, bounds.Width)

		if y >= len(buf.Lines) {
			for x := range line {
				line[x] = Cell{Rune: ' '}
			}

			frame.Lines[y] = line
			continue
		}

		bufLine := buf.Lines[y]

		for x := range bounds.Width {
			if x >= bufLine.Len() {
				line[x] = Cell{Rune: ' '}
				continue
			}

			line[x] = Cell{
				Rune: bufLine.At(x),
			}
		}

		frame.Lines[y] = line
	}

	return frame
}
