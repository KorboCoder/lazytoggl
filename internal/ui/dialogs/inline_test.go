package dialogs

import (
	"slices"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// atHarness is a description input with an inline dropdown, driven the way
// a dialog drives it: every key goes to the dropdown, which forwards text
// keys to the input. chosen are the entry's tags.
type atHarness struct {
	t      *testing.T
	ti     textinput.Model
	s      inlineSuggest
	res    PickResult
	chosen []string
}

func newAtHarness(t *testing.T, value string) *atHarness {
	ti := textinput.New()
	ti.SetValue(value)
	ti.CursorEnd()
	ti.Focus()
	return &atHarness{t: t, ti: ti, s: newInlineSuggest(listProjects, listTags)}
}

func (h *atHarness) keys(ks ...string) {
	for _, k := range ks {
		h.res, _ = h.s.Update(&h.ti, keyMsg(k), false, h.chosen)
	}
}

func (h *atHarness) wantOpen(open bool) {
	h.t.Helper()
	if h.s.Open() != open {
		h.t.Fatalf("open = %v, want %v (value %q)", h.s.Open(), open, h.ti.Value())
	}
}

func (h *atHarness) wantValue(v string) {
	h.t.Helper()
	if h.ti.Value() != v {
		h.t.Fatalf("value = %q, want %q", h.ti.Value(), v)
	}
}

func TestInlineAtOpensAtWordStart(t *testing.T) {
	h := newAtHarness(t, "")
	h.keys("@")
	h.wantOpen(true)
	g := newAtHarness(t, "fix ")
	g.keys("@")
	g.wantOpen(true)
}

func TestInlineAtIgnoresAtInsideWord(t *testing.T) {
	h := newAtHarness(t, "mail me")
	h.keys("@")
	h.wantOpen(false)
	h.wantValue("mail me@")
}

func TestInlineAtIgnoresPastedAt(t *testing.T) {
	h := newAtHarness(t, "")
	h.res, _ = h.s.Update(&h.ti, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" @acme")}, false, nil)
	h.wantOpen(false)
	h.wantValue(" @acme")
}

func TestInlineAtQueryFollowsTyping(t *testing.T) {
	h := newAtHarness(t, "fix ")
	h.keys("@", "i", "n")
	if o := h.s.projectList.Selected(); o.Project.Name != "Internal" {
		t.Fatalf("selected = %+v, want Internal for @in", o)
	}
	h.keys("space", "x") // spaces are part of the search
	h.wantOpen(true)
	if o := h.s.projectList.Selected(); o.Kind != OptionCreate || o.Name != "in x" {
		t.Fatalf("selected = %+v, want create \"in x\"", o)
	}
}

func TestInlineAtClosesOnBackspaceOverAt(t *testing.T) {
	h := newAtHarness(t, "fix ")
	h.keys("@", "a", "backspace")
	h.wantOpen(true)
	h.keys("backspace")
	h.wantOpen(false)
	h.wantValue("fix ")
}

func TestInlineAtClosesWhenCursorLeaves(t *testing.T) {
	h := newAtHarness(t, "x ")
	h.keys("@", "a", "c", "left", "left")
	h.wantOpen(true) // cursor right after the @
	h.keys("left")
	h.wantOpen(false)
}

func TestInlineAtPickSplicesText(t *testing.T) {
	h := newAtHarness(t, "fix login bug ")
	h.keys("@", "i", "n", "t", "enter")
	if h.res != PickPicked || h.s.Picked().project.Project.Name != "Internal" {
		t.Fatalf("res %v picked %+v, want Internal", h.res, h.s.Picked())
	}
	h.wantOpen(false)
	h.wantValue("fix login bug")
}

func TestInlineAtPickInTheMiddle(t *testing.T) {
	h := newAtHarness(t, "fix  bug")
	h.ti.SetCursor(4) // between the two spaces
	h.keys("@", "a", "c", "m", "e", "tab")
	h.wantValue("fix bug")
	if h.ti.Position() != 4 {
		t.Fatalf("cursor = %d, want 4 (where the @ was)", h.ti.Position())
	}
}

func TestInlineAtPickAtStartOfText(t *testing.T) {
	h := newAtHarness(t, "")
	h.keys("@", "a", "c", "m", "e", "enter")
	h.wantValue("")
	if h.s.Picked().project.Project.Name != "ACME" {
		t.Fatalf("picked = %+v, want ACME", h.s.Picked())
	}
}

