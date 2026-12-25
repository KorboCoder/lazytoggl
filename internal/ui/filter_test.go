package ui

// Filtering the list with / (openspec change filter-entries, spec
// entries-list). Fixtures: ID1 running "Writing project plan" on ACME, ID2
// "Standup" (15m, no project) today, ID3 "Yesterday task" on Internal.

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
)

func TestFilterEntries(t *testing.T) {
	projects := map[int64]toggl.Project{101: {ID: 101, Name: "ACME"}}
	entries := []toggl.TimeEntry{
		{ID: 1, ProjectID: 101, Description: "Writing project plan"},
		{ID: 2, Description: "Standup"},
		{ID: 3, ProjectID: 101, Description: "Code review"},
	}
	cases := []struct {
		query string
		want  []int64
	}{
		{"", []int64{1, 2, 3}},
		{"   ", []int64{1, 2, 3}},
		{"STAND", []int64{2}},
		{"acme", []int64{1, 3}},
		{"acme plan", []int64{1}},      // one term per field
		{"  plan   acme ", []int64{1}}, // order and spacing don't matter
		{"standup acme", nil},          // every term must match
		{"xyz", nil},
	}
	for _, c := range cases {
		var got []int64
		for _, e := range filterEntries(entries, c.query, projects) {
			got = append(got, e.ID)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("filterEntries(%q) = %v, want %v", c.query, got, c.want)
		}
	}
}

