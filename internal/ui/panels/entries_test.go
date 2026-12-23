package panels

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

func fin(id int64, start time.Time, dur time.Duration) toggl.TimeEntry {
	return toggl.TimeEntry{ID: id, Start: start, Stop: start.Add(dur), Duration: int64(dur.Seconds())}
}

// testRows: ["Today" header, running, finished, "Yesterday" header, finished,
// "Mon, Jul 9"-style header, finished]
func testRows(now time.Time) []Row {
	entries := []toggl.TimeEntry{
		{ID: 1, Start: now.Add(-10 * time.Minute), Duration: -1},
		fin(2, now.Add(-2*time.Hour), 30*time.Minute),
		fin(3, now.AddDate(0, 0, -1), time.Hour),
		fin(4, now.AddDate(0, 0, -5), 45*time.Minute),
	}
	return BuildRows(entries, now, nil)
}

func TestBuildRows(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	rows := testRows(now)

	wantKinds := []RowKind{RowHeader, RowEntry, RowEntry, RowHeader, RowEntry, RowHeader, RowEntry}
	if len(rows) != len(wantKinds) {
		t.Fatalf("rows = %d, want %d", len(rows), len(wantKinds))
	}
	for i, k := range wantKinds {
		if rows[i].Kind != k {
			t.Fatalf("rows[%d].Kind = %d, want %d", i, rows[i].Kind, k)
		}
	}
	if rows[0].Label != "Today" {
		t.Fatalf("rows[0].Label = %q, want Today", rows[0].Label)
	}
	// Today's total = 10m running (elapsed) + 30m finished.
	if rows[0].Total != 40*time.Minute {
		t.Fatalf("today total = %v, want 40m", rows[0].Total)
	}
	if rows[3].Label != "Yesterday" {
		t.Fatalf("rows[3].Label = %q, want Yesterday", rows[3].Label)
	}
	wantOld := now.AddDate(0, 0, -5).Format("Mon, Jan 2")
	if rows[5].Label != wantOld {
		t.Fatalf("rows[5].Label = %q, want %q", rows[5].Label, wantOld)
	}
}

func TestMoveSkipsHeaders(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	rows := testRows(now)
	var p Entries

	steps := []struct {
		delta int
		want  int
	}{
		{1, 1},  // off the "Today" header onto the running entry
		{1, 2},  //
		{1, 4},  // over the "Yesterday" header
		{1, 6},  // over the date header
		{1, 6},  // bottom: stays
		{-1, 4}, // back up over the header
		{-1, 2},
		{-1, 1},
		{-1, 1}, // top: stays (row 0 is a header)
	}
	for i, s := range steps {
		p.Move(rows, s.delta)
		if p.Cursor != s.want {
			t.Fatalf("step %d: cursor = %d, want %d", i, p.Cursor, s.want)
		}
	}
}

