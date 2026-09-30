/*
MIT License

Copyright (c) 2026 Bruno Guimarães <brunoguimaraes.guigui@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/
package gapbuf

import (
	"slices"
)

// DefaultGapSize represents the default GapBuffer's gap size.
const DefaultGapSize = 32

// GapBuf represents a GapBuffer.
type GapBuf struct {
	buf         []rune
	left, right int
	size        int
}

// New returns an initilalized GapBuffer.
func New() *GapBuf {
	return &GapBuf{
		buf:   make([]rune, DefaultGapSize),
		left:  0,
		right: DefaultGapSize - 1,
		size:  DefaultGapSize,
	}
}

// FromRunes returns a new GapBuffer created from text.
func From(text ...rune) *GapBuf {
	buf := make([]rune, len(text)+DefaultGapSize)

	copy(buf, text)

	return &GapBuf{
		buf:   buf,
		left:  len(text),
		right: len(text) + DefaultGapSize - 1,
		size:  DefaultGapSize,
	}
}

// grow increase g size by n.
func (g *GapBuf) grow(n int) {
	newBuf := make([]rune, len(g.buf)+n)
	copy(newBuf[:g.left], g.buf[:g.left])

	newRight := g.right + n

	copy(newBuf[newRight:], g.buf[g.right+1:])

	g.buf = newBuf
	g.size += n
	g.right = newRight
}

// move moves the g.left to pos.
func (g *GapBuf) move(pos int) {
	if pos < g.left {
		for g.left > pos {
			g.left--
			g.buf[g.right] = g.buf[g.left]
			g.right--
		}
	} else {
		for g.left < pos {
			g.right++
			g.buf[g.left] = g.buf[g.right]
			g.left++
		}
	}
}

// Insert inserts text at pos.
func (g *GapBuf) Insert(pos int, text ...rune) {
	if pos != g.left {
		g.move(pos)
	}

	for i := range text {
		if g.size == 0 {
			newSize := max(DefaultGapSize*4, len(g.buf))
			g.grow(newSize)
		}

		g.buf[g.left] = text[i]
		g.left++
		g.size--
	}
}

// Remove removes the rune at pos.
func (g *GapBuf) Remove(pos int) {
	g.move(pos)
	g.right++
	g.size++
}

// Delete deletes all text from start to end.
func (g *GapBuf) Delete(start, end int) {
	g.move(start)
	g.right += end - start
	g.size += end - start
}

// Concat concatenates two gap buffers together.
func (g *GapBuf) Concat(other *GapBuf) *GapBuf {
	r := make([]rune, 0, g.Len()+other.Len())

	r = append(r, g.buf[:g.left]...)
	r = append(r, g.buf[g.right+1:]...)

	r = append(r, other.buf[:other.left]...)
	r = append(r, other.buf[other.right+1:]...)

	buf := make([]rune, len(r)+DefaultGapSize)

	copy(buf, r)

	return &GapBuf{
		buf:   buf,
		left:  len(r),
		right: len(r) + DefaultGapSize - 1,
		size:  DefaultGapSize,
	}
}

// Len returns g text length.
func (g *GapBuf) Len() int {
	return len(g.buf) - g.size
}

// At returns the rune at i.
func (g *GapBuf) At(i int) rune {
	if i >= g.left {
		i += g.size
	}
	return g.buf[i]
}

// Split returns two gap buffers which contents are g text split at pos.
func (g *GapBuf) Split(pos int) (*GapBuf, *GapBuf) {
	g.move(pos)

	l := From(g.buf[:g.left]...)
	r := From(g.buf[g.right+1:]...)

	return l, r
}

// Runes return a string runes from g text.
func (g *GapBuf) String() string {
	s := slices.Clone(g.buf[:g.left])
	s = append(s, g.buf[g.right+1:]...)

	return string(s)
}

// Runes return a slice of runes from g text.
func (g *GapBuf) Runes() []rune {
	s := slices.Clone(g.buf[:g.left])
	s = append(s, g.buf[g.right+1:]...)

	return s
}

// Clear deletes all text from g.
func (g *GapBuf) Clear() {
	g.Delete(0, g.Len())
}

// Clone returns a copy of g.
func (g *GapBuf) Clone() *GapBuf {
	return From(g.Runes()...)
}

// Replace replaces all text from start to end with text.
func (g *GapBuf) Replace(start, end int, text ...rune) {
	g.Delete(start, end)
	g.Insert(start, text...)
}
