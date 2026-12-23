package panels

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

type RowKind int

const (
	RowHeader RowKind = iota
	RowEntry
)

// Row is one line of the entries list. The list is heterogeneous — day
// headers and entries — so the cursor skips non-selectable rows.
type Row struct {
	Kind  RowKind
	Entry toggl.TimeEntry
	Label string        // header text, e.g. "Today"
	Date  string        // header date beside a relative Label, e.g. "Tue, Jul 14"; "" when Label is the date
	Total time.Duration // header day total
}

func (r Row) selectable() bool { return r.Kind != RowHeader }

// BuildRows flattens entries (newest-first) into list rows: a header per day
// with that day's total, then the day's entries.
func BuildRows(entries []toggl.TimeEntry, now time.Time) []Row {
	var rows []Row
	totals := map[string]time.Duration{}
	for _, e := range entries {
		totals[dayKey(e.Start)] += e.Elapsed(now)
	}
	var curDay string
	for _, e := range entries {
		k := dayKey(e.Start)
		if k != curDay {
			curDay = k
			label, date := dayLabel(e.Start, now), dayDate(e.Start)
			if label == date {
				date = ""
			}
			rows = append(rows, Row{Kind: RowHeader, Label: label, Date: date, Total: totals[k]})
		}
		rows = append(rows, Row{Kind: RowEntry, Entry: e})
	}
	return rows
}

func dayKey(t time.Time) string { return t.Local().Format("2006-01-02") }

func dayLabel(t, now time.Time) string {
	switch dayKey(t) {
	case dayKey(now):
		return "Today"
	case dayKey(now.AddDate(0, 0, -1)):
		return "Yesterday"
	}
	return dayDate(t)
}

func dayDate(t time.Time) string { return t.Local().Format("Mon, Jan 2") }

// Entries is the list panel: it owns only cursor and scroll state; rows are
// rebuilt from the app's entry slice every frame.
type Entries struct {
	Cursor int
	offset int
}

// Move steps the cursor by delta (-1/+1), skipping header rows.
func (m *Entries) Move(rows []Row, delta int) {
	i := m.Cursor + delta
	for i >= 0 && i < len(rows) {
		if rows[i].selectable() {
			m.Cursor = i
			return
		}
		i += delta
	}
}

// SelectID moves the cursor onto the row holding entry id, if it's listed.
func (m *Entries) SelectID(rows []Row, id int64) {
	for i, r := range rows {
		if r.Kind == RowEntry && r.Entry.ID == id {
			m.Cursor = i
			return
		}
	}
}

