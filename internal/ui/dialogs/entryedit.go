package dialogs

import (
	"time"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// EntryEdit is what an edit changed; a nil field was left alone. Saving only
// those keeps what happened to the entry while the dialog was open, or while
// the save waited its turn.
type EntryEdit struct {
	Description *string
	Start, Stop *time.Time
	ProjectID   *int64
	Tags        *[]string // empty removes them all
}

// Apply is e with the edit made. An edited time that no longer fits e, such
// as a start past a stop made meanwhile, lands a minute from the other end.
func (c EntryEdit) Apply(e toggl.TimeEntry) toggl.TimeEntry {
	if c.Description != nil {
		e.Description = *c.Description
	}
	if c.ProjectID != nil {
		e.ProjectID = *c.ProjectID
	}
	if c.Tags != nil {
		e.Tags = *c.Tags
	}
	if c.Start == nil && c.Stop == nil {
		return e
	}
	if c.Start != nil {
		e.Start = *c.Start
	}
	if c.Stop != nil {
		e.Stop = *c.Stop
	}
	if e.Running() {
		return e
	}
	if e.Stop.Sub(e.Start) < time.Minute {
		if c.Stop != nil {
			e.Stop = e.Start.Add(time.Minute)
		} else {
			e.Start = e.Stop.Add(-time.Minute)
		}
	}
	e.Duration = int64(e.Stop.Sub(e.Start).Seconds())
	return e
}
