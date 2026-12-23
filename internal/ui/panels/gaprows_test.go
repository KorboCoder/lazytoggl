package panels

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// between is a stand-in gap rule: from below's stop to above's start, when
// that is at least 5 minutes. The real rule lives in package ui.
func between(above, below toggl.TimeEntry) (time.Time, time.Time, bool) {
	return below.Stop, above.Start, above.Start.Sub(below.Stop) >= 5*time.Minute
}

// gapList renders viewEntries with gap rows at width; the cursor sits on
// row cursor.
func gapList(t *testing.T, width, cursor int) []string {
	t.Helper()
	p := Entries{Cursor: cursor}
	view := p.View(BuildRows(viewEntries(), viewNow, between), viewProjects, viewNow, width, 20, false, true, ListFilter{})
	lines := strings.Split(ansi.Strip(view), "\n")
	for i, l := range lines {
		if w := lipgloss.Width(l); w != width {
			t.Fatalf("line %d is %d cells wide, want %d:\n%s", i, w, width, strings.Join(lines, "\n"))
		}
	}
	return lines
}

func TestBuildRowsAddsGapRows(t *testing.T) {
	rows := BuildRows(viewEntries(), viewNow, between)
	want := []RowKind{RowHeader, RowEntry, RowGap, RowEntry, RowHeader, RowEntry, RowHeader, RowEntry}
	if len(rows) != len(want) {
		t.Fatalf("rows = %d, want %d", len(rows), len(want))
	}
	for i, k := range want {
		if rows[i].Kind != k {
			t.Fatalf("rows[%d].Kind = %d, want %d", i, rows[i].Kind, k)
		}
	}
	if g := rows[2]; !g.From.Equal(at(14, 10, 15)) || !g.To.Equal(at(14, 11, 50)) {
		t.Fatalf("gap = %v–%v, want 10:15–11:50", g.From, g.To)
	}
	// The day total counts entries only: 10m running + 15m standup.
	if rows[0].Total != 25*time.Minute {
		t.Fatalf("today total = %v, want 25m", rows[0].Total)
	}
	if got := BuildRows(viewEntries(), viewNow, nil); len(got) != len(want)-1 {
		t.Fatalf("nil gap rule: rows = %d, want %d", len(got), len(want)-1)
	}
}

// The gap row sits indented under the descriptions, its range in the range
// column, and the duration column empty.
func TestGapRowAlignsWithRanges(t *testing.T) {
	lines := gapList(t, 120, 1)
	gap, standup := lineWith(t, lines, "untracked"), lineWith(t, lines, "Standup")
	if !strings.Contains(gap, "┄ 1h 35m untracked") {
		t.Fatalf("gap row = %q, want ┄ 1h 35m untracked", gap)
	}
	if c, d := col(gap, "┄"), col(standup, "Standup"); c != d+2 {
		t.Fatalf("gap label at column %d, want %d (two in from the description):\n%s\n%s", c, d+2, gap, standup)
	}
	if c, d := col(gap, "10:15–11:50"), col(standup, "10:00–10:15"); c != d {
		t.Fatalf("gap range at column %d, want the range column %d:\n%s\n%s", c, d, gap, standup)
	}
	if rest := strings.TrimSuffix(gap[strings.Index(gap, "11:50")+len("11:50"):], "│"); strings.TrimSpace(rest) != "" {
		t.Fatalf("gap row has text after its range: %q", gap)
	}
	if strings.Contains(gap, ">") {
		t.Fatalf("unselected gap row shows the cursor: %q", gap)
	}
	if sel := lineWith(t, gapList(t, 120, 2), "untracked"); !strings.Contains(sel, "> ") {
		t.Fatalf("selected gap row = %q, want the cursor", sel)
	}
}

// Without a range column the range follows the label while it fits; then
// the range drops, then " untracked".
func TestGapRowNarrow(t *testing.T) {
	cases := []struct {
		width         int
		want, without string
	}{
		{60, "┄ 1h 35m untracked  10:15–11:50", ""},
		{40, "┄ 1h 35m untracked", "10:15"},
		{26, "┄ 1h 35m", "untracked"},
	}
	for _, c := range cases {
		line := gapList(t, c.width, 1)[3]
		if !strings.Contains(line, c.want) {
			t.Errorf("%d columns: gap row = %q, want %q", c.width, line, c.want)
		}
		if c.without != "" && strings.Contains(line, c.without) {
			t.Errorf("%d columns: gap row = %q, want no %q", c.width, line, c.without)
		}
	}
}

// j/k stop on a gap row; jumps land on entries.
func TestMovesOverGapRows(t *testing.T) {
	rows := BuildRows(viewEntries(), viewNow, between) // 1 running, 2 gap, 3 standup
	p := Entries{Cursor: 1}
	p.Move(rows, 1)
	if p.Cursor != 2 {
		t.Fatalf("j from the running entry: cursor = %d, want the gap row 2", p.Cursor)
	}
	p.Day(rows, -1)
	if p.Cursor != 1 {
		t.Fatalf("[ from the gap row: cursor = %d, want the day's first entry 1", p.Cursor)
	}
	p.Cursor = 2
	p.Day(rows, 1)
	if rows[p.Cursor].Kind != RowEntry || p.Cursor != 5 {
		t.Fatalf("] from the gap row: cursor = %d, want yesterday's first entry 5", p.Cursor)
	}
	p.Bottom(rows)
	if rows[p.Cursor].Kind != RowEntry {
		t.Fatalf("G landed on row kind %d, want an entry", rows[p.Cursor].Kind)
	}
	p.Top(rows)
	if p.Cursor != 1 {
		t.Fatalf("g: cursor = %d, want 1", p.Cursor)
	}
}
