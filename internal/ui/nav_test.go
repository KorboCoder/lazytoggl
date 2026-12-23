package ui

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// burst is keys arriving in one read (tmux send-keys, a slow SSH link, key
// repeat), which Bubble Tea delivers as a single multi-rune KeyRunes msg.
func burst(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestBurstOfKeysActsAsEachKey(t *testing.T) {
	d := newDriver(t)
	d.press(burst("jjj")) // running ID1 -> gap row -> Standup -> Yesterday task
	if id, _ := d.m.selectedID(); id != 3 {
		t.Fatalf("selected = %d after a \"jjj\" burst, want 3 (three moves down)", id)
	}
	d.press(burst("kkk"))
	if id, _ := d.m.selectedID(); id != 1 {
		t.Fatalf("selected = %d after a \"kkk\" burst, want 1", id)
	}

	// A held key, and a mix of navigation keys, act as the same keys
	// pressed one at a time.
	for burstKeys, keys := range map[string][]string{"jjj": {"j", "j", "j"}, "Gk]": {"G", "k", "]"}, "jjk": {"j", "j", "k"}} {
		got, want := newDriver(t), newDriver(t)
		got.press(burst(burstKeys))
		want.keys(keys...)
		if got.selected() != want.selected() || want.selected() == 1 {
			t.Fatalf("selected = %d after %q as one msg, want %d (not 1) as pressed one at a time",
				got.selected(), burstKeys, want.selected())
		}
	}
}

// Without bracketed paste, pasted words arrive as multi-rune msgs too.
// Unless one is a key repeated or only navigation keys, it is text: no key
// acts. (Bubble Tea sends a space as its own key, so that still acts.)
func TestBurstOfTextIsNotKeys(t *testing.T) {
	for _, text := range []string{"do the thing", "quit or refresh"} {
		d := newDriver(t)
		before := d.mock.Calls("RecentEntries")
		d.press(burst(text))
		if id := d.selected(); id != 1 || d.m.pending != nil || d.m.quitting || d.m.dialog != nil || d.m.filtering {
			t.Fatalf("%q: selected %d, pending %v, quitting %v, dialog %v, filtering %v; want nothing to act",
				text, id, d.m.pending, d.m.quitting, d.m.dialog != nil, d.m.filtering)
		}
		for _, m := range []string{"Stop", "Start", "Update", "Delete"} {
			if n := d.mock.Calls(m); n != 0 {
				t.Errorf("%q: %s called %d times, want 0", text, m, n)
			}
		}
		if n := d.mock.Calls("RecentEntries"); n != before {
			t.Errorf("%q: refreshed (%d -> %d entries fetches)", text, before, n)
		}
	}
}

// A paste is text, not keys: outside a text input it does nothing.
func TestPasteOutsideInputIsNotKeys(t *testing.T) {
	d := newDriver(t)
	d.press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("jjd"), Paste: true})
	if id, _ := d.m.selectedID(); id != 1 || d.m.pending != nil {
		t.Fatalf("selected = %d, pending = %v after a paste, want the paste ignored", id, d.m.pending)
	}
}

// Inside a dialog a burst stays one msg: pasted or fast-typed text goes in
// whole.
func TestBurstInDialogStaysText(t *testing.T) {
	d := newDriver(t)
	d.key("c")
	d.press(burst("qjd"))
	d.dialogContains("qjd")
	d.press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" pasted"), Paste: true})
	d.dialogContains("qjd pasted")
}

func (d *driver) selected() int64 {
	d.t.Helper()
	id, _ := d.m.selectedID()
	return id
}

func (d *driver) wantSelected(id int64) {
	d.t.Helper()
	if got := d.selected(); got != id {
		d.t.Fatalf("selected = %d, want %d", got, id)
	}
}

