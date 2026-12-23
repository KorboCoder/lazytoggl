package panels

import (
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
	return BuildRows(entries, now)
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

func TestClampSnapsToSelectable(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	rows := testRows(now)
	var p Entries

	p.Cursor = 99
	p.Clamp(rows)
	if p.Cursor != 6 {
		t.Fatalf("clamp beyond end: cursor = %d, want 6", p.Cursor)
	}

	p.Cursor = 3 // "Yesterday" header
	p.Clamp(rows)
	if rows[p.Cursor].Kind == RowHeader {
		t.Fatalf("clamp left cursor on a header (index %d)", p.Cursor)
	}

	p.Cursor = 3
	p.Clamp(BuildRows(nil, now)) // list shrank to nothing
	if p.Cursor != 0 {
		t.Fatalf("clamp on shrink: cursor = %d, want 0", p.Cursor)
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
	view := p.View(BuildRows(entries, viewNow), viewProjects, viewNow, width, 20, false, true, ListFilter{})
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
	view := p.View(BuildRows(entries, viewNow), viewProjects, viewNow, width, height, false, true, f)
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
