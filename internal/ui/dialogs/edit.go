package dialogs

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// dateLayout is the read-only date shown beside a start/stop time.
const dateLayout = "Mon 02 Jan"

type editRow int

const (
	rowDescription editRow = iota
	rowStart
	rowStop
	rowDuration
	rowProject
	rowTags
)

var rowLabels = map[editRow]string{
	rowDescription: "description",
	rowStart:       "start",
	rowStop:        "stop",
	rowDuration:    "duration",
	rowProject:     "project",
	rowTags:        "tags",
}

// Edit is the edit dialog: a form over a draft of the entry. The original
// entry is kept untouched so unchanged fields are saved exactly as they were.
// A running entry has no stop, so it shows only description and start.
type Edit struct {
	orig  toggl.TimeEntry
	now   time.Time
	desc  textinput.Model
	start time.Time
	stop  time.Time
	rows  []editRow
	focus int

	// The project and tags: picked from the project row's picker and the
	// tags row's checklist, or by typing "@" or "#" in the description
	// (inline).
	projects      []toggl.Project
	project       projectChoice
	knownTags     []string
	tags          []string
	inline        inlineSuggest
	pickerOpen    bool
	picker        ProjectPicker
	tagPickerOpen bool
	tagPicker     TagPicker
	// suggest offers past entries for the description; only the log dialog
	// has any.
	suggest descSuggest

	// fieldOpen is set while a time row's field is open over the form:
	// dt (date + HH:MM) for start and stop, field (HH:MM) for duration.
	fieldOpen bool
	dtOpen    bool
	dt        DateTimeField
	field     TimeField
	// fieldFrom / dtFrom are the values the field opened with; accepting
	// them unchanged writes nothing, so the original timestamp (seconds
	// included) survives.
	fieldFrom int
	dtFrom    time.Time
	// reviewing is set while the before/after review is shown.
	reviewing bool

	// logMode makes this the log-entry dialog: a new, finished entry whose
	// orig is the defaults it opened with (see NewLog).
	logMode bool
	// confirmingDiscard is set while the log dialog asks whether to throw
	// away a changed draft. Like the review, it ignores every other key.
	confirmingDiscard bool
}

const dayMinutes = 24 * 60

// NewLog opens the log-entry dialog: the edit form for a new, finished
// entry, defaulting like Toggl's manual mode to the 30 minutes ending now
// (to the minute). The defaults are its orig, so changes() reports exactly
// what the user changed. entries are the loaded ones, which the description
// suggests from.
func NewLog(now time.Time, projects []toggl.Project, entries []toggl.TimeEntry) *Edit {
	// Truncate works on absolute time, so the repeated DST hour rounds right.
	stop := now.Truncate(time.Minute).Local()
	return NewLogAt(stop.Add(-30*time.Minute), stop, now, projects, entries)
}

// NewLogAt opens the log-entry dialog on start-stop exactly, seconds
// included (o/O open it on a gap, so a logged gap meets its neighbours).
func NewLogAt(start, stop, now time.Time, projects []toggl.Project, entries []toggl.TimeEntry) *Edit {
	d := NewEdit(toggl.TimeEntry{Start: start, Stop: stop, Duration: int64(stop.Sub(start).Seconds())}, now, projects, entries)
	d.logMode = true
	d.suggest = newDescSuggest(entries, projects)
	return d
}

// formHelp is the form's help line for the focused row. In log mode esc
// cancels (asking first if anything changed), so it never says "done".
func (d *Edit) formHelp() string {
	esc := "esc done"
	if d.logMode {
		esc = "esc cancel"
	}
	switch {
	case d.logMode && d.rows[d.focus] == rowDescription:
		return "enter log · @ project · # tag · " + esc
	case d.rows[d.focus] == rowDescription:
		return "tab next · @ project · # tag · " + esc
	case d.rows[d.focus] == rowProject:
		return "tab next · enter pick project · " + esc
	case d.rows[d.focus] == rowTags:
		return "tab next · enter pick tags · " + esc
	}
	return "tab next · enter edit time · " + esc
}

func (d *Edit) title() string {
	if d.logMode {
		return "Log entry"
	}
	return "Edit entry"
}