func TestFollowKeepsTheSelection(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	at := func(h, m int) time.Time { return time.Date(2026, 7, 14, h, m, 0, 0, time.Local) }
	mk := func(id int64, start, stop time.Time) toggl.TimeEntry {
		return toggl.TimeEntry{ID: id, Start: start, Stop: stop, Duration: int64(stop.Sub(start).Seconds())}
	}
	a, b, c := mk(1, at(11, 0), at(11, 30)), mk(2, at(10, 0), at(10, 30)), mk(3, at(9, 0), at(9, 30))
	gap := func(above, below toggl.TimeEntry) (time.Time, time.Time, bool) {
		return below.Stop, above.Start, below.Stop.Before(above.Start)
	}
	rows := func(es ...toggl.TimeEntry) []Row { return BuildRows(es, now, gap) }
	// 0 header · 1 A · 2 gap · 3 B · 4 gap · 5 C
	all := rows(a, b, c)
	newer := mk(9, at(11, 40), at(11, 50))
	for _, tc := range []struct {
		name      string
		before    []Row
		cursor    int
		after     []Row
		want      int
		wantEntry int64 // 0: want a gap row
	}{
		{"entry still listed", all, 3, rows(newer, a, b, c), 5, 2},
		{"entry removed: the next below", all, 3, rows(a, c), 3, 3},
		{"last entry removed: the one above", all, 5, rows(a, b), 3, 2},
		{"gap still listed", all, 2, rows(newer, a, b, c), 4, 0},
		{"gap gone: the entry below", all, 4, rows(a, mk(2, at(9, 30), at(10, 30)), c), 4, 3},
		{"nothing listed before: the first entry", nil, 0, all, 1, 1},
	} {
		p := Entries{Cursor: tc.cursor}
		p.Follow(tc.before, tc.after)
		r := tc.after[p.Cursor]
		if p.Cursor != tc.want || (tc.wantEntry == 0) != (r.Kind == RowGap) || (tc.wantEntry != 0 && r.Entry.ID != tc.wantEntry) {
			t.Errorf("%s: cursor %d (%+v), want %d", tc.name, p.Cursor, r, tc.want)
		}
	}
	p := Entries{Cursor: 3}
	p.Follow(all, nil) // the list emptied
	if p.Cursor != 0 {
		t.Errorf("emptied list: cursor = %d, want 0", p.Cursor)
	}
}

// viewNow is a Tuesday, so "Yesterday" is Mon, Jul 13.
var viewNow = time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)

func at(day, h, m int) time.Time { return time.Date(2026, 7, day, h, m, 0, 0, time.Local) }

// viewEntries: today a running entry since 11:50 and a 10:00–10:15 standup;
// yesterday a deploy that ran past midnight; and an entry five days back.
func viewEntries() []toggl.TimeEntry {
	return []toggl.TimeEntry{
		{ID: 1, ProjectID: 101, Description: "Deep work", Start: at(14, 11, 50), Duration: -1},
		{ID: 2, ProjectID: 102, Description: "Standup", Start: at(14, 10, 0), Stop: at(14, 10, 15), Duration: 15 * 60},
		{ID: 3, ProjectID: 101, Description: "Late deploy", Start: at(13, 23, 30), Stop: at(14, 0, 45), Duration: 75 * 60},
		{ID: 4, Description: "Planning", Start: at(9, 9, 12), Stop: at(9, 10, 14), Duration: 62 * 60},
	}
}

var viewProjects = map[int64]toggl.Project{
	101: {ID: 101, Name: "ACME", Color: "#e36a00"},
	102: {ID: 102, Name: "Internal", Color: "#2da608"},
}

// renderList renders the entries panel at the given terminal width and
// returns its visible lines (ANSI stripped, borders included).
func renderList(t *testing.T, entries []toggl.TimeEntry, width int) []string {
	t.Helper()
	var p Entries
	view := p.View(BuildRows(entries, viewNow, nil), viewProjects, viewNow, width, 20, false, true, ListFilter{})
	lines := strings.Split(ansi.Strip(view), "\n")
	for i, l := range lines {
		if w := lipgloss.Width(l); w != width {
			t.Fatalf("line %d is %d cells wide, want %d:\n%s", i, w, width, strings.Join(lines, "\n"))
		}
	}
	return lines
}

// lineWith returns the first line containing s.
func lineWith(t *testing.T, lines []string, s string) string {
	t.Helper()
	for _, l := range lines {
		if strings.Contains(l, s) {
			return l
		}
	}
	t.Fatalf("no line contains %q:\n%s", s, strings.Join(lines, "\n"))
	return ""
}

// col returns the display column where s starts in line, or -1.
func col(line, s string) int {
	i := strings.Index(line, s)
	if i < 0 {
		return -1
	}
	return lipgloss.Width(line[:i])
}

// endCol returns the display column just past s in line.
func endCol(t *testing.T, line, s string) int {
	t.Helper()
	c := col(line, s)
	if c < 0 {
		t.Fatalf("%q not in line %q", s, line)
	}
	return c + lipgloss.Width(s)
}

