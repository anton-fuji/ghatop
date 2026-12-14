//go:build darwin || linux

package term

import (
	"io"
	"os"
	"testing"
	"time"
)

func TestStopEventsReleasesStdin(t *testing.T) {
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer writer.Close()
	terminal := Terminal{in: input}
	for range 2 {
		events, err := terminal.Events(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(writer, "語"); err != nil {
			t.Fatal(err)
		}
		select {
		case key := <-events:
			if key.Key != '語' {
				t.Fatalf("got event %+v", key)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for key")
		}
		stopped := make(chan struct{})
		go func() { terminal.stopEvents(); close(stopped) }()
		select {
		case <-stopped:
		case <-time.After(time.Second):
			t.Fatal("blocked on stdin after stopping")
		}
		if _, ok := <-events; ok {
			t.Fatal("decoder still active")
		}
		if _, err := io.WriteString(writer, "x"); err != nil {
			t.Fatal(err)
		}
		var b [1]byte
		if _, err := input.Read(b[:]); err != nil || b[0] != 'x' {
			t.Fatal("TUI stole editor input")
		}
	}
}
