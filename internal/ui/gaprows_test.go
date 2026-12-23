package ui

// Gap rows in the list, on the fixtures: the running ID1 from 11:50 and
// Standup (ID2) 10:00–10:15 leave a 1h 35m gap row between them, row 2.

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
)

func (d *driver) wantGapSelected() {
	d.t.Helper()
	if row, ok := d.m.entriesPanel.Selected(d.m.rows()); !ok || row.Kind != panels.RowGap {
		d.t.Fatalf("cursor %d is not on a gap row", d.m.entriesPanel.Cursor)
	}
}

func (d *driver) gapRowShown() bool {
	return strings.Contains(ansi.Strip(d.m.View()), "┄ 1h 35m untracked")
}

var (
	fixtureGapStart = fixedNow.Add(-105 * time.Minute) // Standup's stop, 10:15
	fixtureGapStop  = fixedNow.Add(-10 * time.Minute)  // the timer's start, 11:50
)

func TestGapRowBetweenTodaysEntries(t *testing.T) {
	d := newDriver(t)
	line := ""
	for _, l := range strings.Split(ansi.Strip(d.m.View()), "\n") {
		if strings.Contains(l, "untracked") {
			line = l
		}
	}
	if !strings.Contains(line, "┄ 1h 35m untracked") || !strings.Contains(line, "10:15–11:50") {
		t.Fatalf("gap row = %q, want ┄ 1h 35m untracked and 10:15–11:50", line)
	}
	// The day total is still the entries': 10m running + 15m Standup.
	if !strings.Contains(d.screenLine(listTop), "25m") {
		t.Fatalf("Today header = %q, want its total 25m", d.screenLine(listTop))
	}
	d.key("j")
	d.wantGapSelected()
}

func TestGapRowsHiddenUnderFilter(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	if !d.gapRowShown() {
		t.Fatal("an empty filter line hid the gap row")
	}
	d.typeText("a")
	if d.gapRowShown() {
		t.Fatal("gap row shown while a filter is typed")
	}
	d.key("enter")
	if d.gapRowShown() {
		t.Fatal("gap row shown under an applied filter")
	}
	d.key("esc")
	if !d.gapRowShown() {
		t.Fatal("gap row didn't come back when the filter was cleared")
	}
}

func TestEnterOnGapRowLogsIt(t *testing.T) {
	d := newDriver(t)
	d.keys("j", "enter")
	d.dialogContains("Log entry")
	d.dialogContains("Tue 14 Jul 10:15")
	d.dialogContains("Tue 14 Jul 11:50")
	d.keys("Filled", "enter")
	e := loggedEntry(t, d, "Filled")
	if !e.Start.Equal(fixtureGapStart) || !e.Stop.Equal(fixtureGapStop) {
		t.Fatalf("logged %s–%s, want 10:15–11:50", e.Start.Format("15:04:05"), e.Stop.Format("15:04:05"))
	}
	if strings.Contains(ansi.Strip(d.m.View()), "untracked") {
		t.Fatalf("the filled gap still shows:\n%s", ansi.Strip(d.m.View()))
	}
}

// The gap row's span is exact to the second, as o's is.
func TestEnterOnGapRowKeepsSeconds(t *testing.T) {
	d := newDriver(t)
	for i := range d.m.entries {
		if d.m.entries[i].ID == 2 {
			d.m.entries[i].Stop = d.m.entries[i].Stop.Add(17 * time.Second)
		}
	}
	d.keys("j", "enter", "Filled", "enter")
	if e := loggedEntry(t, d, "Filled"); !e.Start.Equal(fixtureGapStart.Add(17 * time.Second)) {
		t.Fatalf("logged from %s, want 10:15:17", e.Start.Format("15:04:05"))
	}
}

func TestGapKeysOnGapRow(t *testing.T) {
	for _, k := range []string{"o", "O"} {
		d := newDriver(t)
		d.keys("j", k)
		d.dialogContains("Tue 14 Jul 10:15")
		d.dialogContains("Tue 14 Jul 11:50")
		d.dialogContains("01:35")
	}
}

func TestEditDeleteOnGapRow(t *testing.T) {
	d := newDriver(t)
	d.keys("j", "e")
	if d.m.dialog != nil {
		t.Fatal("e on a gap row opened a dialog")
	}
	if d.m.status != "untracked gap · enter logs it" {
		t.Fatalf("status = %q, want the gap hint", d.m.status)
	}
	d.m.status = ""
	d.key("d")
	if d.m.pending != nil || len(d.m.entries) != 3 {
		t.Fatalf("d on a gap row deleted something: pending %v, %d entries", d.m.pending, len(d.m.entries))
	}
	if d.m.status != "untracked gap · enter logs it" {
		t.Fatalf("status = %q, want the gap hint", d.m.status)
	}
}

func TestClickSelectsGapRow(t *testing.T) {
	d := newDriver(t)
	d.key("tab")
	d.click(10, listTop+2)
	d.wantGapSelected()
	if d.m.focus != focusEntries {
		t.Fatal("clicking a gap row didn't focus the Entries panel")
	}
}

func TestGapRowHelpLine(t *testing.T) {
	d := newDriver(t)
	d.key("j")
	line := ansi.Strip(d.m.helpLine(200))
	if !strings.HasPrefix(line, "enter log gap") {
		t.Fatalf("help line = %q, want it to start with enter log gap", line)
	}
	for _, absent := range []string{"e edit", "d delete", "o/O"} {
		if strings.Contains(line, absent) {
			t.Fatalf("help line = %q, want no %q on a gap row", line, absent)
		}
	}
}

// Yesterday gets a second entry, 14:00–15:00, so a gap row sits under the
// Yesterday header; with the cursor on it the Summary panel shows yesterday.
func TestSummaryFollowsGapRow(t *testing.T) {
	d := newDriver(t)
	y := fixedNow.AddDate(0, 0, -1)
	d.feed(dataLoadedMsg{entries: append(fixtureEntries()[:2], toggl.TimeEntry{ID: 4, WorkspaceID: 1, Description: "Later yesterday",
		Start: y.Add(2 * time.Hour), Stop: y.Add(3 * time.Hour), Duration: 3600}, fixtureEntries()[2])})
	d.resize(140, 30)
	d.keys("]", "j")
	d.wantGapSelected()
	right := strings.Join(columnsOf(d.m.View(), 140-panels.SummaryWidth), "\n")
	if !strings.Contains(right, "Yesterday · Mon, Jul 13") {
		t.Fatalf("summary on yesterday's gap row:\n%s", right)
	}
}
