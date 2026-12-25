package dialogs

import (
	"slices"
	"strings"
	"testing"
)

func pickTags(t *testing.T, p TagPicker, keys ...string) (TagPicker, PickResult) {
	t.Helper()
	var res PickResult
	for _, k := range keys {
		p, res = p.Update(keyMsg(k))
	}
	return p, res
}

func TestTagPickerTogglesAndKeeps(t *testing.T) {
	p, res := pickTags(t, NewTagPicker(listTags, []string{"bug", "deep-work"}), "space", "enter")
	if res != PickPicked || !slices.Equal(p.Tags(), []string{"deep-work"}) {
		t.Fatalf("res %v tags %q, want picked [deep-work]", res, p.Tags())
	}
}

func TestTagPickerSearchThenToggle(t *testing.T) {
	p, _ := pickTags(t, NewTagPicker(listTags, nil), "m", "e", "e", "space")
	if !slices.Equal(p.Tags(), []string{"meeting"}) {
		t.Fatalf("tags = %q, want [meeting]", p.Tags())
	}
}

func TestTagPickerCreates(t *testing.T) {
	p, _ := pickTags(t, NewTagPicker(listTags, []string{"bug"}), "u", "r", "g", "down", "space")
	if !slices.Equal(p.Tags(), []string{"bug", "urg"}) {
		t.Fatalf("tags = %q, want [bug urg]", p.Tags())
	}
}

func TestTagPickerEscCancels(t *testing.T) {
	if _, res := pickTags(t, NewTagPicker(listTags, nil), "space", "esc"); res != PickCancelled {
		t.Fatalf("res = %v, want cancelled", res)
	}
}

func TestTagPickerEnterOnEmptyListKeeps(t *testing.T) {
	if _, res := pickTags(t, NewTagPicker(nil, nil), "enter"); res != PickPicked {
		t.Fatalf("res = %v, want picked", res)
	}
}

// Until something is toggled, enter checks the highlighted row before
// keeping, so typing a new name and enter adds it; it never unchecks one.
func TestTagPickerEnterChecksHighlightedUntilAToggle(t *testing.T) {
	p := NewTagPicker(listTags, nil)
	if !strings.Contains(p.Help(), "enter pick") {
		t.Fatalf("help = %q, want enter pick", p.Help())
	}
	p, res := pickTags(t, p, "u", "r", "g", "e", "n", "t", "enter")
	if res != PickPicked || !slices.Equal(p.Tags(), []string{"urgent"}) {
		t.Fatalf("res %v tags %q, want picked [urgent]", res, p.Tags())
	}

	p, _ = pickTags(t, NewTagPicker(listTags, nil), "space", "down")
	if !strings.Contains(p.Help(), "enter done") {
		t.Fatalf("help = %q after a toggle, want enter done", p.Help())
	}
	if p, _ = pickTags(t, p, "enter"); !slices.Equal(p.Tags(), []string{"bug"}) {
		t.Fatalf("tags = %q, want [bug]: after a toggle enter only keeps", p.Tags())
	}

	p = NewTagPicker(listTags, []string{"bug"})
	if !strings.Contains(p.Help(), "enter done") {
		t.Fatalf("help = %q on a checked row, want enter done", p.Help())
	}
	if p, _ = pickTags(t, p, "enter"); !slices.Equal(p.Tags(), []string{"bug"}) {
		t.Fatalf("tags = %q, want [bug] kept", p.Tags())
	}
}
