package ui

// Every screen fits the terminal: no line wider than it, and from minHeight
// up no more lines than it is tall, across widths, heights, and the states
// that widen rows.

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// longDriver has a timer running for 101 hours, long descriptions, long
// project names, one of them wide (CJK), and long tag lists.
func longDriver(t *testing.T) *driver {
	d := newDriver(t)
	d.m.projects[101] = toggl.Project{ID: 101, Name: "A client with a very long project name", Color: "#e36a00", Active: true}
	d.m.projects[102] = toggl.Project{ID: 102, Name: "日本語のとても長いプロジェクト名", Color: "#2da608", Active: true}
	for i := range d.m.entries {
		e := &d.m.entries[i]
		switch e.ID {
		case 1:
			e.Start = fixedNow.Add(-101 * time.Hour)
			e.Description = "A timer left running over a long weekend by accident, with a long note"
			e.Tags = []string{"a-rather-long-tag-name-for-the-week", "deep-work"}
		case 2:
			e.Tags = []string{"meeting", "recurring", "team-wide-sync", "タグ"}
		case 3:
			e.Description = "週次の振り返りとロードマップの見直しミーティング"
			e.Tags = []string{"バグ", "deep-work"}
		}
	}
	return d
}

// minHeight is the shortest terminal the layout fits: the Timer panel, the
// Entries panel's floor of 5 rows (entriesHeight), status, and help.
const minHeight = timerH + 5 + 2

func TestViewFitsTerminal(t *testing.T) {
	// minWidth is where a state starts being checked: dialogs keep their
	// fixed 56-column box on a narrower terminal.
	minWidth := map[string]int{
		"long, start dialog with suggestions": 56,
		"long, start dialog tag dropdown":     56,
		"long, start dialog tag checklist":    56,
		"long, edit dialog tag checklist":     56,
		"long, edit review of tags":           56,
	}
	states := map[string]func(*testing.T) *driver{
		"fixtures": newDriver,
		"long":     longDriver,
		"gap row selected": func(t *testing.T) *driver {
			d := newDriver(t)
			d.key("j")
			d.wantGapSelected()
			return d
		},
		"long, filter typed": func(t *testing.T) *driver {
			d := longDriver(t)
			d.key("/")
			d.typeText("a very long filter query that will not fit the title")
			return d
		},
		"long, filter applied": func(t *testing.T) *driver {
			d := longDriver(t)
			d.key("/")
			d.typeText("a")
			d.key("enter")
			return d
		},
		"long, error popup": func(t *testing.T) *driver {
			d := longDriver(t)
			d.feed(errMsg{errors.New("toggl: request failed (500): upstream unavailable, try again in a moment")})
			return d
		},
		"long, start dialog with suggestions": func(t *testing.T) *driver {
			d := longDriver(t)
			d.keys("c", "a")
			return d
		},
		"long, filter by tag": func(t *testing.T) *driver {
			d := longDriver(t)
			d.key("/")
			d.typeText("#deep")
			d.key("enter")
			return d
		},
		"long, start dialog tag dropdown": func(t *testing.T) *driver {
			d := longDriver(t)
			d.keys("c", "#")
			return d
		},
		"long, start dialog tag checklist": func(t *testing.T) *driver {
			d := longDriver(t)
			d.keys("c", "tab", "tab", "enter")
			return d
		},
		"long, edit dialog tag checklist": func(t *testing.T) *driver {
			d := longDriver(t)
			d.keys("e", "shift+tab", "enter")
			return d
		},
		"long, edit review of tags": func(t *testing.T) *driver {
			d := longDriver(t)
			d.keys("e", "shift+tab", "enter")
			d.typeText("another-long-new-tag")
			d.keys(" ", "enter", "esc")
			return d
		},
		"long, help": func(t *testing.T) *driver {
			d := longDriver(t)
			d.key("?")
			return d
		},
	}
	for name, build := range states {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fitsTerminal(t, build(t), max(40, minWidth[name]))
		})
	}
}

// fitsTerminal renders d at every width from minW to 220 and heights 8, 14,
// and 30.
func fitsTerminal(t *testing.T, d *driver, minW int) {
	for _, h := range []int{8, 14, 30} {
		for w := minW; w <= 220; w++ {
			mm, _ := d.m.Update(tea.WindowSizeMsg{Width: w, Height: h})
			d.m = mm.(Model)
			lines := strings.Split(d.m.View(), "\n")
			// Below minHeight the Entries panel keeps its 5-row floor.
			if h >= minHeight && len(lines) > h {
				t.Fatalf("%dx%d: %d lines:\n%s", w, h, len(lines), d.m.View())
			}
			for i, l := range lines {
				if lw := lipgloss.Width(l); lw > w {
					t.Fatalf("%dx%d: line %d is %d cells:\n%s", w, h, i, lw, numbered(lines))
				}
			}
		}
	}
}

func numbered(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		fmt.Fprintf(&b, "%2d %s\n", i, l)
	}
	return b.String()
}
