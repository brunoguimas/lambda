package input

import (
	tea "charm.land/bubbletea/v2"
	"github.com/brunoguimas/lambda.git/internal/core"
)

type KeyHandler struct{}

// TODO: Remove all this dirt logic
func (h KeyHandler) Resolve(e *core.Editor, input string) tea.Cmd {
	switch input {
	case "up":
		e.MoveUp()
	case "down":
		e.MoveDown()
	case "left":
		e.MoveLeft()
	case "right":
		e.MoveRight()
	case "ctrl+c", "ctrl+q":
		return tea.Quit
	case "ctrl+p":
		e.PrevTab()
	case "ctrl+n":
		e.NextTab()
	case "enter", "ctrl+m":
		e.NewLine()
	case "backspace", "ctrl+h":
		e.RemoveLeft()
	case "home":
		e.MoveHome()
	case "end":
		e.MoveEnd()
	case "ctrl+s":
		e.SaveFile()
	default:
		if input == "space" {
			e.Insert([]rune(" ")...)
		} else if len(input) == 1 {
			e.Insert([]rune(input)...)
		}

		e.MoveRight()

	}

	return nil
}
