package core

import tea "charm.land/bubbletea/v2"

type Renderer interface {
	Render(e Editor) (string, tea.Cursor)
}
