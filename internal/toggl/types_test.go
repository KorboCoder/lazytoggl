package toggl

import (
	"slices"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	cases := []struct {
		in, want []string
	}{
		{nil, nil},
		{[]string{" ", ""}, nil},
		// Toggl keeps names that differ only in case as separate tags.
		{[]string{"deep-work", "bug", "Bug", "bug"}, []string{"Bug", "bug", "deep-work"}},
		{[]string{"  meeting ", "Meeting", "alpha", "meeting"}, []string{"alpha", "Meeting", "meeting"}},
		{[]string{"b", "A", "c"}, []string{"A", "b", "c"}},
	}
	for _, c := range cases {
		if got := NormalizeTags(c.in); !slices.Equal(got, c.want) {
			t.Errorf("NormalizeTags(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeTagsLeavesInputAlone(t *testing.T) {
	in := []string{"b", "a"}
	NormalizeTags(in)
	if !slices.Equal(in, []string{"b", "a"}) {
		t.Fatalf("input changed to %q", in)
	}
}
