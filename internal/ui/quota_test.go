package ui

// The request quota in the status line and the rate-limit notice (openspec
// change quota-indicator, spec api-quota).

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// quotaService is the mock with a reading the test sets.
type quotaService struct {
	*toggl.Mock
	q  toggl.Quota
	ok bool
}

func (s *quotaService) Quota() (toggl.Quota, bool) { return s.q, s.ok }

// newQuotaDriver starts with no reading, on a terminal width columns wide.
func newQuotaDriver(t *testing.T, width int) (*driver, *quotaService) {
	t.Helper()
	mock := toggl.NewMock()
	svc := &quotaService{Mock: mock}
	d := newDriverWith(t, svc, mock)
	mm, _ := d.m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
	d.m = mm.(Model)
	return d, svc
}

// setQuota makes the service's reading remaining left, resetting resetsIn
// after fixedNow, and delivers an API reply so the app reads it.
func setQuota(d *driver, s *quotaService, remaining int, resetsIn time.Duration) {
	s.q, s.ok = toggl.Quota{Remaining: remaining, ResetsAt: fixedNow.Add(resetsIn)}, true
	d.feed(dataLoadedMsg{entries: fixtureEntries()})
}

// statusLine is the line above the help line, without JoinVertical's padding.
func statusLine(d *driver) string {
	lines := strings.Split(view(d), "\n")
	return strings.TrimRight(lines[len(lines)-2], " ")
}

func TestQuotaHiddenBeforeReading(t *testing.T) {
	d, _ := newQuotaDriver(t, 100)
	wantNoView(t, d, "req left")
}

func TestQuotaShownAfterReply(t *testing.T) {
	d, s := newQuotaDriver(t, 100)
	setQuota(d, s, 27, 41*time.Minute)
	line := statusLine(d)
	if !strings.HasSuffix(line, "27 req left") || strings.Contains(line, "resets") {
		t.Fatalf("status line = %q, want it to end with \"27 req left\" and no reset time", line)
	}
	if w := lipgloss.Width(line); w != 99 {
		t.Fatalf("status line is %d columns, want 99: right-aligned, one in from the edge", w)
	}

	// The reading changes with the next reply, not while rendering.
	s.q.Remaining = 26
	if line := statusLine(d); !strings.HasSuffix(line, "27 req left") {
		t.Fatalf("status line = %q before a reply, want the reading still at 27", line)
	}
	d.key(" ") // pause: a reply
	if line := statusLine(d); !strings.HasSuffix(line, "26 req left") {
		t.Fatalf("status line = %q after a reply, want 26 left", line)
	}
}

func TestQuotaResetShownWhenLow(t *testing.T) {
	d, s := newQuotaDriver(t, 100)
	setQuota(d, s, 11, 41*time.Minute)
	if line := statusLine(d); !strings.HasSuffix(line, "11 req left") {
		t.Fatalf("status line = %q, want \"11 req left\" with no reset time", line)
	}
	setQuota(d, s, 10, 41*time.Minute)
	if line := statusLine(d); !strings.HasSuffix(line, "10 req left · resets 41m") {
		t.Fatalf("status line = %q, want \"10 req left · resets 41m\"", line)
	}
}

func TestQuotaColours(t *testing.T) {
	saved := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI)
	t.Cleanup(func() { lipgloss.SetColorProfile(saved) })

	amber := lipgloss.NewStyle().Foreground(theme.Amber)
	for _, tc := range []struct {
		remaining int
		style     lipgloss.Style
		text      string
	}{
		{11, theme.MutedStyle, "11 req left"},
		{10, amber, "10 req left · resets 41m"},
		{4, amber, "4 req left · resets 41m"},
		{3, theme.ErrStyle, "3 req left · resets 41m"},
	} {
		d, s := newQuotaDriver(t, 100)
		setQuota(d, s, tc.remaining, 41*time.Minute)
		if want := tc.style.Render(tc.text); !strings.Contains(statusLine(d), want) {
			t.Errorf("%d left: status line = %q, want %q", tc.remaining, statusLine(d), want)
		}
	}
}

func TestQuotaCountsDownAndExpires(t *testing.T) {
	d, s := newQuotaDriver(t, 100)
	setQuota(d, s, 4, 41*time.Minute)
	tickAt(d, 40*60)
	if line := statusLine(d); !strings.HasSuffix(line, "resets 1m") {
		t.Fatalf("status line = %q, want \"resets 1m\" a minute before the reset", line)
	}
	tickAt(d, 40*60+30)
	if line := statusLine(d); !strings.HasSuffix(line, "resets 30s") {
		t.Fatalf("status line = %q, want \"resets 30s\"", line)
	}
	tickAt(d, 41*60)
	wantNoView(t, d, "req left")
}

