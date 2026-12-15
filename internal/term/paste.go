//go:build darwin || linux

package term

import (
	"context"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	MaxPasteRunes = 4096
	pasteStart    = "[200~"
	pasteEnd      = "[201~"
)

// readPaste runs outside the escape-key timers. Even after rejecting the
// payload, drain to the matching end marker so a suffix cannot become input.
func readPaste(ctx context.Context, in <-chan rune) Event {
	var text strings.Builder
	var marker string
	depth, n := 1, 0
	rejected := false
	var interrupt <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return Event{}
		case <-interrupt:
			return Event{Key: 3}
		case r, ok := <-in:
			if !ok && interrupt != nil {
				return Event{Key: 3}
			}
			if !ok {
				return Event{}
			}
			// A pasted Ctrl+C rejects the payload. A lone Ctrl+C also lets the
			// user exit when a terminal never sent the closing delimiter.
			interrupt = nil
			if r == 3 {
				rejected = true
				interrupt = time.After(250 * time.Millisecond)
			}
			if r == 27 {
				if marker != "" {
					rejected = true
				}
				marker = "\x1b"
				continue
			}
			if marker != "" {
				marker += string(r)
				switch marker {
				case "\x1b" + pasteStart:
					depth++
					rejected = true
				case "\x1b" + pasteEnd:
					depth--
					if depth == 0 {
						if rejected {
							return Event{PasteRejected: true}
						}
						return Event{Paste: text.String()}
					}
				default:
					if strings.HasPrefix("\x1b"+pasteStart, marker) || strings.HasPrefix("\x1b"+pasteEnd, marker) {
						continue
					}
					rejected = true
				}
				marker = ""
				continue
			}
			if rejected {
				continue
			}
			if n >= MaxPasteRunes || !unicode.IsPrint(r) || r == utf8.RuneError {
				rejected = true
				continue
			}
			text.WriteRune(r)
			n++
		}
	}
}
