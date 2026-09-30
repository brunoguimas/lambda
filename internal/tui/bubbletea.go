package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/brunoguimas/lambda.git/internal/core"
)

type teaModel struct {
	editor *core.Editor
}

func NewTeaModel(e *core.Editor) teaModel {
	return teaModel{
		editor: e,
	}
}

func (m teaModel) Init() tea.Cmd {
	return nil
}

func (m teaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.editor.Update(msg)
}

func (m teaModel) View() tea.View {
	return m.editor.Render()
}
