package theme

import (
	"testing"
	"time"
)

func TestFormatClock(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "00:00:00"},
		{61 * time.Second, "00:01:01"},
		{3661 * time.Second, "01:01:01"},
		{26*time.Hour + 3*time.Minute, "26:03:00"},
	}
	for _, c := range cases {
		if got := FormatClock(c.d); got != c.want {
			t.Errorf("FormatClock(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestFormatTotal(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{37 * time.Minute, "37m"},
		{3*time.Hour + 45*time.Minute, "3h 45m"},
		{2 * time.Hour, "2h 00m"},
	}
	for _, c := range cases {
		if got := FormatTotal(c.d); got != c.want {
			t.Errorf("FormatTotal(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		s    string
		w    int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello", 4, "hel…"},
		{"hello", 1, "…"},
		{"hello", 0, ""},
		{"héllo wörld", 6, "héllo…"}, // rune-aware, not byte-aware
		{"日本語のメモ", 5, "日本…"},         // display width: each CJK rune is 2 cells
		{"日本語", 6, "日本語"},
	}
	for _, c := range cases {
		if got := Truncate(c.s, c.w); got != c.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", c.s, c.w, got, c.want)
		}
	}
}

func TestTags(t *testing.T) {
	cases := []struct {
		tags []string
		w    int
		want string
	}{
		{nil, 20, ""},
		{[]string{"bug", "deep-work"}, 20, "#bug #deep-work"},
		{[]string{"bug", "deep-work"}, 15, "#bug #deep-work"},
		{[]string{"bug", "deep-work"}, 14, "#bug +1"},
		{[]string{"bug", "deep-work", "meeting"}, 16, "#bug +2"},
		{[]string{"deep-work", "x"}, 6, "#d… +1"},
		{[]string{"deep-work", "x"}, 5, "#dee…"},
		{[]string{"deep-work"}, 6, "#deep…"},
		{[]string{"bug"}, 2, "#…"},
		{[]string{"bug"}, 1, ""},
	}
	for _, c := range cases {
		if got := Tags(c.tags, c.w); got != c.want {
			t.Errorf("Tags(%q, %d) = %q, want %q", c.tags, c.w, got, c.want)
		}
	}
}
