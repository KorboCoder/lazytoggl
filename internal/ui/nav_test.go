package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// burst is keys arriving in one read (tmux send-keys, a slow SSH link, key
// repeat), which Bubble Tea delivers as a single multi-rune KeyRunes msg.
func burst(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestBurstOfKeysActsAsEachKey(t *testing.T) {
	d := newDriver(t)
	d.press(burst("jj")) // running ID1 -> Standup -> Yesterday task
	if id, _ := d.m.selectedID(); id != 3 {
		t.Fatalf("selected = %d after a \"jj\" burst, want 3 (two moves down)", id)
	}
	d.press(burst("kk"))
	if id, _ := d.m.selectedID(); id != 1 {
		t.Fatalf("selected = %d after a \"kk\" burst, want 1", id)
	}
}

// A burst that opens a dialog types the rest into it, as the keys would one
// at a time.
func TestBurstOpeningDialogTypesTheRest(t *testing.T) {
	d := newDriver(t)
	d.press(burst("cfoo"))
	d.dialogContains("Start entry")
	d.dialogContains("foo")
}

func TestBurstOpeningFilterTypesTheRest(t *testing.T) {
	d := newDriver(t)
	d.press(burst("/stand"))
	if !d.m.filtering || d.m.query() != "stand" {
		t.Fatalf("filtering=%v query=%q, want the filter open on \"stand\"", d.m.filtering, d.m.query())
	}
}

// A paste is text, not keys: outside a text input it does nothing.
func TestPasteOutsideInputIsNotKeys(t *testing.T) {
	d := newDriver(t)
	d.press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("jjd"), Paste: true})
	if id, _ := d.m.selectedID(); id != 1 || d.m.pending != nil {
		t.Fatalf("selected = %d, pending = %v after a paste, want the paste ignored", id, d.m.pending)
	}
}

// Inside a dialog a burst stays one msg: pasted or fast-typed text goes in
// whole.
func TestBurstInDialogStaysText(t *testing.T) {
	d := newDriver(t)
	d.key("c")
	d.press(burst("qjd"))
	d.dialogContains("qjd")
	d.press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" pasted"), Paste: true})
	d.dialogContains("qjd pasted")
}
