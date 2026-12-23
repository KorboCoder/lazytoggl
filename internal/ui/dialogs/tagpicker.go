package dialogs

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// TagPicker is the checklist a tags row opens: a search line over a TagList
// of the known and chosen tags. space toggles, enter keeps the result, esc
// drops it. Until something is toggled, enter first checks the highlighted
// row, so typing a name and enter adds it. It takes every key while open;
// space toggles rather than types, so the search is one word, which a
// substring match needs anyway.
type TagPicker struct {
	search  textinput.Model
	list    TagList
	toggled bool
}

func NewTagPicker(known, chosen []string) TagPicker {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "search or create"
	ti.CharLimit = 100
	ti.Width = pickerWidth - 3
	ti.Focus()
	return TagPicker{search: ti, list: NewTagList(known, chosen, true)}
}

// Tags is the checked tags: what enter keeps.
func (p TagPicker) Tags() []string { return p.list.Chosen() }

// Update reports PickPicked on enter (keep Tags) and PickCancelled on esc.
func (p TagPicker) Update(k tea.KeyMsg) (TagPicker, PickResult) {
	switch k.String() {
	case "up", "ctrl+p":
		p.list.Move(-1)
	case "down", "ctrl+n":
		p.list.Move(1)
	case " ":
		p.list.Toggle()
		p.toggled = true
	case "enter":
		if p.picksOnEnter() {
			p.list.Toggle()
		}
		return p, PickPicked
	case "esc":
		return p, PickCancelled
	default:
		before := p.search.Value()
		p.search, _ = p.search.Update(k)
		if v := p.search.Value(); v != before {
			p.list.SetQuery(v)
		}
	}
	return p, PickEditing
}

// picksOnEnter is whether enter checks the highlighted row: nothing was
// toggled yet and the row is unchecked. It never unchecks, so opening the
// checklist and pressing enter can't drop a tag.
func (p TagPicker) picksOnEnter() bool {
	o := p.list.Selected()
	return !p.toggled && o.Name != "" && !p.list.chosen[strings.ToLower(o.Name)]
}

// Help is the checklist's key hint, saying what enter will do.
func (p TagPicker) Help() string {
	if p.picksOnEnter() {
		return "space toggle · enter pick · esc cancel"
	}
	return "space toggle · enter done · esc cancel"
}

func (p TagPicker) View() string {
	return p.search.View() + "\n" + p.list.View(pickerWidth)
}