// manyEntries is 4 days of 10 back-to-back entries each (so no gap rows),
// IDs 100+ newest first: rows are a header every 11 rows, so the list
// scrolls at 100×30 (23 rows fit).
func manyEntries() []toggl.TimeEntry {
	var out []toggl.TimeEntry
	id := int64(100)
	for day := 0; day < 4; day++ {
		end := time.Date(2026, 7, 14-day, 18, 0, 0, 0, time.Local)
		if day == 0 {
			end = fixedNow
		}
		for i := 0; i < 10; i++ {
			start := end.Add(-time.Duration(i+1) * 20 * time.Minute)
			out = append(out, toggl.TimeEntry{ID: id, WorkspaceID: 1, Description: fmt.Sprintf("task %d", id),
				Start: start, Stop: start.Add(20 * time.Minute), Duration: 1200})
			id++
		}
	}
	return out
}

func newManyDriver(t *testing.T) *driver {
	t.Helper()
	d := newDriver(t)
	d.feed(dataLoadedMsg{entries: manyEntries()})
	d.wantSelected(100)
	return d
}

func TestJumpKeys(t *testing.T) {
	d := newDriver(t)
	d.key("G")
	d.wantSelected(3)
	d.key("g")
	d.wantSelected(1)
	d.key("end")
	d.wantSelected(3)
	d.key("home")
	d.wantSelected(1)

	// From the Timer panel they move the list, as j / k do.
	d.keys("tab", "G")
	d.wantSelected(3)
	if d.m.focus != focusTimer {
		t.Fatal("a list jump moved focus off the Timer panel")
	}
}

func TestHalfPageKeys(t *testing.T) {
	d := newManyDriver(t)
	// 23 rows fit, so half a page is 11 rows: row 1 -> 12, the second day's
	// first entry (row 11 is its header).
	d.key("ctrl+d")
	d.wantSelected(110)
	d.key("pgdown") // row 23, past the third day's header at 22
	d.wantSelected(120)
	d.key("ctrl+u")
	d.wantSelected(110)
	d.key("pgup") // row 1: the top header snaps back onto the first entry
	d.wantSelected(100)
}

func TestDayJumpKeys(t *testing.T) {
	d := newDriver(t)
	d.key("]")
	d.wantSelected(3) // Yesterday's first entry
	d.key("]")
	d.wantSelected(3) // no older day: stays
	d.key("[")
	d.wantSelected(1) // already on Yesterday's first: Today's first
	d.keys("j", "[")
	d.wantSelected(1) // inside Today: its first entry
}

func TestJumpKeysUnderFilter(t *testing.T) {
	d := newDriver(t)
	d.keys("/", "an", "enter") // "Writing project plan" and "Standup"
	d.key("G")
	d.wantSelected(2)
	d.key("g")
	d.wantSelected(1)
	d.key("]")
	d.wantSelected(1) // the only listed day
}

// screenLine is line y of the rendered app, ANSI stripped.
func (d *driver) screenLine(y int) string {
	return strings.Split(ansi.Strip(d.m.View()), "\n")[y]
}

// listTop is the screen line of the Entries panel's first row.
const listTop = 4

func TestMovingUpKeepsView(t *testing.T) {
	d := newManyDriver(t)
	for i := 0; i < 30; i++ {
		d.key("j")
	}
	top := d.screenLine(listTop)
	d.key("k")
	if got := d.screenLine(listTop); got != top {
		t.Fatalf("k inside the view scrolled it:\nnow %q\nwas %q", got, top)
	}
}

func (d *driver) mouse(x, y int, button tea.MouseButton) {
	d.t.Helper()
	mm, cmd := d.m.Update(tea.MouseMsg{X: x, Y: y, Button: button, Action: tea.MouseActionPress})
	d.m = mm.(Model)
	d.exec(cmd)
}

func (d *driver) click(x, y int) { d.t.Helper(); d.mouse(x, y, tea.MouseButtonLeft) }