// Clamp snaps the cursor onto the nearest selectable row after the row set
// changes (loads, deletes, refreshes).
func (m *Entries) Clamp(rows []Row) {
	if len(rows) == 0 {
		m.Cursor = 0
		return
	}
	if m.Cursor >= len(rows) {
		m.Cursor = len(rows) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if rows[m.Cursor].selectable() {
		return
	}
	for d := 1; d < len(rows); d++ {
		if i := m.Cursor + d; i < len(rows) && rows[i].selectable() {
			m.Cursor = i
			return
		}
		if i := m.Cursor - d; i >= 0 && rows[i].selectable() {
			m.Cursor = i
			return
		}
	}
	m.Cursor = 0
}

// Selected returns the row under the cursor.
func (m *Entries) Selected(rows []Row) (Row, bool) {
	if m.Cursor < 0 || m.Cursor >= len(rows) {
		return Row{}, false
	}
	return rows[m.Cursor], true
}

// View renders the panel at the given size, keeping the cursor scrolled into
// view.
func (m *Entries) View(rows []Row, projects map[int64]toggl.Project, now time.Time, width, height int, loading, focused bool) string {
	cols := layoutColumns(theme.PanelInnerWidth(width), anyOvernight(rows))
	visible := height - 2
	if visible < 1 {
		visible = 1
	}
	if m.Cursor < m.offset {
		m.offset = m.Cursor
	}
	if m.Cursor >= m.offset+visible {
		m.offset = m.Cursor - visible + 1
	}
	if max := len(rows) - visible; m.offset > max {
		m.offset = max
	}
	if m.offset < 0 {
		m.offset = 0
	}

	var lines []string
	for i := m.offset; i < len(rows) && i < m.offset+visible; i++ {
		lines = append(lines, cols.render(rows[i], i == m.Cursor, projects, now))
	}
	if len(rows) == 0 {
		hint := "no entries yet — press c to start one"
		if loading {
			hint = "loading…"
		}
		lines = append(lines, "  "+theme.MutedStyle.Render(hint))
	}
	return theme.Panel("Entries", strings.Join(lines, "\n"), width, height, focused)
}

const (
	gutterW   = 2 // the cursor's and the running icon's columns, each
	gapW      = 2 // between columns
	durW      = 8 // HH:MM:SS
	projW     = 12
	rangeW    = 11 // HH:MM–HH:MM
	dayMarkW  = 2  // the "+1" after a range that ends on a later day
	minDescW  = 22 // optional columns drop before the description gets narrower
	rowFixedW = 2*gutterW + gapW + durW
)

// columns is one frame's row layout, decided once from the panel's inner
// width so every row and header agrees on where each column sits:
//
//	cursor run desc [gap proj] [gap range] gap duration
//
// Optional columns are added while the description keeps minDescW: the
// project first, then the range, so on a narrowing panel the range drops
// first. A width of 0 means the column is dropped.
type columns struct {
	inner, desc, proj, rng int
}

// layoutColumns lays out rows for an inner width; overnight widens the range
// column for a "+1" day mark, so it is decided from every row, not the visible
// ones, and scrolling never shifts the columns.
func layoutColumns(inner int, overnight bool) columns {
	c := columns{inner: inner, desc: inner - rowFixedW}
	if c.desc-gapW-projW >= minDescW {
		c.proj = projW
		c.desc -= gapW + projW
	}
	rng := rangeW
	if overnight {
		rng += dayMarkW
	}
	if c.proj > 0 && c.desc-gapW-rng >= minDescW {
		c.rng = rng
		c.desc -= gapW + rng
	}
	c.desc = max(c.desc, 1)
	return c
}

func anyOvernight(rows []Row) bool {
	for _, r := range rows {
		if r.Kind == RowEntry && !r.Entry.Running() && daysBetween(r.Entry.Start, r.Entry.Stop) > 0 {
			return true
		}
	}
	return false
}

// daysBetween counts local calendar days from a to b.
func daysBetween(a, b time.Time) int {
	a, b = a.Local(), b.Local()
	da := time.Date(a.Year(), a.Month(), a.Day(), 12, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 12, 0, 0, 0, time.UTC)
	return int(db.Sub(da).Hours() / 24)
}

// clockRange renders an entry's local start and stop, e.g. "09:12–10:14",
// "11:48–now" while running, or "23:30–00:45+1" when it stops a day later.
func clockRange(e toggl.TimeEntry) string {
	start := e.Start.Local().Format("15:04")
	if e.Running() {
		return start + "–now"
	}
	r := start + "–" + e.Stop.Local().Format("15:04")
	if d := daysBetween(e.Start, e.Stop); d > 0 {
		r += fmt.Sprintf("+%d", d)
	}
	return r
}

// cell pads styled to w cells; s is its unstyled text, which decides the width.
func cell(s, styled string, w int) string {
	return styled + theme.Pad(w-lipgloss.Width(s))
}

func (c columns) render(r Row, selected bool, projects map[int64]toggl.Project, now time.Time) string {
	if r.Kind == RowHeader {
		return c.header(r)
	}
	cursor := theme.Pad(gutterW)
	if selected {
		cursor = theme.CursorStyle.Render("> ")
	}
	e := r.Entry
	text := lipgloss.NewStyle()
	run := theme.Pad(gutterW)
	if e.Running() {
		text = theme.RunningStyle
		run = text.Render("▶ ")
	}
	gap := theme.Pad(gapW)

	desc := e.Description
	if desc == "" {
		desc = "(no description)"
	}
	desc = theme.Truncate(desc, c.desc)
	line := cursor + run + cell(desc, text.Render(desc), c.desc)

	if c.proj > 0 {
		name, color := projectLabel(e.ProjectID, projects)
		name = theme.Truncate(name, c.proj)
		style := theme.MutedStyle
		if color != "" {
			style = lipgloss.NewStyle().Foreground(lipgloss.Color(color))
		}
		line += gap + cell(name, style.Render(name), c.proj)
	}
	if c.rng > 0 {
		rng := clockRange(e)
		line += gap + cell(rng, text.Render(rng), c.rng)
	}
	clock := theme.FormatClock(e.Elapsed(now))
	return line + gap + theme.Pad(durW-lipgloss.Width(clock)) + text.Render(clock)
}

// header renders a day header: the label, its date when the label is relative,
// and the day total right-aligned under the duration column. A narrow panel
// drops the date, then truncates the label; the total always stays.
func (c columns) header(r Row) string {
	total := theme.FormatTotal(r.Total)
	room := c.inner - gutterW - gapW - lipgloss.Width(total)
	label := theme.Truncate(r.Label, room)
	left := theme.HeaderStyle.Render(label)
	if date := " · " + r.Date; r.Date != "" && lipgloss.Width(label+date) <= room {
		label += date
		left += theme.MutedStyle.Render(date)
	}
	return theme.Pad(gutterW) + left + theme.Pad(c.inner-gutterW-lipgloss.Width(label)-lipgloss.Width(total)) +
		theme.HeaderStyle.Render(total)
}
