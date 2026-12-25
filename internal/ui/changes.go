package ui

import (
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
)

// Requests run on their own goroutines, so two at once could reach Toggl, and
// their replies the app, in any order. Changes therefore go out one at a time,
// from a queue; a refresh runs beside it (see reapply).

// change is a request that changes something in Toggl, waiting or in flight.
type change struct {
	// key names a change a repeated key press would only repeat, so the
	// second is dropped while the first is unanswered; "" never repeats.
	key    string
	what   string // for the report after quitting, e.g. `pause "Standup"`
	status string // shown when it is made and when it is sent; "" for none
	// failed is added to the report when it fails while quitting.
	failed string
	// build makes the request when its turn comes, from the model as it is
	// by then; nil when there is nothing left to do.
	build func(Model) tea.Cmd
	// beforeError marks a change made before the last error came up: its
	// success doesn't clear the popup, which the user may not have seen yet.
	beforeError bool
}

// changeDoneMsg is the reply to the change in flight, loadDoneMsg the reply
// to a load; they tell which request an errMsg answers.
type changeDoneMsg struct{ reply tea.Msg }
type loadDoneMsg struct{ reply tea.Msg }

func changeCmd(cmd tea.Cmd) tea.Cmd {
	return func() tea.Msg { return changeDoneMsg{cmd()} }
}

// enqueue makes a change: it is sent now, or after the ones before it.
func (m *Model) enqueue(c change) tea.Cmd {
	if c.key != "" {
		same := func(o change) bool { return o.key == c.key }
		if m.sending != nil && same(*m.sending) || slices.ContainsFunc(m.waiting, same) {
			return nil
		}
	}
	m.waiting = append(slices.Clip(m.waiting), c) // older Models share the array
	if c.status != "" {
		m.setStatus(c.status, false)
	}
	if m.sending != nil {
		return nil
	}
	return m.sendNext()
}

// sendNext sends the first waiting change that still has something to do.
func (m *Model) sendNext() tea.Cmd {
	m.sending = nil
	for len(m.waiting) > 0 {
		c := m.waiting[0]
		m.waiting = m.waiting[1:]
		cmd := c.build(*m)
		if cmd == nil {
			continue
		}
		m.sending = &c
		if c.status != "" {
			m.setStatus(c.status, false)
		}
		return changeCmd(cmd)
	}
	return nil
}

// changeDone handles the reply to the change in flight and sends the next.
func (m Model) changeDone(reply tea.Msg) (tea.Model, tea.Cmd) {
	err := replyErr(reply)
	if m.loading && err == nil {
		m.answered = append(slices.Clip(m.answered), reply)
	}
	notice := m.notice
	next, cmd := m.update(reply)
	m = next.(Model)
	if _, ok := reply.(projectCreatedMsg); ok {
		return m, changeCmd(cmd) // its entry is part of the same change
	}

	if err == nil && m.sending != nil && m.sending.beforeError {
		m.notice = notice
	}
	if m.quitting && err != nil && m.sending != nil {
		m.notice = "" // printed after the screen is gone instead
		m.quitErrs = append(m.quitErrs, fmt.Sprintf("couldn't %s (%v)%s", m.sending.what, err, m.sending.failed))
	}
	cmd = tea.Batch(cmd, m.sendNext())
	if m.quitting && m.sending == nil {
		return m, tea.Quit
	}
	return m, cmd
}

// markBeforeError marks the changes in flight and waiting, and the load in
// flight, as an error comes up. It copies the changes, as older Models share
// them.
func (m *Model) markBeforeError() {
	m.loadBeforeError = m.loading
	if m.sending != nil {
		c := *m.sending
		c.beforeError = true
		m.sending = &c
	}
	m.waiting = slices.Clone(m.waiting)
	for i := range m.waiting {
		m.waiting[i].beforeError = true
	}
}

// replyErr is the error in a reply, or nil when the request succeeded.
func replyErr(reply tea.Msg) error {
	switch reply := reply.(type) {
	case errMsg:
		return reply.err
	case deleteFailedMsg:
		return reply.err
	}
	return nil
}

