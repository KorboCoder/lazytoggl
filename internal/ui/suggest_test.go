package ui

// Description suggestions (openspec change description-suggestions, spec
// description-suggestions). Fixtures: Writing project plan (ACME, running),
// Standup (no project), Yesterday task (Internal).

import "testing"

func wantRunning(t *testing.T, d *driver, desc string, projectID int64) {
	t.Helper()
	if d.m.dialog != nil {
		t.Fatalf("dialog still open:\n%s", d.m.dialog.View())
	}
	run := d.m.runningEntry()
	if run == nil || run.Description != desc || run.ProjectID != projectID {
		t.Fatalf("running = %+v, want %q on project %d", run, desc, projectID)
	}
}

func TestStartSuggestionPickThenStart(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "yest")
	d.dialogContains("suggestions")
	d.dialogContains("Yesterday task")
	d.keys("down", "enter") // pick
	d.dialogLacks("suggestions")
	d.dialogContains("> description")
	d.dialogContains("Internal")
	if d.mock.Calls("Start") != 0 {
		t.Fatal("the pick started the timer")
	}
	d.key("enter")
	wantRunning(t, d, "Yesterday task", 102)
	if n := d.mock.Calls("Start"); n != 1 {
		t.Fatalf("Start calls = %d, want 1", n)
	}
}

func TestStartSuggestionEnterWithoutSelectingStartsText(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "stand")
	d.dialogContains("Standup") // the dropdown shows
	d.key("enter")
	wantRunning(t, d, "stand", 0)
}

func TestStartSuggestionUpFromTopDeselects(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "yest", "down", "up", "enter")
	wantRunning(t, d, "yest", 0)
}

// With nothing selected, up isn't the dropdown's: it moves rows as it
// would without one, which closes the dropdown.
func TestSuggestionUpWithNothingSelectedMovesRow(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "stand")
	d.dialogContains("suggestions")
	d.key("up")
	d.dialogLacks("suggestions")
	d.dialogContains("> project")

	d = newDriver(t)
	d.keys("m", "stand")
	d.dialogContains("suggestions")
	d.key("up") // from the first row, up wraps to the last: project
	d.dialogLacks("suggestions")
	d.dialogContains("> project")
}

func TestStartSuggestionEscClosesOnlyDropdown(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "stand", "esc")
	d.dialogLacks("suggestions")
	d.dialogContains("stand")
	d.key("esc")
	if d.m.dialog != nil {
		t.Fatal("a second esc did not cancel the dialog")
	}
}

// down moves rows only while no suggestions show; tab always does.
func TestStartSuggestionTabMovesRow(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "stand", "down")
	d.dialogContains("> description")
	d.keys("esc", "down")
	d.dialogContains("> project")
	d.keys("shift+tab", "x", "tab")
	d.dialogLacks("suggestions")
	d.dialogContains("> project")
}

func TestResumeShowsNoSuggestionsUntilTyping(t *testing.T) {
	d := newDriver(t)
	d.keys("j", "j", "enter") // resume Yesterday task, on Internal
	d.dialogContains("Resume entry")
	d.dialogLacks("suggestions")
	d.key("backspace")
	d.dialogContains("suggestions")
}

func TestStartAtClosesSuggestions(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "stand", " ")
	d.dialogContains("suggestions")
	d.key("@")
	d.dialogLacks("suggestions")
	d.dialogContains("─ project")
	d.keys("int", "enter") // pick Internal from the @ dropdown
	d.dialogLacks("suggestions")
	d.key("enter")
	wantRunning(t, d, "stand", 102)
}

func TestLogSuggestionPickThenLog(t *testing.T) {
	d := newDriver(t)
	d.keys("m", "yest", "down", "enter")
	d.dialogContains("Log entry")
	d.dialogContains("Internal")
	d.key("enter")
	if d.m.dialog != nil {
		t.Fatalf("dialog still open:\n%s", d.m.dialog.View())
	}
	if n := d.mock.Calls("Log"); n != 1 {
		t.Fatalf("Log calls = %d, want 1", n)
	}
	logged := d.m.entries[0]
	for _, e := range d.m.entries {
		if e.ID >= 1000 { // the mock's new IDs
			logged = e
		}
	}
	if logged.Description != "Yesterday task" || logged.ProjectID != 102 || logged.Running() {
		t.Fatalf("logged = %+v, want a finished Yesterday task on Internal", logged)
	}
}

func TestLogSuggestionEscThenDiscardPrompt(t *testing.T) {
	d := newDriver(t)
	d.keys("m", "stand")
	d.dialogContains("suggestions")
	d.key("esc")
	d.dialogLacks("suggestions")
	d.dialogLacks("Discard this entry?")
	d.key("esc")
	d.dialogContains("Discard this entry?")
}

func TestEditShowsNoSuggestions(t *testing.T) {
	d := newDriver(t)
	d.keys("j", "j", "e", "ctrl+u", "stand")
	d.dialogContains("Edit entry")
	d.dialogLacks("suggestions")
}

// A past entry whose project isn't among the loaded ones (deleted, or in a
// list that never loaded) is offered with no project: the row can't name it,
// and starting on its ID would fail at Toggl and spend the request.
func TestStartSuggestionUnknownProjectStartsWithoutOne(t *testing.T) {
	d := newDriver(t)
	for i := range d.m.entries {
		if d.m.entries[i].ID == 3 {
			d.m.entries[i].ProjectID = 999
		}
	}
	d.keys("c", "yest", "down", "enter")
	d.dialogContains("(none)")
	d.key("enter")
	wantRunning(t, d, "Yesterday task", 0)
}