func TestEntryRowShowsRange(t *testing.T) {
	line := lineWith(t, renderList(t, viewEntries(), 100), "Standup")
	proj, rng, dur := col(line, "Internal"), col(line, "10:00–10:15"), col(line, "00:15:00")
	if proj < 0 || rng < 0 || dur < 0 || !(proj < rng && rng < dur) {
		t.Fatalf("want project, then range, then duration in %q", line)
	}
	planning := lineWith(t, renderList(t, viewEntries(), 100), "Planning")
	if !strings.Contains(planning, "09:12–10:14") {
		t.Fatalf("planning row lacks its range: %q", planning)
	}
}

func TestRunningRowShowsNow(t *testing.T) {
	line := lineWith(t, renderList(t, viewEntries(), 100), "Deep work")
	if !strings.Contains(line, "11:50–now") {
		t.Fatalf("running row = %q, want 11:50–now", line)
	}
}

func TestOvernightRangeKeepsAlignment(t *testing.T) {
	lines := renderList(t, viewEntries(), 100)
	deploy := lineWith(t, lines, "Late deploy")
	if !strings.Contains(deploy, "23:30–00:45+1") {
		t.Fatalf("overnight row = %q, want 23:30–00:45+1", deploy)
	}
	rows := map[string]string{ // description → its duration
		"Deep work": "00:10:00", "Standup": "00:15:00", "Late deploy": "01:15:00", "Planning": "01:02:00",
	}
	wantStart, wantEnd := -1, -1
	for desc, dur := range rows {
		line := lineWith(t, lines, desc)
		start := col(line, "–") - len("HH:MM")
		end := endCol(t, line, dur)
		if wantStart < 0 {
			wantStart, wantEnd = start, end
		}
		if start != wantStart || end != wantEnd {
			t.Fatalf("%s: range at %d, duration ends at %d; want %d, %d:\n%s",
				desc, start, end, wantStart, wantEnd, strings.Join(lines, "\n"))
		}
	}
}

// A timer left running for days and a range ending ten days later are
// wider than the usual columns: the columns widen so rows stay aligned and
// within the panel (renderList checks every line is the panel's width).
func TestLongDurationsKeepAlignment(t *testing.T) {
	entries := append(viewEntries(),
		toggl.TimeEntry{ID: 5, Description: "Forgotten timer", Start: viewNow.Add(-101 * time.Hour), Duration: -1},
		fin(6, at(1, 23, 0), 10*24*time.Hour),
	)
	for _, width := range []int{100, 70, 50} {
		lines := renderList(t, entries, width)
		end := endCol(t, lineWith(t, lines, "Forgotten timer"), "101:00:00")
		for desc, dur := range map[string]string{"Standup": "00:15:00", "Planning": "01:02:00"} {
			if got := endCol(t, lineWith(t, lines, desc), dur); got != end {
				t.Fatalf("width %d: %s's duration ends at %d, want %d:\n%s", width, desc, got, end, strings.Join(lines, "\n"))
			}
		}
		if width == 100 && !strings.Contains(strings.Join(lines, "\n"), "23:00–23:00+10") {
			t.Fatalf("width %d: no +10 range:\n%s", width, strings.Join(lines, "\n"))
		}
	}
}

func TestNarrowDropOrder(t *testing.T) {
	cases := []struct {
		width     int
		proj, rng bool
	}{
		{120, true, true},
		{80, true, true},
		{60, true, false},
		{50, false, false},
	}
	for _, c := range cases {
		line := lineWith(t, renderList(t, viewEntries(), c.width), "Standup")
		if got := strings.Contains(line, "Internal"); got != c.proj {
			t.Errorf("width %d: project shown = %v, want %v: %q", c.width, got, c.proj, line)
		}
		if got := strings.Contains(line, "10:00–10:15"); got != c.rng {
			t.Errorf("width %d: range shown = %v, want %v: %q", c.width, got, c.rng, line)
		}
		if !strings.Contains(line, "00:15:00") {
			t.Errorf("width %d: duration missing: %q", c.width, line)
		}
	}
}

