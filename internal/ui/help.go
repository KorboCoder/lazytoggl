package ui

import (
	"slices"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/ui/dialogs"
	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
)

var (
	helpKeyStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#909090", Dark: "#626262"})
	helpDescStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#B2B2B2", Dark: "#4A4A4A"})
	helpSepStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#DDDADA", Dark: "#3C3C3C"})
)

const helpSep = " • "

// fitHelp renders items, most important first, then pinned, as
// "key desc • …" within width cells. Items that don't fit are dropped whole
// from the end, so the line never wraps or ends mid-word, and nothing shows
// while an item before it is dropped; pinned always ends the line.
func fitHelp(items, pinned []key.Binding, width int) string {
	render := func(b key.Binding) string {
		h := b.Help()
		return helpKeyStyle.Render(h.Key) + " " + helpDescStyle.Render(h.Desc)
	}
	join := func(parts []string) string {
		out := ""
		for i, p := range parts {
			if i > 0 {
				out += helpSepStyle.Render(helpSep)
			}
			out += p
		}
		return out
	}
	var tail []string
	for _, b := range pinned {
		tail = append(tail, render(b))
	}
	if lipgloss.Width(join(tail)) > width {
		return ""
	}
	var head []string
	for _, b := range items {
		next := append(slices.Clone(head), render(b))
		if lipgloss.Width(join(append(slices.Clone(next), tail...))) > width {
			break
		}
		head = next
	}
	return join(append(head, tail...))
}

// withHelp is b described for a context; its keys stay b's.
func withHelp(b key.Binding, k, desc string) key.Binding {
	b.SetHelp(k, desc)
	b.SetEnabled(true)
	return b
}

func describe(b key.Binding, desc string) key.Binding { return withHelp(b, b.Help().Key, desc) }

// helpLine is the bottom line: the keys that act right now, fitted to width.
func (m Model) helpLine(width int) string {
	k := m.keys
	if m.filtering {
		return fitHelp(filterHelpKeys(), nil, width)
	}
	var items []key.Binding
	if m.pending != nil {
		items = append(items, describe(k.Undo, "undo"))
	}
	if m.query() != "" {
		items = append(items, k.ClearFilter, describe(k.Filter, "edit filter"))
	}
	if m.focus == focusTimer {
		items = append(items, m.timerHelp()...)
	} else {
		items = append(items, m.entriesHelp()...)
	}
	return fitHelp(items, []key.Binding{k.Help}, width)
}

// spaceHelp is space as it acts now: pause, resume, or nothing when the
// Timer panel is idle.
func (m Model) spaceHelp() []key.Binding {
	switch {
	case m.runningEntry() != nil:
		return []key.Binding{describe(m.keys.Space, "pause")}
	case m.pausedEntry() != nil:
		return []key.Binding{describe(m.keys.Space, "resume")}
	}
	return nil
}

func (m Model) timerHelp() []key.Binding {
	k := m.keys
	items := []key.Binding{describe(k.Enter, "new entry")}
	if m.runningEntry() != nil {
		items[0] = describe(k.Enter, "stop")
	}
	items = append(items, m.spaceHelp()...)
	if m.runningEntry() != nil || m.pausedEntry() != nil {
		items = append(items, k.Edit, k.Delete)
	}
	items = append(items, k.Create, k.Log)
	if m.query() == "" {
		items = append(items, k.Filter)
	}
	return append(items, describe(k.Tab, "entries"))
}

func (m Model) entriesHelp() []key.Binding {
	k := m.keys
	var items []key.Binding
	row, ok := m.entriesPanel.Selected(m.rows())
	onEntry := ok && row.Kind == panels.RowEntry
	switch {
	case onEntry && row.Entry.Running():
		items = append(items, describe(k.Enter, "stop"))
	case onEntry:
		items = append(items, describe(k.Enter, "resume"))
	case ok && row.Kind == panels.RowGap:
		items = append(items, describe(k.Enter, "log gap"))
	}
	items = append(items, m.spaceHelp()...)
	items = append(items, k.Create, k.Log)
	if onEntry {
		items = append(items, k.Edit, k.Delete, withHelp(k.GapBelow, "o/O", "log gap"))
	}
	if m.query() == "" {
		items = append(items, k.Filter)
	}
	return append(items, describe(k.Tab, "timer"))
}

// helpSections groups every binding for the ? popup. The Timer panel's
// enter, e, and d act on its entry, so they are described there too.
func (k keyMap) helpSections() []dialogs.HelpSection {
	return []dialogs.HelpSection{
		{Title: "Timer", Keys: []key.Binding{
			k.Space, k.Create, describe(k.Log, "log a finished entry"),
			describe(k.Enter, "stop it; new entry when idle"),
			describe(k.Edit, "edit the running or paused entry"),
			describe(k.Delete, "delete the running or paused entry"),
		}},
		{Title: "Entries", Keys: []key.Binding{
			describe(k.Enter, "resume; stop the running entry; log a gap"),
			k.Edit, describe(k.Delete, "delete (u undoes for 5s)"), k.Undo,
			k.GapBelow, k.GapAbove, k.Filter, k.ClearFilter,
		}},
		{Title: "Navigation", Keys: []key.Binding{
			k.Up, k.Down, k.Top, k.Bottom, k.HalfDown, k.HalfUp, k.NextDay, k.PrevDay, k.Tab,
		}, Notes: [][2]string{{"wheel", "move the selection"}, {"click", "select an entry, focus a panel"}}},
		{Title: "Global", Keys: []key.Binding{k.Refresh, k.Help, k.Quit}},
	}
}
