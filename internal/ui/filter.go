package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// filterEntries keeps the entries for which every whitespace-separated term
// of query is in the description, the project's name, or a tag name,
// ignoring case. A term starting with "#" matches a tag holding the rest, or
// the term itself, "#" included, in the description or project name (so
// "#123" still finds "Fix #123"). A blank query keeps them all.
func filterEntries(entries []toggl.TimeEntry, query string, projects map[int64]toggl.Project) []toggl.TimeEntry {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return entries
	}
	var out []toggl.TimeEntry
	for _, e := range entries {
		text := []string{strings.ToLower(e.Description)}
		if e.ProjectID != 0 {
			text = append(text, strings.ToLower(projects[e.ProjectID].Name))
		}
		tags := make([]string, len(e.Tags))
		for i, t := range e.Tags {
			tags[i] = strings.ToLower(t)
		}
		if matchesAll(terms, text, tags) {
			out = append(out, e)
		}
	}
	return out
}

func matchesAll(terms, text, tags []string) bool {
	for _, t := range terms {
		if !containsAny(text, t) && !containsAny(tags, strings.TrimPrefix(t, "#")) {
			return false
		}
	}
	return true
}

func containsAny(fields []string, s string) bool {
	for _, f := range fields {
		if strings.Contains(f, s) {
			return true
		}
	}
	return false
}

// newFilterInput is the / line. Its cursor doesn't blink, so it needs no
// blink messages routed to it the way dialogs do.
func newFilterInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.PromptStyle = theme.CursorStyle
	ti.Cursor.SetMode(cursor.CursorStatic)
	return ti
}

// query is the filter the list is under, while it's typed too; "" for none.
func (m Model) query() string { return strings.TrimSpace(m.filter.Value()) }

// listed is the entries the list shows: m.entries under the filter.
func (m Model) listed() []toggl.TimeEntry { return filterEntries(m.entries, m.query(), m.projects) }

// rows is the list's rows. The view and every handler build them here, so
// the cursor always indexes what is on screen and never a hidden entry.
// Gap rows show only unfiltered: a gap between two listed entries may be
// covered by a hidden one.
func (m Model) rows() []panels.Row {
	if m.query() != "" {
		return panels.BuildRows(m.listed(), m.now, nil)
	}
	return panels.BuildRows(m.entries, m.now, listGap(m.taken(), m.now))
}

// taken is the entries whose time is spoken for, which gaps must not cover:
// the listed ones and the deletes still pending or in flight, which keep
// their slot until Toggl confirms them (an undo or a failed delete brings
// them back).
func (m Model) taken() []toggl.TimeEntry {
	out := append([]toggl.TimeEntry(nil), m.entries...)
	if m.pending != nil {
		out = append(out, m.pending.entry)
	}
	for _, g := range m.deleting {
		out = append(out, g.entry)
	}
	return out
}

// selectedID is the ID of the entry under the cursor, if there is one.
func (m Model) selectedID() (int64, bool) {
	row, ok := m.entriesPanel.Selected(m.rows())
	return row.Entry.ID, ok && row.Kind == panels.RowEntry
}

// hiddenNote is added to the status of an action on e when the filter hides
// e from the list, so it doesn't seem lost.
func (m Model) hiddenNote(e toggl.TimeEntry) string {
	if len(filterEntries([]toggl.TimeEntry{e}, m.query(), m.projects)) == 1 {
		return ""
	}
	return " · hidden by the filter"
}

// openFilter (/) opens the filter line on the current filter and focuses
// the list, from either panel: the Timer panel has nothing to filter.
func (m Model) openFilter() (tea.Model, tea.Cmd) {
	m.filtering = true
	m.focus = focusEntries
	m.filter.CursorEnd()
	return m, m.filter.Focus()
}

// handleFilterKey handles keys while the filter line is open. They edit the
// filter: no list or global key acts, except ctrl+c, which quits as anywhere,
// and esc, which closes an error popup before it clears the filter.
func (m Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m.quit()
	case "enter":
		m.filtering = false
		m.filter.Blur()
		if m.query() == "" {
			m.filter.Reset()
		}
		return m, nil
	case "esc":
		// The error popup is topmost, as in the list (handleKey).
		if m.notice != "" {
			m.notice = ""
		} else {
			m.clearFilter()
		}
		return m, nil
	case "up":
		m.entriesPanel.Move(m.rows(), -1)
		return m, nil
	case "down":
		m.entriesPanel.Move(m.rows(), 1)
		return m, nil
	}
	id, ok := m.selectedID()
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	// Stay on the selected entry while it matches; otherwise the first match.
	rows := m.rows()
	if !ok || !m.entriesPanel.SelectID(rows, id) {
		m.entriesPanel.Cursor = 0
		m.entriesPanel.Clamp(rows)
	}
	return m, cmd
}

// clearFilter drops the filter and closes its line, keeping the selected
// entry selected in the full list.
func (m *Model) clearFilter() {
	id, ok := m.selectedID()
	m.filtering = false
	m.filter.Blur()
	m.filter.Reset()
	if ok {
		m.entriesPanel.SelectID(m.rows(), id)
	}
	m.clampCursor()
}

// filterHelpKeys is the help line while the filter line is open.
func filterHelpKeys() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear")),
		key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "move")),
	}
}