func TestWideCharsKeepAlignment(t *testing.T) {
	entries := viewEntries()
	entries[1].Description = "日本語のメモを書いています、とても長い説明です"
	lines := renderList(t, entries, 80)
	wide := lineWith(t, lines, "00:15:00")
	other := lineWith(t, lines, "Late deploy")
	if endCol(t, wide, "00:15:00") != endCol(t, other, "01:15:00") {
		t.Fatalf("durations misaligned:\n%s\n%s", wide, other)
	}
	if !strings.Contains(wide, "…") {
		t.Fatalf("long CJK description not truncated: %q", wide)
	}
}

func TestHeaderShowsDateAndAlignedTotal(t *testing.T) {
	lines := renderList(t, viewEntries(), 100)
	today := lineWith(t, lines, "Today")
	if !strings.Contains(today, "Today · Tue, Jul 14") {
		t.Fatalf("today header = %q, want the date beside the label", today)
	}
	yesterday := lineWith(t, lines, "Yesterday")
	if !strings.Contains(yesterday, "Yesterday · Mon, Jul 13") {
		t.Fatalf("yesterday header = %q", yesterday)
	}
	old := lineWith(t, lines, "Thu, Jul 9")
	if strings.Contains(old, " · ") {
		t.Fatalf("older header repeats its date: %q", old)
	}

	durEnd := endCol(t, lineWith(t, lines, "Standup"), "00:15:00")
	for header, total := range map[string]string{today: "25m", yesterday: "1h 15m", old: "1h 02m"} {
		if !strings.HasSuffix(strings.TrimRight(header, " │"), total) {
			t.Errorf("header %q does not end with its total %q", header, total)
		}
		if got := endCol(t, header, total); got != durEnd {
			t.Errorf("header %q: total ends at %d, want %d (the duration column)", header, got, durEnd)
		}
	}
}

// renderFiltered renders the panel under a filter, like renderList, and
// returns every line (borders included).
func renderFiltered(t *testing.T, entries []toggl.TimeEntry, f ListFilter, width, height int) []string {
	t.Helper()
	var p Entries
	view := p.View(BuildRows(entries, viewNow, nil), viewProjects, viewNow, width, height, false, true, f)
	lines := strings.Split(ansi.Strip(view), "\n")
	if len(lines) != height {
		t.Fatalf("panel is %d lines, want %d", len(lines), height)
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w != width {
			t.Fatalf("line %d is %d cells wide, want %d:\n%s", i, w, width, strings.Join(lines, "\n"))
		}
	}
	return lines
}

func TestEntriesFilterTitle(t *testing.T) {
	lines := renderFiltered(t, viewEntries()[1:2], ListFilter{Query: "stand"}, 80, 10)
	if !strings.HasPrefix(lines[0], "╭─ Entries · /stand (1) ─") {
		t.Fatalf("title = %q", lines[0])
	}
	lines = renderFiltered(t, viewEntries(), ListFilter{}, 80, 10)
	if !strings.HasPrefix(lines[0], "╭─ Entries ──") {
		t.Fatalf("unfiltered title = %q", lines[0])
	}
}

func TestEntriesFilterTitleFits(t *testing.T) {
	q := "a filter far too long to fit in the border of a narrow panel"
	lines := renderFiltered(t, nil, ListFilter{Query: q}, 40, 6)
	if !strings.Contains(lines[0], "…") || !strings.Contains(lines[0], "(0)") || !strings.HasSuffix(lines[0], "─╮") {
		t.Fatalf("title = %q, want the query cut and the count kept", lines[0])
	}
}

func TestEntriesFilterInputLine(t *testing.T) {
	lines := renderFiltered(t, viewEntries(), ListFilter{Query: "", Input: "/ stand"}, 80, 6)
	if got := strings.TrimSpace(strings.Trim(lines[4], "│")); got != "/ stand" {
		t.Fatalf("last inner line = %q, want the filter input", got)
	}
	// Three lines are left for rows: the header and the first two entries.
	if !strings.Contains(lines[3], "Standup") || strings.Contains(strings.Join(lines, "\n"), "Late deploy") {
		t.Fatalf("rows above the input:\n%s", strings.Join(lines, "\n"))
	}
}

