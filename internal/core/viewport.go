package core

type Viewport struct {
	LeftCol, TopRow int
	Width, Height   int
}

func (e *Editor) SetViewport(width, height int) {
	e.Window().Viewport.Width = width
	e.Window().Viewport.Height = height
}

func (e *Editor) Viewport() Viewport {
	return e.Window().Viewport
}