// stopChange stops entry e with cmd (stopCmd or pauseCmd). It comes to
// nothing when e has stopped by the time its turn comes, as a timer started
// before it does.
func stopChange(what, status string, e toggl.TimeEntry, cmd func(Model, int64) tea.Cmd) change {
	return change{
		key: fmt.Sprintf("stop:%d", e.ID), what: what + " " + quoted(e.Description), status: status,
		build: func(m Model) tea.Cmd {
			if cur, ok := m.current(e.ID); !ok || !cur.Running() {
				return nil
			}
			return cmd(m, e.ID)
		},
	}
}

// resumeChange starts a new timer like the paused entry p, as p is when the
// request is sent: an edit may have been waiting before it.
func resumeChange(p toggl.TimeEntry) change {
	return change{
		key: fmt.Sprintf("resume:%d", p.ID), what: "resume " + quoted(p.Description), status: "resuming…",
		build: func(m Model) tea.Cmd {
			e, ok := m.current(p.ID)
			if !ok {
				e = p
			}
			return m.startCmd(toggl.StartRequest{Description: e.Description, ProjectID: e.ProjectID, Tags: e.Tags})
		},
	}
}

// saveChange is a change that saves an entry, first creating newProject if
// it isn't "". save makes the entry's request; project is the new project's
// ID, or 0.
func saveChange(what, status, newProject string, save func(m Model, project int64) tea.Cmd) change {
	c := change{what: what, status: status, build: func(m Model) tea.Cmd { return save(m, 0) }}
	if newProject != "" {
		c.status = "creating project…"
		c.build = func(m Model) tea.Cmd { return m.createProjectCmd(newProject, status, save) }
	}
	return c
}

func quoted(desc string) string { return `"` + label(toggl.TimeEntry{Description: desc}) + `"` }

// current is entry id as the app knows it: listed, or hidden by a delete.
func (m Model) current(id int64) (toggl.TimeEntry, bool) {
	if e, ok := m.entryByID(id); ok {
		return e, true
	}
	if m.pending != nil && m.pending.entry.ID == id {
		return m.pending.entry, true
	}
	g, ok := m.deleting[id]
	return g.entry, ok
}

// addStarted adds a timer that Toggl started, stopping the one before it.
func (m *Model) addStarted(e toggl.TimeEntry) {
	// Toggl stops the running entry when a new one starts; mirror that
	// locally instead of refetching.
	for i := range m.entries {
		stopAt(&m.entries[i], e)
	}
	// Hidden copies too, so an undo doesn't bring back a second timer.
	m.eachHidden(func(g *deletedEntry) { stopAt(&g.entry, e) })
	m.patch(e)
}

// patch stores e in the list, or in its hidden copy when a delete hides it.
func (m *Model) patch(e toggl.TimeEntry) {
	if !m.patchHidden(e, false) {
		m.replaceEntry(e)
	}
}

// reapply puts the changes answered while a load was in flight back on top
// of what it loaded, which may be older. Changes are sent in order, so the
// load has some first part of them; each reply is applied only where the
// loaded entry doesn't show the change yet.
func (m *Model) reapply(loaded []toggl.TimeEntry) {
	has := map[int64]bool{}
	for _, e := range loaded {
		has[e.ID] = true
	}
	for _, reply := range m.answered {
		switch reply := reply.(type) {
		case entryStartedMsg:
			if !has[reply.entry.ID] {
				m.addStarted(reply.entry)
			}
		case entryLoggedMsg:
			if !has[reply.entry.ID] {
				m.patch(reply.entry)
			}
		case entryStoppedMsg:
			m.reapplyStop(reply.entry)
		case entryPausedMsg:
			m.reapplyStop(reply.entry)
		case entryUpdatedMsg:
			cur, ok := m.current(reply.entry.ID)
			if !ok {
				continue // moved out of the window
			}
			e := reply.entry
			if e.Running() && !cur.Running() { // stopped since
				e.Stop = cur.Stop
				e.Duration = int64(e.Stop.Sub(e.Start).Seconds())
			}
			m.patch(e)
		case entryDeletedMsg:
			m.hide(reply.id)
		}
	}
	m.answered = nil
}

func (m *Model) reapplyStop(e toggl.TimeEntry) {
	if cur, ok := m.current(e.ID); ok && cur.Running() {
		m.patch(e)
	}
}
