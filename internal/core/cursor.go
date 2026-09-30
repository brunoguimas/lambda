package core

import tea "charm.land/bubbletea/v2"

type Cursor struct {
	X, Y  int
	Shape tea.CursorShape
}

func (e *Editor) Cursor() *Cursor {
	return e.Window().Cursor
}

func (e *Editor) MoveUp() {
	if e.Cursor().Y > 0 {
		e.Cursor().Y--

		e.adjustCursor()
	}
}

func (e *Editor) MoveDown() {
	if e.Cursor().Y < len(e.Buffer().Lines)-1 {
		e.Cursor().Y++

		e.adjustCursor()
	}
}

func (e *Editor) MoveLeft() {
	if e.Cursor().X > 0 {
		e.Cursor().X--

		e.adjustCursor()
	}
}

func (e *Editor) MoveRight() {
	if e.Cursor().X < e.Line().Len() {
		e.Cursor().X++

		e.adjustCursor()
	}
}

func (e *Editor) adjustCursor() {
	if e.Cursor().X > e.Line().Len() {
		e.Cursor().X = e.Line().Len()
	}

}

func (e *Editor) MoveCursor(x, y int) {
	e.Cursor().X = x
	e.Cursor().Y = y

	e.adjustCursor()
}

func (e *Editor) MoveHome() {
	e.Cursor().X = 0
}

func (e *Editor) MoveEnd() {
	e.Cursor().X = e.Line().Len()
}
