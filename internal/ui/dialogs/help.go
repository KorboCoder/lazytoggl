package dialogs

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// HelpSection is one group of the help popup: bindings, labelled with all
// their keys, and notes for input that isn't a binding (the mouse).
type HelpSection struct {
	Title string
	Keys  []key.Binding
	Notes [][2]string // key label, description
}

// Help is the ? popup listing every key. It lays out for the terminal's
// size, in two columns when they fit, and scrolls when it is too tall.
type Help struct {
	sections      []HelpSection
	width, height int
	body          []string // laid-out lines, before scrolling
	offset        int
}

func NewHelp(sections []HelpSection, width, height int) *Help {
	h := &Help{sections: sections}
	h.Resize(width, height)
	return h
}

var (
	helpTitleStyle = lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	helpKeyStyle   = lipgloss.NewStyle().Bold(true)
)

const (
	helpColGap  = 4
	helpFooterH = 3 // a blank line, the dialogs note, the keys
)

// Resize lays the popup out again for a terminal of this size.
func (h *Help) Resize(width, height int) {
	h.width, h.height = width, height
	column := func(sections []HelpSection) []string {
		keyW := 0 // one key column per column of sections
		for _, s := range sections {
			for _, b := range s.Keys {
				keyW = max(keyW, lipgloss.Width(keyLabel(b)))
			}
			for _, n := range s.Notes {
				keyW = max(keyW, lipgloss.Width(n[0]))
			}
		}
		var lines []string
		for i, s := range sections {
			if i > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, helpTitleStyle.Render(s.Title))
			row := func(k, desc string) {
				lines = append(lines, "  "+helpKeyStyle.Render(k)+theme.Pad(keyW-lipgloss.Width(k)+2)+desc)
			}
			for _, b := range s.Keys {
				row(keyLabel(b), b.Help().Desc)
			}
			for _, n := range s.Notes {
				row(n[0], n[1])
			}
		}
		return lines
	}

	half := (len(h.sections) + 1) / 2
	left, right := column(h.sections[:half]), column(h.sections[half:])
	leftW := widest(left)
	if leftW+helpColGap+widest(right)+4 <= width-2 { // borders and padding, a margin
		h.body = nil
		for i := range max(len(left), len(right)) {
			var l, r string
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			h.body = append(h.body, l+theme.Pad(leftW+helpColGap-lipgloss.Width(l))+r)
		}
	} else {
		h.body = column(h.sections)
	}
	h.scroll(0)
}

func widest(lines []string) int {
	w := 0
	for _, l := range lines {
		w = max(w, lipgloss.Width(l))
	}
	return w
}

// keyLabel is every key of b, e.g. "g/home" or "space".
func keyLabel(b key.Binding) string {
	keys := make([]string, len(b.Keys()))
	for i, k := range b.Keys() {
		switch k {
		case " ":
			k = "space"
		case "up":
			k = "↑"
		case "down":
			k = "↓"
		}
		keys[i] = k
	}
	return strings.Join(keys, "/")
}

// visible is how many body lines fit, borders and footer aside.
func (h *Help) visible() int { return max(min(len(h.body), h.height-2-helpFooterH), 1) }

func (h *Help) scroll(delta int) {
	h.offset = max(min(h.offset+delta, len(h.body)-h.visible()), 0)
}

func (h *Help) Update(msg tea.Msg) (Dialog, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return h, nil
	}
	// Keys read together arrive as one msg; nothing here is text, so press
	// them one at a time.
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 && !k.Paste {
		for _, r := range k.Runes {
			if _, cmd := h.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}); cmd != nil {
				return h, cmd
			}
		}
		return h, nil
	}
	switch k.String() {
	case "esc", "?", "q":
		return h, closeCmd()
	case "j", "down":
		h.scroll(1)
	case "k", "up":
		h.scroll(-1)
	case "g", "home":
		h.scroll(-len(h.body))
	case "G", "end":
		h.scroll(len(h.body))
	}
	return h, nil
}

func (h *Help) View() string {
	keys := "esc close"
	if len(h.body) > h.visible() {
		keys = "j/k scroll · esc close"
	}
	footer := []string{"", "in dialogs: see the dialog's own help line", keys}
	boxW := max(min(max(widest(h.body), widest(footer))+4, h.width-2), 10)
	inner := theme.PanelInnerWidth(boxW)

	var lines []string
	for _, l := range h.body[h.offset : h.offset+h.visible()] {
		lines = append(lines, theme.Truncate(l, inner))
	}
	for _, l := range footer {
		lines = append(lines, theme.MutedStyle.Render(theme.Truncate(l, inner)))
	}
	return box("Keys", lines, boxW)
}
