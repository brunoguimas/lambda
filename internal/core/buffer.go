package core

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/brunoguimas/lambda.git/pkg/gapbuf"
)

type Buffer struct {
	Lines []gapbuf.GapBuf
	File  *os.File
}

func NewBuffer() *Buffer {
	return &Buffer{
		Lines: make([]gapbuf.GapBuf, 0),
	}
}

func (e *Editor) OpenBuffer(path string) error {
	var flags = os.O_CREATE

	if e.Flags.Readonly {
		flags |= os.O_RDONLY
	} else {
		flags |= os.O_RDWR
	}

	f, err := os.OpenFile(path, flags, 0644)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	r := bufio.NewReader(f)

	lines := make([]gapbuf.GapBuf, 0)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}

			return fmt.Errorf("read file: %w", err)
		}

		trim := strings.TrimSuffix(line, "\n")
		lines = append(lines, *gapbuf.From([]rune(trim)...))
	}

	e.Buffers = append(e.Buffers, Buffer{
		Lines: lines,
		File:  f,
	})

	return nil
}

func (e *Editor) Insert(text ...rune) {
	e.Line().Insert(e.Cursor().X, text...)
}

func (e *Editor) Buffer() *Buffer {
	return e.Window().Buffer
}

func (e *Editor) Line() *gapbuf.GapBuf {
	return &e.Buffer().Lines[e.Cursor().Y]
}

func (e *Editor) RemoveLeft() {
	if e.Cursor().X > 0 {
		e.Line().Remove(e.Cursor().X - 1)
		e.MoveLeft()
	}
}

func (e *Editor) NewLine() {
}

func (e *Editor) SaveFile() {
	if e.Flags.Readonly {
		return
	}

	lines := make([]string, len(e.Buffer().Lines))

	for _, line := range e.Buffer().Lines {
		lines = append(lines, line.String())
	}

	content := strings.Join(lines, "\n")

	err := os.WriteFile(e.Buffer().File.Name(), []byte(content), 0644)
	if err != nil {
		panic(err)
	}
}
