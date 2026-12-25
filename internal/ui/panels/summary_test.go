package panels

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// sumNow is Wed 23 Dec 2026, noon: the fetch window starts Tue 15 Dec at noon.
var sumNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.Local)

func dec(day, h, m int) time.Time { return time.Date(2026, 12, day, h, m, 0, 0, time.Local) }

func pfin(id, project int64, start time.Time, dur time.Duration) toggl.TimeEntry {
	e := fin(id, start, dur)
	e.ProjectID = project
	return e
}

var sumProjects = map[int64]toggl.Project{
	101: {ID: 101, Name: "ACME", Color: "#e36a00", Active: true},
	102: {ID: 102, Name: "Internal", Color: "#2da608", Active: true},
	103: {ID: 103, Name: "Beta", Color: "#0b83d9", Active: true},
}

type projTime struct {
	name  string
	total time.Duration
}

func projTimes(d DayTotal) []projTime {
	var out []projTime
	for _, p := range d.Projects {
		out = append(out, projTime{p.Name, p.Total})
	}
	return out
}

func TestSummarizeGroupsAndSorts(t *testing.T) {
	entries := []toggl.TimeEntry{
		pfin(1, 101, dec(23, 10, 0), time.Hour),
		pfin(2, 0, dec(23, 9, 0), 30*time.Minute),
		pfin(3, 102, dec(23, 8, 0), 45*time.Minute),
		pfin(4, 101, dec(23, 7, 0), 50*time.Minute),
		pfin(5, 103, dec(22, 9, 0), 20*time.Minute),
		pfin(6, 102, dec(22, 10, 0), 20*time.Minute),
	}
	s := Summarize(entries, sumProjects, dec(23, 10, 0), sumNow)

	day := s.Day()
	if !day.Date.Equal(dec(23, 0, 0)) {
		t.Fatalf("day = %s, want Dec 23", day.Date)
	}
	want := []projTime{{"ACME", 110 * time.Minute}, {"Internal", 45 * time.Minute}, {"—", 30 * time.Minute}}
	if got := projTimes(day); !equalProjTimes(got, want) {
		t.Fatalf("projects = %v, want %v", got, want)
	}
	if day.Total != 185*time.Minute {
		t.Fatalf("day total = %s, want 3h05m", day.Total)
	}
	// Equal totals sort by name so rows don't flicker.
	tue := s.Week[1]
	if got := projTimes(tue); !equalProjTimes(got, []projTime{{"Beta", 20 * time.Minute}, {"Internal", 20 * time.Minute}}) {
		t.Fatalf("Tuesday = %v, want Beta then Internal", got)
	}
	if s.Total() != 225*time.Minute {
		t.Fatalf("week total = %s, want 3h45m", s.Total())
	}
}

func equalProjTimes(a, b []projTime) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSummarizeRunningEntry(t *testing.T) {
	entries := []toggl.TimeEntry{
		{ID: 1, ProjectID: 101, Start: sumNow.Add(-10 * time.Minute), Duration: -1},
		pfin(2, 101, dec(23, 9, 0), time.Hour),
	}
	s := Summarize(entries, sumProjects, sumNow, sumNow.Add(time.Second))
	p := s.Day().Projects[0]
	if p.Total != 70*time.Minute+time.Second || !p.Running {
		t.Fatalf("ACME = %s running=%v, want 1h10m1s running", p.Total, p.Running)
	}
	if s.Day().Total != 70*time.Minute+time.Second {
		t.Fatalf("day total = %s, want 1h10m1s", s.Day().Total)
	}
}

func TestSummarizeOvernightCountsToStartDay(t *testing.T) {
	entries := []toggl.TimeEntry{pfin(1, 101, dec(22, 23, 30), 75*time.Minute)}
	s := Summarize(entries, sumProjects, dec(22, 23, 30), sumNow)
	if s.Day().Total != 75*time.Minute {
		t.Fatalf("Tuesday = %s, want 1h15m", s.Day().Total)
	}
	if s.Week[2].Total != 0 {
		t.Fatalf("Wednesday = %s, want 0", s.Week[2].Total)
	}
}

func TestSummarizeWeekBounds(t *testing.T) {
	entries := []toggl.TimeEntry{
		pfin(1, 101, dec(21, 0, 5), time.Hour),  // Monday, first minutes
		pfin(2, 101, dec(20, 23, 0), time.Hour), // the Sunday before
	}
	s := Summarize(entries, sumProjects, dec(21, 0, 5), sumNow)
	if !s.Week[0].Date.Equal(dec(21, 0, 0)) || !s.Week[6].Date.Equal(dec(27, 0, 0)) {
		t.Fatalf("week = %s..%s, want Dec 21..27", s.Week[0].Date, s.Week[6].Date)
	}
	if s.Selected != 0 || s.Total() != time.Hour {
		t.Fatalf("selected = %d total = %s, want 0 and 1h", s.Selected, s.Total())
	}

	s = Summarize(entries, sumProjects, dec(20, 23, 0), sumNow)
	if !s.Week[0].Date.Equal(dec(14, 0, 0)) || s.Selected != 6 || s.Total() != time.Hour {
		t.Fatalf("Sunday's week starts %s, selected %d, total %s; want Dec 14, 6, 1h",
			s.Week[0].Date, s.Selected, s.Total())
	}
}

