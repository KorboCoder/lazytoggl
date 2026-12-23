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
		{[]string{"deep-work", "Bug", "bug"}, []string{"Bug", "deep-work"}},
		{[]string{"  meeting ", "Meeting", "alpha"}, []string{"alpha", "meeting"}},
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
