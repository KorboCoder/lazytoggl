package dialogs

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

var suggestNow = time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)

// entry is a finished entry starting hoursAgo hours before suggestNow.
func entry(desc string, projectID int64, hoursAgo int) toggl.TimeEntry {
	start := suggestNow.Add(-time.Duration(hoursAgo) * time.Hour)
	return toggl.TimeEntry{Description: desc, ProjectID: projectID, Start: start, Stop: start.Add(30 * time.Minute), Duration: 1800}
}

// rows is what the open dropdown shows, one plain-text line per row.
func rows(s descSuggest) []string {
	if !s.Open() {
		return nil
	}
	return strings.Split(ansi.Strip(s.View(48)), "\n")
}

// wantRows checks that the dropdown shows exactly these descriptions, in
// order.
func wantRows(t *testing.T, s descSuggest, descs ...string) {
	t.Helper()
	got := rows(s)
	if len(got) != len(descs) {
		t.Fatalf("rows = %q, want %q", got, descs)
	}
	for i, d := range descs {
		if !strings.HasPrefix(strings.TrimLeft(got[i], "> "), d) {
			t.Fatalf("row %d = %q, want %q", i, got[i], d)
		}
	}
}

func TestSuggestionsDedupeNewestFirst(t *testing.T) {
	s := newDescSuggest([]toggl.TimeEntry{
		entry("Standup", 0, 3),
		entry("Standup", 102, 5),
		entry("Code review", 101, 2),
		entry("Standup", 102, 1),
	}, listProjects)
	s.Filter("d", 0)
	wantRows(t, s, "Standup", "Code review", "Standup")
	r := rows(s)
	if !strings.HasSuffix(r[0], "Internal") || !strings.HasSuffix(r[1], "ACME") || !strings.HasSuffix(r[2], "Standup") {
		t.Fatalf("rows = %q, want Standup on Internal, Code review on ACME, Standup with no project", r)
	}
}

func TestSuggestionsSkipBlankAndArchivedDropUnknownProject(t *testing.T) {
	got := buildSuggestions([]toggl.TimeEntry{
		entry("", 101, 1),
		entry("   ", 0, 2),
		entry("Old work", 103, 3), // Old Client is archived
		entry("Lost project", 999, 4),
	}, listProjects)
	if len(got) != 1 || got[0].key() != (suggestionKey{"Lost project", 0}) {
		t.Fatalf("suggestions = %+v, want only Lost project, with no project", got)
	}
}

func TestSuggestFilterPrefixFirst(t *testing.T) {
	s := newDescSuggest([]toggl.TimeEntry{
		entry("Code review", 101, 1),
		entry("Review notes", 0, 2),
		entry("Write docs", 0, 3),
	}, listProjects)
	s.Filter("  REV ", 0)
	wantRows(t, s, "Review notes", "Code review")
}

func TestSuggestFilterCapsAtFive(t *testing.T) {
	var es []toggl.TimeEntry
	for i := 1; i <= 7; i++ {
		es = append(es, entry("task "+string(rune('0'+i)), 0, i))
	}
	s := newDescSuggest(es, listProjects)
	s.Filter("task", 0)
	wantRows(t, s, "task 1", "task 2", "task 3", "task 4", "task 5")
}

func TestSuggestFilterSkipsIdentical(t *testing.T) {
	s := newDescSuggest([]toggl.TimeEntry{
		entry("Standup", 102, 1),
		entry("Standup", 0, 2),
	}, listProjects)
	s.Filter("Standup", 102)
	wantRows(t, s, "Standup")
	if r := rows(s); strings.HasSuffix(r[0], "Internal") {
		t.Fatalf("rows = %q: the pair identical to the text and project shows", r)
	}
}

func TestSuggestFilterClosesWithoutMatch(t *testing.T) {
	s := newDescSuggest([]toggl.TimeEntry{entry("Standup", 0, 1)}, listProjects)
	s.Filter("stand", 0)
	wantRows(t, s, "Standup")
	s.Filter("zzz", 0)
	wantRows(t, s)
	s.Filter("stand", 0)
	s.Filter("  ", 0)
	wantRows(t, s)
}