// NewEdit opens the edit dialog on entry; entries are the loaded ones,
// whose tags are offered.
func NewEdit(entry toggl.TimeEntry, now time.Time, projects []toggl.Project, entries []toggl.TimeEntry) *Edit {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 200
	ti.Width = boxWidth - 8
	ti.SetValue(entry.Description)
	ti.CursorEnd()
	ti.Focus()
	d := &Edit{
		orig:  entry,
		now:   now,
		desc:  ti,
		start: entry.Start.Local(),
		rows:  []editRow{rowDescription, rowStart},

		projects:  projects,
		project:   projectChoice{ID: entry.ProjectID},
		knownTags: knownTags(entries),
		tags:      toggl.NormalizeTags(entry.Tags),
	}
	d.inline = newInlineSuggest(projects, d.knownTags)
	if !entry.Running() {
		d.stop = entry.Stop.Local()
		d.rows = append(d.rows, rowStop, rowDuration)
	}
	d.rows = append(d.rows, rowProject, rowTags)
	return d
}

func (d *Edit) Update(msg tea.Msg) (Dialog, tea.Cmd) {
	k, isKey := msg.(tea.KeyMsg)
	if d.confirmingDiscard {
		if isKey {
			// d, not y: in the edit review y saves, so y must never
			// discard here.
			switch k.String() {
			case "d":
				return d, closeCmd()
			case "esc":
				d.confirmingDiscard = false
				return d, d.setFocus(d.focus) // restart the input's blink
			}
		}
		return d, nil
	}
	if d.reviewing {
		if isKey {
			return d, d.updateReview(k)
		}
		return d, nil
	}
	if d.fieldOpen {
		if isKey {
			d.updateField(k)
		}
		return d, nil
	}
	if d.pickerOpen {
		if isKey {
			var res PickResult
			d.picker, res = d.picker.Update(k)
			if res != PickEditing {
				d.pickerOpen = false
			}
			if res == PickPicked {
				d.project = chose(d.picker.Picked())
				// Logging: back to the description, where enter logs.
				// Editing keeps the row, as enter there never saves.
				if d.logMode {
					return d, d.setFocus(0)
				}
			}
		}
		return d, nil
	}
	if d.tagPickerOpen {
		if isKey {
			var res PickResult
			d.tagPicker, res = d.tagPicker.Update(k)
			if res != PickEditing {
				d.tagPickerOpen = false
			}
			if res == PickPicked {
				d.tags = d.tagPicker.Tags()
				if d.logMode {
					return d, d.setFocus(0)
				}
			}
		}
		return d, nil
	}
	// While the @ or # dropdown is open it owns every key, so enter picks
	// and esc closes only the dropdown.
	if isKey && d.rows[d.focus] == rowDescription && d.inline.Open() {
		return d, d.updateAt(k)
	}
	if isKey && d.rows[d.focus] == rowDescription {
		if res, ok := d.suggest.Update(k); ok {
			if res == PickPicked {
				d.suggest.Picked().fill(&d.desc, &d.project, &d.tags)
			}
			return d, nil
		}
	}
	if isKey {
		switch k.String() {
		case "esc":
			if len(d.changes()) == 0 {
				return d, closeCmd()
			}
			if d.logMode {
				d.confirmingDiscard = true
				return d, nil
			}
			d.reviewing = true
			return d, nil
		case "tab", "down":
			return d, d.setFocus(d.focus + 1)
		case "shift+tab", "up":
			return d, d.setFocus(d.focus - 1)
		case "enter":
			switch d.rows[d.focus] {
			case rowDescription:
				if d.logMode {
					return d, d.logCmd()
				}
				return d, d.setFocus(d.focus + 1)
			case rowProject:
				d.picker = NewProjectPicker(d.projects, d.project.set())
				d.pickerOpen = true
				return d, nil
			case rowTags:
				d.tagPicker = NewTagPicker(d.knownTags, d.tags)
				d.tagPickerOpen = true
				return d, nil
			}
			d.openField()
			return d, nil
		}
	}
	if d.rows[d.focus] != rowDescription {
		return d, nil
	}
	if isKey {
		return d, d.updateAt(k)
	}
	var cmd tea.Cmd
	d.desc, cmd = d.desc.Update(msg)
	return d, cmd
}

