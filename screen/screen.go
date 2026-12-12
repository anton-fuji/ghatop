// Package screen draws styled text to a terminal without owning input or the event loop.
package screen

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"
)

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
	if measure == nil {
		measure = DefaultWidth
	}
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
	clusters := split(value)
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
	for row := max(0, y); row < min(c.h, y+height); row++ {
		for col := max(0, x); col < min(c.w, x+width); col++ {
			c.put(col, row, 1, " ", style)
		}
	}
}

func (c *Canvas) clusterWidth(cluster string) int { return min(2, max(0, c.width(cluster))) }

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

func combining(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r >= 0x1f3fb && r <= 0x1f3ff
}

func flag(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

func split(value string) []string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	var clusters []string
	start, prev := 0, rune(0)
	regional := 0
	for i, r := range value {
		if i > 0 && !combining(r) && r != '\u200d' && prev != '\u200d' && !(flag(r) && regional%2 == 1) {
			clusters = append(clusters, value[start:i])
			start = i
		}
		if flag(r) {
			regional++
		} else {
			regional = 0
		}
		prev = r
	}
	if len(value) > 0 {
		clusters = append(clusters, value[start:])
	}
	return clusters
}

// DefaultWidth handles common Japanese characters, combining marks and emoji.
// Use a custom width policy for terminals with different conventions.
func DefaultWidth(cluster string) int {
	width := 0
	for _, r := range cluster {
		switch {
		case r == '\ufe0f' || r == '\u20e3':
			width = 2
		case combining(r), r == '\u200d', unicode.Is(unicode.Cf, r):
		case r >= 0x1100 && r <= 0x115f,
			r >= 0x2e80 && r <= 0xa4cf && r != 0x303f,
			r >= 0xac00 && r <= 0xd7a3,
			r >= 0xf900 && r <= 0xfaff,
			r >= 0xfe10 && r <= 0xfe6f,
			r >= 0xff01 && r <= 0xff60,
			r >= 0xffe0 && r <= 0xffe6,
			r >= 0x1f000 && r <= 0x1faff,
			r >= 0x20000 && r <= 0x3fffd:
			width = 2
		default:
			width = max(width, 1)
		}
	}
	return width
}

// Renderer writes only rows that changed since the last successful draw.
type Renderer struct {
	out           io.Writer
	width, height int
	previous      []cell
	palette       map[int]RGB
	mapStyle      func(Style) Style
}

func NewRenderer(out io.Writer) *Renderer { return &Renderer{out: out} }

// NewRendererWithTrueColor overrides the Style color values in palette with RGB
// colors. Unmapped colors keep their ANSI values. Pass nil for ANSI output only.
func NewRendererWithTrueColor(out io.Writer, palette map[int]RGB) *Renderer {
	return &Renderer{out: out, palette: maps.Clone(palette)}
}

// NewRendererWithStyleMap applies a fixed style mapping before ANSI encoding.
// The zero Style always uses terminal defaults.
func NewRendererWithStyleMap(out io.Writer, mapStyle func(Style) Style) *Renderer {
	return NewRendererWithMappedPalette(out, mapStyle, nil)
}

// NewRendererWithMappedPalette maps styles before applying RGB palette overrides.
func NewRendererWithMappedPalette(out io.Writer, mapStyle func(Style) Style, palette map[int]RGB) *Renderer {
	return &Renderer{out: out, mapStyle: mapStyle, palette: maps.Clone(palette)}
}

