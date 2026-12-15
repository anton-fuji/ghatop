package reviewui

import (
	"slices"
	"unicode/utf8"

	"github.com/anton-fuji/ghatop/internal/term"
)

// Insert text only into the active editable field. Never replay a paste
// through key bindings, even in a confirmation or a command palette.
func (a *app) paste(event term.Event) {
	a.prefix, a.count = 0, 0
	text := event.Paste
	n := utf8.RuneCountInString(text)
	switch {
	case a.panel.kind != 0 || a.quota.open:
		return
	case a.helpOpen:
		if a.helpSearch.editing && !event.PasteRejected && len(a.helpSearch.query)+n <= 500 {
			s := &a.helpSearch
			s.query = slices.Insert(s.query, s.cursor, []rune(text)...)
			s.cursor += n
			a.helpTop = 0
		}
	case a.runs.open && a.prompt != commandPrompt:
		s := &a.runs
		o := &s.op
		switch o.stage {
		case opRef, opInputs:
			if o.overflow {
				return
			}
			if event.PasteRejected || len(o.input)+n > term.MaxPasteRunes {
				o.overflow = true
				o.notice = a.tr("貼付不可 · Ctrl+U", "Invalid · Ctrl+U")
				return
			}
			o.notice = ""
			o.input = slices.Insert(o.input, o.cursor, []rune(text)...)
			o.cursor += n
		case opClosed:
			if s.Editing && !event.PasteRejected && len([]rune(s.Query))+n <= 500 {
				s.SetQuery(string(slices.Insert([]rune(s.Query), s.cursor, []rune(text)...)))
				s.cursor += n
			}
		}
	case a.prompt != noPrompt:
		if !event.PasteRejected && len(a.input)+n <= 500 {
			a.input = slices.Insert(a.input, a.cursor, []rune(text)...)
			a.cursor += n
			a.commandIndex = 0
		}
	}
}
