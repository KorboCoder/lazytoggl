// Package ui is the Bubble Tea application: the root model owns the entry
// list (source of truth for rendering), panel focus, and the open dialog.
// All service calls run as async tea.Cmds; mutations patch local state from
// the response and never trigger a refetch (see docs/ARCHITECTURE.md).
package ui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/dialogs"
	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
	"github.com/KorboCoder/lazytoggl/internal/ui/theme"
)

const (
	focusTimer = iota
	focusEntries
)

type Model struct {
	svc  toggl.Service
	keys keyMap

	entries  []toggl.TimeEntry
	projects map[int64]toggl.Project
	// projectsLoaded is set once Projects succeeds. Until then a refresh
	// fetches them too, and the pickers offer no create option.
	projectsLoaded bool

	entriesPanel panels.Entries
	focus        int
	dialog       dialogs.Dialog

	// filter is the list's / filter: its value is the query (see rows), and
	// filtering is set while its line is open and takes the keys.
	filter    textinput.Model
	filtering bool

	// pausedID is the entry shown "paused" in the Timer panel: stopped via
	// space, but kept visible (frozen clock, ⏸) until resumed or superseded
	// by a new entry. Toggl has no native pause, so this is UI-only state
	// layered over m.entries, the same source of truth used elsewhere.
	pausedID int64

	// pending is the delete u can undo until its deadline; deleting holds
	// deletes sent but not yet answered. Both stay hidden from refreshes.
	pending  *pendingDelete
	deleting map[int64]deletedEntry

	// sending is the change in flight and waiting the ones behind it, which
	// are sent one at a time (see changes.go).
	sending *change
	waiting []change
	// answered are the successful replies to changes since the load in
	// flight was sent, which reapply puts on top of what it brings.
	answered []tea.Msg

	// quitting is set by q/ctrl+c while changes are waiting or in flight:
	// the app quits once they're answered (a second q quits at once).
	quitting bool
	// quitErrs are changes that didn't reach Toggl while quitting, reported
	// after the program exits (QuitError).
	quitErrs []string

	width, height int
	now           time.Time
	loading       bool // a load is in flight
	// loadBeforeError is change.beforeError for the load in flight.
	loadBeforeError bool
	status          string
	statusErr       bool

	// notice is the floating corner popup shown when an API call fails —
	// unlike the one-line status it can't be missed or silently overwritten
	// by the next status change. Cleared by esc, by any successful API
	// response, or when noticeExpiry passes.
	notice       string
	noticeExpiry time.Time

	// quota is the service's request-budget reading as of the last API
	// reply, or the tick that found it expired; hasQuota is false until a
	// reply brought one. See liveQuota.
	quota    toggl.Quota
	hasQuota bool

	// title is the terminal window title last sent; Update sends a new one
	// only when windowTitle changes.
	title string
}

// noticeTTL is how long the API-error popup stays up if not dismissed.
const noticeTTL = 10 * time.Second

func New(svc toggl.Service) Model {
	return Model{
		svc:      svc,
		keys:     defaultKeys(),
		projects: map[int64]toggl.Project{},
		focus:    focusEntries,
		filter:   newFilterInput(),
		now:      time.Now(),
		loading:  true,
		status:   "loading…",
	}
}

// Messages.

type tickMsg time.Time

type dataLoadedMsg struct {
	entries  []toggl.TimeEntry
	projects []toggl.Project
}

type entryStartedMsg struct{ entry toggl.TimeEntry }
type entryStoppedMsg struct{ entry toggl.TimeEntry }
type entryPausedMsg struct{ entry toggl.TimeEntry }
type entryUpdatedMsg struct{ entry toggl.TimeEntry }

// entryLoggedMsg reports a finished entry created after the fact. Unlike
// entryStartedMsg it never stops the running entry (nor does Toggl).
type entryLoggedMsg struct{ entry toggl.TimeEntry }

// projectCreatedMsg reports a project created for an entry being saved;
// next saves the entry with the project's ID.
type projectCreatedMsg struct {
	project toggl.Project
	status  string // shown while next runs: "starting…" or "saving…"
	next    func(m Model, projectID int64) tea.Cmd
}
type entryDeletedMsg struct{ id int64 }

// deleteFailedMsg reports a delete Toggl refused; the entry comes back.
type deleteFailedMsg struct {
	gone deletedEntry
	err  error
}

// undoGrace is how long a delete can be undone before it is sent: undoing
// costs no request because nothing was sent yet.
const undoGrace = 5 * time.Second

// deletedEntry is an entry hidden by d, with whether it was the timer
// panel's paused entry, so an undo (or a failed delete) restores it as it was.
type deletedEntry struct {
	entry  toggl.TimeEntry
	paused bool
}

// pendingDelete is the one delete that u can still undo.
type pendingDelete struct {
	deletedEntry
	deadline time.Time
}
type errMsg struct{ err error }

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadCmd(true), tickCmd())
}

