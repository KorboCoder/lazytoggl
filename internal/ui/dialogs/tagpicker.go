package dialogs

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// TagPicker is the checklist a tags row opens: a search line over a TagList
// of the known and chosen tags. space toggles, enter keeps the result, esc
// drops it. It takes every key while open; space toggles rather than types,
// so the search is one word, which a substring match needs anyway.
type TagPicker struct {
	search textinput.Model
	list   TagList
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
	case "enter":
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

func (p TagPicker) View() string {
	return p.search.View() + "\n" + p.list.View(pickerWidth)
}
