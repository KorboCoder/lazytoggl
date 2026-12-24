package toggl

import (
	"sort"
	"strings"
	"time"
)

// TimeEntry mirrors a Toggl Track time entry. A running entry has a zero
// Stop time and a negative Duration, matching the API convention.
type TimeEntry struct {
	ID          int64
	WorkspaceID int64
	ProjectID   int64 // 0 means no project
	Description string
	Start       time.Time
	Stop        time.Time
	Duration    int64    // seconds; -1 while running
	Tags        []string // tag names, NormalizeTags'd; nil for none
}

func (e TimeEntry) Running() bool { return e.Stop.IsZero() }

// Elapsed is the entry's tracked time as of now. Running entries are computed
// locally from Start so the UI can tick without any API traffic.
func (e TimeEntry) Elapsed(now time.Time) time.Duration {
	if e.Running() {
		d := now.Sub(e.Start)
		if d < 0 {
			d = 0
		}
		return d
	}
	return time.Duration(e.Duration) * time.Second
}

// NormalizeTags is tags as a set: names trimmed, blanks dropped, names equal
// ignoring case kept once (the first spelling), sorted A-Z ignoring case.
// Every tag list is kept this way, so two are equal exactly when their
// elements are, and every view lists them in one order. nil for none.
func NormalizeTags(tags []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if li, lj := strings.ToLower(out[i]), strings.ToLower(out[j]); li != lj {
			return li < lj
		}
		return out[i] < out[j]
	})
	return out
}

type Project struct {
	ID    int64
	Name  string
	Color string // hex, e.g. "#e36a00"
	// Active is false for an archived project. Archived projects are kept
	// so old entries still show their names, but aren't offered to pick.
	Active bool
}

type Workspace struct {
	ID   int64
	Name string
}

type Me struct {
	ID                 int64
	Fullname           string
	DefaultWorkspaceID int64
}

// Quota is a reading of Toggl's request budget, from the
// X-Toggl-Quota-Remaining and X-Toggl-Quota-Resets-In response headers.
// ResetsAt is absolute so the UI can count down without asking again.
type Quota struct {
	Remaining int
	ResetsAt  time.Time
}
