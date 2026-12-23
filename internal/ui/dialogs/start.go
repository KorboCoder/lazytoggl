package dialogs

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// Start is the start/resume dialog: a description, a project row, and a
// tags row. The project is picked from the row's picker, or by typing "@"
// in the description, and tags by typing "#" or from the tags row's
// checklist; typing also suggests past entries (suggest).
type Start struct {
	title     string
	input     textinput.Model
	inline    inlineSuggest
	suggest   descSuggest
	projects  []toggl.Project
	project   projectChoice
	knownTags []string
	tags      []string
	focus     int // startDescription, startProject, or startTags
	// pickerOpen / tagPickerOpen are set while the project row's picker or
	// the tags row's checklist is open; it then takes every key.
	pickerOpen    bool
	picker        ProjectPicker
	tagPickerOpen bool
	tagPicker     TagPicker
}

const (
	startDescription = iota
	startProject
	startTags
	startRows
)

// NewStart opens the dialog on a description, project, and tags; entries
// are the loaded ones, which the description suggests from and whose tags
// are offered.
func NewStart(title, description string, projectID int64, tags []string, projects []toggl.Project, entries []toggl.TimeEntry) *Start {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = "what are you working on?"
	ti.CharLimit = 200
	ti.Width = boxWidth - 8
	ti.SetValue(description)
	ti.CursorEnd()
	ti.Focus()
	known := knownTags(entries)
	return &Start{
		title: title, input: ti, inline: newInlineSuggest(projects, known),
		suggest:  newDescSuggest(entries, projects),
		projects: projects, project: projectChoice{ID: projectID},
		knownTags: known, tags: toggl.NormalizeTags(tags),
	}
}

func (d *Start) Update(msg tea.Msg) (Dialog, tea.Cmd) {
	k, isKey := msg.(tea.KeyMsg)
	if !isKey {
		var cmd tea.Cmd
		d.input, cmd = d.input.Update(msg)
		return d, cmd
	}
	if d.pickerOpen {
		var res PickResult
		d.picker, res = d.picker.Update(k)
		if res != PickEditing {
			d.pickerOpen = false
		}
		if res == PickPicked {
			d.project = chose(d.picker.Picked())
			// Back to the description, where enter starts: picking is
			// usually the last step before going.
			return d, d.setFocus(startDescription)
		}
		return d, nil
	}
	if d.tagPickerOpen {
		var res PickResult
		d.tagPicker, res = d.tagPicker.Update(k)
		if res != PickEditing {
			d.tagPickerOpen = false
		}
		if res == PickPicked {
			d.tags = d.tagPicker.Tags()
			return d, d.setFocus(startDescription)
		}
		return d, nil
	}
	if d.focus == startDescription && d.inline.Open() {
		return d, d.updateAt(k)
	}
	if d.focus == startDescription {
		if res, ok := d.suggest.Update(k); ok {
			if res == PickPicked {
				d.suggest.Picked().fill(&d.input, &d.project, &d.tags)
			}
			return d, nil
		}
	}
	switch k.String() {
	case "esc":
		return d, closeCmd()
	case "tab", "down":
		return d, d.setFocus((d.focus + 1) % startRows)
	case "shift+tab", "up":
		return d, d.setFocus((d.focus + startRows - 1) % startRows)
	case "enter":
		switch d.focus {
		case startProject:
			d.picker = NewProjectPicker(d.projects, d.project.set())
			d.pickerOpen = true
			return d, nil
		case startTags:
			d.tagPicker = NewTagPicker(d.knownTags, d.tags)
			d.tagPickerOpen = true
			return d, nil
		}
		return d, d.submitCmd()
	}
	if d.focus != startDescription {
		return d, nil
	}
	return d, d.updateAt(k)
}

// updateAt sends a description key through the inline dropdown, then
// refilters the suggestions if typing changed the text. The @ and #
// dropdowns win: while one is open, and after it picks, no suggestions show.
func (d *Start) updateAt(k tea.KeyMsg) tea.Cmd {
	before := d.input.Value()
	res, cmd := d.inline.Update(&d.input, k, d.project.set(), d.tags)
	switch {
	case res == PickPicked:
		d.inline.Picked().apply(&d.project, &d.tags)
	case d.inline.Open():
		d.suggest.Close()
	case d.input.Value() != before:
		d.suggest.Filter(d.input.Value(), d.project.ID)
	}
	return cmd
}

func (d *Start) setFocus(i int) tea.Cmd {
	d.suggest.Close()
	d.focus = i
	if i == startDescription {
		return d.input.Focus()
	}
	d.input.Blur()
	return nil
}

func (d *Start) submitCmd() tea.Cmd {
	req := toggl.StartRequest{Description: strings.TrimSpace(d.input.Value()), ProjectID: d.project.ID, Tags: d.tags}
	newProject := d.project.NewName
	return func() tea.Msg { return StartSubmitMsg{Req: req, NewProject: newProject} }
}

func (d *Start) rowLine(i int, label, value string) string {
	label = fmt.Sprintf("%-11s", label)
	if i == d.focus {
		return theme.CursorStyle.Render("> "+label) + value
	}
	return theme.MutedStyle.Render("  "+label) + value
}

func (d *Start) View() string {
	var help string
	switch {
	case d.tagPickerOpen:
		help = d.tagPicker.Help()
	case d.pickerOpen, d.inline.Open(), d.suggest.Selected():
		help = "↑/↓ choose · enter pick · esc close"
	case d.suggest.Open():
		help = "↓ suggestions · enter start · esc close"
	case d.focus == startProject:
		help = "enter pick project · tab next · esc cancel"
	case d.focus == startTags:
		help = "enter pick tags · tab next · esc cancel"
	default:
		help = "enter start · @ project · # tag · esc cancel"
	}
	lines := []string{
		d.rowLine(startDescription, "description", ""),
		"  " + d.input.View(),
		"",
		d.rowLine(startProject, "project", projectLabel(d.project, d.projects)),
		d.rowLine(startTags, "tags", tagsLabel(d.tags, rowValueWidth)),
		"",
		theme.MutedStyle.Render(help),
	}
	switch {
	case d.inline.Open():
		return overlayInBox(d.title, lines, d.inline.Popup(), 2)
	case d.suggest.Open():
		return overlayInBox(d.title, lines, suggestPopup(d.suggest), 2)
	case d.pickerOpen:
		return overlayInBox(d.title, lines, listPopup("project", d.picker.View()), 4)
	case d.tagPickerOpen:
		// Upward from the tags row, the last, so the dialog doesn't grow.
		pop := listPopup("tags", d.tagPicker.View())
		return overlayInBox(d.title, lines, pop, max(0, 4-lipgloss.Height(pop)))
	}
	return box(d.title, lines, boxWidth)
}