// On a narrow terminal the quota gives way: the undo hint keeps its place.
func TestQuotaDroppedForUndoHint(t *testing.T) {
	d, s := newQuotaDriver(t, 60)
	setQuota(d, s, 4, 41*time.Minute)
	for i := range d.m.entries {
		if d.m.entries[i].ID == 3 {
			d.m.entries[i].Description = "Quarterly roadmap review with the design team"
		}
	}
	d.keys("j", "j", "d")
	line := statusLine(d)
	if !strings.Contains(line, "u undo (5s)") || strings.Contains(line, "req left") || lipgloss.Width(line) > 60 {
		t.Fatalf("status line (%d cols) = %q, want \"u undo (5s)\" within 60 and no quota", lipgloss.Width(line), line)
	}
}

// A status that fits alone isn't shortened for the quota either.
func TestQuotaDroppedForLongStatus(t *testing.T) {
	d, s := newQuotaDriver(t, 60)
	setQuota(d, s, 4, 41*time.Minute)
	msg := "toggl: request failed (500): upstream unavailable"
	d.feed(errMsg{errors.New(msg)})
	line := statusLine(d)
	if !strings.Contains(line, msg) || strings.Contains(line, "req left") {
		t.Fatalf("status line = %q, want the whole error and no quota", line)
	}
}

func TestQuotaBesideUndoHint(t *testing.T) {
	d, s := newQuotaDriver(t, 120)
	setQuota(d, s, 4, 41*time.Minute)
	d.keys("j", "j", "d")
	line := statusLine(d)
	if !strings.Contains(line, `deleted "Yesterday task" · u undo (5s)`) ||
		!strings.HasSuffix(line, "4 req left · resets 41m") {
		t.Fatalf("status line = %q, want the undo hint and the quota", line)
	}
}

// noticeText is the notice popup's text with its border and wrapping
// undone, so a phrase can be found whatever the box width.
func noticeText(d *driver) string {
	var words []string
	for _, line := range strings.Split(d.m.noticeView(), "\n") {
		words = append(words, strings.Fields(strings.Trim(line, "│╭╮╰╯─"))...)
	}
	return strings.Join(words, " ")
}

func TestRateLimitNoticeSaysReset(t *testing.T) {
	d, s := newQuotaDriver(t, 100)
	s.q, s.ok = toggl.Quota{Remaining: 0, ResetsAt: fixedNow.Add(41 * time.Minute)}, true
	d.feed(errMsg{toggl.ErrRateLimited})
	if text := noticeText(d); !strings.Contains(text, "The quota resets in 41m.") || strings.Contains(text, "Wait a bit") {
		t.Fatalf("notice = %q, want it to say the quota resets in 41m", text)
	}
}

func TestRateLimitNoticeWithoutReading(t *testing.T) {
	d, s := newQuotaDriver(t, 100)
	d.feed(errMsg{toggl.ErrRateLimited})
	if text := noticeText(d); !strings.Contains(text, "Wait a bit before retrying.") {
		t.Fatalf("notice = %q without a reading, want \"Wait a bit before retrying.\"", text)
	}

	// A reading past its reset time says nothing about now.
	s.q, s.ok = toggl.Quota{Remaining: 0, ResetsAt: fixedNow.Add(-time.Minute)}, true
	d.feed(errMsg{toggl.ErrRateLimited})
	if text := noticeText(d); !strings.Contains(text, "Wait a bit before retrying.") {
		t.Fatalf("notice = %q with a stale reading, want \"Wait a bit before retrying.\"", text)
	}
}

// The reading is the tightest bucket; when its reset passes, another bucket
// can still limit, so the app reads the service again (no request) instead
// of dropping the quota until the next reply.
func TestQuotaRereadWhenReadingExpires(t *testing.T) {
	d, s := newQuotaDriver(t, 100)
	setQuota(d, s, 2, 10*time.Minute)
	s.q = toggl.Quota{Remaining: 8, ResetsAt: fixedNow.Add(50 * time.Minute)} // the workspaces bucket
	tickAt(d, 10*60)
	if line := statusLine(d); !strings.HasSuffix(line, "8 req left · resets 40m") {
		t.Fatalf("status line = %q after the tightest bucket reset, want \"8 req left · resets 40m\"", line)
	}
}
