package panels

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// SummaryWidth is the Summary panel's width, borders included.
const SummaryWidth = 36

// SummaryFits reports whether a terminal this wide has room for the Summary
// panel beside an Entries panel that still shows all its columns.
func SummaryFits(termWidth int) bool { return termWidth-SummaryWidth >= fullListWidth }

// DayState says how much of a day the loaded entries cover.
type DayState int

const (
	DayLoaded    DayState = iota
	DayPartial            // the fetch window opens during the day
	DayNotLoaded          // the day ends before the fetch window opens
	DayFuture             // after today
)

// ProjectTotal is one project's time on one day.
type ProjectTotal struct {
	ProjectID   int64 // 0: no project
	Name, Color string
	Total       time.Duration
	Running     bool // holds the running entry
}

// DayTotal is one day's time, split by project, largest first.
type DayTotal struct {
	Date     time.Time // local midnight
	State    DayState
	Total    time.Duration
	Projects []ProjectTotal
}

// Summary is the week (Monday first) holding the summarized day.
type Summary struct {
	Week     [7]DayTotal
	Selected int  // index of the summarized day in Week
	Filtered bool // only the entries a list filter shows were counted
}

func (s Summary) Day() DayTotal { return s.Week[s.Selected] }

// Total sums every loaded entry in the week, a lower bound when Partial.
func (s Summary) Total() time.Duration {
	var t time.Duration
	for _, d := range s.Week {
		t += d.Total
	}
	return t
}

// Partial reports whether some day of the week isn't fully loaded.
func (s Summary) Partial() bool {
	for _, d := range s.Week {
		if !d.covered() {
			return true
		}
	}
	return false
}

// covered reports whether the loaded entries hold all of the day's time.
func (d DayTotal) covered() bool { return d.State == DayLoaded || d.State == DayFuture }

// Summarize totals the week holding day from entries, attributing each entry
// to the local day it starts on, as the list headers do.
func Summarize(entries []toggl.TimeEntry, projects map[int64]toggl.Project, day, now time.Time) Summary {
	date := midnight(day)
	monday := weekStart(date)
	today, since := midnight(now), toggl.RecentEntriesSince(now)

	s := Summary{Selected: daysBetween(monday, date)}
	for i := range s.Week {
		d := monday.AddDate(0, 0, i)
		s.Week[i] = DayTotal{Date: d, State: dayState(d, today, since)}
	}
	var index [7]map[int64]int // project ID → position in that day's Projects
	for _, e := range entries {
		i := daysBetween(monday, e.Start)
		if i < 0 || i >= len(s.Week) {
			continue
		}
		d := &s.Week[i]
		if index[i] == nil {
			index[i] = map[int64]int{}
		}
		j, ok := index[i][e.ProjectID]
		if !ok {
			name, color := projectLabel(e.ProjectID, projects)
			j = len(d.Projects)
			index[i][e.ProjectID] = j
			d.Projects = append(d.Projects, ProjectTotal{ProjectID: e.ProjectID, Name: name, Color: color})
		}
		p := &d.Projects[j]
		p.Total += e.Elapsed(now)
		p.Running = p.Running || e.Running()
		d.Total += e.Elapsed(now)
	}
	for i := range s.Week {
		ps := s.Week[i].Projects
		sort.Slice(ps, func(a, b int) bool {
			if ps[a].Total != ps[b].Total {
				return ps[a].Total > ps[b].Total
			}
			if ps[a].Name != ps[b].Name {
				return ps[a].Name < ps[b].Name
			}
			return ps[a].ProjectID < ps[b].ProjectID
		})
	}
	return s
}

// weekStart is the local midnight of the Monday on or before t.
func weekStart(t time.Time) time.Time {
	d := midnight(t)
	return d.AddDate(0, 0, -(int(d.Weekday())+6)%7)
}

