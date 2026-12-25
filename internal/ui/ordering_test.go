package ui

// Requests that overlap (openspec change order-overlapping-requests, specs
// request-ordering and entry-editing). These use the Tear bridge as a slow
// network: a request is queued until the test serves it (Toggl processes it)
// and delivers its reply, in any order. Fixtures as in delete_test.go.

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

type slowNet struct {
	t *testing.T
	*tearBridge
}

func newSlowNet(t *testing.T) *slowNet {
	t.Helper()
	return &slowNet{t, newTearBridge(100, 30)}
}

func (n *slowNet) keys(ks ...string) {
	for _, k := range ks {
		n.send(tearKey(k))
	}
}

func (n *slowNet) rename(name string) { n.keys("e", "ctrl+u", name, "esc", "y") }

// sent is the requests sent and not yet delivered, by name.
func (n *slowNet) sent() []string {
	out := []string{}
	for _, c := range n.calls {
		out = append(out, c.name)
	}
	return out
}

func (n *slowNet) wantSent(want ...string) {
	n.t.Helper()
	if got := n.sent(); !reflect.DeepEqual(got, append([]string{}, want...)) {
		n.t.Fatalf("requests in flight = %q, want %q", got, want)
	}
}

func (n *slowNet) do(op, name string) {
	n.t.Helper()
	for _, c := range n.calls {
		if c.name == name {
			if err := n.act(tearRequest{Op: op, Call: c.id}); err != nil {
				n.t.Fatal(err)
			}
			return
		}
	}
	n.t.Fatalf("no %q in flight, only %q", name, n.sent())
}

func (n *slowNet) serve(name string)   { n.t.Helper(); n.do("serve", name) }
func (n *slowNet) deliver(name string) { n.t.Helper(); n.do("deliver", name) }
func (n *slowNet) answer(name string)  { n.t.Helper(); n.serve(name); n.deliver(name) }
func (n *slowNet) refuse(name string)  { n.t.Helper(); n.do("fail", name); n.deliver(name) }

func (n *slowNet) wait(secs int) { _ = n.act(tearRequest{Op: "wait", Secs: secs}) }

func (n *slowNet) entry(id int64) toggl.TimeEntry {
	n.t.Helper()
	e, ok := n.m.entryByID(id)
	if !ok {
		n.t.Fatalf("entry %d is not listed", id)
	}
	return e
}

// wantSynced checks the list shows exactly what Toggl has.
func (n *slowNet) wantSynced() {
	n.t.Helper()
	byID := func(es []toggl.TimeEntry) map[int64]string {
		out := map[int64]string{}
		for _, e := range es {
			out[e.ID] = e.Description + " " + span(e)
		}
		return out
	}
	if ui, server := byID(n.m.entries), byID(n.svc.entries); len(n.m.entries) != len(ui) || !reflect.DeepEqual(ui, server) {
		n.t.Fatalf("list shows %v\nToggl has  %v", ui, server)
	}
}

// --- Changes are sent one at a time ---

func TestSecondChangeWaitsForFirst(t *testing.T) {
	n := newSlowNet(t)
	n.rename("renamed")
	n.keys("c", "new", "enter")
	n.wantSent("update")
	n.answer("update")
	n.wantSent("start")
	n.answer("start")
	n.wantSent()
	if run := n.m.runningEntry(); run == nil || run.Description != "new" {
		t.Fatalf("running = %+v, want the new timer", run)
	}
	n.wantSynced()
}

func TestFailedChangeSendsNext(t *testing.T) {
	n := newSlowNet(t)
	n.rename("renamed")
	n.keys("m", "logged", "enter")
	n.refuse("update")
	n.wantSent("log")
	if n.m.notice == "" {
		t.Fatal("no error notice for the failed rename")
	}
	n.answer("log")
	if n.m.notice == "" {
		t.Fatal("the log, already waiting when the rename failed, cleared its error")
	}
	n.wantSynced()
	n.answerAll(func() { n.keys(" ") }) // a change made after the error clears it
	if n.m.notice != "" {
		t.Fatalf("notice = %q, want it cleared by a later success", n.m.notice)
	}
}

// answerAll runs f, then answers every request until none is left.
func (n *slowNet) answerAll(f func()) {
	n.t.Helper()
	f()
	for len(n.calls) > 0 {
		n.answer(n.calls[0].name)
	}
}

func TestNewProjectAndEntryStayTogether(t *testing.T) {
	n := newSlowNet(t)
	n.keys("c", "job", " ", "@", "fresh", "enter", "enter")
	n.keys("m", "logged", "enter")
	n.wantSent("start") // creating the project
	n.answer("start")
	if len(n.svc.projects) != 3 {
		t.Fatalf("projects = %d, want the new one created", len(n.svc.projects))
	}
	n.wantSent("start") // the entry itself, before the log
	n.answer("start")
	if run := n.m.runningEntry(); run == nil || run.ProjectID != n.svc.projects[2].ID {
		t.Fatalf("running = %+v, want it in the new project", run)
	}
	n.wantSent("log")
	n.answer("log")
	n.wantSynced()
}