// updateAt sends a description key through the inline dropdown, then
// refilters the suggestions if typing changed the text (see Start.updateAt).
func (d *Edit) updateAt(k tea.KeyMsg) tea.Cmd {
	before := d.desc.Value()
	res, cmd := d.inline.Update(&d.desc, k, d.project.set(), d.tags)
	switch {
	case res == PickPicked:
		d.inline.Picked().apply(&d.project, &d.tags)
	case d.inline.Open():
		d.suggest.Close()
	case d.desc.Value() != before:
		d.suggest.Filter(d.desc.Value(), d.project.ID)
	}
	return cmd
}

func (d *Edit) setFocus(i int) tea.Cmd {
	d.suggest.Close()
	n := len(d.rows)
	d.focus = ((i % n) + n) % n
	if d.rows[d.focus] == rowDescription {
		return d.desc.Focus()
	}
	d.desc.Blur()
	return nil
}

// openField opens the focused time row's field: date + HH:MM for start
// and stop, HH:MM for duration.
func (d *Edit) openField() {
	d.fieldOpen = true
	d.dtOpen = true
	switch d.rows[d.focus] {
	case rowStart:
		d.dt = NewDateTimeField(d.start, d.startLowerBound(), d.lastMinuteToday(), d.resolveStart)
	case rowStop:
		d.dt = NewDateTimeField(d.stop, time.Time{}, d.lastMinuteToday(), d.resolveStop)
	case rowDuration:
		d.dtOpen = false
		d.field = NewTimeField(min(d.durationMinutes(), dayMinutes-1), 1, dayMinutes-1)
		d.fieldFrom = d.field.Value()
		return
	}
	d.dtFrom = d.dt.Value()
}

// maxWrap is how long an entry may become when a typed time is placed on
// the neighbouring day. Real overnight entries are short; a typo that would
// wrap into a ~23h entry stays on its day instead.
const maxWrap = 12 * time.Hour

// resolveStop places a typed stop time on its first occurrence after start
// when that makes an entry of at most maxWrap, crossing midnight if needed;
// otherwise the time stays on the field's date.
func (d *Edit) resolveStop(day time.Time, minutes int) time.Time {
	c := atClock(d.start, minutes)
	if !c.After(d.start) {
		c = c.AddDate(0, 0, 1)
	}
	if c.Sub(d.start) <= maxWrap && !c.After(d.lastMinuteToday()) {
		return c
	}
	return atClock(day, minutes)
}

// resolveStart places a typed start time on its last occurrence before the
// other end (stop, or now for a running entry) when that is within maxWrap.
func (d *Edit) resolveStart(day time.Time, minutes int) time.Time {
	other := d.stop
	if d.orig.Running() {
		other = d.now
	}
	c := atClock(other, minutes)
	if !c.Before(other) {
		c = c.AddDate(0, 0, -1)
	}
	lo := d.startLowerBound()
	if other.Sub(c) <= maxWrap && (lo.IsZero() || !c.Before(lo)) {
		return c
	}
	return atClock(day, minutes)
}

// lastMinuteToday bounds every date: nothing is set past today.
func (d *Edit) lastMinuteToday() time.Time { return atClock(d.now, dayMinutes-1) }

// startLowerBound keeps a running entry's start within a week, so the next
// refresh (which fetches the last 8 days) still finds it. A finished
// entry's start has no lower bound.
func (d *Edit) startLowerBound() time.Time {
	if !d.orig.Running() {
		return time.Time{}
	}
	return midnight(d.now).AddDate(0, 0, -7)
}

func (d *Edit) updateField(k tea.KeyMsg) {
	var res FieldResult
	if d.dtOpen {
		d.dt, res = d.dt.Update(k)
		switch res {
		case FieldAccepted:
			if v := d.dt.Value(); !v.Equal(d.dtFrom) {
				d.applyTime(d.rows[d.focus], v)
			}
			d.fieldOpen = false
		case FieldReverted:
			d.fieldOpen = false
		}
		return
	}
	d.field, res = d.field.Update(k)
	switch res {
	case FieldAccepted:
		if v := d.field.Value(); v != d.fieldFrom {
			d.applyField(d.rows[d.focus], v)
		}
		d.fieldOpen = false
	case FieldReverted:
		d.fieldOpen = false
	}
}

