package core

type Tab struct {
	Windows       []Window
	currentWindow int
}

func (e *Editor) NewTab(buf *Buffer) {
	win := NewWindow(buf)

	tab := Tab{
		Windows: []Window{win},
	}

	e.Tabs = append(e.Tabs, tab)
}

func (e *Editor) Tab() *Tab {
	return &e.Tabs[e.currentTab]
}

func (t *Tab) Window() *Window {
	return &t.Windows[t.currentWindow]
}