func TestEntriesFilterNoMatches(t *testing.T) {
	lines := renderFiltered(t, nil, ListFilter{Query: "xyz"}, 80, 6)
	view := strings.Join(lines, "\n")
	if !strings.Contains(view, `no entries match "xyz"`) || strings.Contains(view, "press c") {
		t.Fatalf("empty filtered list:\n%s", view)
	}
	if !strings.Contains(lines[0], "Entries · /xyz (0)") {
		t.Fatalf("title = %q", lines[0])
	}
}

func TestEntriesJumps(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	rows := testRows(now) // H0 E1 E2 H3 E4 H5 E6

	steps := []struct {
		name string
		from int
		move func(*Entries)
		want int
	}{
		{"top", 6, func(p *Entries) { p.Top(rows) }, 1},
		{"bottom", 1, func(p *Entries) { p.Bottom(rows) }, 6},
		{"next day from the day's first", 1, func(p *Entries) { p.Day(rows, 1) }, 4},
		{"next day from inside a day", 2, func(p *Entries) { p.Day(rows, 1) }, 4},
		{"next day at the last day", 6, func(p *Entries) { p.Day(rows, 1) }, 6},
		{"day start from inside a day", 2, func(p *Entries) { p.Day(rows, -1) }, 1},
		{"previous day from a day's start", 4, func(p *Entries) { p.Day(rows, -1) }, 1},
		{"previous day from the oldest day", 6, func(p *Entries) { p.Day(rows, -1) }, 4},
		{"previous day at the first day", 1, func(p *Entries) { p.Day(rows, -1) }, 1},
		{"half page down", 2, func(p *Entries) { p.Page(rows, 4, 1) }, 4},
		{"half page down onto a header snaps on", 1, func(p *Entries) { p.Page(rows, 4, 1) }, 4},
		{"half page down past the end", 6, func(p *Entries) { p.Page(rows, 4, 1) }, 6},
		{"half page up", 6, func(p *Entries) { p.Page(rows, 4, -1) }, 4},
		{"half page up onto the top header snaps back", 2, func(p *Entries) { p.Page(rows, 4, -1) }, 1},
	}
	for _, s := range steps {
		p := Entries{Cursor: s.from}
		s.move(&p)
		if p.Cursor != s.want {
			t.Errorf("%s: cursor %d -> %d, want %d", s.name, s.from, p.Cursor, s.want)
		}
	}

	var empty Entries
	empty.Top(nil)
	empty.Bottom(nil)
	empty.Day(nil, 1)
	empty.Page(nil, 4, 1)
	if empty.Cursor != 0 {
		t.Fatalf("moves on an empty list left cursor at %d", empty.Cursor)
	}
}

// longRows is one day of n entries, "entry 01" newest: row i (i ≥ 1) is
// "entry i".
func longRows(now time.Time, n int) []Row {
	var entries []toggl.TimeEntry
	for i := 1; i <= n; i++ {
		e := fin(int64(i), now.Add(-time.Duration(i)*10*time.Minute), 5*time.Minute)
		e.Description = fmt.Sprintf("entry %02d", i)
		entries = append(entries, e)
	}
	return BuildRows(entries, now, nil)
}

// topRow renders the panel and returns its first content line.
func topRow(p *Entries, rows []Row, height int) string {
	view := ansi.Strip(p.View(rows, nil, viewNow, 60, height, false, true, ListFilter{}))
	return strings.Split(view, "\n")[1]
}

