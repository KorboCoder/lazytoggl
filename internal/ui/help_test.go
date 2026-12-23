package ui

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/ui/dialogs"
)

func helpKey(k, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(k), key.WithHelp(k, desc))
}

func TestFitHelp(t *testing.T) {
	items := []key.Binding{helpKey("a", "one"), helpKey("b", "looooooong"), helpKey("c", "x")}
	pinned := []key.Binding{helpKey("?", "help")}
	fit := func(w int) string { return ansi.Strip(fitHelp(items, pinned, w)) }

	if got := fit(100); got != "a one • b looooooong • c x • ? help" {
		t.Fatalf("wide: %q", got)
	}
	// "c x" would fit without "b …", but never ahead of a dropped item.
	if got := fit(len("a one • c x • ? help")); got != "a one • ? help" {
		t.Fatalf("b doesn't fit: %q, want c dropped with it", got)
	}
	if got := fit(len("? help")); got != "? help" {
		t.Fatalf("just room for ? help: %q", got)
	}
	if got := fit(5); got != "" {
		t.Fatalf("no room for ? help: %q, want empty", got)
	}
	if got := ansi.Strip(fitHelp(items, nil, 12)); got != "a one" {
		t.Fatalf("nothing pinned: %q", got)
	}
	for w := 0; w <= 60; w++ {
		if got := fit(w); lipgloss.Width(got) > w {
			t.Fatalf("width %d: %q is %d wide", w, got, lipgloss.Width(got))
		}
	}
}

// helpLine is the bottom line of the screen, trimmed.
func helpLine(d *driver) string {
	lines := strings.Split(ansi.Strip(d.m.View()), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func wantHelpPrefix(t *testing.T, d *driver, prefix string) {
	t.Helper()
	if got := helpLine(d); !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, "? help") {
		t.Fatalf("help line = %q, want it to start with %q and end with \"? help\"", got, prefix)
	}
}

func TestHelpLineContexts(t *testing.T) {
	d := newDriver(t)
	d.resize(130, 30)
	wantHelpPrefix(t, d, "enter stop • space pause • c new entry")
	d.keys("j", "j")
	wantHelpPrefix(t, d, "enter resume • space pause")

	d.key("tab")
	wantHelpPrefix(t, d, "enter stop • space pause • e edit • d delete • c new entry")
	d.key(" ") // pause
	wantHelpPrefix(t, d, "enter new entry • space resume • e edit • d delete")
	d.key(" ") // resume, then stop: idle
	d.key("enter")
	wantHelpPrefix(t, d, "enter new entry • c new entry")
	for _, unwanted := range []string{"space", "e edit", "d delete"} {
		if strings.Contains(helpLine(d), unwanted) {
			t.Fatalf("idle Timer panel's help line has %q: %q", unwanted, helpLine(d))
		}
	}

	d.keys("tab", "/")
	if got := helpLine(d); got != "enter apply • esc clear • ↑/↓ move" {
		t.Fatalf("typing a filter: help line = %q", got)
	}
	d.typeText("stand")
	d.key("enter")
	wantHelpPrefix(t, d, "esc clear filter • / edit filter • enter resume")
	d.key("d")
	wantHelpPrefix(t, d, "u undo • esc clear filter")
}

// helpContexts are drivers in each help line context.
func helpContexts(t *testing.T) map[string]*driver {
	t.Helper()
	timer := newDriver(t)
	timer.key("tab")
	typing := newDriver(t)
	typing.key("/")
	applied := newDriver(t)
	applied.keys("/", "stand", "enter")
	pending := newDriver(t)
	pending.keys("j", "j", "d")
	return map[string]*driver{"entries": newDriver(t), "timer": timer, "typing a filter": typing,
		"filter applied": applied, "delete pending": pending}
}

func TestHelpLineFitsEveryWidth(t *testing.T) {
	for name, d := range helpContexts(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d.t = t
			for w := 30; w <= 200; w++ {
				d.resize(w, 30)
				lines := strings.Split(ansi.Strip(d.m.View()), "\n")
				for i, l := range lines {
					if lw := lipgloss.Width(l); lw > w {
						t.Fatalf("at %d columns: line %d is %d wide: %q", w, i, lw, l)
					}
				}
				if name != "typing a filter" && !strings.HasSuffix(helpLine(d), "? help") {
					t.Fatalf("at %d columns: help line %q doesn't end with ? help", w, helpLine(d))
				}
			}
		})
	}
}

func TestHelpPopupOpensAndCloses(t *testing.T) {
	d := newDriver(t)
	d.resize(130, 32)
	d.key("?")
	if _, ok := d.m.dialog.(*dialogs.Help); !ok {
		t.Fatalf("? opened %T, want the help popup", d.m.dialog)
	}
	for _, want := range []string{"Keys", "Timer", "Entries", "Navigation", "Global", "g/home",
		"ctrl+d/pgdown", "]", "wheel", "q/ctrl+c", "in dialogs: see the dialog's own help line"} {
		d.dialogContains(want)
	}
	d.key("esc")
	if d.m.dialog != nil {
		t.Fatal("esc didn't close the help popup")
	}
	d.key("?")
	d.key("?")
	if d.m.dialog != nil {
		t.Fatal("? didn't close the help popup")
	}
}

func TestHelpPopupQDoesNotQuit(t *testing.T) {
	d := newDriver(t)
	d.key("?")
	_, cmd := d.m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Fatal("q in the help popup returned no command")
	}
	msg := cmd()
	if _, ok := msg.(dialogs.CloseMsg); !ok {
		t.Fatalf("q in the help popup sent %T, want it to close the popup", msg)
	}
	d.key("q")
	if d.m.dialog != nil || d.m.quitting {
		t.Fatal("q didn't just close the help popup")
	}

	d.key("?")
	_, cmd = d.m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c in the help popup didn't quit")
	}
}

func TestHelpPopupKeysDontLeak(t *testing.T) {
	d := newDriver(t)
	d.keys("?", "d", " ", "c", "j")
	if d.m.pending != nil || d.m.runningEntry() == nil {
		t.Fatal("a key reached the app through the help popup")
	}
	if _, ok := d.m.dialog.(*dialogs.Help); !ok {
		t.Fatalf("dialog = %T, want the help popup still open", d.m.dialog)
	}
	d.wantSelected(1)
}

func TestHelpPopupShortTerminal(t *testing.T) {
	d := newDriver(t)
	d.resize(100, 14)
	d.key("?")
	lines := strings.Split(ansi.Strip(d.m.View()), "\n")
	if len(lines) > 14 {
		t.Fatalf("popup screen is %d lines in a 14-line terminal", len(lines))
	}
	d.dialogContains("j/k scroll")
	before := d.m.dialog.View()
	d.keys("j", "j")
	if d.m.dialog.View() == before {
		t.Fatal("j didn't scroll the help popup")
	}
	d.resize(130, 40)
	d.dialogLacks("j/k scroll")
}

// Every binding the app matches keys against is listed in the popup.
func TestHelpSectionsCoverEveryBinding(t *testing.T) {
	var listed [][]string
	for _, s := range defaultKeys().helpSections() {
		for _, b := range s.Keys {
			listed = append(listed, b.Keys())
		}
	}
	v := reflect.ValueOf(defaultKeys())
	for i := range v.NumField() {
		b := v.Field(i).Interface().(key.Binding)
		if !slices.ContainsFunc(listed, func(keys []string) bool { return slices.Equal(keys, b.Keys()) }) {
			t.Errorf("keyMap.%s (%v) is missing from the help popup", v.Type().Field(i).Name, b.Keys())
		}
	}
}