func midnight(t time.Time) time.Time {
	t = t.Local()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func dayState(date, today, since time.Time) DayState {
	switch {
	case date.After(today):
		return DayFuture
	case !date.Before(since):
		return DayLoaded
	case !date.AddDate(0, 0, 1).After(since):
		return DayNotLoaded
	}
	return DayPartial
}

const (
	sumTimeW  = 7  // "10h 05m"
	sumNameW  = 12 // a project row's name
	sumLabelW = 6  // a week row's day: "Mon 21"
)

// SummaryView renders the Summary panel: the summarized day's projects, then
// its week day by day. Every line is built to the inner width exactly.
func SummaryView(s Summary, now time.Time, width, height int, loading bool) string {
	title, empty := "Summary", "nothing tracked"
	if s.Filtered {
		title, empty = "Summary · filtered", "no matches"
	}
	if loading && s.Total() == 0 {
		return theme.Panel(title, theme.MutedStyle.Render("loading…"), width, height, false)
	}
	inner, tw := theme.PanelInnerWidth(width), timeWidth(s)
	week := weekLines(s, now, inner, tw)
	room := height - 2 - 1 - 1 - len(week) // borders, day header, blank line
	lines := append(dayLines(s.Day(), now, inner, tw, room, empty), "")
	return theme.Panel(title, strings.Join(append(lines, week...), "\n"), width, height, false)
}

// timeWidth is the time column's width: sumTimeW, or wider for a day over
// 99 hours (a timer left running counts toward its start day). No project's
// total, nor a folded rest, exceeds its day's.
func timeWidth(s Summary) int {
	w := sumTimeW
	for _, d := range s.Week {
		w = max(w, lipgloss.Width(theme.FormatTotal(d.Total)))
	}
	return w
}

// minProjectRows is how many project rows the day keeps on a short panel,
// where the week's last days are cut instead.
const minProjectRows = 3

// dayLines is the day's header and up to room project rows (at least
// minProjectRows), totals tw wide; projects that don't fit fold into one "+N
// more" row. empty is the line for a day with nothing counted.
func dayLines(d DayTotal, now time.Time, w, tw, room int, empty string) []string {
	label, date := dayLabel(d.Date, now), dayDate(d.Date)
	if label == date {
		date = ""
	}
	var partial string
	if !d.covered() {
		partial = "partial"
	}
	lines := []string{headerLine(label, theme.FormatTotal(d.Total), w, date, partial)}
	if len(d.Projects) == 0 {
		return append(lines, theme.MutedStyle.Render(empty))
	}

	shown, folded := d.Projects, []ProjectTotal(nil)
	if room = max(room, minProjectRows); len(shown) > room {
		shown, folded = d.Projects[:room-1], d.Projects[room-1:]
	}
	barW := w - sumNameW - 1 - 1 - tw
	largest := d.Projects[0].Total
	for _, p := range shown {
		name := theme.Truncate(p.Name, sumNameW)
		style := projectStyle(p.Color)
		tstyle := lipgloss.NewStyle()
		if p.Running {
			tstyle = theme.RunningStyle
		}
		lines = append(lines, cell(name, style.Render(name), sumNameW)+" "+
			style.Render(eighthsBar(p.Total, largest, barW))+" "+rightCell(theme.FormatTotal(p.Total), tstyle, tw))
	}
	if len(folded) > 0 {
		var rest time.Duration
		for _, p := range folded {
			rest += p.Total
		}
		more := fmt.Sprintf("+%d more", len(folded))
		lines = append(lines, cell(more, theme.MutedStyle.Render(more), w-tw)+
			rightCell(theme.FormatTotal(rest), theme.MutedStyle, tw))
	}
	return lines
}

// weekLines is the week's header, one row per day with its total tw wide,
// and a footnote when some day isn't loaded.
func weekLines(s Summary, now time.Time, w, tw int) []string {
	monday := s.Week[0].Date
	dates := weekDates(monday)
	label, note := dates, ""
	switch thisMonday := weekStart(now); {
	case monday.Equal(thisMonday):
		label, note = "This week", dates
	case monday.Equal(thisMonday.AddDate(0, 0, -7)):
		label, note = "Last week", dates
	}
	lines := []string{headerLine(label, theme.FormatTotal(s.Total()), w, note)}

	var largest time.Duration
	for _, d := range s.Week {
		if d.covered() {
			largest = max(largest, d.Total)
		}
	}
	barW := w - 2 - sumLabelW - 1 - 1 - tw
	for i, d := range s.Week {
		gutter := theme.Pad(2)
		name := d.Date.Format("Mon 2")
		if dayKey(d.Date) == dayKey(now) {
			name = "Today"
		}
		lstyle := lipgloss.NewStyle()
		switch {
		case i == s.Selected:
			gutter, lstyle = theme.CursorStyle.Render("▸ "), theme.CursorStyle
		case d.State != DayLoaded:
			lstyle = theme.MutedStyle
		}
		line := gutter + cell(name, lstyle.Render(name), sumLabelW) + " "
		switch {
		case !d.covered():
			line += theme.Pad(barW+1) + rightCell("·", theme.MutedStyle, tw)
		case d.Total == 0 && d.State == DayFuture:
		case d.Total == 0:
			line += theme.Pad(barW+1) + rightCell("0m", theme.MutedStyle, tw)
		default:
			line += stackedBar(d, largest, barW) + " " + rightCell(theme.FormatTotal(d.Total), lipgloss.NewStyle(), tw)
		}
		lines = append(lines, line)
	}
	if s.Partial() {
		lines = append(lines, theme.MutedStyle.Render(theme.Truncate("· not loaded; total is partial", w)))
	}
	return lines
}

// weekDates is "Dec 21–27", or "Nov 30–Dec 6" across months.
func weekDates(monday time.Time) string {
	sunday := monday.AddDate(0, 0, 6)
	if sunday.Month() == monday.Month() {
		return monday.Format("Jan 2") + "–" + sunday.Format("2")
	}
	return monday.Format("Jan 2") + "–" + sunday.Format("Jan 2")
}

// headerLine is label in HeaderStyle, then each non-empty note muted after
// " · " while it fits, and total right-aligned to w. The label truncates
// before the total does.
func headerLine(label, total string, w int, notes ...string) string {
	room := w - gapW - lipgloss.Width(total)
	label = theme.Truncate(label, room)
	plain, styled := label, theme.HeaderStyle.Render(label)
	for _, n := range notes {
		if n == "" {
			continue
		}
		add := " · " + n
		if lipgloss.Width(plain+add) > room {
			break
		}
		plain += add
		styled += theme.MutedStyle.Render(add)
	}
	return styled + theme.Pad(w-lipgloss.Width(plain)-lipgloss.Width(total)) + theme.HeaderStyle.Render(total)
}

// rightCell right-aligns s, styled, in w cells.
func rightCell(s string, style lipgloss.Style, w int) string {
	return theme.Pad(w-lipgloss.Width(s)) + style.Render(s)
}

func projectStyle(color string) lipgloss.Style {
	if color == "" {
		return theme.MutedStyle
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
}

var eighths = []string{"", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// eighthsBar is a w-cell bar for d out of largest, in eighths of a cell, at
// least one eighth for any time at all.
func eighthsBar(d, largest time.Duration, w int) string {
	units := 0
	if largest > 0 {
		units = int(math.Round(float64(d) / float64(largest) * float64(w*8)))
	}
	if d > 0 {
		units = max(units, 1)
	}
	bar := strings.Repeat("█", units/8) + eighths[units%8]
	return bar + theme.Pad(w-lipgloss.Width(bar))
}

// stackedBar is a w-cell bar for the day out of largest, split into its
// projects' colors. Segment ends are rounded from running totals, so the
// segments add up to the bar's length with no gaps.
func stackedBar(d DayTotal, largest time.Duration, w int) string {
	cells := 0
	if largest > 0 {
		cells = max(int(math.Round(float64(d.Total)/float64(largest)*float64(w))), 1)
	}
	var bar string
	var sum time.Duration
	end := 0
	for _, p := range d.Projects {
		sum += p.Total
		next := int(math.Round(float64(sum) / float64(d.Total) * float64(cells)))
		if next > end {
			bar += projectStyle(p.Color).Render(strings.Repeat("█", next-end))
			end = next
		}
	}
	return bar + theme.Pad(w-end)
}
