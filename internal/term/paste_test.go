//go:build darwin || linux

package term

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPasteAtomic(t *testing.T) {
	for _, text := range []string{"Y:q", `{"tag":"バージョン1"}`, strings.Repeat("界", MaxPasteRunes)} {
		for _, mouse := range []bool{false, true} {
			got := decodeWithMouse(t, "\x1b[200~"+text+"\x1b[201~j", mouse)
			if !slices.Equal(got, []Event{{Paste: text}, {Key: 'j'}}) {
				t.Fatalf("mouse=%t got %d events", mouse, len(got))
			}
		}
	}
}

func TestPasteDrainInvalid(t *testing.T) {
	for _, text := range []string{"a\rb", "a\nb", "a\x03Y", "\x1b[<0;1;1M", "\xff", "\x1b[20x", "\x1b[200~Y\x1b[201~", strings.Repeat("a", MaxPasteRunes+1)} {
		got := decode(t, "\x1b[200~"+text+"Y:q\r\x1b[201~k")
		if !slices.Equal(got, []Event{{PasteRejected: true}, {Key: 'k'}}) {
			t.Fatalf("invalid paste %.15q emitted %d events", text, len(got))
		}
	}
	if got := decode(t, "\x1b[200~Y:q\r\x1b[201"); len(got) != 0 {
		t.Fatalf("truncated paste emitted %+v", got)
	}
	if got := decode(t, "\x1b[200~Y:q\r\x03"); !slices.Equal(got, []Event{{Key: 3}}) {
		t.Fatalf("interrupt emitted %+v", got)
	}
}

func TestPasteSplit(t *testing.T) {
	in := make(chan rune, 64)
	out := make(chan Event, 64)
	go decodeEvents(t.Context(), in, out, true)
	for _, part := range []string{"\x1b[20", "0~Y\x1b[20", "1~"} {
		for _, r := range part {
			in <- r
		}
		if part != "1~" {
			time.Sleep(300 * time.Millisecond)
		}
	}
	close(in)
	var events []Event
	for e := range out {
		events = append(events, e)
	}
	if !slices.Equal(events, []Event{{Paste: "Y"}}) {
		t.Fatalf("split paste emitted %+v", events)
	}
}
