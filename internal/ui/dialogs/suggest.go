package dialogs

import (
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// suggestion is a past entry offered for a description: picking it sets
// the description and the project, and adds its tags.
type suggestion struct {
	Description string
	ProjectID   int64
	Tags        []string // the most recent entry's
}

// key is what makes a suggestion distinct: its description and project.
type suggestionKey struct {
	Description string
	ProjectID   int64
}

func (sg suggestion) key() suggestionKey { return suggestionKey{sg.Description, sg.ProjectID} }

// fill puts the suggestion's description in ti, sets its project, and adds
// its tags.
func (sg suggestion) fill(ti *textinput.Model, project *projectChoice, tags *[]string) {
	ti.SetValue(sg.Description)
	ti.CursorEnd()
	*project = projectChoice{ID: sg.ProjectID}
	*tags = addTags(*tags, sg.Tags...)
}

// maxSuggestions is how many rows the dropdown shows at most.
const maxSuggestions = 5

// buildSuggestions lists each distinct description and project pair among
// entries once, most recent first, with the tags of its most recent entry. Blank descriptions are skipped, and so
// are archived projects: no project list offers them, and Toggl won't start
// an entry on one. A project not among projects (deleted, or projects never
// loaded) is dropped from its suggestion: the row couldn't name it, and its
// ID may fail at Toggl.
func buildSuggestions(entries []toggl.TimeEntry, projects []toggl.Project) []suggestion {
	active := map[int64]bool{}
	for _, p := range projects {
		active[p.ID] = p.Active
	}
	sorted := append([]toggl.TimeEntry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Start.After(sorted[j].Start) })
	seen := map[suggestionKey]bool{}
	var out []suggestion
	for _, e := range sorted {
		s := suggestion{Description: e.Description, ProjectID: e.ProjectID, Tags: e.Tags}
		isActive, known := active[s.ProjectID]
		if !known {
			s.ProjectID = 0
		}
		if strings.TrimSpace(s.Description) == "" || (known && !isActive) || seen[s.key()] {
			continue
		}
		seen[s.key()] = true
		out = append(out, s)
	}
	return out
}

// descSuggest is the dropdown of past entries under a description input.
// It is open exactly while it shows matches, and opens with nothing
// selected, so enter and tab keep their usual meaning until the user moves
// into it. The dialog calls Filter when typing changes the text.
type descSuggest struct {
	all      []suggestion
	projects map[int64]toggl.Project
	shown    []suggestion
	sel      int // index into shown; -1 is nothing selected
	picked   suggestion
}

func newDescSuggest(entries []toggl.TimeEntry, projects []toggl.Project) descSuggest {
	byID := make(map[int64]toggl.Project, len(projects))
	for _, p := range projects {
		byID[p.ID] = p
	}
	return descSuggest{all: buildSuggestions(entries, projects), projects: byID, sel: -1}
}

func (s descSuggest) Open() bool { return len(s.shown) > 0 }

// Selected reports whether a row is selected, so enter and tab would pick.
// The zero value, which the edit dialog keeps, is closed and selects nothing.
func (s descSuggest) Selected() bool { return s.Open() && s.sel >= 0 }

// Picked is the suggestion chosen by the last PickPicked.
func (s descSuggest) Picked() suggestion { return s.picked }

func (s *descSuggest) Close() { s.shown, s.sel = nil, -1 }

// Filter shows the suggestions whose description contains text (ignoring
// case and surrounding spaces), those starting with it first, leaving out
// the one identical to text on projectID, since picking it changes nothing.
func (s *descSuggest) Filter(text string, projectID int64) {
	s.Close()
	q := strings.ToLower(strings.TrimSpace(text))
	if q == "" {
		return
	}
	current := suggestionKey{Description: strings.TrimSpace(text), ProjectID: projectID}
	var prefix, inner []suggestion
	for _, sg := range s.all {
		d := strings.ToLower(sg.Description)
		switch {
		case sg.key() == current:
		case strings.HasPrefix(d, q):
			prefix = append(prefix, sg)
		case strings.Contains(d, q):
			inner = append(inner, sg)
		}
	}
	shown := append(prefix, inner...)
	s.shown = shown[:min(len(shown), maxSuggestions)]
}

// Update handles a key while the dropdown is open, reporting whether it
// took it. enter, tab, and up are taken only with a row selected, so with
// none they move rows or submit as without the dropdown.
func (s *descSuggest) Update(k tea.KeyMsg) (PickResult, bool) {
	if !s.Open() {
		return PickEditing, false
	}
	switch k.String() {
	case "down", "ctrl+n":
		s.sel = min(s.sel+1, len(s.shown)-1)
	case "up", "ctrl+p":
		if s.sel < 0 {
			return PickEditing, false
		}
		s.sel--
	case "enter", "tab":
		if s.sel < 0 {
			return PickEditing, false
		}
		s.picked = s.shown[s.sel]
		s.Close()
		return PickPicked, true
	case "esc":
		s.Close()
		return PickCancelled, true
	default:
		return PickEditing, false
	}
	return PickEditing, true
}

// View renders the rows, width columns wide: the description on the left,
// cut first when space runs out, then its tags, muted, in the room left,
// and the project's name on the right in its colour.
func (s descSuggest) View(width int) string {
	w := width - 2 // the selection marker
	lines := make([]string, len(s.shown))
	for i, sg := range s.shown {
		p, hasProject := s.projects[sg.ProjectID]
		name := ""
		if sg.ProjectID != 0 && hasProject {
			name = theme.Truncate(p.Name, w/2)
		}
		gap := 0
		if name != "" {
			gap = 2
		}
		descW := w - lipgloss.Width(name) - gap
		marker, descStyle := "  ", lipgloss.NewStyle()
		if i == s.sel {
			marker, descStyle = "> ", theme.CursorStyle
		}
		desc := theme.Truncate(sg.Description, descW)
		plain, styled := desc, descStyle.Render(marker+desc)
		if t := theme.Tags(sg.Tags, descW-lipgloss.Width(desc)-1); t != "" {
			plain += " " + t
			styled += " " + theme.MutedStyle.Render(t)
		}
		line := styled
		if name != "" {
			pad := theme.Pad(w - lipgloss.Width(plain) - lipgloss.Width(name))
			line += pad + lipgloss.NewStyle().Foreground(lipgloss.Color(p.Color)).Render(name)
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// suggestWidth is the suggestion popup's outer width: the dialog's content
// width, since a row holds a description and a project name.
const suggestWidth = boxWidth - 4

// suggestPopup boxes the dropdown for overlaying under the description.
func suggestPopup(s descSuggest) string {
	content := s.View(theme.PanelInnerWidth(suggestWidth))
	return theme.Panel("suggestions", content, suggestWidth, len(s.shown)+2, true)
}
