package render

import (
	tea "charm.land/bubbletea/v2"
	"github.com/brunoguimas/lambda.git/internal/core"
)

func CalcCursor(e core.Editor, l Layout) tea.Cursor {
	return tea.Cursor{
		Position: tea.Position{
			X: e.Cursor().X + l.Gutter.Width,
			Y: e.Cursor().Y + l.Tabline.Height,
		},
		Shape: tea.CursorBar,
	}

}
