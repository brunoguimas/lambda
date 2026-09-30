package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/brunoguimas/lambda.git/internal/core"
	"github.com/brunoguimas/lambda.git/internal/input"
	"github.com/brunoguimas/lambda.git/internal/render"
	"github.com/brunoguimas/lambda.git/internal/tui"
)

type Flags struct {
	Readonly bool
}

func Run(files []string, flags core.Flags) error {
	e := core.NewEditor(input.KeyHandler{}, render.Renderer{}, flags)
	err := e.OpenFiles(files)
	if err != nil {
		return err
	}

	m := tui.NewTeaModel(e)
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		return err
	}

	return nil
}