func TestWaitingChangeShowsItsStatus(t *testing.T) {
	n := newSlowNet(t)
	n.rename("renamed")
	n.keys(" ")
	n.answer("update")
	if n.m.status != "pausing…" {
		t.Fatalf("status = %q, want pausing…", n.m.status)
	}
}

func TestStopDroppedAfterNewStart(t *testing.T) {
	n := newSlowNet(t)
	n.keys("c", "new", "enter", " ")
	n.answer("start")
	n.wantSent() // Toggl stopped the old entry already
	if run := n.m.runningEntry(); run == nil || run.Description != "new" {
		t.Fatalf("running = %+v, want the new timer still running", run)
	}
	n.wantSynced()
}

// --- Repeated keys ---

func TestResumeTwiceStartsOnce(t *testing.T) {
	n := newSlowNet(t)
	n.answerAll(func() { n.keys(" ") })
	n.answerAll(func() { n.keys(" ", " ") })
	if got := len(n.svc.entries); got != 4 {
		t.Fatalf("entries = %d, want 4 (one resumed)", got)
	}
}

func TestResumeUsesNameBeingSaved(t *testing.T) {
	n := newSlowNet(t)
	n.answerAll(func() { n.keys(" ") })
	n.rename("renamed")
	n.keys(" ")
	n.answer("update")
	n.answer("start")
	if run := n.m.runningEntry(); run == nil || run.Description != "renamed" {
		t.Fatalf("running = %+v, want the paused entry's new name", run)
	}
}

func TestPauseThenStopSendsOne(t *testing.T) {
	n := newSlowNet(t)
	n.rename("renamed") // keeps the pause waiting, not in flight
	n.keys(" ", "enter")
	n.answer("update")
	n.answer("pause")
	n.wantSent()
	if n.m.pausedEntry() == nil {
		t.Fatal("the first press, a pause, did not win")
	}
}

func TestRefreshTwiceSendsOne(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r", "r")
	n.wantSent("load")
}

func TestRefreshAgainAfterError(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r")
	n.refuse("load")
	n.keys("r")
	n.wantSent("load")
}

// A change's error says nothing about the refresh still in flight.
func TestRefreshStillInFlightAfterChangeFails(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r", " ")
	n.refuse("pause")
	n.keys("r")
	n.wantSent("load")
}

// --- Edits change only the edited fields ---

func TestRenameWhilePausingKeepsStop(t *testing.T) {
	n := newSlowNet(t)
	n.keys(" ")
	n.rename("renamed")
	n.answer("pause")
	n.answer("update")
	if e := n.entry(1); e.Running() || e.Description != "renamed" {
		t.Fatalf("entry = %+v, want it renamed and still stopped", e)
	}
	n.wantSynced()
}

func TestEditKeepsRefreshedFields(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r", "e", "ctrl+u", "renamed")
	n.svc.entries[0].ProjectID = 102 // changed on the web
	n.answer("load")
	n.keys("esc", "y")
	n.answer("update")
	if e := n.entry(1); e.ProjectID != 102 || e.Description != "renamed" {
		t.Fatalf("entry = %+v, want the new name and project 102", e)
	}
	n.wantSynced()
}

// An entry a refresh dropped from the list is saved from the copy the
// dialog opened with.
func TestEditOfEntryGoneFromWindow(t *testing.T) {
	n := newSlowNet(t)
	n.keys("]", "e", "ctrl+u", "renamed") // ID3, yesterday
	n.send(dataLoadedMsg{entries: fixtureEntries()[:2]})
	n.keys("esc", "y")
	n.answer("update")
	if e := n.entry(3); e.Description != "renamed" || !e.Start.Equal(fixedNow.AddDate(0, 0, -1)) {
		t.Fatalf("entry = %+v, want it renamed with its times kept", e)
	}
}

// --- A refresh beside changes ---

func TestPauseSurvivesOlderRefresh(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r")
	n.serve("load")
	n.keys(" ")
	n.answer("pause") // not held back by the refresh
	n.deliver("load")
	if p := n.m.pausedEntry(); p == nil || p.Running() {
		t.Fatalf("paused = %+v, want the entry paused", p)
	}
	n.wantSynced()
}

func TestDeleteSurvivesOlderRefresh(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r")
	n.serve("load")
	n.keys("d")
	n.wait(6)
	n.answer("delete")
	n.deliver("load")
	n.wantSynced()
}

func TestStartDuringFirstLoad(t *testing.T) {
	n := newSlowNet(t)
	n.m = New(n.svc) // before anything loaded
	n.exec(n.m.Init())
	n.serve("load")
	n.keys("c", "new", "enter")
	n.answer("start")
	n.deliver("load")
	n.wantSynced()
	if run := n.m.runningEntry(); run == nil || run.Description != "new" {
		t.Fatalf("running = %+v, want only the new timer", run)
	}
}

