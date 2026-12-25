package dialogs

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// inlineKind is which dropdown a description input has open.
type inlineKind int

const (
	inlineNone    inlineKind = iota
	inlineProject            // "@": the project list
	inlineTag                // "#": the tag list
)

// inlineTriggers maps the character that opens a dropdown to its kind.
var inlineTriggers = map[rune]inlineKind{'@': inlineProject, '#': inlineTag}

// inlinePick is what the dropdown picked: a project option or a tag name.
type inlinePick struct {
	kind    inlineKind
	project Option
	tag     string
}

// apply sets a picked project, or adds a picked tag to tags.
func (p inlinePick) apply(project *projectChoice, tags *[]string) {
	if p.kind == inlineTag {
		*tags = addTags(*tags, p.tag)
		return
	}
	*project = chose(p.project)
}

// addTags is tags with more added, normalized, never writing into tags'
// backing array (which may be an entry's).
func addTags(tags []string, more ...string) []string {
	return toggl.NormalizeTags(append(slices.Clip(tags), more...))
}

// pickList is what the shared list keys need from a list.
type pickList interface {
	Move(by int)
	Empty() bool
	SetQuery(q string)
}

// inlineSuggest is the inline dropdown of a description input: "@" at a word
// start opens the project list, "#" the tag list. The text after the
// trigger is its search, and picking removes that text. While open it owns
// enter, tab, esc, and the selection keys, so the dialog's own enter/esc
// never run; other keys still edit the description. One component holds
// both lists because it forwards text keys to the input, which only one may.
type inlineSuggest struct {
	projects    []toggl.Project
	tags        []string // the known tags
	kind        inlineKind
	trigger     rune
	at          int // rune index of the trigger
	projectList ProjectList
	tagList     TagList
	picked      inlinePick
}

func newInlineSuggest(projects []toggl.Project, tags []string) inlineSuggest {
	return inlineSuggest{projects: projects, tags: tags}
}

func (s inlineSuggest) Open() bool { return s.kind != inlineNone }

// Picked is what the last PickPicked chose.
func (s inlineSuggest) Picked() inlinePick { return s.picked }

func (s *inlineSuggest) list() pickList {
	if s.kind == inlineTag {
		return &s.tagList
	}
	return &s.projectList
}

// Update handles a key for the description input ti. While a dropdown is
// open it takes the list keys; any other key edits ti, then the dropdown
// opens or closes to match the text. hasProject offers "No project" and
// chosen hides the entry's tags when a dropdown opens. While closed, enter
// (and the dialog's other keys) are ignored here.
func (s *inlineSuggest) Update(ti *textinput.Model, k tea.KeyMsg, hasProject bool, chosen []string) (PickResult, tea.Cmd) {
	if s.Open() {
		if res, ok := listKey(s.list(), k); ok {
			switch res {
			case PickPicked:
				s.picked = inlinePick{kind: s.kind, project: s.projectList.Selected(), tag: s.tagList.Selected().Name}
				s.splice(ti)
				s.kind = inlineNone
			case PickCancelled:
				s.kind = inlineNone
			}
			return res, nil
		}
	} else if k.String() == "enter" {
		return PickEditing, nil
	}
	var cmd tea.Cmd
	*ti, cmd = ti.Update(k)
	runes := []rune(ti.Value())
	pos := ti.Position()
	if s.Open() {
		if s.at >= len(runes) || runes[s.at] != s.trigger || pos <= s.at {
			s.kind = inlineNone
		} else if q := string(runes[s.at+1 : pos]); s.kind == inlineTag && k.String() == " " && !s.someTagContains(q) {
			// A space ends a tag search ("Fix #123 flaky test") unless a
			// known tag has one there: tag names may contain spaces.
			s.kind = inlineNone
		} else {
			s.list().SetQuery(q)
		}
		return PickEditing, cmd
	}
	// Only a single typed trigger opens it: a paste containing one doesn't.
	if k.Type != tea.KeyRunes || len(k.Runes) != 1 {
		return PickEditing, cmd
	}
	r := k.Runes[0]
	kind, isTrigger := inlineTriggers[r]
	at := pos - 1
	if !isTrigger || at < 0 || runes[at] != r || (at > 0 && runes[at-1] != ' ') {
		return PickEditing, cmd
	}
	s.kind, s.trigger, s.at = kind, r, at
	if kind == inlineTag {
		s.tagList = NewTagList(s.tags, chosen, false)
	} else {
		s.projectList = NewProjectList(s.projects, hasProject)
	}
	return PickEditing, cmd
}

func (s inlineSuggest) someTagContains(q string) bool {
	q = strings.ToLower(q)
	return slices.ContainsFunc(s.tags, func(t string) bool { return strings.Contains(strings.ToLower(t), q) })
}

// splice removes the trigger and search from ti, joining what was around
// it with a single space (or none at either end), and leaves the cursor at
// the join.
func (s *inlineSuggest) splice(ti *textinput.Model) {
	runes := []rune(ti.Value())
	end := min(max(ti.Position(), s.at), len(runes))
	before := strings.TrimRight(string(runes[:s.at]), " ")
	after := strings.TrimLeft(string(runes[end:]), " ")
	value, cursor := before+after, len([]rune(before))
	if before != "" && after != "" {
		value, cursor = before+" "+after, cursor+1
	}
	ti.SetValue(value)
	ti.SetCursor(cursor)
}

// Popup boxes the open dropdown for overlaying under the description.
func (s inlineSuggest) Popup() string {
	if s.kind == inlineTag {
		return listPopup("tag", s.tagList.View(pickerWidth))
	}
	return listPopup("project", s.projectList.View(pickerWidth))
}
