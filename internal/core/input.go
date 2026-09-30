package core

import tea "charm.land/bubbletea/v2"

type KeyHandler interface {
	Resolve(e *Editor, input string) tea.Cmd
}