// Update handles msg, then keeps the list's stored scroll offset in step
// with what View draws (so clicks hit the drawn rows) and sends the window
// title when it changed.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	m = next.(Model)
	m.entriesPanel.Scroll(len(m.rows()), m.listRows())
	if t := windowTitle(m.runningEntry(), m.pausedEntry(), m.now); t != m.title {
		m.title = t
		cmd = tea.Batch(cmd, tea.SetWindowTitle(t))
	}
	return m, cmd
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if isAPIReply(msg) {
		m.quota, m.hasQuota = m.svc.Quota()
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if h, ok := m.dialog.(*dialogs.Help); ok {
			h.Resize(msg.Width, msg.Height)
		}
		// The filter line scrolls within the panel: prompt and cursor aside.
		// Re-placing the cursor rescrolls the text to the new width.
		m.filter.Width = theme.PanelInnerWidth(m.entriesWidth()) - lipgloss.Width(m.filter.Prompt) - 1
		m.filter.SetCursor(m.filter.Position())
		return m, nil

	case tickMsg:
		m.now = time.Time(msg)
		// The reading was the tightest bucket; past its reset another may
		// still limit, and the service knows it without a request.
		if _, ok := m.liveQuota(); m.hasQuota && !ok {
			m.quota, m.hasQuota = m.svc.Quota()
		}
		if m.notice != "" && m.now.After(m.noticeExpiry) {
			m.notice = ""
		}
		// The grace period is over: send the delete (1 request).
		if p := m.pending; p != nil && !m.now.Before(p.deadline) {
			cmd := m.commitPending()
			return m, tea.Batch(tickCmd(), cmd)
		}
		return m, tickCmd()

	case changeDoneMsg:
		return m.changeDone(msg.reply)

	case loadDoneMsg:
		next, cmd := m.update(msg.reply)
		m = next.(Model)
		m.loading = false // a failed load too
		m.answered = nil
		return m, cmd

	case dataLoadedMsg:
		m.loading = false
		if !m.loadBeforeError {
			m.notice = ""
		}
		m.keepSelection(func() {
			m.entries = m.withoutDeleted(msg.entries)
			m.reapply(msg.entries)
		})
		// A refresh reuses the session's project map (projects rarely change
		// and every request counts against the hourly quota); msg.projects
		// is non-nil only when they were fetched. Merged, not replaced, so a
		// project created before a late load survives it.
		if msg.projects != nil {
			for _, p := range msg.projects {
				m.projects[p.ID] = p
			}
			m.projectsLoaded = true
		}
		if m.sending == nil { // else it says what is being sent
			m.setStatus("", false)
		}
		return m, nil

	case entryStartedMsg:
		m.keepSelection(func() {
			m.addStarted(msg.entry)
			// The new timer supersedes a pause, a hidden one too.
			m.eachHidden(func(g *deletedEntry) { g.paused = false })
		})
		m.pausedID = 0
		m.notice = ""
		m.setStatus("timer started"+m.hiddenNote(msg.entry), false)
		return m, nil

	case entryStoppedMsg:
		m.patch(msg.entry)
		m.notice = ""
		m.setStatus("timer stopped", false)
		return m, nil

	case entryPausedMsg:
		if !m.patchHidden(msg.entry, true) {
			m.replaceEntry(msg.entry)
			m.pausedID = msg.entry.ID
		}
		m.notice = ""
		m.setStatus("paused", false)
		return m, nil

	case entryUpdatedMsg:
		if m.patchHidden(msg.entry, false) {
			m.setStatus("entry saved", false)
			return m, nil
		}
		var prevStart time.Time
		if prev, ok := m.entryByID(msg.entry.ID); ok {
			prevStart = prev.Start
		}
		// An edit can move the entry to another day; keep it selected.
		m.keepSelection(func() { m.replaceEntry(msg.entry) })
		m.selectEntry(msg.entry.ID)
		m.notice = ""
		m.setStatus(savedStatus(msg.entry, prevStart, m.now)+m.hiddenNote(msg.entry), false)
		return m, nil

	case deleteFailedMsg:
		// Back where it was, without moving the cursor off what the user
		// has moved on to.
		m.keepSelection(func() {
			// m.deleting's copy, not msg.gone: it took the changes answered
			// while the delete was in flight (eachHidden).
			gone, ok := m.deleting[msg.gone.entry.ID]
			if !ok {
				gone = msg.gone
			}
			delete(m.deleting, msg.gone.entry.ID)
			m.restore(gone)
		})
		return m.update(errMsg{msg.err})

	case entryDeletedMsg:
		// The entry left the list at d; now its slot frees up.
		m.keepSelection(func() { delete(m.deleting, msg.id) })
		m.notice = ""
		m.setStatus("entry deleted", false)
		return m, nil

	case errMsg:
		text := msg.err.Error()
		var create createProjectError
		switch {
		case errors.Is(msg.err, toggl.ErrRateLimited):
			then := "Wait a bit before retrying."
			if q, ok := m.liveQuota(); ok {
				then = "The quota resets in " + untilText(q.ResetsAt.Sub(m.now)) + "."
			}
			text = "Rate limited by Toggl — the Free plan allows 30 requests/hour. " + then
		case errors.Is(msg.err, toggl.ErrForbidden) && errors.As(msg.err, &create):
			text = "Toggl refused to create the project — this workspace may only let admins create projects. Nothing was saved."
		case errors.Is(msg.err, toggl.ErrForbidden):
			text = "Toggl refused the request — you may not have permission."
		}
		m.notice = text
		m.noticeExpiry = m.now.Add(noticeTTL)
		m.markBeforeError()
		m.setStatus(msg.err.Error(), true)
		return m, nil

	case dialogs.CloseMsg:
		m.dialog = nil
		return m, nil

	case dialogs.StartSubmitMsg:
		m.dialog = nil
		cmd := m.enqueue(saveChange("start "+quoted(msg.Req.Description), "starting…", msg.NewProject,
			func(m Model, project int64) tea.Cmd {
				req := msg.Req
				if project != 0 {
					req.ProjectID = project
				}
				return m.startCmd(req)
			}))
		return m, cmd

	case projectCreatedMsg:
		// Added before the entry is saved, so a failed save can reuse it.
		m.projects[msg.project.ID] = msg.project
		m.setStatus(msg.status, false)
		return m, msg.next(m, msg.project.ID)

	case dialogs.LogSubmitMsg:
		m.dialog = nil
		cmd := m.enqueue(saveChange("log "+quoted(msg.Req.Description), "logging…", msg.NewProject,
			func(m Model, project int64) tea.Cmd {
				req := msg.Req
				if project != 0 {
					req.ProjectID = project
				}
				return m.logCmd(req)
			}))
		return m, cmd

	case entryLoggedMsg:
		m.keepSelection(func() { m.replaceEntry(msg.entry) })
		m.selectEntry(msg.entry.ID)
		m.notice = ""
		m.setStatus(loggedStatus(msg.entry, m.now)+m.hiddenNote(msg.entry), false)
		return m, nil

	case dialogs.EditSubmitMsg:
		m.dialog = nil
		cmd := m.enqueue(saveChange("edit "+quoted(msg.Orig.Description), "saving…", msg.NewProject,
			func(m Model, project int64) tea.Cmd {
				edit := msg.Edit
				if project != 0 {
					edit.ProjectID = &project
				}
				// On the entry as it is now: a stop or a refresh may have
				// changed it since the dialog opened. A refresh may also
				// have dropped it from the list.
				e, ok := m.current(msg.Orig.ID)
				if !ok {
					e = msg.Orig
				}
				return m.updateCmd(edit.Apply(e))
			}))
		return m, cmd

	case tea.KeyMsg:
		// Keys that arrive in one read (key repeat, tmux send-keys, a slow
		// link) come as one multi-rune msg, which no binding matches. So
		// does a paste without bracketed paste, so outside text inputs only
		// a held key or navigation keys are pressed one at a time; any other
		// burst may be text, which must not run commands.
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && !msg.Paste && m.dialog == nil && !m.filtering {
			if !isKeyBurst(msg.Runes) {
				return m, nil
			}
			var cmds []tea.Cmd
			var next tea.Model = m
			for _, r := range msg.Runes {
				var cmd tea.Cmd
				next, cmd = next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}, Alt: msg.Alt})
				cmds = append(cmds, cmd)
			}
			return next, tea.Batch(cmds...)
		}
		// While quitting, only a second q/ctrl+c acts (quitting at once):
		// anything else could start work that would be dropped on exit.
		if m.quitting {
			if msg.String() == "ctrl+c" || (m.dialog == nil && key.Matches(msg, m.keys.Quit)) {
				return m.quit()
			}
			return m, nil
		}
		if m.dialog != nil {
			if msg.String() == "ctrl+c" {
				return m.quit()
			}
			var cmd tea.Cmd
			m.dialog, cmd = m.dialog.Update(msg)
			return m, cmd
		}
		if m.filtering {
			return m.handleFilterKey(msg)
		}
		return m.handleKey(msg)

	case tea.MouseMsg:
		if m.dialog != nil || m.quitting {
			return m, nil
		}
		return m.handleMouse(msg)

	default:
		// Everything else (e.g. cursor blink) belongs to the open dialog.
		if m.dialog != nil {
			var cmd tea.Cmd
			m.dialog, cmd = m.dialog.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	rows := m.rows()

	switch {
	case msg.String() == "esc":
		// The topmost thing goes first: the floating error popup, then the
		// filter.
		if m.notice != "" {
			m.notice = ""
		} else if m.query() != "" {
			m.clearFilter()
		}
		return m, nil

	case key.Matches(msg, m.keys.Filter):
		return m.openFilter()

	case key.Matches(msg, m.keys.Quit):
		return m.quit()

	case key.Matches(msg, m.keys.Help):
		m.dialog = dialogs.NewHelp(m.keys.helpSections(), m.width, m.height)
		return m, nil

	case key.Matches(msg, m.keys.Tab):
		if m.focus == focusTimer {
			m.focus = focusEntries
		} else {
			m.focus = focusTimer
		}
		return m, nil

	case key.Matches(msg, m.keys.Refresh):
		if m.loading {
			return m, nil // one is on its way
		}
		m.loading = true
		m.loadBeforeError = false
		m.answered = nil
		m.setStatus("refreshing…", false)
		return m, m.loadCmd(!m.projectsLoaded)

	case key.Matches(msg, m.keys.Up):
		m.entriesPanel.Move(rows, -1)
		return m, nil

	case key.Matches(msg, m.keys.Down):
		m.entriesPanel.Move(rows, 1)
		return m, nil

	case key.Matches(msg, m.keys.Top):
		m.entriesPanel.Top(rows)
		return m, nil

	case key.Matches(msg, m.keys.Bottom):
		m.entriesPanel.Bottom(rows)
		return m, nil

	case key.Matches(msg, m.keys.HalfDown), key.Matches(msg, m.keys.HalfUp):
		dir := 1
		if key.Matches(msg, m.keys.HalfUp) {
			dir = -1
		}
		m.entriesPanel.Page(rows, m.listRows(), dir)
		return m, nil

	case key.Matches(msg, m.keys.NextDay):
		m.entriesPanel.Day(rows, 1)
		return m, nil

	case key.Matches(msg, m.keys.PrevDay):
		m.entriesPanel.Day(rows, -1)
		return m, nil

	case key.Matches(msg, m.keys.Space):
		// Pause/resume toggles whatever the Timer panel is already showing.
		// Toggl has no real pause, so pausing stops the entry via the API
		// but keeps it pinned in the Timer panel (⏸, frozen clock) until
		// resumed, instead of clearing back to idle. It's a no-op when the
		// panel is idle — space never reaches into history to resume
		// something that wasn't already active or paused.
		if run := m.runningEntry(); run != nil {
			cmd := m.enqueue(stopChange("pause", "pausing…", *run, Model.pauseCmd))
			return m, cmd
		}
		if p := m.pausedEntry(); p != nil {
			cmd := m.enqueue(resumeChange(*p))
			return m, cmd
		}
		return m, nil

	case key.Matches(msg, m.keys.Create):
		m.dialog = dialogs.NewStart("Start entry", "", 0, nil, m.projectList(), m.entries)
		return m, textinput.Blink

	case key.Matches(msg, m.keys.Log):
		m.dialog = dialogs.NewLog(m.now, m.projectList(), m.entries)
		return m, textinput.Blink

	case key.Matches(msg, m.keys.GapBelow), key.Matches(msg, m.keys.GapAbove):
		return m.openGap(rows, key.Matches(msg, m.keys.GapAbove))

	case key.Matches(msg, m.keys.Enter):
		return m.handleEnter(rows)

	case key.Matches(msg, m.keys.Edit):
		if e := m.actionTarget(rows); e != nil {
			m.dialog = dialogs.NewEdit(*e, m.now, m.projectList(), m.entries)
			return m, textinput.Blink
		}
		return m, nil

	case key.Matches(msg, m.keys.Delete):
		if e := m.actionTarget(rows); e != nil {
			return m.deleteWithUndo(*e)
		}
		return m, nil

	case key.Matches(msg, m.keys.Undo):
		if p := m.pending; p != nil {
			m.keepSelection(func() {
				m.pending = nil
				m.restore(p.deletedEntry)
			})
			m.selectEntry(p.entry.ID)
		}
		return m, nil
	}
	return m, nil
}

