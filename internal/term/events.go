//go:build darwin || linux

package term

import (
	"bufio"
	"context"
	"strconv"
	"strings"
	"time"
)

type Event struct {
	Key   rune
	Mouse Mouse
}

type MouseKind uint8

const (
	MousePress MouseKind = iota + 1
	MouseRelease
	MouseDrag
	WheelUp
	WheelDown
)

type Mouse struct {
	Kind MouseKind
	X, Y int // Zero-based cell coordinates.
}

const (
	Up rune = -1 - iota
	Down
	Left
	Right
	Home
	End
	PageUp
	PageDown
	Delete
)

func (t *Terminal) Events(ctx context.Context) <-chan Event {
	in := make(chan rune)
	go func() {
		defer close(in)
		reader := bufio.NewReader(t.in)
		for {
			key, _, err := reader.ReadRune()
			if err != nil {
				return
			}
			select {
			case in <- key:
			case <-ctx.Done():
				return
			}
		}
	}()
	out := make(chan Event)
	go decodeEvents(ctx, in, out, t.mouse)
	return out
}

func parseMouse(seq string) (Mouse, bool) {
	if !strings.HasPrefix(seq, "[<") || len(seq) < 8 {
		return Mouse{}, false
	}
	code, tail, ok := strings.Cut(seq[2:len(seq)-1], ";")
	if !ok {
		return Mouse{}, false
	}
	column, row, ok := strings.Cut(tail, ";")
	if !ok {
		return Mouse{}, false
	}
	x, errX := strconv.ParseUint(column, 10, 16)
	y, errY := strconv.ParseUint(row, 10, 16)
	if errX != nil || errY != nil || x == 0 || y == 0 {
		return Mouse{}, false
	}

	var kind MouseKind
	switch seq[len(seq)-1] {
	case 'M':
		switch code {
		case "0":
			kind = MousePress
		case "32":
			kind = MouseDrag
		case "64":
			kind = WheelUp
		case "65":
			kind = WheelDown
		default:
			return Mouse{}, false
		}
	case 'm':
		// A modifier pressed during a drag must not strand the divider.
		button, err := strconv.ParseUint(code, 10, 8)
		if err != nil || button&^(4|8|16) != 0 {
			return Mouse{}, false
		}
		kind = MouseRelease
	default:
		return Mouse{}, false
	}
	return Mouse{Kind: kind, X: int(x) - 1, Y: int(y) - 1}, true
}

var sequences = map[string]rune{
	"[A": Up, "[B": Down, "[C": Right, "[D": Left,
	"OA": Up, "OB": Down, "OC": Right, "OD": Left,
	"[H": Home, "[F": End, "OH": Home, "OF": End,
	"[1~": Home, "[4~": End, "[3~": Delete, "[5~": PageUp, "[6~": PageDown,
}

type escapeSequence struct {
	buf    strings.Builder
	legacy int
}

// feed returns a zero event and true for a complete but unsupported sequence.
func (s *escapeSequence) feed(key rune) (Event, bool) {
	if s.legacy > 0 {
		s.legacy--
		return Event{}, s.legacy == 0
	}
	// Bound storage but consume an entire report, including overlong
	// or malformed coordinates. Never dispatch its digits as shortcuts.
	if s.buf.Len() < 32 {
		s.buf.WriteRune(key)
	}
	seq := s.buf.String()
	switch {
	case seq == "[M":
		// A terminal without SGR support can send three X10 data bytes.
		s.legacy = 3
	case strings.HasPrefix(seq, "[<"):
		if key == 'M' || key == 'm' {
			mouse, _ := parseMouse(seq)
			return Event{Mouse: mouse}, true
		}
	case len(seq) > 1 && key >= '@' && key <= '~':
		return Event{Key: sequences[seq]}, true
	}
	return Event{}, false
}

func decodeEvents(ctx context.Context, in <-chan rune, out chan<- Event, mouse bool) {
	defer close(out)
	emit := func(event Event) bool {
		// Consume stray reports in full even when mouse handling is off.
		if !mouse && event.Mouse.Kind != 0 {
			return true
		}
		select {
		case out <- event:
			return true
		case <-ctx.Done():
			return false
		}
	}
	timer := time.NewTimer(0)
	timer.Stop()
	defer timer.Stop()
	var timeout <-chan time.Time
	var seq escapeSequence
	for {
		select {
		case <-ctx.Done():
			return
		case <-timeout:
			timeout = nil
			if seq.buf.Len() == 0 && !emit(Event{Key: 27}) {
				return
			}
		case key, ok := <-in:
			if !ok {
				return
			}
			if timeout != nil {
				timer.Stop()
				timeout = nil
				if seq.buf.Len() == 0 && key != '[' && key != 'O' {
					if !emit(Event{Key: 27}) {
						return
					}
				} else if key != 27 && key != 3 {
					if event, complete := seq.feed(key); complete {
						if event != (Event{}) && !emit(event) {
							return
						}
						continue
					}
					timer.Reset(250 * time.Millisecond)
					timeout = timer.C
					continue
				}
			}
			if key == 27 {
				seq = escapeSequence{}
				timer.Reset(45 * time.Millisecond)
				timeout = timer.C
			} else if !emit(Event{Key: key}) {
				return
			}
		}
	}
}
