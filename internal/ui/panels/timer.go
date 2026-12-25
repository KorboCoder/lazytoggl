package panels

import (
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// Timer renders the active-timer panel: the running entry with a live clock,
// a paused entry with a frozen clock (Toggl has no native pause — pausing
// stops the entry, but the panel keeps showing it until resumed), or an
// idle hint when neither is set. Each also shows today, today's total.
func Timer(running, paused *toggl.TimeEntry, today time.Duration, projects map[int64]toggl.Project, now time.Time, width int, focused bool) string {
	iw := theme.PanelInnerWidth(width)
	total := "today " + theme.FormatTotal(today)
	var line string
	switch {
	case running != nil:
		line = renderTimerLine(*running, "▶ ", theme.RunningStyle, total, projects, now, iw)
	case paused != nil:
		line = renderTimerLine(*paused, "⏸ ", theme.PausedStyle, total, projects, now, iw)
	default:
		line = theme.MutedStyle.Render(idleLine(total, iw))
	}
	return theme.Panel("Timer", line, width, 3, focused)
}

// idleLine is the idle hint with today's total, shortening the hint before
// the total drops: the help line also says c starts an entry.
func idleLine(total string, iw int) string {
	const hint, short = "no timer running — press c to start", "no timer running"
	for _, l := range []string{hint + " · " + total, short + " · " + total} {
		if lipgloss.Width(l) <= iw {
			return l
		}
	}
	return theme.Truncate(hint, iw)
}

// renderTimerLine lays out "icon desc … project  since HH:MM · today  clock".
// Before the description gets narrower than minDescW, the start time drops,
// then today's total, as the list's optional columns do, and then a long
// project name is cut.
func renderTimerLine(e toggl.TimeEntry, icon string, accent lipgloss.Style, today string, projects map[int64]toggl.Project, now time.Time, iw int) string {
	clock := theme.FormatClock(e.Elapsed(now))
	projName, projColor := projectLabel(e.ProjectID, projects)
	gap := theme.Pad(gapW)

	room := iw - lipgloss.Width(icon) - gapW // the description and its gap to the right part
	meta := "since " + e.Start.Local().Format("15:04") + " · " + today
	if room-lipgloss.Width(projName+gap+meta+gap+clock) < minDescW {
		meta = today
	}
	if room-lipgloss.Width(projName+gap+meta+gap+clock) < minDescW {
		// Without since and today, a long project name gives way next, down
		// to the list's project width.
		meta = ""
		projName = theme.Truncate(projName, max(projW, room-lipgloss.Width(gap+clock)-minDescW))
	}
	right := projName + gap + clock
	if meta != "" {
		right = projName + gap + meta + gap + clock
	}

	desc := e.Description
	if desc == "" {
		desc = "(no description)"
	}
	descW := room - lipgloss.Width(right)
	desc = theme.Truncate(desc, descW)
	desc, styledDesc := withTags(desc, desc, e.Tags, descW)

	projStyle := theme.MutedStyle
	if projColor != "" {
		projStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(projColor))
	}
	styledRight := projStyle.Render(projName) + gap
	if meta != "" {
		styledRight += theme.MutedStyle.Render(meta) + gap
	}
	styledRight += accent.Render(clock)
	return accent.Render(icon) + styledDesc + theme.Pad(iw-lipgloss.Width(icon+desc+right)) + styledRight
}

// projectLabel returns the display name and color for a project ID; "—" with
// no color when the entry has no project.
func projectLabel(projectID int64, projects map[int64]toggl.Project) (string, string) {
	if p, ok := projects[projectID]; ok && projectID != 0 {
		return p.Name, p.Color
	}
	return "—", ""
}