// applyTime writes an accepted start or stop into the draft. Start keeps
// stop, stop keeps start, and an entry is never shorter than a minute: a
// time that would cross the other end lands a minute from it. Stepping
// start's date moves the whole entry; a time moved only by date steps
// keeps its seconds.
func (d *Edit) applyTime(r editRow, v time.Time) {
	days := d.dt.Stepped()
	switch r {
	case rowStart:
		if days != 0 && !d.orig.Running() {
			d.stop = d.stop.AddDate(0, 0, days)
		}
		if d.dt.Clocked() {
			d.start = restoreIfSameMinute(v, d.orig.Start)
		} else {
			d.start = d.start.AddDate(0, 0, days)
		}
		if d.orig.Running() {
			latest := d.now.Truncate(time.Minute).Add(-time.Minute)
			if d.start.After(latest) && !d.start.Equal(d.orig.Start) {
				d.start = latest
			}
		} else if d.stop.Sub(d.start) < time.Minute {
			d.start = d.stop.Add(-time.Minute)
		}
	case rowStop:
		if d.dt.Clocked() {
			d.stop = restoreIfSameMinute(v, d.orig.Stop)
		} else {
			d.stop = d.stop.AddDate(0, 0, days)
		}
		if d.stop.Sub(d.start) < time.Minute {
			d.stop = d.start.Add(time.Minute)
		}
	}
}

// applyField writes an accepted duration into the draft: start stays and
// stop becomes start plus the duration.
func (d *Edit) applyField(r editRow, minutes int) {
	switch r {
	case rowDuration:
		want := max(1, minutes)
		stop := d.start.Add(time.Duration(want) * time.Minute)
		d.stop = restoreIfSameMinute(stop, d.orig.Stop)
		// Restoring the old stop's seconds must keep the typed duration;
		// with a start that has seconds it can fall a minute short.
		if d.stop.Sub(d.start) < time.Minute || d.durationMinutes() != want {
			d.stop = stop
		}
	}
}

// restoreIfSameMinute returns the original timestamp when t names the same
// minute, so retyping a time you'd changed gives back its exact seconds.
func restoreIfSameMinute(t, orig time.Time) time.Time {
	if t.Truncate(time.Minute).Equal(orig.Truncate(time.Minute)) {
		return orig.Local()
	}
	return t
}

// atClock is t's date at the given minutes since midnight, zero seconds.
func atClock(t time.Time, minutes int) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), minutes/60, minutes%60, 0, 0, time.Local)
}

func (d *Edit) fieldErr() string {
	if d.dtOpen {
		return d.dt.Err()
	}
	return d.field.Err()
}

func (d *Edit) updateReview(k tea.KeyMsg) tea.Cmd {
	switch k.String() {
	case "y", "enter":
		return d.submitCmd()
	case "esc":
		d.reviewing = false
		// The review swallowed the input's blink ticks; restart them.
		return d.setFocus(d.focus)
	case "n":
		return closeCmd()
	}
	return nil
}

// change is one field that differs from the original entry.
type change struct{ label, before, after string }

// changes lists the fields the draft changed, in row order. Duration is
// listed whenever it differs, since moving either end changes it.
func (d *Edit) changes() []change {
	o := d.orig
	var out []change
	if desc := d.description(); desc != o.Description {
		out = append(out, change{"description", o.Description, desc})
	}
	if !d.start.Equal(o.Start) {
		before, after := whenPair(o.Start.Local(), d.start)
		out = append(out, change{"start", before, after})
	}
	if !o.Running() {
		if !d.stop.Equal(o.Stop) {
			before, after := whenPair(o.Stop.Local(), d.stop)
			out = append(out, change{"stop", before, after})
		}
		before := int(o.Stop.Sub(o.Start) / time.Minute)
		if after := d.durationMinutes(); after != before {
			out = append(out, change{"duration", clock(before), clock(after)})
		}
	}
	if d.project != (projectChoice{ID: o.ProjectID}) {
		out = append(out, change{"project",
			projectLabel(projectChoice{ID: o.ProjectID}, d.projects),
			projectLabel(d.project, d.projects)})
	}
	if orig := toggl.NormalizeTags(o.Tags); !slices.Equal(d.tags, orig) {
		out = append(out, change{"tags", tagsLabel(orig, reviewWidth), tagsLabel(d.tags, reviewWidth)})
	}
	return out
}