func TestClickSelectsEntry(t *testing.T) {
	d := newDriver(t)
	d.key("tab")
	d.click(10, listTop+5) // row 5: "Yesterday task"
	d.wantSelected(3)
	if d.m.focus != focusEntries {
		t.Fatal("clicking an entry didn't focus the Entries panel")
	}

	d.key("tab")
	d.click(10, listTop+4) // the Yesterday header: focus only
	d.wantSelected(3)
	if d.m.focus != focusEntries {
		t.Fatal("clicking a header didn't focus the Entries panel")
	}
}

func TestClickTimerFocuses(t *testing.T) {
	d := newDriver(t)
	d.click(50, 1)
	if d.m.focus != focusTimer {
		t.Fatal("clicking the Timer panel didn't focus it")
	}
	d.wantSelected(1)
}

func TestWheelMovesSelection(t *testing.T) {
	d := newDriver(t)
	d.mouse(10, listTop, tea.MouseButtonWheelDown)
	d.wantGapSelected()
	d.mouse(10, listTop, tea.MouseButtonWheelDown)
	d.wantSelected(2)
	d.mouse(10, listTop, tea.MouseButtonWheelDown)
	d.wantSelected(3)
	d.mouse(10, listTop, tea.MouseButtonWheelUp)
	d.wantSelected(2)
}

// clickRowCheck clicks screen line y and checks the entry selected is the
// one drawn there.
func clickRowCheck(t *testing.T, d *driver, x, y int) {
	t.Helper()
	drawn := d.screenLine(y)
	d.click(x, y)
	e, _ := d.entryByID(d.selected())
	if !strings.Contains(drawn, e.Description) {
		t.Fatalf("clicked %q, selected %q", drawn, e.Description)
	}
}

func TestClickAfterScrolling(t *testing.T) {
	d := newManyDriver(t)
	d.key("G")
	if strings.Contains(d.screenLine(listTop), "Today") {
		t.Fatal("setup: the list didn't scroll")
	}
	clickRowCheck(t, d, 10, listTop+2)
	clickRowCheck(t, d, 10, listTop+15)
}

func TestClickWithSummaryPanel(t *testing.T) {
	d := newManyDriver(t)
	mm, _ := d.m.Update(tea.WindowSizeMsg{Width: 130, Height: 30})
	d.m = mm.(Model)
	if !strings.Contains(d.screenLine(3), "Summary") {
		t.Fatal("setup: no Summary panel at 130 columns")
	}
	d.keys("G", "k")
	clickRowCheck(t, d, 50, listTop+5)

	// The Summary panel is not part of the list.
	before := d.selected()
	d.key("tab")
	d.click(120, listTop+5)
	d.wantSelected(before)
	if d.m.focus != focusTimer {
		t.Fatal("clicking the Summary panel moved focus")
	}
}

func TestClickIgnoredWithDialog(t *testing.T) {
	d := newDriver(t)
	d.key("c")
	d.click(10, listTop+4)
	d.mouse(10, listTop, tea.MouseButtonWheelDown)
	if d.m.dialog == nil {
		t.Fatal("a click closed the dialog")
	}
	d.wantSelected(1)
}

func TestClickWhileFiltering(t *testing.T) {
	d := newDriver(t)
	d.key("/")
	filterLine := 3 + d.m.entriesHeight() - 2
	if !strings.Contains(d.screenLine(filterLine), "/ ") {
		t.Fatalf("setup: line %d is %q, not the filter line", filterLine, d.screenLine(filterLine))
	}
	d.click(10, filterLine)
	d.click(10, 1) // the Timer panel: focus stays on the list being filtered
	if !d.m.filtering || d.m.focus != focusEntries {
		t.Fatalf("filtering=%v focus=%d after clicks on the filter line and Timer", d.m.filtering, d.m.focus)
	}
	d.wantSelected(1)
	d.click(10, listTop+3) // a row still selects, as up / down do
	d.wantSelected(2)
	if !d.m.filtering {
		t.Fatal("clicking a row closed the filter line")
	}
}

