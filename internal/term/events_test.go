//go:build darwin || linux

package term

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func decode(t *testing.T, text string) []Event {
	return decodeWithMouse(t, text, true)
}

func decodeWithMouse(t *testing.T, text string, mouse bool) []Event {
	t.Helper()
	in := make(chan rune, len(text))
	for _, r := range text {
		in <- r
	}
	close(in)
	out := make(chan Event, len(text))
	decodeEvents(t.Context(), in, out, mouse)
	var got []Event
	for event := range out {
		got = append(got, event)
	}
	return got
}

func TestMouseAndKeyboard(t *testing.T) {
	got := decode(t, "j\x1b[<0;1;1M\x1b[<32;125;13M\x1b[<0;126;13m\x1b[A\x1b[<64;10000;65535M\x1b[<65;1;1M語\x1bOF\x1b[5~\x1bq")
	want := []Event{
		{Key: 'j'},
		{Mouse: Mouse{MousePress, 0, 0}},
		{Mouse: Mouse{MouseDrag, 124, 12}},
		{Mouse: Mouse{MouseRelease, 125, 12}},
		{Key: Up},
		{Mouse: Mouse{WheelUp, 9999, 65534}},
		{Mouse: Mouse{WheelDown, 0, 0}},
		{Key: '語'}, {Key: End}, {Key: PageUp}, {Key: 27}, {Key: 'q'},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("events = %+v, want %+v", got, want)
	}
}

func TestIgnoreUnsupportedReports(t *testing.T) {
	for _, sequence := range []string{
		"[<1;2;3M", "[<2;2;3m", "[<35;1;1M", "[<66;1;1M", "[<65;1;1m",
		"[<0;0;1M", "[<0;1;65536M", "[<0;-1;4M", "[<0;3;4;1M", "[<0;q;4M",
		"[<0;" + strings.Repeat("1", 100) + ";4M", "[M q4",
	} {
		got := decode(t, "\x1b"+sequence+"j")
		if !slices.Equal(got, []Event{{Key: 'j'}}) {
			t.Errorf("%q leaked or swallowed keys: %+v", sequence, got)
		}
	}
}

func TestIncompleteReportResynchronizes(t *testing.T) {
	got := decode(t, "\x1b[<0;12\x1b[D\x1b[<0;2;\x03")
	if !slices.Equal(got, []Event{{Key: Left}, {Key: 3}}) {
		t.Fatalf("events = %+v", got)
	}
}

func TestEscapeTimeout(t *testing.T) {
	in := make(chan rune, 1)
	in <- 27
	out := make(chan Event)
	go decodeEvents(t.Context(), in, out, true)
	select {
	case event := <-out:
		if event.Key != 27 {
			t.Fatalf("got %+v, want Esc", event)
		}
	case <-time.After(time.Second):
		t.Fatal("Esc did not arrive")
	}
}

func TestDisabledMouseConsumesReportsAndPreservesKeys(t *testing.T) {
	events := decodeWithMouse(t, "j\x1b[<0;4;3M\x1b[<32;5;3M\x1b[<0;5;3m\x1b[<64;1;1M\x1b[<65;2;1M\x1b[Aq", false)
	if !slices.Equal(events, []Event{{Key: 'j'}, {Key: Up}, {Key: 'q'}}) {
		t.Fatalf("unexpected events: %+v", events)
	}
}
