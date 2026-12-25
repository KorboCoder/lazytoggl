package panels

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

func TestTimerStates(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	running := &toggl.TimeEntry{ID: 1, Description: "Deep work", Start: now.Add(-10 * time.Minute), Duration: -1}
	paused := &toggl.TimeEntry{ID: 2, Description: "Old task", Start: now.Add(-30 * time.Minute),
		Stop: now.Add(-5 * time.Minute), Duration: 25 * 60}

	cases := []struct {
		name             string
		running, paused  *toggl.TimeEntry
		want, wantAbsent []string
	}{
		{"idle", nil, nil, []string{"no timer running"}, []string{"▶", "⏸"}},
		{"running", running, paused, []string{"▶", "Deep work", "00:10:00"}, []string{"⏸", "Old task"}},
		{"paused", nil, paused, []string{"⏸", "Old task", "00:25:00"}, []string{"▶", "Deep work"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			view := Timer(c.running, c.paused, 0, nil, now, 60, false)
			for _, want := range c.want {
				if !strings.Contains(view, want) {
					t.Errorf("view missing %q:\n%s", want, view)
				}
			}
			for _, absent := range c.wantAbsent {
				if strings.Contains(view, absent) {
					t.Errorf("view unexpectedly contains %q:\n%s", absent, view)
				}
			}
		})
	}
}

// A running entry with a stale paused ID must win: the panel never shows
// both states at once.
func TestTimerRunningTakesPriorityOverPaused(t *testing.T) {
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.Local)
	running := &toggl.TimeEntry{ID: 1, Description: "Active", Start: now, Duration: -1}
	paused := &toggl.TimeEntry{ID: 2, Description: "Stale paused", Start: now, Stop: now, Duration: 60}

	view := Timer(running, paused, 0, nil, now, 60, false)
	if strings.Contains(view, "⏸") || strings.Contains(view, "Stale paused") {
		t.Errorf("paused state leaked through while running:\n%s", view)
	}
}

// todayTotal is today's total the timer tests pass: 1h 29m.
const todayTotal = 89 * time.Minute

// timerLine renders the Timer panel and returns its content line, ANSI
// stripped, after checking every line fits the width.
func timerLine(t *testing.T, running, paused *toggl.TimeEntry, width int) string {
	t.Helper()
	lines := strings.Split(ansi.Strip(Timer(running, paused, todayTotal, viewProjects, viewNow, width, false)), "\n")
	for _, l := range lines {
		if w := lipgloss.Width(l); w != width {
			t.Fatalf("line is %d cells wide, want %d:\n%s", w, width, strings.Join(lines, "\n"))
		}
	}
	return lines[1]
}

func TestTimerShowsSince(t *testing.T) {
	running := &toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "Deep work", Start: at(14, 11, 50), Duration: -1}
	paused := &toggl.TimeEntry{ID: 2, Description: "Old task", Start: at(14, 11, 30), Stop: at(14, 11, 55), Duration: 25 * 60}

	line := timerLine(t, running, nil, 80)
	proj, since, clock := col(line, "ACME"), col(line, "since 11:50"), col(line, "00:10:00")
	if proj < 0 || since < 0 || clock < 0 || !(proj < since && since < clock) {
		t.Fatalf("want project, then since, then clock in %q", line)
	}
	if line := timerLine(t, nil, paused, 80); !strings.Contains(line, "since 11:30") {
		t.Fatalf("paused timer = %q, want since 11:30", line)
	}
}

func TestTimerDropsSinceWhenNarrow(t *testing.T) {
	running := &toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "Deep work", Start: at(14, 11, 50), Duration: -1}
	line := timerLine(t, running, nil, 40)
	if strings.Contains(line, "since") {
		t.Fatalf("narrow timer kept since: %q", line)
	}
	for _, want := range []string{"Deep work", "ACME", "00:10:00"} {
		if !strings.Contains(line, want) {
			t.Fatalf("narrow timer lacks %q: %q", want, line)
		}
	}
}