// openGap opens the log dialog on the gap below (o) or above (O) the
// selected list entry. It acts on the list only: the timer panel has no
// selection.
func (m Model) openGap(rows []panels.Row, above bool) (tea.Model, tea.Cmd) {
	if m.focus == focusTimer {
		return m, nil
	}
	row, ok := m.entriesPanel.Selected(rows)
	if ok && row.Kind == panels.RowGap {
		return m.logGap(row)
	}
	if !ok || row.Kind != panels.RowEntry {
		return m, nil
	}
	gap, side := gapBelow, "below"
	if above {
		if row.Entry.Running() {
			m.setStatus("nothing after the running entry", false)
			return m, nil
		}
		gap, side = gapAbove, "above"
	}
	start, stop, ok := gap(m.taken(), row.Entry, m.now)
	if !ok {
		desc := row.Entry.Description
		if desc == "" {
			desc = "(no description)"
		}
		m.setStatus(fmt.Sprintf("no gap %s \"%s\"", side, desc), false)
		return m, nil
	}
	m.dialog = dialogs.NewLogAt(start, stop, m.now, m.projectList(), m.entries)
	return m, textinput.Blink
}

// logGap opens the log dialog on a gap row's span: enter, o, and O agree.
func (m Model) logGap(row panels.Row) (tea.Model, tea.Cmd) {
	m.dialog = dialogs.NewLogAt(row.From, row.To, m.now, m.projectList(), m.entries)
	return m, textinput.Blink
}

