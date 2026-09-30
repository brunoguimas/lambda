package core

import tea "charm.land/bubbletea/v2"

type Window struct {
	Viewport Viewport
	Cursor   *Cursor
	Buffer   *Buffer
}

func NewWindow(buf *Buffer) Window {
	return Window{
		Viewport: Viewport{
			LeftCol: 0,
			TopRow:  0,
			Width:   80,
			Height:  24,
		},
		Cursor: &Cursor{
			X:     0,
			Y:     0,
			Shape: tea.CursorBar,
		},
		Buffer: buf,
	}
}
func (e *Editor) Window() *Window {
	tab := e.Tab()
	return &tab.Windows[tab.currentWindow]
}

func (e *Editor) NextTab() {
	if e.currentTab < len(e.Tabs) {
		e.currentTab++
	}
}

func (e *Editor) PrevTab() {
	if e.currentTab > 0 {
		e.currentTab--
	}
}