// A long project name gives way, after since, before the description gets
// narrower than minDescW, down to the list's project width; the clock stays.
func TestTimerTruncatesLongProject(t *testing.T) {
	projects := map[int64]toggl.Project{101: {ID: 101, Name: "A client with a very long project name", Color: "#e36a00"}}
	running := &toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "Deep work", Start: viewNow.Add(-101 * time.Hour), Duration: -1}
	for width := 40; width <= 120; width++ {
		lines := strings.Split(ansi.Strip(Timer(running, nil, todayTotal, projects, viewNow, width, false)), "\n")
		for _, l := range lines {
			if w := lipgloss.Width(l); w != width {
				t.Fatalf("width %d: line is %d cells:\n%s", width, w, strings.Join(lines, "\n"))
			}
		}
		line := lines[1]
		if !strings.Contains(line, "101:00:00") || !strings.Contains(line, "A client") {
			t.Fatalf("width %d: line = %q, want the project's start and the clock", width, line)
		}
		if width == 60 && (!strings.Contains(line, "Deep work") || strings.Contains(line, "since")) {
			t.Fatalf("width %d: line = %q, want the description whole and since dropped", width, line)
		}
	}
}

func TestTimerShowsTags(t *testing.T) {
	running := &toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "Deep work", Start: at(14, 11, 50), Duration: -1,
		Tags: []string{"deep-work", "focus"}}
	if line := timerLine(t, running, nil, 80); !strings.Contains(line, "Deep work #deep-work #focus") || !strings.Contains(line, "since 11:50") {
		t.Fatalf("timer = %q, want the tags after the description and since kept", line)
	}
	for width := 30; width <= 80; width++ {
		line := timerLine(t, running, nil, width)
		if !strings.Contains(line, "00:10:00") {
			t.Fatalf("width %d: timer = %q lost its clock", width, line)
		}
	}
}

func TestTimerShowsTodayTotal(t *testing.T) {
	running := &toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "Deep work", Start: at(14, 11, 50), Duration: -1}
	paused := &toggl.TimeEntry{ID: 2, Description: "Old task", Start: at(14, 11, 30), Stop: at(14, 11, 55), Duration: 25 * 60}

	line := timerLine(t, running, nil, 80)
	if !strings.Contains(line, "since 11:50 · today 1h 29m  00:10:00") {
		t.Fatalf("timer = %q, want since 11:50 · today 1h 29m before the clock", line)
	}
	if !strings.HasSuffix(strings.TrimSuffix(line, " │"), "00:10:00") {
		t.Fatalf("timer = %q, want the clock last", line)
	}
	if line := timerLine(t, nil, paused, 80); !strings.Contains(line, "since 11:30 · today 1h 29m") {
		t.Fatalf("paused timer = %q, want today's total", line)
	}
}

// since drops first, then today's total, before the project is cut.
func TestTimerDropsTodayAfterSince(t *testing.T) {
	running := &toggl.TimeEntry{ID: 1, ProjectID: 101, Description: "Deep work", Start: at(14, 11, 50), Duration: -1}
	cases := []struct {
		width        int
		since, today bool
	}{
		{80, true, true},
		{60, false, true},
		{50, false, false},
	}
	for _, c := range cases {
		line := timerLine(t, running, nil, c.width)
		if strings.Contains(line, "since") != c.since || strings.Contains(line, "today 1h 29m") != c.today {
			t.Errorf("%d columns: timer = %q, want since %v, today %v", c.width, line, c.since, c.today)
		}
		if !strings.Contains(line, "Deep work") || !strings.Contains(line, "ACME") {
			t.Errorf("%d columns: timer = %q, want the description and project whole", c.width, line)
		}
	}
}

func TestTimerIdleShowsTodayTotal(t *testing.T) {
	cases := []struct {
		width int
		want  string
	}{
		{60, "no timer running — press c to start · today 1h 29m"},
		{40, "no timer running · today 1h 29m"},
		{30, "no timer running — press …"},
	}
	for _, c := range cases {
		if line := timerLine(t, nil, nil, c.width); !strings.Contains(line, c.want) {
			t.Errorf("%d columns: idle timer = %q, want %q", c.width, line, c.want)
		}
	}
}