// reviewWidth is the room a review line leaves after its label.
const reviewWidth = boxWidth - 4 - 12

// whenPair formats a changed time for the review: HH:MM on both sides, or
// date and time on both sides when the date changed.
func whenPair(before, after time.Time) (string, string) {
	if midnight(before).Equal(midnight(after)) {
		return clock(minutesOfDay(before)), clock(minutesOfDay(after))
	}
	return before.Format(dateLayout) + " " + clock(minutesOfDay(before)),
		after.Format(dateLayout) + " " + clock(minutesOfDay(after))
}

func (d *Edit) reviewView() string {
	var lines []string
	for _, c := range d.changes() {
		label := theme.MutedStyle.Render(fmt.Sprintf("%-12s", c.label))
		if c.label == "description" {
			w := (boxWidth - 6 - 12 - 4) / 2
			lines = append(lines, label+theme.Truncate(c.before, w)+" -> "+theme.Truncate(c.after, w))
			continue
		}
		if c.label == "tags" && lipgloss.Width(c.before+" -> "+c.after) > reviewWidth {
			// Too long for one line: the after side gets its own.
			lines = append(lines, label+c.before, strings.Repeat(" ", 9)+"-> "+theme.Truncate(c.after, reviewWidth))
			continue
		}
		lines = append(lines, label+c.before+" -> "+c.after)
		if c.label == "start" && !toggl.InRecentWindow(d.start, d.now) {
			// The next refresh won't fetch it; it's still saved in Toggl.
			lines = append(lines, strings.Repeat(" ", 12)+theme.MutedStyle.Render("(outside list)"))
		}
	}
	lines = append(lines, "", theme.MutedStyle.Render("y/enter save · esc back · n discard"))
	return box("Save changes?", lines, boxWidth)
}

// description is the description to save: the trimmed input, or the
// original verbatim when they differ only by surrounding whitespace.
func (d *Edit) description() string {
	desc := strings.TrimSpace(d.desc.Value())
	if desc == strings.TrimSpace(d.orig.Description) {
		return d.orig.Description
	}
	return desc
}

// edit is the fields the draft changed: the ones changes() lists.
func (d *Edit) edit() EntryEdit {
	o := d.orig
	var out EntryEdit
	if desc := d.description(); desc != o.Description {
		out.Description = &desc
	}
	if !d.start.Equal(o.Start) {
		start := d.start
		out.Start = &start
	}
	if !o.Running() && !d.stop.Equal(o.Stop) {
		stop := d.stop
		out.Stop = &stop
	}
	if d.project != (projectChoice{ID: o.ProjectID}) {
		// A project to create has no ID yet; the app fills it in after
		// creating it (EditSubmitMsg.NewProject).
		id := d.project.ID
		out.ProjectID = &id
	}
	if !slices.Equal(d.tags, toggl.NormalizeTags(o.Tags)) {
		tags := d.tags
		out.Tags = &tags
	}
	return out
}

// logCmd submits the log-entry dialog's draft as a new finished entry.
func (d *Edit) logCmd() tea.Cmd {
	req := toggl.LogRequest{Description: d.description(), ProjectID: d.project.ID, Start: d.start, Stop: d.stop, Tags: d.tags}
	newProject := d.project.NewName
	return func() tea.Msg { return LogSubmitMsg{Req: req, NewProject: newProject} }
}

func (d *Edit) submitCmd() tea.Cmd {
	msg := EditSubmitMsg{Orig: d.orig, Edit: d.edit(), NewProject: d.project.NewName}
	return func() tea.Msg { return msg }
}