func TestInlineAtEscKeepsText(t *testing.T) {
	h := newAtHarness(t, "")
	h.keys("@", "a", "c", "m", "esc")
	if h.res != PickCancelled {
		t.Fatalf("res = %v, want cancelled", h.res)
	}
	h.wantOpen(false)
	h.wantValue("@acm")
}

func TestInlineAtConsumesEnterAndEsc(t *testing.T) {
	h := newAtHarness(t, "x ")
	h.keys("@", "down", "up")
	h.wantValue("x @") // selection keys don't reach the input
	h.keys("enter")
	if h.res != PickPicked {
		t.Fatalf("enter while open = %v, want picked", h.res)
	}
	// Closed again: enter belongs to the dialog, so the suggester ignores it.
	h.keys("enter")
	if h.res != PickEditing || h.s.Open() {
		t.Fatalf("enter while closed = %v open %v, want ignored", h.res, h.s.Open())
	}
}

func TestHashOpensTagListAtWordStart(t *testing.T) {
	h := newAtHarness(t, "fix ")
	h.keys("#")
	h.wantOpen(true)
	if h.s.kind != inlineTag {
		t.Fatalf("kind = %v, want the tag list", h.s.kind)
	}
	g := newAtHarness(t, "issue")
	g.keys("#")
	g.wantOpen(false)
	g.wantValue("issue#")
}

func TestHashPickAddsTagAndSplices(t *testing.T) {
	h := newAtHarness(t, "fix ")
	h.keys("#", "b", "u", "enter")
	if h.res != PickPicked || h.s.Picked() != (inlinePick{kind: inlineTag, project: Option{Kind: -1}, tag: "bug"}) {
		t.Fatalf("res %v picked %+v, want tag bug", h.res, h.s.Picked())
	}
	h.wantOpen(false)
	h.wantValue("fix")
}

func TestHashCreatesNewTag(t *testing.T) {
	h := newAtHarness(t, "")
	h.keys("#", "u", "r", "g", "tab")
	if got := h.s.Picked().tag; got != "urg" {
		t.Fatalf("picked tag = %q, want urg", got)
	}
	h.wantValue("")
}

func TestHashHidesChosenTags(t *testing.T) {
	h := newAtHarness(t, "")
	h.chosen = []string{"bug"}
	h.keys("#", "b", "u", "g")
	if !h.s.tagList.Empty() {
		t.Fatalf("options for a chosen tag = %+v, want none", h.s.tagList.options)
	}
	h.keys("enter") // nothing to pick: stays open, text kept
	h.wantOpen(true)
	h.wantValue("#bug")
}

func TestHashEscKeepsText(t *testing.T) {
	h := newAtHarness(t, "Fix ")
	h.keys("#", "1", "2", "esc")
	h.wantOpen(false)
	h.wantValue("Fix #12")
}

// A space ends the search, keeping the text, so an issue ref like #123
// stays in the description; a tag whose name has the space keeps it open.
func TestHashSpaceClosesUnlessATagHasIt(t *testing.T) {
	h := newAtHarness(t, "Fix ")
	h.keys("#", "1", "2", "3", "space", "f")
	h.wantOpen(false)
	h.wantValue("Fix #123 f")

	g := newAtHarness(t, "")
	g.s = newInlineSuggest(listProjects, []string{"bug", "Deep work"})
	g.keys("#", "d", "e", "e", "p", "space")
	g.wantOpen(true)
	g.keys("w", "enter")
	if p := g.s.Picked(); p.tag != "Deep work" {
		t.Fatalf("picked = %+v, want tag Deep work", p)
	}
}

func TestHashBackspaceClosesAndAtStillWorks(t *testing.T) {
	h := newAtHarness(t, "")
	h.keys("#", "backspace")
	h.wantOpen(false)
	h.keys("@", "a", "c", "m", "e", "enter")
	if p := h.s.Picked(); p.kind != inlineProject || p.project.Project.Name != "ACME" {
		t.Fatalf("picked = %+v, want project ACME", p)
	}
}

func TestPickApply(t *testing.T) {
	orig := make([]string, 1, 4)
	orig[0] = "meeting"
	tags := orig
	var project projectChoice
	inlinePick{kind: inlineTag, tag: "bug"}.apply(&project, &tags)
	if !slices.Equal(tags, []string{"bug", "meeting"}) || orig[:2][1] != "" {
		t.Fatalf("tags = %q (orig backing %q), want [bug meeting] and orig untouched", tags, orig[:2])
	}
	inlinePick{kind: inlineProject, project: Option{Kind: OptionCreate, Name: "x"}}.apply(&project, &tags)
	if project != (projectChoice{NewName: "x"}) {
		t.Fatalf("project = %+v, want new x", project)
	}
}
