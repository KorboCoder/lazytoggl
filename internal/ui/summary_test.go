package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
)

func (d *driver) resize(w, h int) {
	mm, _ := d.m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	d.m = mm.(Model)
}

// columnsOf returns the cells of every screen line from column from on, ANSI
// stripped: the Summary panel's region when from is width-SummaryWidth.
func columnsOf(view string, from int) []string {
	var out []string
	for _, l := range strings.Split(ansi.Strip(view), "\n") {
		out = append(out, ansi.TruncateLeft(l, from, ""))
	}
	return out
}

func TestSummaryPanelShowsWhenWide(t *testing.T) {
	d := newDriver(t)
	d.resize(140, 30)
	right := strings.Join(columnsOf(d.m.View(), 140-panels.SummaryWidth), "\n")
	if !strings.Contains(right, "╭─ Summary") || !strings.Contains(right, "Today · Tue, Jul 14") {
		t.Fatalf("no Summary panel on the right at 140 columns:\n%s", right)
	}
	if !strings.Contains(d.m.View(), "11:50–now") {
		t.Fatal("the list lost its range column beside the summary")
	}
	for _, l := range strings.Split(d.m.View(), "\n") {
		if w := ansi.StringWidth(l); w > 140 {
			t.Fatalf("line is %d cells wide at 140 columns: %q", w, ansi.Strip(l))
		}
	}

	d.resize(100, 30)
	if strings.Contains(d.m.View(), "Summary") {
		t.Fatal("Summary panel shows at 100 columns")
	}
}

func TestSummaryFollowsCursorDay(t *testing.T) {
	d := newDriver(t)
	d.resize(140, 30)
	d.keys("down", "down") // past today's finished entry onto yesterday's
	right := strings.Join(columnsOf(d.m.View(), 140-panels.SummaryWidth), "\n")
	if !strings.Contains(right, "Yesterday · Mon, Jul 13") || !strings.Contains(right, "Internal") {
		t.Fatalf("summary didn't follow the cursor to yesterday:\n%s", right)
	}
	if strings.Contains(right, "Today ·") {
		t.Fatalf("summary still shows today:\n%s", right)
	}
}
