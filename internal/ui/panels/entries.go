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
	RowGap // untracked time between two entries of one day
)

// Row is one line of the entries list. The list is heterogeneous — day
// headers, entries, and gaps — so the cursor skips non-selectable rows.
type Row struct {
	Kind     RowKind
	Entry    toggl.TimeEntry
	Label    string        // header text, e.g. "Today"
	Date     string        // header date beside a relative Label, e.g. "Tue, Jul 14"; "" when Label is the date
	Total    time.Duration // header day total
	From, To time.Time     // a gap row's untracked span
}

func (r Row) selectable() bool { return r.Kind != RowHeader }

// GapFunc is the untracked gap the list shows between above and below,
// consecutive entries of one day, if any.
type GapFunc func(above, below toggl.TimeEntry) (from, to time.Time, ok bool)

// BuildRows flattens entries (newest-first) into list rows: a header per day
// with that day's total, then the day's entries, with a gap row wherever gap
// reports one between two of them. A nil gap adds no gap rows.
func BuildRows(entries []toggl.TimeEntry, now time.Time, gap GapFunc) []Row {
	var rows []Row
	totals := map[string]time.Duration{}
	for _, e := range entries {
		totals[dayKey(e.Start)] += e.Elapsed(now)
	}
	var curDay string
	for i, e := range entries {
		k := dayKey(e.Start)
		if k != curDay {
			curDay = k
			label, date := dayLabel(e.Start, now), dayDate(e.Start)
			if label == date {
				date = ""
			}
			rows = append(rows, Row{Kind: RowHeader, Label: label, Date: date, Total: totals[k]})
		} else if gap != nil {
			if from, to, ok := gap(entries[i-1], e); ok {
				rows = append(rows, Row{Kind: RowGap, From: from, To: to})
			}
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
// rebuilt from the app's entry slice every frame. offset, the first visible
// row, is kept across frames, so the view only scrolls when the cursor would
// leave it and a click maps to the row drawn under it (RowAt).
type Entries struct {
	Cursor int
	offset int
}

// ListRows is how many rows fit in a panel height lines tall: the borders
// take two lines and an open filter line one more.
func ListRows(height int, filterOpen bool) int {
	visible := height - 2
	if filterOpen {
		visible--
	}
	return max(visible, 1)
}

// Scroll moves the view just enough to show the cursor, within n rows.
func (m *Entries) Scroll(n, visible int) {
	if m.Cursor < m.offset {
		m.offset = m.Cursor
	}
	if m.Cursor >= m.offset+visible {
		m.offset = m.Cursor - visible + 1
	}
	m.offset = max(min(m.offset, n-visible), 0)
}

// RowAt is the index of the row drawn on line y of the panel (0 is the top
// border), and whether a row is drawn there.
func (m *Entries) RowAt(rows []Row, y, visible int) (int, bool) {
	i := m.offset + y - 1
	if y < 1 || y > visible || i >= len(rows) {
		return 0, false
	}
	return i, true
}

// Top and Bottom select the first and last entry.
func (m *Entries) Top(rows []Row) { m.seek(rows, 0, 1) }

func (m *Entries) Bottom(rows []Row) { m.seek(rows, len(rows)-1, -1) }

// Page moves the cursor and the view by half of visible rows, down (dir 1)
// or up (-1), so the cursor keeps its place on screen.
func (m *Entries) Page(rows []Row, visible, dir int) {
	if len(rows) == 0 {
		return
	}
	step := dir * max(visible/2, 1)
	m.offset += step
	m.seek(rows, max(min(m.Cursor+step, len(rows)-1), 0), dir)
	m.Scroll(len(rows), visible)
}

// Day moves to the first entry of the next day down (dir 1), or up (-1) to
// the first entry of the cursor's day, and from there of the day above, like
// vim's ]] and [[. At the ends of the list it stays put.
func (m *Entries) Day(rows []Row, dir int) {
	if m.Cursor < 0 || m.Cursor >= len(rows) {
		return
	}
	h := m.Cursor // the cursor's day header
	for h >= 0 && rows[h].selectable() {
		h--
	}
	if dir < 0 && m.Cursor > h+1 {
		m.Cursor = h + 1
		return
	}
	for i := h + dir; i >= 0 && i+1 < len(rows); i += dir {
		if !rows[i].selectable() {
			m.Cursor = i + 1
			return
		}
	}
}

// seek puts the cursor on the selectable row nearest i, looking in
// direction dir first, then back.
func (m *Entries) seek(rows []Row, i, dir int) {
	for _, d := range []int{dir, -dir} {
		for j := i; j >= 0 && j < len(rows); j += d {
			if rows[j].selectable() {
				m.Cursor = j
				return
			}
		}
	}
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

// SelectID moves the cursor onto the row holding entry id, and reports
// whether it is listed.
func (m *Entries) SelectID(rows []Row, id int64) bool {
	for i, r := range rows {
		if r.Kind == RowEntry && r.Entry.ID == id {
			m.Cursor = i
			return true
		}
	}
	return false
}

// Follow keeps the selection steady when the rows change from before to
// rows: on the same entry or gap row while it is listed; else on the
// nearest entry that was below it (older), then above it; else on the first
// entry. It never moves onto a gap row it wasn't on.
func (m *Entries) Follow(before, rows []Row) {
	at := map[int64]int{}
	for i, r := range rows {
		if r.Kind == RowEntry {
			at[r.Entry.ID] = i
		}
	}
	if c := m.Cursor; c >= 0 && c < len(before) {
		if sel := before[c]; sel.Kind == RowGap {
			for i, r := range rows {
				if r.Kind == RowGap && r.From.Equal(sel.From) && r.To.Equal(sel.To) {
					m.Cursor = i
					return
				}
			}
		}
		for _, d := range []int{1, -1} {
			for i := c; i >= 0 && i < len(before); i += d {
				if j, ok := at[before[i].Entry.ID]; before[i].Kind == RowEntry && ok {
					m.Cursor = j
					return
				}
			}
		}
	}
	m.Cursor = 0
	for i, r := range rows {
		if r.Kind == RowEntry {
			m.Cursor = i
			return
		}
	}
}

// Selected returns the row under the cursor.
func (m *Entries) Selected(rows []Row) (Row, bool) {
	if m.Cursor < 0 || m.Cursor >= len(rows) {
		return Row{}, false
	}
	return rows[m.Cursor], true
}

// ListFilter is the list's / filter as the panel shows it.
type ListFilter struct {
	Query string // the filter text; "" when the list isn't filtered
	Input string // the rendered filter line while it is typed; "" when closed
}

// View renders the panel at the given size, keeping the cursor scrolled into
// view. rows are the listed rows, already filtered.
func (m *Entries) View(rows []Row, projects map[int64]toggl.Project, now time.Time, width, height int, loading, focused bool, filter ListFilter) string {
	rng, dur := columnWidths(rows, now)
	cols := layoutColumns(theme.PanelInnerWidth(width), rng, dur)
	visible := ListRows(height, filter.Input != "") // the filter line takes the last line
	m.Scroll(len(rows), visible)

	var lines []string
	for i := m.offset; i < len(rows) && i < m.offset+visible; i++ {
		lines = append(lines, cols.render(rows[i], i == m.Cursor, projects, now))
	}
	if len(rows) == 0 {
		hint := "no entries yet — press c to start one"
		switch {
		case loading:
			hint = "loading…"
		case filter.Query != "":
			hint = theme.Truncate(fmt.Sprintf("no entries match %q", filter.Query), cols.inner-gutterW)
		}
		lines = append(lines, "  "+theme.MutedStyle.Render(hint))
	}
	if filter.Input != "" {
		for len(lines) < visible {
			lines = append(lines, "")
		}
		lines = append(lines, filter.Input)
	}
	return theme.Panel(entriesTitle(rows, filter.Query, width), strings.Join(lines, "\n"), width, height, focused)
}

// entriesTitle is "Entries", or with a filter "Entries · /query (n)", n the
// listed entries; the query is cut so the title fits the panel's border.
func entriesTitle(rows []Row, query string, width int) string {
	if query == "" {
		return "Entries"
	}
	n := 0
	for _, r := range rows {
		if r.Kind == RowEntry {
			n++
		}
	}
	head, tail := "Entries · /", fmt.Sprintf(" (%d)", n)
	room := width - 6 - lipgloss.Width(head+tail) // "╭─ ", " ─╮"
	return head + theme.Truncate(query, max(room, 1)) + tail
}

const (
	gutterW  = 2 // the cursor's and the running icon's columns, each
	gapW     = 2 // between columns
	durW     = 8 // HH:MM:SS
	projW    = 12
	rangeW   = 11 // HH:MM–HH:MM
	dayMarkW = 2  // the "+1" after a range that ends on a later day
	minDescW = 22 // optional columns drop before the description gets narrower
	// fullListWidth is the narrowest Entries panel, borders included, that
	// shows every column with an overnight range.
	fullListWidth = 4 + 2*gutterW + gapW + durW + gapW + projW + gapW + rangeW + dayMarkW + minDescW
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
	inner, desc, proj, rng, dur int
}

// layoutColumns lays out rows for an inner width, with the range and
// duration columns rng and dur wide (see columnWidths).
func layoutColumns(inner, rng, dur int) columns {
	c := columns{inner: inner, desc: inner - 2*gutterW - gapW - dur, dur: dur}
	if c.desc-gapW-projW >= minDescW {
		c.proj = projW
		c.desc -= gapW + projW
	}
	if c.proj > 0 && c.desc-gapW-rng >= minDescW {
		c.rng = rng
		c.desc -= gapW + rng
	}
	c.desc = max(c.desc, 1)
	return c
}

// columnWidths is the widest range and duration among rows, at least rangeW
// and durW: a "+1" day mark, or a timer running past 99 hours, widens its
// column for every row. It is decided from every row, not the visible ones,
// so scrolling never shifts the columns.
func columnWidths(rows []Row, now time.Time) (rng, dur int) {
	rng, dur = rangeW, durW
	for _, r := range rows {
		if r.Kind == RowEntry {
			rng = max(rng, lipgloss.Width(clockRange(r.Entry)))
			dur = max(dur, lipgloss.Width(theme.FormatClock(r.Entry.Elapsed(now))))
		}
	}
	return rng, dur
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

// withTags appends tags, muted, to a description already cut to w cells,
// in whatever room it leaves: the description is never cut for them. It
// returns the plain and the styled text.
func withTags(desc, styled string, tags []string, w int) (string, string) {
	t := theme.Tags(tags, w-lipgloss.Width(desc)-1)
	if t == "" {
		return desc, styled
	}
	return desc + " " + t, styled + " " + theme.MutedStyle.Render(t)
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
	if r.Kind == RowGap {
		return cursor + theme.Pad(gutterW) + c.gap(r)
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
	plain, styled := withTags(desc, text.Render(desc), e.Tags, c.desc)
	line := cursor + run + cell(plain, styled, c.desc)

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
	return line + gap + theme.Pad(c.dur-lipgloss.Width(clock)) + text.Render(clock)
}

// header renders a day header: the label, its date when the label is relative,
// and the day total right-aligned under the duration column. A narrow panel
// drops the date, then truncates the label; the total always stays.
func (c columns) header(r Row) string {
	return theme.Pad(gutterW) + headerLine(r.Label, theme.FormatTotal(r.Total), c.inner-gutterW, r.Date)
}

// gapIndent sets a gap row's label in from the descriptions, so it reads
// as a note on the day rather than an entry.
const gapIndent = 2

// gap renders a gap row after the gutters: "┄ 45m untracked" indented in
// the description column and the span in the range column, the duration
// column left empty for tracked time. The description column always holds
// the label (minDescW). Without a range column the span follows the label
// while it fits; then it drops, then " untracked".
func (c columns) gap(r Row) string {
	length := theme.FormatTotal(r.To.Sub(r.From))
	span := r.From.Local().Format("15:04") + "–" + r.To.Local().Format("15:04")
	faint, muted := theme.FaintStyle, theme.MutedStyle
	label := "┄ " + length + " untracked"
	styled := faint.Render("┄ ") + muted.Render(length) + faint.Render(" untracked")
	indent := theme.Pad(gapIndent)

	if c.rng > 0 { // a range column implies a project column (layoutColumns)
		w := c.desc - gapIndent + gapW + c.proj
		return indent + cell(label, styled, w) + theme.Pad(gapW) + faint.Render(span)
	}

	room := c.inner - 2*gutterW - gapIndent
	short := "┄ " + length
	switch {
	case lipgloss.Width(label+"  "+span) <= room:
		return indent + styled + faint.Render("  "+span)
	case lipgloss.Width(label) <= room:
		return indent + styled
	case lipgloss.Width(short) <= room:
		return indent + faint.Render("┄ ") + muted.Render(length)
	}
	return indent + faint.Render(theme.Truncate(short, room))
}
