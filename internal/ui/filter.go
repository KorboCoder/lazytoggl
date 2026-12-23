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
// of query is in the description or the project's name, ignoring case. A
// blank query keeps them all.
func filterEntries(entries []toggl.TimeEntry, query string, projects map[int64]toggl.Project) []toggl.TimeEntry {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return entries
	}
	var out []toggl.TimeEntry
	for _, e := range entries {
		desc := strings.ToLower(e.Description)
		var proj string
		if e.ProjectID != 0 {
			proj = strings.ToLower(projects[e.ProjectID].Name)
		}
		if matchesAll(terms, desc, proj) {
			out = append(out, e)
		}
	}
	return out
}

func matchesAll(terms []string, desc, proj string) bool {
	for _, t := range terms {
		if !strings.Contains(desc, t) && !strings.Contains(proj, t) {
			return false
		}
	}
	return true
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
func (m Model) rows() []panels.Row { return panels.BuildRows(m.listed(), m.now) }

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
// filter: no list or global key acts, except ctrl+c, which quits as anywhere.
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
		m.clearFilter()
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

// filterHelp is the help line while the filter line is open.
type filterHelp struct{ apply, clear, move key.Binding }

func newFilterHelp() filterHelp {
	return filterHelp{
		apply: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply")),
		clear: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear")),
		move:  key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "move")),
	}
}

func (k filterHelp) ShortHelp() []key.Binding  { return []key.Binding{k.apply, k.clear, k.move} }
func (k filterHelp) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
