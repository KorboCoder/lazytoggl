package dialogs

import (
	"strings"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

// TagOption is one row of a tag list: a tag, or one to create.
type TagOption struct {
	Name   string
	Create bool
}

// TagList is the tag list shared by the inline # dropdown and the tags
// checklist: known tags A-Z, substring filtering, the create option,
// selection, and its view. The dropdown leaves out the entry's chosen tags;
// the checklist lists them too, marked, and toggles them.
type TagList struct {
	known     []string        // NormalizeTags'd; in a checklist, chosen ones too
	chosen    map[string]bool // chosen tags; Bug and bug are two, as in Toggl
	checklist bool
	query     string
	options   []TagOption
	sel       int
	offset    int
}

func NewTagList(known, chosen []string, checklist bool) TagList {
	l := TagList{chosen: map[string]bool{}, checklist: checklist}
	for _, t := range chosen {
		l.chosen[strings.TrimSpace(t)] = true
	}
	if checklist {
		known = append(append([]string(nil), known...), chosen...)
	}
	l.known = toggl.NormalizeTags(known)
	l.rebuild()
	return l
}

// SetQuery filters the list and puts the selection back on the first option.
func (l *TagList) SetQuery(q string) {
	l.query = q
	l.sel, l.offset = 0, 0
	l.rebuild()
}

func (l *TagList) rebuild() {
	l.options = l.options[:0]
	q := strings.ToLower(strings.TrimSpace(l.query))
	// A name equal to a known or chosen tag ignoring case offers that tag,
	// never a create: lazytoggl doesn't make a second spelling itself.
	exact := false
	for _, t := range l.known {
		lt := strings.ToLower(t)
		exact = exact || lt == q
		if (l.checklist || !l.chosen[t]) && strings.Contains(lt, q) {
			l.options = append(l.options, TagOption{Name: t})
		}
	}
	for t, on := range l.chosen {
		exact = exact || (on && strings.ToLower(t) == q)
	}
	if q != "" && !exact {
		l.options = append(l.options, TagOption{Name: strings.TrimSpace(l.query), Create: true})
	}
}

// Move steps the selection, stopping at either end.
func (l *TagList) Move(by int) {
	if len(l.options) == 0 {
		return
	}
	l.sel = max(0, min(len(l.options)-1, l.sel+by))
	if l.sel < l.offset {
		l.offset = l.sel
	}
	if l.sel >= l.offset+listRows {
		l.offset = l.sel - listRows + 1
	}
}

func (l TagList) Empty() bool { return len(l.options) == 0 }

// Selected is the highlighted option; the zero TagOption when empty.
func (l TagList) Selected() TagOption {
	if l.Empty() {
		return TagOption{}
	}
	return l.options[l.sel]
}

// Toggle flips the selected tag in a checklist; on the create option it
// adds the new tag, checked, as an ordinary row.
func (l *TagList) Toggle() {
	o := l.Selected()
	if o.Name == "" {
		return
	}
	l.chosen[o.Name] = !l.chosen[o.Name]
	if o.Create {
		l.known = toggl.NormalizeTags(append(l.known, o.Name))
		l.rebuild()
	}
}

// Chosen is the checked tags, normalized.
func (l TagList) Chosen() []string {
	var out []string
	for _, t := range l.known {
		if l.chosen[t] {
			out = append(out, t)
		}
	}
	return out
}

func (l TagList) label(o TagOption) string {
	switch {
	case o.Create:
		return `+ Create "#` + o.Name + `"`
	case !l.checklist:
		return "#" + o.Name
	case l.chosen[o.Name]:
		return "[x] #" + o.Name
	}
	return "[ ] #" + o.Name
}

// View renders up to listRows options, width columns wide, with a marker on
// the selection, or why there is nothing to pick.
func (l TagList) View(width int) string {
	if l.Empty() {
		msg := "type a tag name"
		if q := strings.TrimSpace(l.query); q != "" {
			msg = "#" + q + " already added"
		}
		return theme.MutedStyle.Render(theme.Truncate(msg, width))
	}
	end := min(len(l.options), l.offset+listRows)
	lines := make([]string, 0, end-l.offset)
	for i := l.offset; i < end; i++ {
		label := theme.Truncate(l.label(l.options[i]), width-2)
		if i == l.sel {
			lines = append(lines, theme.CursorStyle.Render("> "+label))
			continue
		}
		lines = append(lines, "  "+label)
	}
	return strings.Join(lines, "\n")
}

// knownTags is the distinct tags of entries, normalized: what the dropdown
// and the checklist offer, without asking Toggl for its tags.
func knownTags(entries []toggl.TimeEntry) []string {
	var all []string
	for _, e := range entries {
		all = append(all, e.Tags...)
	}
	return toggl.NormalizeTags(all)
}

// tagsLabel is how tags read on a tags row and in the review, w cells at
// most.
func tagsLabel(tags []string, w int) string {
	if len(tags) == 0 {
		return "(none)"
	}
	return theme.Tags(tags, w)
}

// rowValueWidth is the room a form row leaves its value: the box's inner
// width less the marker and the padded label.
const rowValueWidth = boxWidth - 4 - 2 - 11