// titlesSent runs cmd and returns the window titles it sets, skipping
// commands that don't answer at once (the 1-second tick, mock API calls).
func titlesSent(cmd tea.Cmd) []string {
	if cmd == nil {
		return nil
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-done:
	case <-time.After(50 * time.Millisecond):
		return nil
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		var out []string
		for _, c := range batch {
			out = append(out, titlesSent(c)...)
		}
		return out
	}
	if v := reflect.ValueOf(msg); msg != nil && v.Type() == titleMsgType {
		return []string{v.String()}
	}
	return nil
}

var titleMsgType = reflect.TypeOf(tea.SetWindowTitle("")())

// update feeds msg straight to the model and returns the titles it sends.
func (d *driver) update(msg tea.Msg) []string {
	d.t.Helper()
	mm, cmd := d.m.Update(msg)
	d.m = mm.(Model)
	return titlesSent(cmd)
}

func wantTitles(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("titles sent = %q, want %q", got, want)
	}
}

func TestWindowTitleFollowsTimer(t *testing.T) {
	mock := toggl.NewMock()
	d := &driver{t: t, m: New(mock), mock: mock}
	wantTitles(t, d.update(tea.WindowSizeMsg{Width: 100, Height: 30}), "lazytoggl")
	d.update(tickMsg(fixedNow.Add(30 * time.Second)))
	wantTitles(t, d.update(dataLoadedMsg{entries: fixtureEntries()}),
		"▶ 00:10 Writing project plan · lazytoggl")

	run, _ := d.entryByID(1)
	run.Stop = fixedNow.Add(time.Minute)
	run.Duration = 11 * 60
	wantTitles(t, d.update(entryPausedMsg{entry: run}), "⏸ 00:11 Writing project plan · lazytoggl")

	d.key("tab")
	wantTitles(t, d.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")}), "lazytoggl")

	wantTitles(t, d.update(entryStartedMsg{entry: toggl.TimeEntry{ID: 50, Start: fixedNow, Duration: -1}}),
		"▶ 00:00 (no description) · lazytoggl")
}

func TestWindowTitleSentOnlyOnChange(t *testing.T) {
	d := newDriver(t) // running for 10 minutes at fixedNow
	wantTitles(t, d.update(tickMsg(fixedNow.Add(30*time.Second))))
	wantTitles(t, d.update(tickMsg(fixedNow.Add(59*time.Second))))
	wantTitles(t, d.update(tickMsg(fixedNow.Add(60*time.Second))), "▶ 00:11 Writing project plan · lazytoggl")
	wantTitles(t, d.update(tickMsg(fixedNow.Add(61*time.Second))))
	wantTitles(t, d.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}))

	// A paused clock is frozen: ticks send nothing.
	run, _ := d.entryByID(1)
	run.Stop = fixedNow.Add(90 * time.Second)
	run.Duration = 690
	wantTitles(t, d.update(entryPausedMsg{entry: run}), "⏸ 00:11 Writing project plan · lazytoggl")
	wantTitles(t, d.update(tickMsg(fixedNow.Add(10*time.Minute))))
}

func TestWindowTitleClockAndDescription(t *testing.T) {
	running := func(start time.Time, desc string) *toggl.TimeEntry {
		return &toggl.TimeEntry{ID: 9, Start: start, Duration: -1, Description: desc}
	}
	for _, c := range []struct {
		name string
		e    *toggl.TimeEntry
		want string
	}{
		{"100 hours or more", running(fixedNow.Add(-(123*time.Hour + 45*time.Minute + 30*time.Second)), "Marathon"),
			"▶ 123:45 Marathon · lazytoggl"},
		{"start ahead of the clock", running(fixedNow.Add(5*time.Minute), "Skewed"), "▶ 00:00 Skewed · lazytoggl"},
		{"control characters", running(fixedNow, "a\x1b]0;pwned\x07b\x7f\u009bc\td\n"), "▶ 00:00 a]0;pwnedbcd · lazytoggl"},
	} {
		if got := windowTitle(c.e, nil, fixedNow); got != c.want {
			t.Errorf("%s: title = %q, want %q", c.name, got, c.want)
		}
	}
}
