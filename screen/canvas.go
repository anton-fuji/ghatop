// Package screen draws styled text to a terminal without owning input or the event loop.
package screen

import "github.com/anton-fuji/ghatop/internal/celltext"

// Style controls the foreground, background and emphasis of a cell.
// Color values 1–256 map to ANSI palette entries 0–255. Zero uses the terminal default.
type Style struct {
	FG, BG int
	Bold   bool
}

// RGB is a 24-bit terminal color.
type RGB struct {
	R, G, B uint8
}

type cell struct {
	text  string
	style Style
	tail  bool
}

// WidthFunc reports the width of a display cluster in terminal cells.
type WidthFunc func(string) int

// Canvas is a frame of styled terminal cells.
type Canvas struct {
	w, h  int
	width WidthFunc
	cells []cell
}

func New(width, height int, measure WidthFunc) *Canvas {
	width, height = max(0, width), max(0, height)
	return &Canvas{width, height, measure, make([]cell, width*height)}
}

// Size returns the frame dimensions in cells.
func (c *Canvas) Size() (int, int) { return c.w, c.h }

// Text writes a single line within limit cells, reserving the last cell for an ellipsis when needed.
func (c *Canvas) Text(x, y, limit int, value string, style Style) {
	limit = min(limit, c.w-x)
	if y < 0 || y >= c.h || x < 0 || limit < 1 {
		return
	}
	if c.width == nil && celltext.PrintableASCII(value) {
		n := len(value)
		if n > limit {
			n = limit - 1
		}
		for i := 0; i < n; i++ {
			c.put(x+i, y, 1, value[i:i+1], style)
		}
		if n < len(value) {
			c.put(x+n, y, 1, "…", style)
		}
		return
	}
	var scratch [64]string
	clusters := splitInto(scratch[:0], value)
	total := 0
	for _, cluster := range clusters {
		total += c.clusterWidth(cluster)
	}
	marker := ""
	if total > limit {
		marker = "…"
		if size := c.clusterWidth(marker); size == 0 || size > limit {
			marker = ""
		} else {
			limit -= size
		}
	}
	for _, cluster := range clusters {
		size := c.clusterWidth(cluster)
		if size > limit {
			break
		}
		if size > 0 {
			c.put(x, y, size, cluster, style)
			x += size
			limit -= size
		}
	}
	if marker != "" {
		c.put(x, y, c.clusterWidth(marker), marker, style)
	}
}

// Fill writes spaces with style within the given rectangle.
func (c *Canvas) Fill(x, y, width, height int, style Style) {
	if x == 0 && y == 0 && width == c.w && height == c.h {
		// A full repaint overwrites both halves of every wide glyph.
		for i := range c.cells {
			c.cells[i] = cell{text: " ", style: style}
		}
		return
	}
	for row := max(0, y); row < min(c.h, y+height); row++ {
		for col := max(0, x); col < min(c.w, x+width); col++ {
			c.put(col, row, 1, " ", style)
		}
	}
}

func (c *Canvas) clusterWidth(cluster string) int {
	if c.width == nil {
		return DefaultWidth(cluster)
	}
	return min(2, max(0, c.width(cluster)))
}

func (c *Canvas) put(x, y, width int, value string, style Style) {
	if width < 1 || x+width > c.w {
		return
	}
	row := c.cells[y*c.w : (y+1)*c.w]
	for col := x; col < x+width; col++ {
		if row[col].tail && col > 0 {
			row[col-1] = cell{style: row[col-1].style}
		}
		if col+1 < c.w && row[col+1].tail {
			row[col+1] = cell{style: row[col+1].style}
		}
		row[col] = cell{}
	}
	row[x] = cell{text: value, style: style}
	if width == 2 {
		row[x+1] = cell{style: style, tail: true}
	}
}
