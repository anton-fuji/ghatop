package screen

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"
)

// Renderer writes only rows that changed since the last successful draw.
type Renderer struct {
	out           io.Writer
	output        bytes.Buffer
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
	output := &r.output
	output.Reset()
	if reset {
		output.WriteString("\x1b[0m\x1b[2J")
	}
	for y := 0; y < c.h; y++ {
		start, end := y*c.w, (y+1)*c.w
		row := c.cells[start:end]
		if !reset && slices.Equal(row, r.previous[start:end]) {
			continue
		}
		fmt.Fprintf(output, "\x1b[%d;1H\x1b[0m", y+1)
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
					r.writeStyle(output, mapped)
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
		data := output.Bytes()
		n, err := r.out.Write(data)
		if err != nil || n != len(data) {
			r.width, r.height = -1, -1
			if err == nil {
				err = io.ErrShortWrite
			}
			return err
		}
	}
	r.width, r.height = c.w, c.h
	if reset {
		// Release references to hidden rows after shrinking the terminal.
		r.previous = slices.Clone(c.cells)
	} else if output.Len() > 0 {
		copy(r.previous, c.cells)
	}
	return nil
}

func (r *Renderer) writeStyle(out *bytes.Buffer, style Style) {
	out.WriteString("\x1b[0")
	if style.Bold {
		out.WriteString(";1")
	}
	r.writeColor(out, 38, style.FG)
	r.writeColor(out, 48, style.BG)
	out.WriteByte('m')
}

func (r *Renderer) writeColor(out *bytes.Buffer, channel, color int) {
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