func TestSuggestKeys(t *testing.T) {
	s := newDescSuggest([]toggl.TimeEntry{
		entry("Standup", 102, 1),
		entry("Stand-in", 101, 2),
	}, listProjects)
	s.Filter("stand", 0)

	// Nothing selected: enter, tab, and up are the dialog's.
	for _, k := range []string{"enter", "tab", "up", "ctrl+p"} {
		if _, ok := s.Update(keyMsg(k)); ok {
			t.Fatalf("%s with nothing selected was taken by the dropdown", k)
		}
	}
	// down selects the first row; up from it deselects.
	s.Update(keyMsg("down"))
	s.Update(keyMsg("up"))
	if _, ok := s.Update(keyMsg("enter")); ok {
		t.Fatal("up from the first row kept a row selected")
	}
	// ctrl+n twice: the second row; past the end it stays there.
	s.Update(keyMsg("ctrl+n"))
	s.Update(keyMsg("ctrl+n"))
	s.Update(keyMsg("ctrl+n"))
	res, ok := s.Update(keyMsg("tab"))
	if !ok || res != PickPicked || s.Picked().key() != (suggestionKey{"Stand-in", 101}) {
		t.Fatalf("tab = %v, %v, picked %+v; want Stand-in on ACME", res, ok, s.Picked())
	}
	if s.Open() {
		t.Fatal("the dropdown stayed open after a pick")
	}

	// ctrl+p moves up like up; esc closes.
	s.Filter("stand", 0)
	s.Update(keyMsg("down"))
	s.Update(keyMsg("down"))
	s.Update(keyMsg("ctrl+p"))
	if res, _ := s.Update(keyMsg("enter")); res != PickPicked || s.Picked().key() != (suggestionKey{"Standup", 102}) {
		t.Fatalf("picked %+v after down, down, ctrl+p; want Standup on Internal", s.Picked())
	}
	s.Filter("stand", 0)
	if res, ok := s.Update(keyMsg("esc")); !ok || res != PickCancelled || s.Open() {
		t.Fatalf("esc = %v, %v, open %v; want the dropdown closed", res, ok, s.Open())
	}
	// Closed, it takes nothing.
	if _, ok := s.Update(keyMsg("down")); ok {
		t.Fatal("a closed dropdown took down")
	}
}

func TestSuggestViewShowsProject(t *testing.T) {
	s := newDescSuggest([]toggl.TimeEntry{entry("Yesterday task", 102, 1)}, listProjects)
	s.Filter("yest", 0)
	r := rows(s)
	if len(r) != 1 || !strings.Contains(r[0], "Yesterday task") || !strings.HasSuffix(r[0], "Internal") {
		t.Fatalf("rows = %q, want Yesterday task with Internal at the end", r)
	}
	s.Update(keyMsg("down"))
	if r := rows(s); !strings.HasPrefix(r[0], "> ") {
		t.Fatalf("selected row = %q, want the > marker", r[0])
	}
}

func TestSuggestViewTruncatesDescription(t *testing.T) {
	long := strings.Repeat("long description ", 5)
	s := newDescSuggest([]toggl.TimeEntry{entry(long, 102, 1)}, listProjects)
	s.Filter("long", 0)
	r := rows(s)
	if len(r) != 1 || ansi.StringWidth(r[0]) > 48 || !strings.Contains(r[0], "…") || !strings.HasSuffix(r[0], "Internal") {
		t.Fatalf("row = %q, want at most 48 columns, the description cut, Internal kept", r)
	}
}

func TestSuggestionsCarryNewestTags(t *testing.T) {
	old, recent := entry("Standup", 102, 5), entry("Standup", 102, 1)
	old.Tags, recent.Tags = []string{"bug"}, []string{"meeting"}
	s := newDescSuggest([]toggl.TimeEntry{old, recent}, listProjects)
	s.Filter("stand", 0)
	r := rows(s)
	if len(r) != 1 || !strings.Contains(r[0], "Standup #meeting") || !strings.HasSuffix(r[0], "Internal") {
		t.Fatalf("rows = %q, want one Standup #meeting on Internal", r)
	}
}