// gapHint is the status for e and d on a gap row, which has no entry.
const gapHint = "untracked gap · enter logs it"

// actionTarget is the entry e/d act on: whatever the Timer panel is showing
// (running, else paused) when it's focused, otherwise the list selection.
func (m *Model) actionTarget(rows []panels.Row) *toggl.TimeEntry {
	if m.focus == focusTimer {
		if run := m.runningEntry(); run != nil {
			return run
		}
		if p := m.pausedEntry(); p != nil {
			return p
		}
		m.setStatus("no timer running", false)
		return nil
	}
	row, ok := m.entriesPanel.Selected(rows)
	switch {
	case ok && row.Kind == panels.RowEntry:
		e := row.Entry
		return &e
	case ok && row.Kind == panels.RowGap:
		m.setStatus(gapHint, false)
	}
	return nil
}

// handleEnter resumes a past entry (pre-filled dialog) or stops the running
// one; on an idle Timer panel it opens the create dialog like c does.
func (m Model) handleEnter(rows []panels.Row) (tea.Model, tea.Cmd) {
	if m.focus == focusTimer {
		if run := m.runningEntry(); run != nil {
			cmd := m.enqueue(stopChange("stop", "stopping…", *run, Model.stopCmd))
			return m, cmd
		}
		m.dialog = dialogs.NewStart("Start entry", "", 0, nil, m.projectList(), m.entries)
		return m, textinput.Blink
	}

	row, ok := m.entriesPanel.Selected(rows)
	if ok && row.Kind == panels.RowGap {
		return m.logGap(row)
	}
	if !ok || row.Kind != panels.RowEntry {
		return m, nil
	}
	if row.Entry.Running() {
		cmd := m.enqueue(stopChange("stop", "stopping…", row.Entry, Model.stopCmd))
		return m, cmd
	}
	m.dialog = dialogs.NewStart("Resume entry", row.Entry.Description,
		row.Entry.ProjectID, row.Entry.Tags, m.projectList(), m.entries)
	return m, textinput.Blink
}

