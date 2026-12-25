package ui

// Entry tags (openspec change entry-tags, spec tags). Fixtures: ID1 running
// "Writing project plan" on ACME #deep-work, ID2 "Standup" #meeting, ID3
// "Yesterday task" on Internal #bug #deep-work.

import (
	"context"
	"slices"
	"testing"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// recorder is the mock, keeping what each request carried.
type recorder struct {
	*toggl.Mock
	starts  []toggl.StartRequest
	updates []toggl.TimeEntry
}

func (r *recorder) Start(ctx context.Context, req toggl.StartRequest) (toggl.TimeEntry, error) {
	r.starts = append(r.starts, req)
	return r.Mock.Start(ctx, req)
}

func (r *recorder) Update(ctx context.Context, e toggl.TimeEntry) (toggl.TimeEntry, error) {
	r.updates = append(r.updates, e)
	return r.Mock.Update(ctx, e)
}

func newRecordingDriver(t *testing.T) (*driver, *recorder) {
	t.Helper()
	r := &recorder{Mock: toggl.NewMock()}
	return newDriverWith(t, r, r.Mock), r
}

func wantStarted(t *testing.T, r *recorder, desc string, tags ...string) {
	t.Helper()
	if len(r.starts) != 1 {
		t.Fatalf("%d starts, want 1: %+v", len(r.starts), r.starts)
	}
	if req := r.starts[0]; req.Description != desc || !slices.Equal(req.Tags, tags) {
		t.Fatalf("started %q with tags %q, want %q with %q", req.Description, req.Tags, desc, tags)
	}
}

func TestStartHashPicksTagThenStarts(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.key("c")
	d.typeText("fix #bu")
	d.dialogContains("tag")
	d.key("enter") // picks: never starts
	if len(r.starts) != 0 {
		t.Fatal("picking a tag started the timer")
	}
	d.dialogContains("> description")
	d.dialogContains("tags       #bug")
	d.key("enter")
	wantStarted(t, r, "fix", "bug")
	if run := d.m.runningEntry(); run == nil || !slices.Equal(run.Tags, []string{"bug"}) {
		t.Fatalf("running = %+v, want tagged bug", run)
	}
}

func TestStartSeveralTags(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.key("c")
	d.typeText("#bu")
	d.key("enter")
	d.typeText("plan #mee")
	d.key("enter")
	d.dialogContains("tags       #bug #meeting")
	d.key("enter")
	wantStarted(t, r, "plan", "bug", "meeting")
}

// A new tag costs no request of its own: Toggl creates it from the name.
func TestStartNewTag(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.key("c")
	d.typeText("#urgent")
	d.dialogContains(`+ Create "#urgent"`)
	d.keys("enter", "enter")
	wantStarted(t, r, "", "urgent")
	for _, m := range []string{"RecentEntries", "Projects", "CreateProject", "Update", "Log"} {
		if n := d.mock.Calls(m); n != 0 {
			t.Errorf("%s called %d times, want 0", m, n)
		}
	}
}

// An issue ref is text: the space after it closes the dropdown, so enter
// starts the description as typed.
func TestStartHashIssueRefStaysText(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.key("c")
	d.typeText("Fix #123 flaky test")
	d.key("enter")
	wantStarted(t, r, "Fix #123 flaky test")
}

func TestStartHashEscKeepsText(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.key("c")
	d.typeText("Fix #12")
	d.key("esc")
	d.dialogContains("Fix #12")
	d.dialogLacks("Create")
	d.key("enter")
	wantStarted(t, r, "Fix #12")
}

func TestStartRowsWrap(t *testing.T) {
	d := newDriver(t)
	d.keys("c", "tab", "tab")
	d.dialogContains("> tags")
	d.key("tab")
	d.dialogContains("> description")
	d.key("up")
	d.dialogContains("> tags")
	d.key("up")
	d.dialogContains("> project")
}

func TestStartChecklistAddsTag(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.keys("c", "tab", "tab", "enter")
	d.dialogContains("[ ] #meeting")
	d.dialogContains("space toggle · enter pick · esc cancel")
	d.typeText("mee")
	d.keys(" ", "enter")
	d.dialogContains("> description")
	d.dialogContains("tags       #meeting")
	d.key("enter")
	wantStarted(t, r, "", "meeting")
}

func TestStartChecklistEnterCreatesTypedTag(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.keys("c", "tab", "tab", "enter")
	d.typeText("urgent")
	d.dialogContains(`> + Create "#urgent"`)
	d.key("enter")
	d.dialogContains("tags       #urgent")
	d.key("enter")
	wantStarted(t, r, "", "urgent")
}

func TestResumeCarriesTags(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.keys("]", "enter") // ID3
	d.dialogContains("tags       #bug #deep-work")
	d.key("enter")
	wantStarted(t, r, "Yesterday task", "bug", "deep-work")
}

// space continues a paused entry with its tags, as Toggl's continue does.
func TestContinueCarriesTags(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.keys(" ", " ")
	wantStarted(t, r, "Writing project plan", "deep-work")
}

func TestSuggestionPickAddsTags(t *testing.T) {
	d, r := newRecordingDriver(t)
	d.keys("c", "yest")
	d.dialogContains("#bug #deep-work")
	d.keys("down", "enter")
	d.dialogContains("tags       #bug #deep-work")
	d.key("enter")
	wantStarted(t, r, "Yesterday task", "bug", "deep-work")
	if r.starts[0].ProjectID != 102 {
		t.Fatalf("project = %d, want Internal (102)", r.starts[0].ProjectID)
	}
}

func TestEditRemoveTagSendsRemaining(t *testing.T) {
	d := openEditID3(t)
	r := &recorder{Mock: d.mock}
	d.m.svc = r
	d.dialogContains("tags       #bug #deep-work")
	d.keys("shift+tab", "enter") // tags is last; its checklist opens on #bug
	d.dialogContains("> [x] #bug")
	d.keys(" ", "enter")
	d.dialogContains("> tags       #deep-work")
	d.key("esc")
	d.dialogContains("tags        #bug #deep-work -> #deep-work")
	d.key("y")
	if len(r.updates) != 1 || !slices.Equal(r.updates[0].Tags, []string{"deep-work"}) {
		t.Fatalf("updates = %+v, want one with tags [deep-work]", r.updates)
	}
	if e, _ := d.entryByID(3); !slices.Equal(e.Tags, []string{"deep-work"}) {
		t.Fatalf("entry tags = %q, want [deep-work] from the response", e.Tags)
	}
}

func TestEditChecklistEscDropsChanges(t *testing.T) {
	d := openEditID3(t)
	d.keys("shift+tab", "enter", " ", "esc")
	d.dialogContains("tags       #bug #deep-work")
	d.key("esc") // nothing changed: closes without a review
	if d.m.dialog != nil {
		t.Fatalf("dialog still open:\n%s", d.m.dialog.View())
	}
}

func TestEditHashAddsTag(t *testing.T) {
	d := openEditID3(t)
	d.typeText(" #mee")
	d.key("enter")
	d.dialogContains("tags       #bug #deep-work #meeting")
	d.dialogContains("> description")
	d.key("esc")
	d.dialogContains("tags        #bug #deep-work ")
	d.dialogContains("         -> #bug #deep-work #meeting")
}

func TestLogWithTag(t *testing.T) {
	d := newDriver(t)
	d.key("m")
	d.typeText("review #mee")
	d.keys("enter", "enter")
	if e := loggedEntry(t, d, "review"); !slices.Equal(e.Tags, []string{"meeting"}) {
		t.Fatalf("logged tags = %q, want [meeting]", e.Tags)
	}
}

// Toggl keeps Bug and bug as two tags; an edit that leaves the tags alone
// must send both back, or Toggl drops one.
func TestEditKeepsBothSpellings(t *testing.T) {
	d := newDriver(t)
	for i := range d.m.entries {
		if d.m.entries[i].ID == 3 {
			d.m.entries[i].Tags = []string{"Bug", "bug"}
		}
	}
	d.keys("]", "e")
	r := &recorder{Mock: d.mock}
	d.m.svc = r
	d.dialogContains("tags       #Bug #bug")
	d.typeText(" x")
	d.key("esc")
	d.key("y")
	if len(r.updates) != 1 || !slices.Equal(r.updates[0].Tags, []string{"Bug", "bug"}) {
		t.Fatalf("updates = %+v, want one with tags [Bug bug]", r.updates)
	}
}
