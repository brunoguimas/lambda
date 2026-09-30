package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/brunoguimas/lambda.git/internal/core"
)

type Layout struct {
	Bounds Rect

	Gutter  Rect
	Tabline Rect
	Frames  []Frame
	Status  Rect
}

// TODO: Remove magic numbers
func NewLayout(e core.Editor) Layout {
	return Layout{
		Bounds: Rect{
			X: 0, Y: 0,
			Width:  e.Viewport().Width,
			Height: e.Viewport().Height,
		},
		Tabline: Rect{
			X: 0, Y: 0,
			Width:  e.Viewport().Width,
			Height: 1,
		},
		Gutter: Rect{
			X:      0,
			Y:      1,
			Width:  5,
			Height: e.Viewport().Height - 2,
		},
		Status: Rect{
			X:      0,
			Y:      e.Viewport().Height - 1,
			Height: 0,
			Width:  e.Viewport().Width,
		},
		Frames: make([]Frame, 0),
	}
}

func (l *Layout) AddFrame(buf *core.Buffer) {
	bounds := Rect{
		X:      0,
		Y:      l.Tabline.Height,
		Width:  l.Bounds.Width,
		Height: l.Bounds.Height - l.Tabline.Height - l.Status.Height,
	}

	l.Frames = append(l.Frames, NewFrame(buf, bounds))
}

// TODO: Create multiple frame logic.
func (l *Layout) Render(e core.Editor) string {
	f := l.Frames[0]

	var s strings.Builder

	l.renderTabline(&s, e)
	l.renderBuffer(&s, f)

	return s.String()
}

func (l *Layout) renderTabline(s *strings.Builder, e core.Editor) {
	for i, tab := range e.Tabs {
		if &e.Tabs[i] == e.Tab() {
			s.WriteString(lipgloss.Sprintf("| *%s |", tab.Window().Buffer.File.Name()))
			continue
		}
		s.WriteString(lipgloss.Sprintf("| %s |", tab.Window().Buffer.File.Name()))
	}

	s.WriteByte('\n')
}

// TODO: Separate gutter rendering and buffer rendering, renderBuffer should
// return n lines, renderGutter should insert gutter behind all these lines
func (l *Layout) renderBuffer(s *strings.Builder, f Frame) {
	for row, line := range f.Lines {
		s.WriteString(lipgloss.Sprintf("  %2d ", row))

		for _, cell := range line {
			s.WriteRune(cell.Rune)
		}

		s.WriteByte('\n')
	}
}