func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	status, hint := m.statusTexts(m.width - 1)
	statusLine := " "
	if status != "" {
		if m.statusErr && !m.quitting {
			statusLine = " " + theme.ErrStyle.Render(status)
		} else {
			statusLine = " " + theme.MutedStyle.Render(status)
		}
	}
	if hint != "" {
		if status == "" {
			statusLine = " " + theme.MutedStyle.Render(hint)
		} else {
			statusLine += theme.MutedStyle.Render(" · " + hint)
		}
	}
	// The quota goes right-aligned, but only beside the whole status and
	// hint: on a narrow line it's dropped before either is shortened.
	if q := m.quotaView(); q != "" {
		if gap := m.width - 1 - lipgloss.Width(statusLine) - lipgloss.Width(q); gap >= 2 {
			statusLine += strings.Repeat(" ", gap) + q
		}
	}
	helpView := " " + m.helpLine(m.width-1)
	entriesH := m.entriesHeight()

	timer := panels.Timer(m.runningEntry(), m.pausedEntry(), m.todayTotal(), m.projects, m.now, m.width, m.focus == focusTimer)
	rows := m.rows()
	entriesW := m.entriesWidth()
	filter := panels.ListFilter{Query: m.query()}
	if m.filtering {
		filter.Input = m.filter.View()
	}
	entriesView := m.entriesPanel.View(rows, m.projects, m.now, entriesW, entriesH,
		m.loading, m.focus == focusEntries, filter)
	if entriesW < m.width {
		day := m.now
		switch row, ok := m.entriesPanel.Selected(rows); {
		case ok && row.Kind == panels.RowEntry:
			day = row.Entry.Start
		case ok && row.Kind == panels.RowGap:
			day = row.From
		}
		// The summary counts what the list shows: under /acme, "ACME this week".
		s := panels.Summarize(m.listed(), m.projects, day, m.now)
		s.Filtered = filter.Query != ""
		summary := panels.SummaryView(s, m.now, panels.SummaryWidth, entriesH, m.loading)
		entriesView = lipgloss.JoinHorizontal(lipgloss.Top, entriesView, summary)
	}

	view := lipgloss.JoinVertical(lipgloss.Left, timer, entriesView, statusLine, helpView)

	if m.dialog != nil {
		view = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.dialog.View())
	}
	if m.notice != "" {
		box := m.noticeView()
		x := m.width - lipgloss.Width(box) - 1
		if x > 0 {
			view = theme.Overlay(view, box, x, 1)
		}
	}
	return view
}

// todayTotal is the Timer panel's "today": every loaded entry that starts
// today, listed or not, as the unfiltered Today header counts them.
func (m Model) todayTotal() time.Duration {
	var d time.Duration
	for _, e := range m.entries {
		if sameDay(e, m.now) {
			d += e.Elapsed(m.now)
		}
	}
	return d
}

// timerH is the Timer panel's height; the Entries panel starts below it.
const timerH = 3

// entriesHeight is the Entries panel's height: what the Timer panel, the
// status line, and the help line leave. View, paging, and the mouse all
// measure the list with it.
func (m Model) entriesHeight() int { return max(m.height-timerH-2, 5) }

// listRows is how many rows the Entries panel shows.
func (m Model) listRows() int { return panels.ListRows(m.entriesHeight(), m.filtering) }

// handleMouse: the wheel moves the list selection; a left click selects the
// entry under it or focuses the panel under it. Rows are hit-tested by the
// panel from the offset it drew with.
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	rows := m.rows()
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		m.entriesPanel.Move(rows, -1)
	case msg.Button == tea.MouseButtonWheelDown:
		m.entriesPanel.Move(rows, 1)
	case msg.Button != tea.MouseButtonLeft || msg.Action != tea.MouseActionPress:
	case msg.Y < timerH:
		// The filter line keeps focus on the list while it is open.
		if !m.filtering {
			m.focus = focusTimer
		}
	case msg.X < m.entriesWidth() && msg.Y < timerH+m.entriesHeight():
		i, ok := m.entriesPanel.RowAt(rows, msg.Y-timerH, m.listRows())
		if ok && rows[i].Kind != panels.RowHeader {
			m.entriesPanel.Cursor = i
		} else if m.filtering {
			return m, nil // the filter line, or the panel's border
		}
		m.focus = focusEntries
	}
	return m, nil
}

// isKeyBurst is whether runes that came as one msg are keys, not text: one
// key repeated, or only the list's navigation keys, which change nothing.
func isKeyBurst(runes []rune) bool {
	repeated, nav := true, true
	for _, r := range runes {
		repeated = repeated && r == runes[0]
		nav = nav && strings.ContainsRune("jkgG[]", r)
	}
	return repeated || nav
}

