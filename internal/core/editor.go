package core

import (
	tea "charm.land/bubbletea/v2"
	"github.com/brunoguimas/lambda.git/pkg/gapbuf"
)

// TODO: Improve the editor api
// TODO: Define core package file responsabilities.
// TODO: Add ID logic to tabs, windows and buffers.
type Editor struct {
	Buffers    []Buffer
	Tabs       []Tab
	currentTab int
	Renderer   Renderer
	KeyHandler KeyHandler
	Flags      Flags
}

func NewEditor(kh KeyHandler, r Renderer, flags Flags) *Editor {
	e := &Editor{
		KeyHandler: kh,
		Renderer:   r,
		Flags:      flags,
	}

	return e
}

func (e *Editor) OpenFiles(paths []string) error {
	if len(paths) == 0 {
		e.NewTab(&Buffer{Lines: make([]gapbuf.GapBuf, 0)})
		return nil
	}

	for _, path := range paths {
		if err := e.OpenBuffer(path); err != nil {
			return err
		}
	}

	for _, buf := range e.Buffers {
		e.NewTab(&buf)
	}

	return nil
}

func (e *Editor) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return e.KeyHandler.Resolve(e, msg.String())
	case tea.WindowSizeMsg:
		e.SetViewport(msg.Width, msg.Height)
	case tea.MouseClickMsg:
		e.MoveCursor(msg.X, msg.Y)
	case tea.PasteMsg:
		e.Insert([]rune(msg.Content)...)
	}

	return nil
}

func (e *Editor) Render() tea.View {
	s, c := e.Renderer.Render(*e)
	v := tea.NewView(s)
	v.AltScreen = true
	v.WindowTitle = "lambda"
	v.ReportFocus = true
	v.MouseMode = tea.MouseModeAllMotion
	v.Cursor = &c

	return v
}