func TestSummarizeDayStates(t *testing.T) {
	this := Summarize(nil, nil, sumNow, sumNow)
	want := []DayState{DayLoaded, DayLoaded, DayLoaded, DayFuture, DayFuture, DayFuture, DayFuture}
	for i, w := range want {
		if this.Week[i].State != w {
			t.Fatalf("this week[%d] = %v, want %v", i, this.Week[i].State, w)
		}
	}
	if this.Partial() {
		t.Fatal("this week is fully loaded")
	}

	last := Summarize(nil, nil, dec(17, 9, 0), sumNow)
	want = []DayState{DayNotLoaded, DayPartial, DayLoaded, DayLoaded, DayLoaded, DayLoaded, DayLoaded}
	for i, w := range want {
		if last.Week[i].State != w {
			t.Fatalf("last week[%d] = %v, want %v", i, last.Week[i].State, w)
		}
	}
	if !last.Partial() {
		t.Fatal("last week is partly outside the window")
	}
}

// renderSummary renders the panel and returns its inner lines, ANSI stripped,
// after checking every line is exactly SummaryWidth cells.
func renderSummary(t *testing.T, s Summary, height int, loading bool) []string {
	t.Helper()
	out := SummaryView(s, sumNow, SummaryWidth, height, loading)
	lines := strings.Split(out, "\n")
	if len(lines) != height {
		t.Fatalf("panel is %d lines, want %d", len(lines), height)
	}
	var inner []string
	for i, l := range lines {
		if w := lipgloss.Width(l); w != SummaryWidth {
			t.Fatalf("line %d is %d cells, want %d: %q", i, w, SummaryWidth, ansi.Strip(l))
		}
		if i > 0 && i < len(lines)-1 {
			inner = append(inner, strings.TrimSuffix(strings.TrimPrefix(ansi.Strip(l), "│ "), " │"))
		}
	}
	return inner
}

func sumEntries() []toggl.TimeEntry {
	return []toggl.TimeEntry{
		{ID: 1, ProjectID: 101, Start: sumNow.Add(-50 * time.Minute), Duration: -1},
		pfin(2, 101, dec(23, 9, 0), time.Hour),
		pfin(3, 102, dec(23, 8, 0), 45*time.Minute),
		pfin(4, 0, dec(23, 7, 0), 30*time.Minute),
		pfin(5, 102, dec(21, 9, 0), 6*time.Hour+10*time.Minute),
	}
}

func TestSummaryViewDay(t *testing.T) {
	lines := renderSummary(t, Summarize(sumEntries(), sumProjects, sumNow, sumNow), 24, false)
	if got := lines[0]; !strings.HasPrefix(got, "Today · Wed, Dec 23") || !strings.HasSuffix(got, "3h 05m") {
		t.Fatalf("header = %q", got)
	}
	for i, want := range []struct{ name, time string }{{"ACME", "1h 50m"}, {"Internal", "45m"}, {"—", "30m"}} {
		l := lines[1+i]
		if !strings.HasPrefix(l, want.name) || !strings.HasSuffix(l, want.time) || !strings.Contains(l, "█") {
			t.Fatalf("row %d = %q, want %s … %s with a bar", i, l, want.name, want.time)
		}
	}
	// The largest project's bar fills its column; the others are shorter.
	if a, i := strings.Count(lines[1], "█"), strings.Count(lines[2], "█"); a != 11 || i >= a {
		t.Fatalf("bars: ACME %d cells, Internal %d; want 11 and fewer", a, i)
	}
	if strings.TrimSpace(lines[4]) != "" {
		t.Fatalf("line after the projects = %q, want blank", lines[4])
	}
}

func TestSummaryViewRunningStyle(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.ANSI256)
	out := SummaryView(Summarize(sumEntries(), sumProjects, sumNow, sumNow), sumNow, SummaryWidth, 24, false)
	if !strings.Contains(out, theme.RunningStyle.Render("1h 50m")) {
		t.Fatal("the running project's time is not in the running style")
	}
}

