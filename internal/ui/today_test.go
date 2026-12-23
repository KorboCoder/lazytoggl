package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// timerText is the Timer panel's content line, ANSI stripped.
func (d *driver) timerText() string { return ansi.Strip(d.screenLine(1)) }

// The fixtures' today: the running entry's 10 minutes and Standup's 15.
func TestTimerTodayTotal(t *testing.T) {
	d := newDriver(t)
	if line := d.timerText(); !strings.Contains(line, "since 11:50 · today 25m") {
		t.Fatalf("timer = %q, want since 11:50 · today 25m", line)
	}

	mm, _ := d.m.Update(tickMsg(fixedNow.Add(time.Minute)))
	d.m = mm.(Model)
	if line := d.timerText(); !strings.Contains(line, "today 26m") {
		t.Fatalf("timer = %q a minute later, want today 26m", line)
	}

	d.keys("/", "stand", "enter")
	if line := d.timerText(); !strings.Contains(line, "today 26m") {
		t.Fatalf("timer = %q under /stand, want today's total over every entry", line)
	}
	d.key("esc")

	// Idle: the fixtures without the running entry leave Standup's 15m.
	// (A stop through the mock would hand back the mock's own copy of ID1.)
	d.feed(dataLoadedMsg{entries: fixtureEntries()[1:]})
	if line := d.timerText(); !strings.Contains(line, "no timer running — press c to start · today 15m") {
		t.Fatalf("idle timer = %q, want the hint and today 15m", line)
	}
}

func TestTimerTodayTotalOnNarrowTerminal(t *testing.T) {
	d := newDriver(t)
	mm, _ := d.m.Update(tea.WindowSizeMsg{Width: 60, Height: 30})
	d.m = mm.(Model)
	if line := d.timerText(); !strings.Contains(line, "today 25m") || strings.Contains(line, "since") {
		t.Fatalf("timer at 60 columns = %q, want today 25m and no since", line)
	}
}
