package utils

import (
	"bytes"
	"iter"
	"maps"
)

// Grid is a 2D map of runes with a fixed width and height.
// Cells that were never set hold the zero rune.
type Grid struct {
	grid map[Point]rune

	w int
	h int
}

// NewGrid returns an empty grid of w columns and h rows.
func NewGrid(w, h int) Grid {
	return Grid{
		h:    h,
		w:    w,
		grid: map[Point]rune{},
	}
}

// NewGridFromStr builds a grid from the puzzle input, one string per row.
// The width is the length of the first line. The input is expected to be
// ASCII: X is the byte offset in the line.
func NewGridFromStr(lines []string) Grid {
	g := Grid{
		h: len(lines),
		w: len(lines[0]),

		grid: map[Point]rune{},
	}

	for y, l := range lines {
		for x, c := range l {
			p := NewPoint(x, y)
			g.grid[p] = c
		}
	}

	return g
}

// NewGridFromStrFunc applies the callback function f() to the runes read from
// the grid, and stores the returned value in the grid position.
// This can be used to extend the Grid capabilities to trigger external
// actions, like for example collect a number of "interesting" locations,
// like in 2016/24
func NewGridFromStrFunc(lines []string, f func(p Point, r rune) rune) Grid {
	g := Grid{
		h: len(lines),
		w: len(lines[0]),

		grid: map[Point]rune{},
	}

	for y, l := range lines {
		for x, c := range l {
			p := NewPoint(x, y)
			g.grid[p] = f(p, c)
		}
	}

	return g
}

// Height returns the number of rows.
func (g Grid) Height() int {
	return g.h
}

// Width returns the number of columns.
func (g Grid) Width() int {
	return g.w
}

// SetRune sets the cell at p to r. It does not check bounds.
func (g *Grid) SetRune(p Point, r rune) {
	g.grid[p] = r
}

// GetRune returns the rune at p, or the zero rune if p was never set or out of bounds.
func (g *Grid) GetRune(p Point) rune {
	return g.grid[p]
}

// Clone returns a copy of g. Changes to the copy do not affect g.
func (g Grid) Clone() Grid {
	return Grid{
		grid: maps.Clone(g.grid),
		w:    g.w,
		h:    g.h,
	}
}

// String returns the grid as text, one line per row, followed by an empty
// line.
func (g Grid) String() string {
	var b bytes.Buffer

	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			p := NewPoint(x, y)
			b.WriteRune(g.grid[p])
		}
		b.WriteRune('\n')
	}

	return b.String()

}

// OutOfBounds reports whether p is outside the grid.
func (g Grid) OutOfBounds(p Point) bool {
	return p.X >= g.w || p.X < 0 || p.Y >= g.h || p.Y < 0
}

// AdjacentPoints is like [Point.Adjacent] but skips the points outside the
// grid.
func (g Grid) AdjacentPoints(p Point, diagonals bool) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for p := range p.Adjacent(diagonals) {
			if g.OutOfBounds(p) {
				continue
			}

			if !yield(p) {
				return
			}
		}
	}
}

// MapFunc calls f for each cell that was set in the grid.
// The order of the calls is not defined.
func (g Grid) MapFunc(f func(r rune)) {
	for _, v := range g.grid {
		f(v)
	}
}

// All returns an interator over point-rune pairs of g, row by row, column by column.
func (g Grid) All() iter.Seq2[Point, rune] {
	return func(yield func(p Point, r rune) bool) {
		for y := 0; y < g.h; y++ {
			for x := 0; x < g.w; x++ {
				p := NewPoint(x, y)
				if !yield(p, g.GetRune(p)) {
					return
				}
			}
		}
	}

}

// Transform returns a copy of g turned or mirrored by f, which should be one
// of [Orientations]. g is not changed.
//
// The functions in Orientations turn points around the origin (0,0), but a
// grid has to turn around its center to land on itself. So each cell is moved
// to coordinates relative to the center, transformed with f, and moved back.
//
// For an n×n grid with cells 0 to n-1, the center is at (n-1)/2, which is
// half a cell off when n is even. To stay with integers, the distance from
// the center is doubled:
//
//	u = 2x - (n-1)    (for n = 4: x = 0 1 2 3 gives u = -3 -1 1 3)
//
// The values of u are integers and symmetric around 0 for any n, so every
// orientation maps the grid onto itself. After f, x = (u + n-1) / 2 brings
// the cell back to 0..n-1. The division is always exact.
func (g Grid) Transform(f func(Point) Point) Grid {
	g2 := NewGrid(g.Width(), g.Height())

	toCentered := func(p Point) Point {
		return Point{
			X: 2*p.X - (g.Width() - 1),
			Y: 2*p.Y - (g.Height() - 1),
		}
	}

	fromCentered := func(p Point) Point {
		return Point{
			X: (p.X + g.Width() - 1) / 2,
			Y: (p.Y + g.Height() - 1) / 2,
		}
	}

	for p, c := range g.All() {
		dest := toCentered(p)
		dest = f(dest)
		dest = fromCentered(dest)
		g2.SetRune(dest, c)
	}

	return g2
}