func TestSummaryViewWeek(t *testing.T) {
	lines := renderSummary(t, Summarize(sumEntries(), sumProjects, dec(21, 9, 0), sumNow), 24, false)
	at := indexWith(t, lines, "This week")
	if got := lines[at]; !strings.HasPrefix(got, "This week · Dec 21–27") || !strings.HasSuffix(got, "9h 15m") {
		t.Fatalf("week header = %q", got)
	}
	rows := lines[at+1 : at+8]
	wantRows := []struct{ prefix, suffix string }{
		{"▸ Mon 21", "6h 10m"},
		{"  Tue 22", "0m"},
		{"  Today", "3h 05m"},
		{"  Thu 24", "Thu 24"},
		{"  Fri 25", "Fri 25"},
		{"  Sat 26", "Sat 26"},
		{"  Sun 27", "Sun 27"},
	}
	for i, w := range wantRows {
		got := strings.TrimRight(rows[i], " ")
		if !strings.HasPrefix(got, w.prefix) || !strings.HasSuffix(got, w.suffix) {
			t.Fatalf("week row %d = %q, want %q … %q", i, got, w.prefix, w.suffix)
		}
	}
	if strings.Count(rows[0], "█") != 15 {
		t.Fatalf("the week's largest day should fill the bar: %q", rows[0])
	}
	if strings.Contains(strings.Join(lines, "\n"), "partial") {
		t.Fatal("a fully loaded week says partial")
	}
}

func TestSummaryViewPartialWeek(t *testing.T) {
	entries := []toggl.TimeEntry{
		pfin(1, 101, dec(17, 9, 0), 2*time.Hour),
		pfin(2, 101, dec(15, 14, 0), time.Hour), // after the window opens at noon
	}
	lines := renderSummary(t, Summarize(entries, sumProjects, dec(17, 9, 0), sumNow), 24, false)
	at := indexWith(t, lines, "Last week")
	if got := lines[at]; !strings.HasPrefix(got, "Last week · Dec 14–20") || !strings.HasSuffix(got, "3h 00m") {
		t.Fatalf("week header = %q", got)
	}
	for i, prefix := range []string{"  Mon 14", "  Tue 15"} {
		got := strings.TrimRight(lines[at+1+i], " ")
		if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, "·") || strings.Contains(got, "█") {
			t.Fatalf("%s row = %q, want a muted dot and no bar", prefix, got)
		}
	}
	if got := lines[at+4]; !strings.HasPrefix(got, "▸ Thu 17") || !strings.HasSuffix(got, "2h 00m") {
		t.Fatalf("Thursday row = %q", got)
	}
	if got := lines[at+8]; !strings.Contains(got, "not loaded") || !strings.Contains(got, "partial") {
		t.Fatalf("footnote = %q, want it to say the total is partial", got)
	}

	// The window opens mid-Tuesday, so Tuesday's own header says partial.
	lines = renderSummary(t, Summarize(entries, sumProjects, dec(15, 14, 0), sumNow), 24, false)
	if got := lines[0]; !strings.HasPrefix(got, "Tue, Dec 15 · partial") || !strings.HasSuffix(got, "1h 00m") {
		t.Fatalf("partial day header = %q", got)
	}
}

func TestSummaryViewEmpty(t *testing.T) {
	lines := renderSummary(t, Summarize(nil, sumProjects, sumNow, sumNow), 24, false)
	if !strings.HasPrefix(lines[0], "Today · Wed, Dec 23") || strings.TrimSpace(lines[1]) != "nothing tracked" {
		t.Fatalf("empty day = %q / %q", lines[0], lines[1])
	}
	lines = renderSummary(t, Summarize(nil, sumProjects, sumNow, sumNow), 24, true)
	if strings.TrimSpace(lines[0]) != "loading…" || strings.TrimSpace(strings.Join(lines[1:], "")) != "" {
		t.Fatalf("loading = %q", lines)
	}
}

func TestSummaryViewWidths(t *testing.T) {
	projects := map[int64]toggl.Project{
		101: {ID: 101, Name: "A very long project name indeed", Color: "#e36a00"},
		102: {ID: 102, Name: "日本語のプロジェクト名", Color: "#2da608"},
	}
	entries := []toggl.TimeEntry{
		pfin(1, 101, dec(23, 9, 0), 10*time.Hour+5*time.Minute),
		pfin(2, 102, dec(23, 8, 0), 5*time.Minute),
	}
	lines := renderSummary(t, Summarize(entries, projects, sumNow, sumNow), 24, false)
	for i, want := range []string{"A very long…", "日本語のプ…"} {
		if !strings.HasPrefix(lines[1+i], want) {
			t.Fatalf("row %d = %q, want it to start %q", i, lines[1+i], want)
		}
	}
	inner := theme.PanelInnerWidth(SummaryWidth)
	for i, l := range lines[:3] {
		if w := lipgloss.Width(strings.TrimRight(l, " ")); w != inner {
			t.Fatalf("line %d ends at %d, want %d: %q", i, w, inner, l)
		}
	}
}

