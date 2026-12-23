package dialogs

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func bind(desc string, keys ...string) key.Binding {
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(keys[0], desc))
}

func testSections() []HelpSection {
	return []HelpSection{
		{Title: "Timer", Keys: []key.Binding{bind("pause/resume", " "), bind("new entry", "c")}},
		{Title: "Entries", Keys: []key.Binding{bind("edit", "e"), bind("delete", "d"), bind("undo delete", "u")}},
		{Title: "Navigation", Keys: []key.Binding{bind("up", "up", "k"), bind("first", "g", "home")},
			Notes: [][2]string{{"wheel", "move the selection"}}},
		{Title: "Global", Keys: []key.Binding{bind("quit", "q", "ctrl+c")}},
	}
}

func helpLines(t *testing.T, h *Help, width int) []string {
	t.Helper()
	lines := strings.Split(ansi.Strip(h.View()), "\n")
	for i, l := range lines {
		if w := lipgloss.Width(l); w > width {
			t.Fatalf("line %d is %d wide, over %d:\n%s", i, w, width, strings.Join(lines, "\n"))
		}
	}
	return lines
}

func lineWith(lines []string, a, b string) bool {
	for _, l := range lines {
		if strings.Contains(l, a) && strings.Contains(l, b) {
			return true
		}
	}
	return false
}

func TestHelpLayout(t *testing.T) {
	wide := helpLines(t, NewHelp(testSections(), 120, 40), 120)
	v := strings.Join(wide, "\n")
	for _, want := range []string{"Keys", "space", "pause/resume", "↑/k", "g/home", "q/ctrl+c",
		"wheel", "move the selection", "in dialogs: see the dialog's own help line", "esc close"} {
		if !strings.Contains(v, want) {
			t.Errorf("popup lacks %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "j/k scroll") {
		t.Error("popup offers scrolling when everything fits")
	}
	if !lineWith(wide, "Timer", "Navigation") {
		t.Errorf("wide popup isn't two columns:\n%s", v)
	}

	narrow := helpLines(t, NewHelp(testSections(), 40, 40), 40)
	if lineWith(narrow, "Timer", "Navigation") {
		t.Errorf("narrow popup is still two columns:\n%s", strings.Join(narrow, "\n"))
	}
	for _, w := range []int{20, 30, 50, 70, 90} {
		helpLines(t, NewHelp(testSections(), w, 40), w)
	}
}

func press(h *Help, k string) (Dialog, tea.Cmd) {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	switch k {
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	}
	return h.Update(msg)
}

func TestHelpScrolls(t *testing.T) {
	h := NewHelp(testSections(), 40, 10)
	lines := helpLines(t, h, 40)
	if len(lines) > 10 {
		t.Fatalf("popup is %d lines in a 10-line terminal", len(lines))
	}
	if !strings.Contains(strings.Join(lines, "\n"), "j/k scroll") {
		t.Fatal("a popup taller than the terminal doesn't say it scrolls")
	}
	first := lines[1]
	press(h, "j")
	if got := helpLines(t, h, 40)[1]; got == first {
		t.Fatal("j didn't scroll")
	}
	press(h, "k")
	if got := helpLines(t, h, 40)[1]; got != first {
		t.Fatalf("k didn't scroll back: %q, want %q", got, first)
	}
	press(h, "G")
	if v := strings.Join(helpLines(t, h, 40), "\n"); !strings.Contains(v, "q/ctrl+c") {
		t.Fatalf("G didn't reach the bottom:\n%s", v)
	}
	press(h, "down") // past the bottom: stays
	press(h, "g")
	if got := helpLines(t, h, 40)[1]; got != first {
		t.Fatal("g didn't go back to the top")
	}
	h.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("jj")}) // a burst scrolls twice
	press(h, "k")
	press(h, "k")
	if got := helpLines(t, h, 40)[1]; got != first {
		t.Fatal("a jj burst didn't scroll two lines")
	}

	h.Resize(120, 40)
	if v := strings.Join(helpLines(t, h, 120), "\n"); strings.Contains(v, "j/k scroll") {
		t.Fatal("after growing the terminal the popup still scrolls")
	}
}

func TestHelpCloses(t *testing.T) {
	for _, k := range []string{"esc", "?", "q"} {
		_, cmd := press(NewHelp(testSections(), 80, 30), k)
		if cmd == nil {
			t.Fatalf("%s returned no command", k)
		}
		if _, ok := cmd().(CloseMsg); !ok {
			t.Fatalf("%s didn't close the popup", k)
		}
	}
	if _, cmd := press(NewHelp(testSections(), 80, 30), "d"); cmd != nil {
		t.Fatal("d did something in the help popup")
	}
}
