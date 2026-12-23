package dialogs

import (
	"slices"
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