func TestEntriesScrollKeepsView(t *testing.T) {
	rows := longRows(viewNow.Add(10*time.Hour), 30)
	const height = 12 // 10 rows
	var p Entries
	for i := 0; i < 15; i++ {
		p.Move(rows, 1)
		topRow(&p, rows, height)
	}
	before := topRow(&p, rows, height)
	if !strings.Contains(before, "entry 06") {
		t.Fatalf("after scrolling to entry 15 the top row is %q, want entry 06", before)
	}
	p.Move(rows, -1)
	if after := topRow(&p, rows, height); after != before {
		t.Fatalf("moving up inside the view scrolled it: top row %q, was %q", after, before)
	}

	// A half page moves the view with the cursor.
	p.Page(rows, ListRows(height, false), 1)
	if got := topRow(&p, rows, height); !strings.Contains(got, "entry 11") {
		t.Fatalf("after a half page down the top row is %q, want entry 11", got)
	}
}

func TestEntriesRowAt(t *testing.T) {
	rows := longRows(viewNow.Add(10*time.Hour), 30)
	const height = 12
	visible := ListRows(height, false)
	var p Entries
	for i := 0; i < 15; i++ {
		p.Move(rows, 1)
	}
	p.Scroll(len(rows), visible) // what each frame does

	lines := strings.Split(ansi.Strip(p.View(rows, nil, viewNow, 60, height, false, true, ListFilter{})), "\n")
	for y := 1; y <= visible; y++ {
		i, ok := p.RowAt(rows, y, visible)
		want := fmt.Sprintf("entry %02d", i)
		if !ok || !strings.Contains(lines[y], want) {
			t.Fatalf("RowAt(%d) = %d, %v; line drawn there is %q", y, i, ok, lines[y])
		}
	}
	for _, y := range []int{0, visible + 1, height, -1} {
		if i, ok := p.RowAt(rows, y, visible); ok {
			t.Errorf("RowAt(%d) = %d, want no row (border or outside)", y, i)
		}
	}

	// The filter line takes the last row: it is no list row.
	fv := ListRows(height, true)
	if _, ok := p.RowAt(rows, fv+1, fv); ok {
		t.Error("RowAt on the filter line returned a row")
	}

	// Below a short list's last row there is nothing to hit.
	short := testRows(viewNow)
	var q Entries
	if _, ok := q.RowAt(short, len(short)+1, visible); ok {
		t.Error("RowAt below the last row returned a row")
	}
}

func tagged(e toggl.TimeEntry, tags ...string) toggl.TimeEntry {
	e.Tags = tags
	return e
}

// Tags follow the description inside its column, so no column moves.
func TestRowShowsTags(t *testing.T) {
	entries := viewEntries()
	entries[1] = tagged(entries[1], "meeting")
	lines := renderList(t, entries, 100)
	standup, deploy := lineWith(t, lines, "Standup"), lineWith(t, lines, "Late deploy")
	if !strings.Contains(standup, "Standup #meeting") {
		t.Fatalf("row = %q, want Standup #meeting", standup)
	}
	if col(standup, "Internal") != col(deploy, "ACME") {
		t.Fatalf("tags moved the project column:\n%s\n%s", standup, deploy)
	}
}

func TestRowTagsGiveWayToDescription(t *testing.T) {
	// At 40 columns the description column is minDescW (22) wide.
	entries := []toggl.TimeEntry{
		tagged(toggl.TimeEntry{ID: 1, Description: "Fix tests", Start: at(14, 9, 0), Stop: at(14, 10, 0), Duration: 3600}, "bug", "deep-work"),
		tagged(toggl.TimeEntry{ID: 2, Description: "A description that fills the column", Start: at(14, 8, 0), Stop: at(14, 9, 0), Duration: 3600}, "bug"),
	}
	lines := renderList(t, entries, 40)
	if line := lineWith(t, lines, "Fix tests"); !strings.Contains(line, "Fix tests #bug +1") {
		t.Fatalf("row = %q, want Fix tests #bug +1", line)
	}
	if line := lineWith(t, lines, "A description"); strings.Contains(line, "#") {
		t.Fatalf("row = %q, want the description and no tags", line)
	}
}
