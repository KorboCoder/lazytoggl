package dialogs

import (
	"reflect"
	"testing"
	"time"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// Going back from the review onto the description row must restart the
// input's cursor blink, which stops while the review swallows its ticks.
func TestEditBackFromReviewRestartsDescriptionBlink(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	e := toggl.TimeEntry{ID: 3, Description: "Task", Start: now.Add(-2 * time.Hour), Stop: now.Add(-time.Hour), Duration: 3600}
	var dlg Dialog = NewEdit(e, now, nil, nil)
	dlg, _ = dlg.Update(keyMsg("X"))    // edit the description
	dlg, _ = dlg.Update(keyMsg("esc"))  // open the review
	_, cmd := dlg.Update(keyMsg("esc")) // back to the form
	if cmd == nil {
		t.Fatal("back from review returned no command; the description cursor stays frozen")
	}
}

func TestEntryEditApply(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 7, 14, h, m, 0, 0, time.Local) }
	ptr := func(t time.Time) *time.Time { return &t }
	name, project := "renamed", int64(7)
	none, noTags := int64(0), []string(nil)
	base := toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "work", Start: at(11, 0), Stop: at(12, 0), Duration: 3600, Tags: []string{"bug"}}
	running := base
	running.Stop, running.Duration = time.Time{}, -1
	short := base
	short.Stop, short.Duration = base.Start.Add(5*time.Second), 5

	with := func(e toggl.TimeEntry, f func(*toggl.TimeEntry)) toggl.TimeEntry { f(&e); return e }
	for _, c := range []struct {
		name string
		edit EntryEdit
		on   toggl.TimeEntry
		want toggl.TimeEntry
	}{
		{"nothing", EntryEdit{}, base, base},
		{"description", EntryEdit{Description: &name}, base, with(base, func(e *toggl.TimeEntry) { e.Description = name })},
		{"description of a short entry", EntryEdit{Description: &name}, short, with(short, func(e *toggl.TimeEntry) { e.Description = name })},
		{"project", EntryEdit{ProjectID: &project}, base, with(base, func(e *toggl.TimeEntry) { e.ProjectID = 7 })},
		{"no project, no tags", EntryEdit{ProjectID: &none, Tags: &noTags}, base, with(base, func(e *toggl.TimeEntry) { e.ProjectID, e.Tags = 0, nil })},
		{"start", EntryEdit{Start: ptr(at(11, 30))}, base, with(base, func(e *toggl.TimeEntry) { e.Start, e.Duration = at(11, 30), 1800 })},
		{"stop", EntryEdit{Stop: ptr(at(11, 30))}, base, with(base, func(e *toggl.TimeEntry) { e.Stop, e.Duration = at(11, 30), 1800 })},
		{"start of a running entry", EntryEdit{Start: ptr(at(11, 30))}, running, with(running, func(e *toggl.TimeEntry) { e.Start = at(11, 30) })},
		{"start past the stop", EntryEdit{Start: ptr(at(12, 3))}, base, with(base, func(e *toggl.TimeEntry) { e.Start, e.Duration = at(11, 59), 60 })},
		{"stop before the start", EntryEdit{Stop: ptr(at(10, 0))}, base, with(base, func(e *toggl.TimeEntry) { e.Stop, e.Duration = at(11, 1), 60 })},
	} {
		if got := c.edit.Apply(c.on); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