// typeText types s one key at a time, as a user would.
func (d *driver) typeText(s string) {
	d.t.Helper()
	for _, r := range s {
		if r == ' ' {
			d.press(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
			continue
		}
		d.press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

// listedIDs is the entries the list shows, top to bottom.
func listedIDs(d *driver) []int64 {
	var ids []int64
	for _, r := range d.m.rows() {
		if r.Kind == panels.RowEntry {
			ids = append(ids, r.Entry.ID)
		}
	}
	return ids
}

func wantListed(t *testing.T, d *driver, want ...int64) {
	t.Helper()
	if got := listedIDs(d); !reflect.DeepEqual(got, want) {
		t.Fatalf("listed = %v, want %v", got, want)
	}
}

func selectedID(t *testing.T, d *driver) int64 {
	t.Helper()
	row, ok := d.m.entriesPanel.Selected(d.m.rows())
	if !ok || row.Kind != panels.RowEntry {
		t.Fatalf("no entry selected (cursor %d)", d.m.entriesPanel.Cursor)
	}
	return row.Entry.ID
}

// title is the Entries panel's top border, ANSI stripped.
func title(d *driver) string {
	for _, l := range strings.Split(ansi.Strip(d.m.View()), "\n") {
		if strings.Contains(l, "╭─ Entries") {
			return l
		}
	}
	return ""
}

func TestFilterTypingNarrowsLive(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("st")
	wantListed(t, d, 2, 3) // "Standup", "Yesterday task"
	d.typeText("and")
	wantListed(t, d, 2)
	rows := d.m.rows()
	if rows[0].Kind != panels.RowHeader || rows[0].Label != "Today" || rows[0].Total != 15*time.Minute {
		t.Fatalf("header = %+v, want Today totalling 15m", rows[0])
	}
	wantView(t, d, "/ stand")
	wantView(t, d, "15m")
	wantNoView(t, d, "Yesterday")
}

func TestFilterFromTimerPanelFocusesList(t *testing.T) {
	d := newDriver(t)
	d.key("tab")
	if d.m.focus != focusTimer {
		t.Fatal("tab didn't focus the timer panel")
	}
	d.key("/")
	if !d.m.filtering || d.m.focus != focusEntries {
		t.Fatalf("filtering = %v, focus = %d; want the filter open on the list", d.m.filtering, d.m.focus)
	}
}

func TestFilterSwallowsGlobalKeys(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("q c m ?jkoOedur")
	d.key("tab")
	if d.m.dialog != nil {
		t.Fatalf("a key opened a dialog: %T", d.m.dialog)
	}
	if run := d.m.runningEntry(); run == nil || run.ID != 1 {
		t.Fatal("space paused the timer")
	}
	if d.m.focus != focusEntries || d.m.pending != nil {
		t.Fatal("a typed key reached the list")
	}
	for _, m := range []string{"Stop", "Start", "Delete", "RecentEntries"} {
		if n := d.mock.Calls(m); n > 0 {
			t.Fatalf("%s called %d times", m, n)
		}
	}
	if got := d.m.filter.Value(); got != "q c m ?jkoOedur" {
		t.Fatalf("filter = %q, want every key typed", got)
	}
}

func TestFilterCtrlCQuits(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	_, cmd := d.m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c returned no command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c while filtering didn't quit")
	}
}

func TestFilterArrowsMoveSelection(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.keys("down", "down") // over the gap row, which shows while the filter is empty
	if id := selectedID(t, d); id != 2 {
		t.Fatalf("selected %d after down, want 2", id)
	}
	if !d.m.filtering || d.m.filter.Value() != "" {
		t.Fatal("down left the filter or typed into it")
	}
}

func TestFilterEnterKeepsAndActs(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.key("enter")
	if d.m.filtering {
		t.Fatal("enter left the filter line open")
	}
	wantListed(t, d, 2)
	if got := title(d); !strings.Contains(got, "Entries · /stand (1)") {
		t.Fatalf("title = %q", got)
	}
	d.key("e")
	d.dialogContains("Edit entry")
	d.dialogContains("Standup")
}

func TestFilterEnterEmptyCloses(t *testing.T) {
	d := newDriver(t)
	d.keys("/", "enter")
	if d.m.filtering {
		t.Fatal("enter on an empty filter left it open")
	}
	if got := title(d); strings.Contains(got, "·") {
		t.Fatalf("title = %q, want plain Entries", got)
	}
	wantListed(t, d, 1, 2, 3)
}

func TestFilterEscWhileTypingClears(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.key("esc")
	if d.m.filtering || d.m.filter.Value() != "" {
		t.Fatalf("esc: filtering = %v, filter = %q", d.m.filtering, d.m.filter.Value())
	}
	wantListed(t, d, 1, 2, 3)
	wantNoView(t, d, "/ stand")
}

func TestFilterSlashEditsCurrent(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.keys("enter", "/")
	if !d.m.filtering {
		t.Fatal("/ didn't reopen the filter")
	}
	d.key("backspace")
	if got := d.m.filter.Value(); got != "stan" {
		t.Fatalf("filter = %q, want the current one edited", got)
	}
}

func TestEscClearsAppliedFilter(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.keys("enter", "esc")
	wantListed(t, d, 1, 2, 3)
	if got := title(d); strings.Contains(got, "/stand") {
		t.Fatalf("title still shows the filter: %q", got)
	}
}

func TestEscDismissesNoticeBeforeFilter(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.key("enter")
	d.feed(errMsg{errors.New("boom")})
	d.key("esc")
	if d.m.notice != "" {
		t.Fatal("esc didn't dismiss the notice")
	}
	wantListed(t, d, 2)
	d.key("esc")
	wantListed(t, d, 1, 2, 3)
}

// While typing, as in the list, the popup is topmost: esc closes it first
// and leaves the filter line open and typed.
func TestEscWhileTypingDismissesNoticeFirst(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.feed(errMsg{errors.New("boom")})
	d.key("esc")
	wantNoView(t, d, "esc to dismiss")
	wantView(t, d, "/ stand")
	wantListed(t, d, 2)
	d.key("esc")
	wantNoView(t, d, "/ stand")
	wantListed(t, d, 1, 2, 3)
}

func TestFilterKeepsOrMovesSelection(t *testing.T) {
	d := newDriver(t)
	d.key("down") // ID2 "Standup"
	d.key("/")
	d.typeText("s") // Standup and Yesterday task match
	if id := selectedID(t, d); id != 2 {
		t.Fatalf("selected %d, want Standup kept", id)
	}

	d = newDriver(t) // cursor on the running ID1
	d.key("/")
	d.typeText("yesterday")
	if id := selectedID(t, d); id != 3 {
		t.Fatalf("selected %d, want the first match, 3", id)
	}
}

func TestFilterClearKeepsSelection(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.keys("enter", "esc")
	if id := selectedID(t, d); id != 2 {
		t.Fatalf("selected %d after clearing, want Standup still selected", id)
	}
}

func TestFilterActionsUseListedRows(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("yesterday")
	d.key("enter")

	d.key("enter")
	d.dialogContains("Resume entry")
	d.dialogContains("Yesterday task")
	d.key("esc")

	d.key("d")
	if d.m.pending == nil || d.m.pending.entry.ID != 3 {
		t.Fatalf("d deleted %+v, want Yesterday task", d.m.pending)
	}
	wantView(t, d, `no entries match "yesterday"`)
	d.key("u")
	wantListed(t, d, 3)
	if id := selectedID(t, d); id != 3 {
		t.Fatalf("selected %d after undo, want 3", id)
	}
}

func TestFilterHiddenLogReported(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.key("enter")
	d.key("m")
	d.key("Review")
	d.key("enter")
	if n := d.mock.Calls("Log"); n != 1 {
		t.Fatalf("Log calls = %d, want 1", n)
	}
	wantListed(t, d, 2)
	if id := selectedID(t, d); id != 2 {
		t.Fatalf("selected %d, want the listed Standup", id)
	}
	if d.m.status != "entry logged · hidden by the filter" {
		t.Fatalf("status = %q", d.m.status)
	}
}

func TestFilterHiddenStartReported(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.key("enter")
	d.keys("c", "Review", "enter")
	if run := d.m.runningEntry(); run == nil || run.Description != "Review" {
		t.Fatalf("running = %+v, want Review", run)
	}
	wantListed(t, d, 2)
	if d.m.status != "timer started · hidden by the filter" {
		t.Fatalf("status = %q", d.m.status)
	}
}

func TestFilterHiddenEditReported(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("stand")
	d.key("enter")
	d.feed(entryUpdatedMsg{entry: toggl.TimeEntry{ID: 2, WorkspaceID: 1, Description: "Sync",
		Start: fixedNow.Add(-2 * time.Hour), Stop: fixedNow.Add(-105 * time.Minute), Duration: 15 * 60}})
	wantListed(t, d)
	if d.m.status != "entry saved · hidden by the filter" {
		t.Fatalf("status = %q", d.m.status)
	}
	wantView(t, d, `no entries match "stand"`)

	d.key("esc")
	if id := selectedID(t, d); id == 0 {
		t.Fatal("no selection after clearing")
	}
}

// A hidden entry right after the selected one still bounds O's gap: Lunch
// starts at 13:20, 20 minutes after Yesterday task ends.
func TestFilterGapRespectsHiddenEntries(t *testing.T) {
	d := newDriver(t)
	y := fixedNow.AddDate(0, 0, -1) // ID3 runs 12:00-13:00 yesterday
	d.feed(dataLoadedMsg{entries: append(fixtureEntries(), toggl.TimeEntry{ID: 4, WorkspaceID: 1,
		Description: "Lunch", Start: y.Add(80 * time.Minute), Stop: y.Add(2 * time.Hour), Duration: 2400})})
	d.key("/")
	d.typeText("yesterday")
	d.keys("enter", "O")
	d.dialogContains("Log entry")
	d.dialogContains("Mon 13 Jul 13:00")
	d.dialogContains("Mon 13 Jul 13:20") // not the 30-minute fallback, 13:30
}

func TestFilterHelpLine(t *testing.T) {
	d := newDriver(t)
	d.resize(130, 30)
	wantView(t, d, "/ filter")
	d.key("/")
	wantView(t, d, "enter apply")
	wantView(t, d, "esc clear")
	wantNoView(t, d, "c new entry")
	d.typeText("stand")
	d.key("enter")
	wantView(t, d, "esc clear filter • / edit filter")
}

func TestSummaryFollowsFilter(t *testing.T) {
	d := newDriver(t)
	d.resize(140, 30)
	d.key("/")
	d.typeText("acme")
	d.key("enter")
	right := strings.Join(columnsOf(d.m.View(), 140-panels.SummaryWidth), "\n")
	if !strings.Contains(right, "Summary · filtered") || !strings.Contains(right, "ACME") {
		t.Fatalf("summary isn't filtered:\n%s", right)
	}
	if strings.Contains(right, "—") {
		t.Fatalf("summary still counts Standup (no project):\n%s", right)
	}
}

// A filter typed on a wide terminal still fits the line after the terminal
// narrows, before the next keystroke.
func TestFilterLineFitsAfterNarrowing(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("a very long filter query that will not fit the title")
	mm, _ := d.m.Update(tea.WindowSizeMsg{Width: 40, Height: 30})
	d.m = mm.(Model)
	for i, l := range strings.Split(view(d), "\n") {
		if w := ansi.StringWidth(l); w > 40 {
			t.Fatalf("line %d is %d cells on a 40-column terminal:\n%s", i, w, view(d))
		}
	}
	wantView(t, d, "the title")
}

func TestFilterMatchesTags(t *testing.T) {
	projects := map[int64]toggl.Project{101: {ID: 101, Name: "ACME"}}
	entries := []toggl.TimeEntry{
		{ID: 1, ProjectID: 101, Description: "Writing project plan", Tags: []string{"deep-work"}},
		{ID: 2, Description: "Standup", Tags: []string{"Meeting"}},
		{ID: 3, Description: "Fix #123 debugging", Tags: []string{"bug"}},
		{ID: 4, Description: "Untagged"},
	}
	cases := []struct {
		query string
		want  []int64
	}{
		{"meeting", []int64{2}},   // a plain word matches tags too
		{"deep acme", []int64{1}}, // a tag and a project
		{"bug", []int64{3}},       // the tag, and "debugging"
		{"#bug", []int64{3}},      // tags only
		{"#meet", []int64{2}},     // a tag holding the rest, ignoring case
		{"#ging", nil},            // not the description's "debugging"
		{"#123", []int64{3}},      // the literal text in the description
		{"#", []int64{1, 2, 3}},   // any tagged entry (and the literal #)
		{"#deep-work plan", []int64{1}},
	}
	for _, c := range cases {
		var got []int64
		for _, e := range filterEntries(entries, c.query, projects) {
			got = append(got, e.ID)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("filterEntries(%q) = %v, want %v", c.query, got, c.want)
		}
	}
}

func TestFilterByTagInTheList(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	d.typeText("#meet")
	view := ansi.Strip(d.m.View())
	if !strings.Contains(view, "Entries · /#meet (1)") || !strings.Contains(view, "Standup #meeting") {
		t.Fatalf("filter #meet should list only Standup:\n%s", view)
	}
}
