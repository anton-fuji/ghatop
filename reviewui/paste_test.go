package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
)

func TestDispatchPaste(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	a := &app{}
	a.runs.open = true
	o := &a.runs.op
	o.stage = opRef
	o.request.Kind = "dispatch"
	l := newEventLoop(a, nil, nil, nil)
	paste := func(text string) {
		t.Helper()
		if l.input(t.Context(), term.Event{Paste: text}) {
			t.Fatal("paste quit")
		}
	}
	paste("feature/テスト")
	if string(o.input) != "feature/テスト" || o.stage != opRef {
		t.Fatal("ref paste")
	}
	a.operationKey(t.Context(), '\r')
	const inputs = `{"build":"now"}`
	paste(inputs)
	if string(o.input) != inputs || o.stage != opInputs {
		t.Fatal("input paste")
	}
	a.operationKey(t.Context(), '\r')
	paste("Y")
	paste("q")
	if o.stage != opConfirm || o.request.Ref != "feature/テスト" || o.request.Inputs["build"] != "now" {
		t.Fatal("paste changed confirmation")
	}
}

func TestRejectedPasteBlocksSubmission(t *testing.T) {
	a := &app{}
	a.runs.open = true
	o := &a.runs.op
	o.stage = opRef
	l := newEventLoop(a, nil, nil, nil)
	for _, ev := range []term.Event{{PasteRejected: true}, {Paste: strings.Repeat("界", term.MaxPasteRunes)}} {
		o.input = []rune("main")
		l.input(t.Context(), ev)
		a.operationKey(t.Context(), '\r')
		if !o.overflow || o.notice == "" || o.stage != opRef || string(o.input) != "main" {
			t.Fatal("invalid paste allowed a partial ref")
		}
		a.operationKey(t.Context(), 21)
		if o.overflow || len(o.input) != 0 {
			t.Fatal("Ctrl+U did not clear invalid paste")
		}
	}
}

func TestPasteNoBindings(t *testing.T) {
	a := &app{}
	l := newEventLoop(a, nil, nil, nil)
	if l.input(t.Context(), term.Event{Paste: ":quit"}) || a.prompt != noPrompt {
		t.Fatal("paste triggered command")
	}
	a.openPrompt(commandPrompt, "qt")
	a.cursor = 1
	if l.input(t.Context(), term.Event{Paste: "ui"}) || a.prompt != commandPrompt || string(a.input) != "quit" || a.cursor != 3 {
		t.Fatal("command was not inserted at cursor")
	}
}