func TestFailedRefreshKeepsChanges(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r", " ")
	n.answer("pause")
	n.refuse("load")
	if n.m.notice == "" || n.m.pausedEntry() == nil {
		t.Fatalf("notice %q, paused %v; want the error and the pause", n.m.notice, n.m.pausedEntry())
	}
	n.wantSynced()
}

func TestFailedRefreshErrorOutlivesEarlierChanges(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r")
	n.rename("renamed")
	n.keys(" ")
	n.refuse("load")
	n.answer("update") // in flight when the refresh failed
	if n.m.notice == "" {
		t.Fatal("the change in flight cleared the refresh's error")
	}
	n.answer("pause") // waiting when it failed
	if n.m.notice == "" {
		t.Fatal("the waiting change cleared the refresh's error")
	}
}

func TestFailedChangeErrorOutlivesEarlierRefresh(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r", " ")
	n.refuse("pause")
	n.answer("load") // in flight when the pause failed
	if n.m.notice == "" {
		t.Fatal("the refresh in flight cleared the pause's error")
	}
	n.answerAll(func() { n.keys("r") }) // one made after the error clears it
	if n.m.notice != "" {
		t.Fatalf("notice = %q, want it cleared by a later refresh", n.m.notice)
	}
}

// The new entry is deleted before the older refresh, which has neither it
// nor the stop it caused, arrives.
func TestStartedThenDeletedDuringRefresh(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r")
	n.serve("load")
	n.keys("c", "new", "enter")
	n.answer("start")
	n.keys("g", "d") // the new entry, still undoable
	n.deliver("load")
	if run := n.m.runningEntry(); run != nil {
		t.Fatalf("running = %+v, want none: the new timer stopped it", run)
	}
}

// A refresh newer than a rename's reply also has the start sent after it.
// Applying the rename again must not restart the entry the start stopped.
func TestRenameAppliedAgainKeepsNewerStop(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r")
	n.rename("renamed")
	n.answer("update")
	n.keys("c", "new", "enter")
	n.serve("start")
	n.answer("load")
	if e := n.entry(1); e.Running() {
		t.Fatalf("entry = %+v, want it stopped as the refresh had it", e)
	}
	n.deliver("start")
	n.wantSynced()
}

// --- Quitting ---

func TestQuitWaitsForPause(t *testing.T) {
	n := newSlowNet(t)
	n.keys(" ", "q")
	if n.quit {
		t.Fatal("quit before the pause was answered")
	}
	if !strings.Contains(n.m.View(), "saving before quitting… (q again to quit now)") {
		t.Fatalf("no quitting status:\n%s", n.m.View())
	}
	n.answer("pause")
	if !n.quit || n.m.QuitError() != "" {
		t.Fatalf("quit %v, error %q; want a clean quit", n.quit, n.m.QuitError())
	}
}

func TestQuitSendsWaitingChanges(t *testing.T) {
	n := newSlowNet(t)
	n.rename("renamed")
	n.keys("m", "logged", "enter", "q")
	n.answer("update")
	if n.quit {
		t.Fatal("quit with a log waiting")
	}
	n.answer("log")
	if !n.quit {
		t.Fatal("did not quit once everything was answered")
	}
	n.wantSynced()
}

func TestQuitDuringRefreshIsImmediate(t *testing.T) {
	n := newSlowNet(t)
	n.keys("r", "q")
	if !n.quit {
		t.Fatal("a refresh held up quitting")
	}
}

func TestFailedPauseOnQuitIsReported(t *testing.T) {
	n := newSlowNet(t)
	n.keys(" ", "q")
	n.refuse("pause")
	if msg := n.m.QuitError(); !n.quit || !strings.Contains(msg, `couldn't pause "Writing project plan"`) || !strings.Contains(msg, "injected failure") {
		t.Fatalf("quit %v, QuitError() = %q; want the failed pause named", n.quit, msg)
	}
}

func TestQuitNowReportsUnansweredAndUnsent(t *testing.T) {
	n := newSlowNet(t)
	n.rename("renamed")
	n.keys("m", "logged", "enter", "q", "q")
	if !n.quit {
		t.Fatal("a second q did not quit")
	}
	lines := strings.Split(n.m.QuitError(), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `edit "Writing project plan" may not have gone through`) ||
		!strings.Contains(lines[1], `not sent: log "logged"`) {
		t.Fatalf("QuitError() = %q", lines)
	}
}

// --- The queue costs a lone change nothing ---

func TestLoneChangeIsSentAtOnce(t *testing.T) {
	n := newSlowNet(t)
	n.keys("d")
	n.wait(int(undoGrace / time.Second))
	n.wantSent("delete")
}