// windowTitle is the terminal title: the Timer panel's entry with its
// elapsed time to the minute, so it changes at most once a minute.
func windowTitle(running, paused *toggl.TimeEntry, now time.Time) string {
	icon, e := "▶", running
	if e == nil {
		icon, e = "⏸", paused
	}
	if e == nil {
		return "lazytoggl"
	}
	d := max(e.Elapsed(now), 0).Truncate(time.Minute)
	clock := fmt.Sprintf("%02d:%02d", int(d/time.Hour), int(d/time.Minute)%60)
	// The title goes out inside an OSC sequence: a control character in the
	// description (ESC, BEL, C1) could end it early and inject another.
	desc := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, label(*e))
	return fmt.Sprintf("%s %s %s · lazytoggl", icon, clock, desc)
}

// noticeView renders the floating API-error popup for the top-right corner.
func (m Model) noticeView() string {
	w := 44
	if max := m.width - 8; w > max {
		w = max
	}
	content := theme.ErrStyle.Render("⚠ API error") + "\n" +
		m.notice + "\n" +
		theme.MutedStyle.Render("esc to dismiss")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Red).
		Padding(0, 1).
		Width(w).
		Render(content)
}

// Helpers.

// isAPIReply reports whether msg answers a service call, after which the
// service may hold a new quota reading.
func isAPIReply(msg tea.Msg) bool {
	switch msg.(type) {
	case dataLoadedMsg, entryStartedMsg, entryStoppedMsg, entryPausedMsg, entryUpdatedMsg,
		entryLoggedMsg, projectCreatedMsg, entryDeletedMsg, deleteFailedMsg, errMsg:
		return true
	}
	return false
}

// liveQuota is the quota reading while it's current. Past its reset time
// the number is stale, so it's dropped until a tick re-reads the service or
// the next reply brings one.
func (m Model) liveQuota() (toggl.Quota, bool) {
	return m.quota, m.hasQuota && m.now.Before(m.quota.ResetsAt)
}

const (
	quotaLow      = 10 // and below: the reset time shows, in amber
	quotaCritical = 3  // and below: red
)

// quotaView is the status line's quota, coloured by how much is left; ""
// without a current reading.
func (m Model) quotaView() string {
	q, ok := m.liveQuota()
	if !ok {
		return ""
	}
	text := fmt.Sprintf("%d req left", q.Remaining)
	style := theme.MutedStyle
	if q.Remaining <= quotaLow {
		text += " · resets " + untilText(q.ResetsAt.Sub(m.now))
		style = lipgloss.NewStyle().Foreground(theme.Amber)
	}
	if q.Remaining <= quotaCritical {
		style = theme.ErrStyle
	}
	return style.Render(text)
}

// untilText is a countdown in whole minutes rounded up, or in seconds for
// the last minute.
func untilText(d time.Duration) string {
	if secs := int((d + time.Second - 1) / time.Second); secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	return fmt.Sprintf("%dm", int((d+time.Minute-1)/time.Minute))
}

func (m *Model) setStatus(s string, isErr bool) {
	m.status = s
	m.statusErr = isErr
}

// keepSelection runs change, which alters the list's rows, and keeps the
// selection on the same entry, or the nearest one when change removed it,
// rather than on the same row index (see panels.Entries.Follow).
func (m *Model) keepSelection(change func()) {
	before := m.rows()
	change()
	m.entriesPanel.Follow(before, m.rows())
}

// selectEntry moves the cursor onto entry id, if it is listed.
func (m *Model) selectEntry(id int64) {
	m.entriesPanel.SelectID(m.rows(), id)
}

// entriesWidth is the Entries panel's width, which the Summary panel shares
// on wide terminals.
func (m Model) entriesWidth() int {
	if panels.SummaryFits(m.width) {
		return m.width - panels.SummaryWidth
	}
	return m.width
}

// savedStatus is the status after an edit. An entry whose start was moved
// outside the fetch window (too old, or after now) stays listed for now but
// won't come back on refresh, so say so rather than let it vanish
// unexplained.
func savedStatus(e toggl.TimeEntry, prevStart, now time.Time) string {
	if e.Start.Equal(prevStart) {
		return "entry saved"
	}
	return windowStatus("entry saved", "moved to", e, now)
}

// loggedStatus is the status after logging a new entry: there is no earlier
// start, so it warns whenever the entry lands outside the window.
func loggedStatus(e toggl.TimeEntry, now time.Time) string {
	return windowStatus("entry logged", "on", e, now)
}

// windowStatus is done, plus a warning when e's start is outside the fetch
// window: it stays listed now but won't come back on refresh.
func windowStatus(done, dayPrep string, e toggl.TimeEntry, now time.Time) string {
	if toggl.InRecentWindow(e.Start, now) {
		return done
	}
	if e.Start.After(now) {
		return done + " — starts after now, outside the list; it drops off on refresh"
	}
	days := int(toggl.RecentEntriesLookback / (24 * time.Hour))
	return fmt.Sprintf("%s — %s %s, outside the %d-day list; it drops off on refresh",
		done, dayPrep, e.Start.Local().Format("Mon, Jan 2"), days)
}

