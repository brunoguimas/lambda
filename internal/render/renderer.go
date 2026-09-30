package render

import (
	tea "charm.land/bubbletea/v2"
	"github.com/brunoguimas/lambda.git/internal/core"
)

type Renderer struct{}

func (r Renderer) Render(e core.Editor) (string, tea.Cursor) {
	layout := NewLayout(e)

	for _, buf := range e.Buffers {
		layout.AddFrame(&buf)
	}

	return layout.Render(e), CalcCursor(e, layout)
}
