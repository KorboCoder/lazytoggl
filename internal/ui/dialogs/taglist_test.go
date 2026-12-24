package dialogs

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

var listTags = []string{"meeting", "bug", "deep-work"}

// tagLabels is what the list shows, one plain line per option, markers cut.
func tagLabels(l TagList) []string {
	var out []string
	for _, line := range strings.Split(ansi.Strip(l.View(30)), "\n") {
		out = append(out, strings.TrimSpace(strings.TrimPrefix(line, "> ")))
	}
	return out
}

func wantTagLabels(t *testing.T, l TagList, want ...string) {
	t.Helper()
	if got := tagLabels(l); !slices.Equal(got, want) {
		t.Fatalf("options = %q, want %q", got, want)
	}
}

func TestTagListKnownAZWithoutChosen(t *testing.T) {
	wantTagLabels(t, NewTagList(listTags, nil, false), "#bug", "#deep-work", "#meeting")
	wantTagLabels(t, NewTagList(listTags, []string{"bug"}, false), "#deep-work", "#meeting")
}

func TestTagListFiltersWithCreate(t *testing.T) {
	l := NewTagList(listTags, nil, false)
	l.SetQuery("DE")
	wantTagLabels(t, l, "#deep-work", `+ Create "#DE"`)
	l.SetQuery("  urgent ")
	wantTagLabels(t, l, `+ Create "#urgent"`)
	if o := l.Selected(); !o.Create || o.Name != "urgent" {
		t.Fatalf("selected = %+v, want create urgent", o)
	}
}

func TestTagListNoCreateOnExactName(t *testing.T) {
	l := NewTagList(listTags, []string{"meeting"}, false)
	l.SetQuery("Bug")
	wantTagLabels(t, l, "#bug")
	l.SetQuery("meeting")
	wantTagLabels(t, l, "#meeting already added")
	if !l.Empty() {
		t.Fatal("a list showing only a message must be empty")
	}
}

func TestTagListEmptyWithoutTags(t *testing.T) {
	wantTagLabels(t, NewTagList(nil, nil, false), "type a tag name")
}

func TestTagChecklistMarksAndToggles(t *testing.T) {
	l := NewTagList(listTags, []string{"bug", "legacy"}, true)
	wantTagLabels(t, l, "[x] #bug", "[ ] #deep-work", "[x] #legacy", "[ ] #meeting")
	l.Toggle() // bug off
	l.Move(1)
	l.Toggle() // deep-work on
	if got := l.Chosen(); !slices.Equal(got, []string{"deep-work", "legacy"}) {
		t.Fatalf("chosen = %q, want [deep-work legacy]", got)
	}
}

func TestTagChecklistCreateAddsChecked(t *testing.T) {
	l := NewTagList(listTags, nil, true)
	l.SetQuery("urgent")
	wantTagLabels(t, l, `+ Create "#urgent"`)
	l.Toggle()
	wantTagLabels(t, l, "[x] #urgent")
	if got := l.Chosen(); !slices.Equal(got, []string{"urgent"}) {
		t.Fatalf("chosen = %q, want [urgent]", got)
	}
}

func TestTagListScrollsToSelection(t *testing.T) {
	var many []string
	for _, c := range "abcdefghij" {
		many = append(many, string(c))
	}
	l := NewTagList(many, nil, false)
	for range 7 {
		l.Move(1)
	}
	got := tagLabels(l)
	if len(got) != listRows || got[len(got)-1] != "#h" {
		t.Fatalf("view = %q, want %d rows ending at #h", got, listRows)
	}
}

// Toggl keeps Bug and bug as two tags, so the checklist does too, and a
// case variant of a known tag still offers that tag rather than a create.
func TestTagListCaseVariants(t *testing.T) {
	l := NewTagList([]string{"bug"}, []string{"Bug", "bug"}, true)
	wantTagLabels(t, l, "[x] #Bug", "[x] #bug")
	l.Move(1)
	l.Toggle()
	wantTagLabels(t, l, "[x] #Bug", "[ ] #bug")
	if got := l.Chosen(); !slices.Equal(got, []string{"Bug"}) {
		t.Fatalf("chosen = %q, want [Bug]", got)
	}

	d := NewTagList([]string{"bug"}, []string{"Bug"}, false)
	d.SetQuery("BUG")
	wantTagLabels(t, d, "#bug")
}