// replaceEntry patches e into m.entries and keeps them newest-first, which
// panels.BuildRows relies on to group days: an edit can move an entry's
// start anywhere, even to another day.
func (m *Model) replaceEntry(e toggl.TimeEntry) {
	found := false
	for i := range m.entries {
		if m.entries[i].ID == e.ID {
			m.entries[i] = e
			found = true
			break
		}
	}
	if !found {
		m.entries = append([]toggl.TimeEntry{e}, m.entries...)
	}
	sort.SliceStable(m.entries, func(i, j int) bool { return m.entries[i].Start.After(m.entries[j].Start) })
}

func (m Model) entryByID(id int64) (toggl.TimeEntry, bool) {
	for _, e := range m.entries {
		if e.ID == id {
			return e, true
		}
	}
	return toggl.TimeEntry{}, false
}

func (m Model) runningEntry() *toggl.TimeEntry {
	for i := range m.entries {
		if m.entries[i].Running() {
			return &m.entries[i]
		}
	}
	return nil
}

// pausedEntry looks up pausedID in m.entries (the source of truth), so a
// paused entry that gets edited or deleted elsewhere stays consistent (or
// disappears) without any separate bookkeeping.
func (m Model) pausedEntry() *toggl.TimeEntry {
	if m.pausedID == 0 {
		return nil
	}
	for i := range m.entries {
		if m.entries[i].ID == m.pausedID {
			return &m.entries[i]
		}
	}
	return nil
}

// projectList is the session's projects, archived included, for the
// dialogs' pickers (which order and filter them). It is nil until projects
// have loaded, which the pickers show instead of offering to create them.
func (m Model) projectList() []toggl.Project {
	if !m.projectsLoaded {
		return nil
	}
	out := make([]toggl.Project, 0, len(m.projects))
	for _, p := range m.projects {
		out = append(out, p)
	}
	return out
}

func (m Model) projectName(id int64) string {
	if p, ok := m.projects[id]; ok && id != 0 {
		return p.Name
	}
	return ""
}

// Commands (async service calls).

// loadCmd fetches entries, plus projects on the initial load only — a
// refresh reuses the session's project map so it costs one request instead
// of two against the hourly quota.
func (m Model) loadCmd(withProjects bool) tea.Cmd {
	svc := m.svc
	load := func() tea.Msg {
		ctx := context.Background()
		entries, err := svc.RecentEntries(ctx)
		if err != nil {
			return errMsg{err}
		}
		msg := dataLoadedMsg{entries: entries}
		if withProjects {
			projects, err := svc.Projects(ctx)
			if err != nil {
				return errMsg{err}
			}
			// Non-nil marks them fetched, even for a workspace with none.
			msg.projects = append([]toggl.Project{}, projects...)
		}
		return msg
	}
	return func() tea.Msg { return loadDoneMsg{load()} }
}

// createProjectError marks a failure to create a project, so the notice can
// say what was refused and that the entry wasn't saved either.
type createProjectError struct {
	name string
	err  error
}

func (e createProjectError) Error() string {
	return fmt.Sprintf("creating project %q: %v", e.name, e.err)
}

func (e createProjectError) Unwrap() error { return e.err }

// createProjectCmd creates a project for an entry being saved (1 request);
// next then saves the entry with it.
func (m Model) createProjectCmd(name, status string, next func(Model, int64) tea.Cmd) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		p, err := svc.CreateProject(context.Background(), name)
		if err != nil {
			return errMsg{createProjectError{name: name, err: err}}
		}
		return projectCreatedMsg{project: p, status: status, next: next}
	}
}

func (m Model) logCmd(req toggl.LogRequest) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		e, err := svc.Log(context.Background(), req)
		if err != nil {
			return errMsg{err}
		}
		return entryLoggedMsg{entry: e}
	}
}

func (m Model) startCmd(req toggl.StartRequest) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		e, err := svc.Start(context.Background(), req)
		if err != nil {
			return errMsg{err}
		}
		return entryStartedMsg{entry: e}
	}
}

func (m Model) stopCmd(id int64) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		e, err := svc.Stop(context.Background(), id)
		if err != nil {
			return errMsg{err}
		}
		return entryStoppedMsg{entry: e}
	}
}

// pauseCmd stops the entry via the same API call as stopCmd, but tags the
// result as a pause so the Timer panel keeps it pinned instead of going idle.
func (m Model) pauseCmd(id int64) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		e, err := svc.Stop(context.Background(), id)
		if err != nil {
			return errMsg{err}
		}
		return entryPausedMsg{entry: e}
	}
}

func (m Model) updateCmd(entry toggl.TimeEntry) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		e, err := svc.Update(context.Background(), entry)
		if err != nil {
			return errMsg{err}
		}
		return entryUpdatedMsg{entry: e}
	}
}

// quit quits, but first sends a pending delete and waits for the changes
// waiting or in flight, so none is silently dropped. A load is not waited
// for. A second q/ctrl+c while waiting quits at once.
func (m Model) quit() (tea.Model, tea.Cmd) {
	if m.quitting {
		if m.sending != nil {
			m.quitErrs = append(m.quitErrs, "quit before Toggl answered: "+m.sending.what+" may not have gone through")
		}
		for _, c := range m.waiting {
			m.quitErrs = append(m.quitErrs, "not sent: "+c.what)
		}
		return m, tea.Quit
	}
	cmd := m.commitPending()
	if m.sending == nil {
		return m, tea.Quit
	}
	m.quitting = true
	m.dialog = nil
	return m, cmd
}