func (r *Renderer) Draw(c *Canvas) error {
	reset := r.width != c.w || r.height != c.h
	var output strings.Builder
	if reset {
		output.WriteString("\x1b[0m\x1b[2J")
	}
	for y := 0; y < c.h; y++ {
		start, end := y*c.w, (y+1)*c.w
		row := c.cells[start:end]
		if !reset && slices.Equal(row, r.previous[start:end]) {
			continue
		}
		fmt.Fprintf(&output, "\x1b[%d;1H\x1b[0m", y+1)
		style, encoded := Style{}, Style{}
		for _, entry := range row {
			if entry.tail {
				continue
			}
			if style != entry.style {
				style = entry.style
				mapped := style
				if r.mapStyle != nil && style != (Style{}) {
					mapped = r.mapStyle(style)
				}
				if mapped != encoded {
					r.writeStyle(&output, mapped)
					encoded = mapped
				}
			}
			if entry.text == "" {
				output.WriteByte(' ')
			} else {
				output.WriteString(entry.text)
			}
		}
		output.WriteString("\x1b[0m")
	}
	if output.Len() > 0 {
		data := output.String()
		n, err := io.WriteString(r.out, data)
		if err != nil || n != len(data) {
			r.width, r.height = -1, -1
			if err == nil {
				err = io.ErrShortWrite
			}
			return err
		}
	}
	r.width, r.height = c.w, c.h
	r.previous = append(r.previous[:0], c.cells...)
	return nil
}

func (r *Renderer) writeStyle(out *strings.Builder, style Style) {
	out.WriteString("\x1b[0")
	if style.Bold {
		out.WriteString(";1")
	}
	r.writeColor(out, 38, style.FG)
	r.writeColor(out, 48, style.BG)
	out.WriteByte('m')
}

func (r *Renderer) writeColor(out *strings.Builder, channel, color int) {
	if color < 1 {
		return
	}
	if rgb, ok := r.palette[color]; ok {
		fmt.Fprintf(out, ";%d;2;%d;%d;%d", channel, rgb.R, rgb.G, rgb.B)
	} else if color > 256 {
		return
	} else if color <= 8 {
		fmt.Fprintf(out, ";%d", channel+color-9)
	} else if color <= 16 {
		fmt.Fprintf(out, ";%d", channel+color+43)
	} else {
		fmt.Fprintf(out, ";%d;5;%d", channel, color-1)
	}
}

// TextWidth returns the width of a line using the default terminal width policy.
func TextWidth(line string) int {
	width := 0
	for _, cluster := range split(line) {
		width += DefaultWidth(cluster)
	}
	return width
}

// WrapText wraps text at display-cell boundaries, preserving line breaks.
func WrapText(text string, width int) []string {
	if width < 2 {
		return nil
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "    ")
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		var current strings.Builder
		cells := 0
		for _, cluster := range split(line) {
			size := DefaultWidth(cluster)
			if cells+size > width {
				lines = append(lines, current.String())
				current.Reset()
				cells = 0
			}
			current.WriteString(cluster)
			cells += size
		}
		lines = append(lines, current.String())
	}
	return lines
}

// WrapWords preserves line breaks and prefers wrapping at spaces. Long words
// and runs without spaces still wrap at display-cluster boundaries.
func WrapWords(text string, width int) []string {
	if width < 2 {
		return nil
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "    ")
	var rows []string
	for _, line := range strings.Split(text, "\n") {
		clusters := split(line)
		if len(clusters) == 0 {
			rows = append(rows, "")
			continue
		}
		for start := 0; start < len(clusters); {
			end, cells, lastSpace := start, 0, -1
			hasText := false
			for end < len(clusters) {
				cluster := clusters[end]
				size := DefaultWidth(cluster)
				space := strings.TrimSpace(cluster) == ""
				if hasText && space {
					lastSpace = end
				}
				if cells+size > width {
					break
				}
				hasText = hasText || !space
				cells += size
				end++
			}
			if end < len(clusters) && lastSpace > start {
				rows = append(rows, strings.TrimRightFunc(strings.Join(clusters[start:lastSpace], ""), unicode.IsSpace))
				start = lastSpace + 1
				for start < len(clusters) && strings.TrimSpace(clusters[start]) == "" {
					start++
				}
			} else {
				rows = append(rows, strings.Join(clusters[start:end], ""))
				start = end
			}
		}
	}
	return rows
}

// TailText shortens a line at its beginning, keeping the rightmost display cells.
func TailText(value string, width int) string {
	if width < 1 {
		return ""
	}
	if TextWidth(value) <= width {
		return value
	}
	clusters := split(value)
	start, cells := len(clusters), 1
	for start > 0 {
		size := DefaultWidth(clusters[start-1])
		if cells+size > width {
			break
		}
		cells += size
		start--
	}
	return "…" + strings.Join(clusters[start:], "")
}