// A timer running for 101 hours counts toward its start day, so its totals
// are wider than "10h 05m": the time column widens and every line still fits.
func TestSummaryViewLongTotals(t *testing.T) {
	entries := []toggl.TimeEntry{
		{ID: 1, ProjectID: 101, Start: sumNow.Add(-101 * time.Hour), Duration: -1}, // Dec 19, 07:00
		pfin(2, 102, dec(19, 8, 0), 45*time.Minute),
	}
	lines := renderSummary(t, Summarize(entries, sumProjects, sumNow.Add(-101*time.Hour), sumNow), 24, false)
	inner := theme.PanelInnerWidth(SummaryWidth)
	for _, want := range []string{"ACME", "Internal", "Sat 19"} {
		if l := lines[indexWith(t, lines, want)]; lipgloss.Width(strings.TrimRight(l, " ")) != inner {
			t.Fatalf("the %s row ends at %d, want %d:\n%s", want, lipgloss.Width(strings.TrimRight(l, " ")), inner, strings.Join(lines, "\n"))
		}
	}
}

func TestSummaryViewFoldsProjects(t *testing.T) {
	projects := map[int64]toggl.Project{}
	var entries []toggl.TimeEntry
	for i := int64(1); i <= 6; i++ {
		projects[i] = toggl.Project{ID: i, Name: string(rune('A' + i - 1)), Color: "#e36a00"}
		entries = append(entries, pfin(i, i, dec(23, int(i), 0), time.Duration(70-i)*time.Minute))
	}
	// 16 lines leave 14 inside: the week takes 9 with its blank line, the
	// header 1, so 4 rows for projects: A to C, then the other three folded.
	lines := renderSummary(t, Summarize(entries, projects, sumNow, sumNow), 16, false)
	for i, name := range []string{"A ", "B ", "C "} {
		if !strings.HasPrefix(lines[1+i], name) {
			t.Fatalf("row %d = %q, want %s", 1+i, lines[1+i], name)
		}
	}
	if got := lines[4]; !strings.HasPrefix(got, "+3 more") || !strings.HasSuffix(got, "3h 15m") {
		t.Fatalf("fold row = %q, want +3 more … 3h 15m", got)
	}
	if !strings.HasPrefix(lines[6], "This week") {
		t.Fatalf("week header at %q", lines[6])
	}

	// Too short for the whole week: the day keeps three rows and the week's
	// last days are cut instead.
	lines = renderSummary(t, Summarize(entries, projects, sumNow, sumNow), 12, false)
	if !strings.HasPrefix(lines[2], "B ") || !strings.HasPrefix(lines[3], "+4 more") {
		t.Fatalf("short panel rows = %q, want A, B, +4 more", lines[1:4])
	}
	if !strings.HasPrefix(lines[5], "This week") {
		t.Fatalf("week header at %q", lines[5])
	}
}

func TestSummaryFitsKeepsListColumns(t *testing.T) {
	min := fullListWidth + SummaryWidth
	if !SummaryFits(min) || SummaryFits(min-1) {
		t.Fatalf("SummaryFits threshold is not %d", min)
	}
	if c := layoutColumns(theme.PanelInnerWidth(min-SummaryWidth), rangeW+dayMarkW, durW); c.proj == 0 || c.rng == 0 {
		t.Fatalf("beside the summary at %d columns the list drops a column: %+v", min, c)
	}
	if c := layoutColumns(theme.PanelInnerWidth(min-SummaryWidth-1), rangeW+dayMarkW, durW); c.rng != 0 {
		t.Fatalf("fullListWidth is not the narrowest full layout: %+v", c)
	}
}

func indexWith(t *testing.T, lines []string, s string) int {
	t.Helper()
	for i, l := range lines {
		if strings.Contains(l, s) {
			return i
		}
	}
	t.Fatalf("no line contains %q in %q", s, lines)
	return -1
}

func TestSummaryViewFiltered(t *testing.T) {
	s := Summarize(nil, sumProjects, sumNow, sumNow)
	s.Filtered = true
	out := ansi.Strip(SummaryView(s, sumNow, SummaryWidth, 24, false))
	if !strings.HasPrefix(out, "╭─ Summary · filtered ─") {
		t.Fatalf("title: %q", strings.SplitN(out, "\n", 2)[0])
	}
	if !strings.Contains(out, "no matches") || strings.Contains(out, "nothing tracked") {
		t.Fatalf("empty filtered day:\n%s", out)
	}
	s.Filtered = false
	if out := ansi.Strip(SummaryView(s, sumNow, SummaryWidth, 24, false)); !strings.HasPrefix(out, "╭─ Summary ──") {
		t.Fatalf("unfiltered title: %q", strings.SplitN(out, "\n", 2)[0])
	}
}
