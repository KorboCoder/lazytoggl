package ui

// The selection stays on its entry when the list's rows change under it
// (deletes, undo, refreshes, starts), and a change never lands it on a gap row.

import (
	"testing"
	"time"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// The delete landing opens a gap row above the selection, which must not
// pull the cursor onto it.
func TestDeleteLandingKeepsSelection(t *testing.T) {
	d := newDriver(t)
	d.feed(dataLoadedMsg{entries: threeToday()})
	selectEntry(d, 3)
	d.key("d") // B pending
	wantSelected(t, d, 4)
	tickAt(d, 5) // B's delete lands: a gap row 10:00–11:00 opens above C
	if got := untrackedRows(d); len(got) != 1 {
		t.Fatalf("gap rows = %q, want the landed slot", got)
	}
	wantSelected(t, d, 4)
}

// d twice deletes two entries in a row: the next one below, then, at the end
// of the list, the one above.
func TestDeleteTwiceDeletesConsecutiveEntries(t *testing.T) {
	d := newDriver(t)
	d.feed(dataLoadedMsg{entries: threeToday()})
	selectEntry(d, 3)
	d.keys("d", "d") // B sent and landed, C pending
	if d.m.pending == nil || d.m.pending.entry.ID != 4 {
		t.Fatalf("pending = %+v, want C (ID4)", d.m.pending)
	}
	if n := d.mock.Calls("Delete"); n != 1 {
		t.Fatalf("Delete calls = %d, want 1 (B)", n)
	}
	wantSelected(t, d, 2)
}

// Deleting the running entry from the Timer panel leaves the list's
// selection where it was.
func TestTimerDeleteKeepsListSelection(t *testing.T) {
	d := newDriver(t)
	selectEntry(d, 2)
	d.keys("tab", "d")
	wantSelected(t, d, 2)
}

func TestRefreshKeepsSelection(t *testing.T) {
	d := newDriver(t)
	selectEntry(d, 2)
	newer := toggl.TimeEntry{ID: 4, WorkspaceID: 1, Description: "Logged elsewhere",
		Start: fixedNow.Add(-time.Hour), Stop: fixedNow.Add(-30 * time.Minute), Duration: 1800}
	f := fixtureEntries()
	d.feed(dataLoadedMsg{entries: []toggl.TimeEntry{f[0], newer, f[1], f[2]}})
	wantSelected(t, d, 2)
}

func TestStartKeepsSelection(t *testing.T) {
	d := newDriver(t)
	selectEntry(d, 2)
	d.feed(entryStartedMsg{entry: toggl.TimeEntry{ID: 50, WorkspaceID: 1, Description: "New",
		Start: fixedNow, Duration: -1}})
	wantSelected(t, d, 2)
}

// A refresh while a gap row is selected keeps that gap selected.
func TestRefreshKeepsGapSelected(t *testing.T) {
	d := newDriver(t)
	d.key("j")
	d.wantGapSelected()
	d.feed(dataLoadedMsg{entries: fixtureEntries()})
	d.wantGapSelected()
}

// A failed delete comes back without moving the cursor off the entry the
// user moved on to.
func TestFailedDeleteKeepsSelection(t *testing.T) {
	mock := toggl.NewMock()
	d := newDriverWith(t, failingDeleteService{mock}, mock)
	selectEntry(d, 2)
	d.key("d") // Standup pending
	mm, cmd := d.m.Update(tickMsg(fixedNow.Add(5 * time.Second)))
	d.m = mm.(Model)
	selectEntry(d, 3)
	runSkippingTicks(d, cmd) // the delete fails: Standup comes back above
	if _, ok := d.entryByID(2); !ok {
		t.Fatal("the failed delete didn't bring Standup back")
	}
	wantSelected(t, d, 3)
}