const quittingStatus = "saving before quitting… (q again to quit now)"

// QuitError describes changes that didn't reach Toggl while quitting, for
// printing after the program exits; "" when there were none.
func (m Model) QuitError() string {
	return strings.Join(m.quitErrs, "\n")
}

// deleteWithUndo hides e at once and makes it the pending delete; a delete
// already pending is sent now, since only one can be undone.
func (m Model) deleteWithUndo(e toggl.TimeEntry) (tea.Model, tea.Cmd) {
	cmd := m.commitPending()
	gone := deletedEntry{entry: e, paused: e.ID == m.pausedID}
	m.keepSelection(func() {
		m.pending = &pendingDelete{deletedEntry: gone, deadline: m.now.Add(undoGrace)}
		m.hide(e.ID)
	})
	return m, cmd
}

// withoutDeleted drops the pending delete and deletes still in flight from
// freshly loaded entries: Toggl returns them until the DELETE lands. Their
// hidden copies take the fresh data, so an undo restores what Toggl has.
func (m *Model) withoutDeleted(entries []toggl.TimeEntry) []toggl.TimeEntry {
	out := entries[:0:0]
	for _, e := range entries {
		if !m.patchHidden(e, false) {
			out = append(out, e)
		}
	}
	return out
}

// eachHidden applies f to the pending delete and the deletes in flight.
func (m *Model) eachHidden(f func(*deletedEntry)) {
	if m.pending != nil {
		p := *m.pending // copy: older Models share the pointer
		f(&p.deletedEntry)
		m.pending = &p
	}
	for id, g := range m.deleting {
		f(&g)
		m.deleting[id] = g
	}
}

// patchHidden stores e in its hidden copy, if e is pending or in flight,
// and reports whether it was. paused marks it paused (a pause reply); a
// running copy is never paused.
func (m *Model) patchHidden(e toggl.TimeEntry, paused bool) bool {
	found := false
	m.eachHidden(func(g *deletedEntry) {
		if g.entry.ID == e.ID {
			g.entry = e
			g.paused = (g.paused || paused) && !e.Running()
			found = true
		}
	})
	return found
}

// stopAt mirrors Toggl stopping a running entry when started begins.
func stopAt(e *toggl.TimeEntry, started toggl.TimeEntry) {
	if e.Running() && e.ID != started.ID {
		e.Stop = started.Start
		e.Duration = int64(started.Start.Sub(e.Start).Seconds())
	}
}

// label is an entry's description for messages.
func label(e toggl.TimeEntry) string {
	if e.Description == "" {
		return "(no description)"
	}
	return e.Description
}

// hide removes the entry from m.entries, and so from the list and the
// timer panel, which both read it.
func (m *Model) hide(id int64) {
	for i := range m.entries {
		if m.entries[i].ID == id {
			m.entries = append(m.entries[:i], m.entries[i+1:]...)
			break
		}
	}
	if id == m.pausedID {
		m.pausedID = 0
	}
}

// restore puts a hidden entry back as it was.
func (m *Model) restore(gone deletedEntry) {
	m.replaceEntry(gone.entry)
	if gone.paused {
		m.pausedID = gone.entry.ID
	}
}

// commitPending makes the pending delete, if any, a change to send.
func (m *Model) commitPending() tea.Cmd {
	p := m.pending
	if p == nil {
		return nil
	}
	m.pending = nil
	if m.deleting == nil {
		m.deleting = map[int64]deletedEntry{}
	}
	m.deleting[p.entry.ID] = p.deletedEntry
	gone := p.deletedEntry
	return m.enqueue(change{
		what: "delete " + quoted(gone.entry.Description), failed: ": it's still in Toggl",
		build: func(m Model) tea.Cmd { return m.deleteCmd(gone) },
	})
}

func (m Model) deleteCmd(gone deletedEntry) tea.Cmd {
	svc := m.svc
	id := gone.entry.ID
	return func() tea.Msg {
		if err := svc.Delete(context.Background(), id); err != nil {
			return deleteFailedMsg{gone: gone, err: err}
		}
		return entryDeletedMsg{id: id}
	}
}

// statusTexts is the status and the undo hint for a status line width
// columns wide. While a delete can be undone, the hint rides along with any
// other status, so u is never available without saying so; when they don't
// fit, the description shortens first, then the other status, so "u undo
// (Ns)" stays on screen.
func (m Model) statusTexts(width int) (status, hint string) {
	status = m.status
	if m.quitting {
		status = quittingStatus
	}
	p := m.pending
	if p == nil {
		return ansi.Truncate(status, max(width, 0), "…"), ""
	}
	left := p.deadline.Sub(m.now)
	secs := max(int((left+time.Second-1)/time.Second), 0) // round up
	head, tail := `deleted "`, fmt.Sprintf(`" · u undo (%ds)`, secs)
	desc := label(p.entry)
	if status != "" {
		width -= ansi.StringWidth(status) + len(" · ")
	}
	room := width - ansi.StringWidth(head+tail)
	if room < ansi.StringWidth(desc) {
		desc = ansi.Truncate(desc, max(room, 4), "…")
	}
	hint = head + desc + tail
	if width < ansi.StringWidth(hint) && status != "" {
		over := ansi.StringWidth(hint) - width
		status = ansi.Truncate(status, max(ansi.StringWidth(status)-over, 1), "…")
	}
	return status, hint
}