// clock formats a time of day, or a duration, as HH:MM (minutes floored).
func clock(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

func minutesOfDay(t time.Time) int { return t.Hour()*60 + t.Minute() }

func (d *Edit) durationMinutes() int { return int(d.stop.Sub(d.start) / time.Minute) }

// rowValue renders a time row's current value.
func (d *Edit) rowValue(r editRow) string {
	switch r {
	case rowStart:
		return d.start.Format(dateLayout) + " " + clock(minutesOfDay(d.start))
	case rowStop:
		return d.stop.Format(dateLayout) + " " + clock(minutesOfDay(d.stop))
	case rowDuration:
		return clock(d.durationMinutes())
	case rowProject:
		return projectLabel(d.project, d.projects)
	case rowTags:
		return tagsLabel(d.tags, rowValueWidth)
	}
	return ""
}

// rowLine renders one row: a focus marker, a padded label, and its value.
func (d *Edit) rowLine(i int) string {
	r := d.rows[i]
	label := fmt.Sprintf("%-11s", rowLabels[r])
	if i == d.focus {
		return theme.CursorStyle.Render("> "+label) + d.rowValue(r)
	}
	return theme.MutedStyle.Render("  "+label) + d.rowValue(r)
}

// rowY is the content line a row is drawn on (description's input takes a
// line of its own, then a blank line before the time rows).
func rowY(i int) int {
	if i == 0 {
		return 0
	}
	return 2 + i
}

func (d *Edit) View() string {
	if d.reviewing {
		return d.reviewView()
	}
	lines := []string{d.rowLine(0), "  " + d.desc.View(), ""}
	for i := 1; i < len(d.rows); i++ {
		lines = append(lines, d.rowLine(i))
	}
	lines = append(lines, "")
	if d.fieldOpen {
		if err := d.fieldErr(); err != "" {
			lines = append(lines, theme.ErrStyle.Render(err))
		}
		switch {
		case d.dtOpen && d.dt.DateActive():
			lines = append(lines,
				theme.MutedStyle.Render("ctrl+a/x +/-1 day"),
				theme.MutedStyle.Render("tab time · enter ok · esc revert"))
		case d.dtOpen:
			lines = append(lines,
				theme.MutedStyle.Render("0-9 type · h l ^ $ w b move · ctrl+a/x +/-1"),
				theme.MutedStyle.Render("tab date/time · enter ok · esc revert"))
		default:
			lines = append(lines,
				theme.MutedStyle.Render("0-9 type · h l ^ $ w b move · ctrl+a/x +/-1"),
				theme.MutedStyle.Render("enter ok · esc revert"))
		}
	} else if d.confirmingDiscard {
		lines = append(lines, theme.MutedStyle.Render("Discard this entry? d discard · esc back"))
	} else if d.tagPickerOpen {
		lines = append(lines, theme.MutedStyle.Render(d.tagPicker.Help()))
	} else if d.pickerOpen || d.inline.Open() || d.suggest.Selected() {
		lines = append(lines, theme.MutedStyle.Render("↑/↓ choose · enter pick · esc close"))
	} else if d.suggest.Open() {
		lines = append(lines, theme.MutedStyle.Render("↓ suggestions · enter log · esc close"))
	} else {
		lines = append(lines, theme.MutedStyle.Render(d.formHelp()))
	}
	switch {
	case d.inline.Open():
		// Below the description input.
		return overlayInBox(d.title(), lines, d.inline.Popup(), 2)
	case d.suggest.Open():
		return overlayInBox(d.title(), lines, suggestPopup(d.suggest), 2)
	case d.pickerOpen, d.tagPickerOpen:
		// The project and tags rows are last, so their pickers open upward.
		pop := listPopup("project", d.picker.View())
		if d.tagPickerOpen {
			pop = listPopup("tags", d.tagPicker.View())
		}
		return overlayInBox(d.title(), lines, pop, max(0, rowY(d.focus)-lipgloss.Height(pop)))
	}
	view := box(d.title(), lines, boxWidth)
	if !d.fieldOpen {
		return view
	}
	// The field pops over the right side of the form, its middle line level
	// with the row it edits (+1 for the dialog's top border, -1 for its own).
	title := rowLabels[d.rows[d.focus]]
	content := d.field.View()
	if d.dtOpen {
		content = d.dt.View()
	}
	w := lipgloss.Width(title) + 6
	for _, l := range strings.Split(content, "\n") {
		w = max(w, lipgloss.Width(l)+4)
	}
	h := strings.Count(content, "\n") + 3
	pop := theme.Panel(title, content, w, h, true)
	return theme.Overlay(view, pop, boxWidth-w-2, rowY(d.focus))
}
