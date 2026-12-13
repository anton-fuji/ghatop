//go:build darwin || linux

package term

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Feed one sequence directly so timeouts and goroutine scheduling don't affect fuzzing.
func FuzzEscapeSequence(f *testing.F) {
	for _, s := range []string{
		"[A", "OF", "[6~", "[M q4", "[<0;1;1M", "[<32;65535;1M",
		"[<4;1;1m", "[<65;2;4M", "[<0;" + strings.Repeat("9", 100) + ";4M",
		"[<語;2;3M", "[\xff~",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		var seq escapeSequence
		for i, r := range raw {
			event, done := seq.feed(r)
			if seq.buf.Len() > 32+utf8.UTFMax-1 {
				t.Fatal("unbounded sequence buffer")
			}
			if !done {
				if event != (Event{}) {
					t.Fatalf("partial sequence leaked %+v", event)
				}
				continue
			}
			_, n := utf8.DecodeRuneInString(raw[i:])
			prefix := raw[:i+n]
			if event.Mouse.Kind != 0 {
				m := event.Mouse
				if event.Key != 0 || m.Kind > WheelDown || m.X < 0 || m.X >= 65535 || m.Y < 0 || m.Y >= 65535 ||
					!strings.HasPrefix(prefix, "[<") || (r != 'M' && r != 'm') {
					t.Fatalf("invalid mouse event %+v", event)
				}
			} else if event.Key != sequences[prefix] {
				t.Fatalf("unexpected shortcut %d from %q", event.Key, prefix)
			}
			return
		}
	})
}
