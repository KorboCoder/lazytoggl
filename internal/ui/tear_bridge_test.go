package ui

// The Go half of the Tear models in tear/: a line-oriented JSON bridge that
// drives the real Model. It differs from driver_test.go in one way that
// matters: a service call isn't answered at once. It is queued, and the model
// test chooses when Toggl processes it ("serve"/"fail") and, separately, when
// the reply reaches the UI ("deliver"), as concurrent requests really behave.
//
// It only runs when tear/bridge.ts starts it (LAZYTOGGL_TEAR_BRIDGE=1).

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui/panels"
)

// tearService is Toggl with no latency and the bridge's clock. Calls apply
// atomically, in the order the test serves them.
type tearService struct {
	now      time.Time
	entries  []toggl.TimeEntry
	projects []toggl.Project
	nextID   int64
	fail     bool // the next call fails without being applied
	// clobbered notes each Update that sent other times or another project
	// than the server had: a lost update, when the test only renames.
	clobbered []string
	// invalid notes entries saved with impossible times, and entries logged
	// as "gap" that overlap one Toggl already has.
	invalid []string
}

func (s *tearService) failed() error {
	if s.fail {
		return errors.New("tear: injected failure")
	}
	return nil
}

func (s *tearService) Me(context.Context) (toggl.Me, error) { return toggl.Me{}, s.failed() }
func (s *tearService) Quota() (toggl.Quota, bool)           { return toggl.Quota{}, false }

func (s *tearService) RecentEntries(context.Context) ([]toggl.TimeEntry, error) {
	if err := s.failed(); err != nil {
		return nil, err
	}
	var out []toggl.TimeEntry
	for _, e := range s.entries {
		if e.Running() || toggl.InRecentWindow(e.Start, s.now) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.After(out[j].Start) })
	return out, nil
}

func (s *tearService) Projects(context.Context) ([]toggl.Project, error) {
	return append([]toggl.Project(nil), s.projects...), s.failed()
}

func (s *tearService) CreateProject(_ context.Context, name string) (toggl.Project, error) {
	if err := s.failed(); err != nil {
		return toggl.Project{}, err
	}
	s.nextID++
	p := toggl.Project{ID: s.nextID, Name: name, Active: true}
	s.projects = append(s.projects, p)
	return p, nil
}

func (s *tearService) Start(_ context.Context, req toggl.StartRequest) (toggl.TimeEntry, error) {
	if err := s.failed(); err != nil {
		return toggl.TimeEntry{}, err
	}
	s.nextID++
	e := toggl.TimeEntry{ID: s.nextID, WorkspaceID: 1, ProjectID: req.ProjectID, Description: req.Description,
		Start: s.now, Duration: -1, Tags: toggl.NormalizeTags(req.Tags)}
	for i := range s.entries {
		stopAt(&s.entries[i], e)
	}
	s.entries = append(s.entries, e)
	return e, nil
}

func (s *tearService) Log(_ context.Context, req toggl.LogRequest) (toggl.TimeEntry, error) {
	if err := s.failed(); err != nil {
		return toggl.TimeEntry{}, err
	}
	s.nextID++
	e := toggl.TimeEntry{ID: s.nextID, WorkspaceID: 1, ProjectID: req.ProjectID, Description: req.Description,
		Start: req.Start, Stop: req.Stop, Duration: int64(req.Stop.Sub(req.Start).Seconds()), Tags: toggl.NormalizeTags(req.Tags)}
	s.checkTimes(e)
	s.checkGap(e)
	s.entries = append(s.entries, e)
	return e, nil
}

func (s *tearService) find(id int64) (*toggl.TimeEntry, error) {
	if err := s.failed(); err != nil {
		return nil, err
	}
	for i := range s.entries {
		if s.entries[i].ID == id {
			return &s.entries[i], nil
		}
	}
	return nil, errors.New("time entry not found")
}

func (s *tearService) Stop(_ context.Context, id int64) (toggl.TimeEntry, error) {
	e, err := s.find(id)
	if err != nil {
		return toggl.TimeEntry{}, err
	}
	if e.Running() {
		e.Stop = s.now
		e.Duration = int64(s.now.Sub(e.Start).Seconds())
	}
	return *e, nil
}

func (s *tearService) Update(_ context.Context, u toggl.TimeEntry) (toggl.TimeEntry, error) {
	e, err := s.find(u.ID)
	if err != nil {
		return toggl.TimeEntry{}, err
	}
	if !u.Start.Equal(e.Start) || !u.Stop.Equal(e.Stop) || u.ProjectID != e.ProjectID {
		s.clobbered = append(s.clobbered, fmt.Sprintf("entry %d: server had %s, update sent %s", u.ID, span(*e), span(u)))
	}
	if span(u) != span(*e) { // an untouched short entry is fine
		s.checkTimes(u)
	}
	*e = u
	return u, nil
}

func (s *tearService) Delete(_ context.Context, id int64) error {
	if _, err := s.find(id); err != nil {
		return err
	}
	for i := range s.entries {
		if s.entries[i].ID == id {
			s.entries = append(s.entries[:i:i], s.entries[i+1:]...)
			break
		}
	}
	return nil
}

// checkTimes notes in invalid what no dialog should ever save.
func (s *tearService) checkTimes(e toggl.TimeEntry) {
	now := s.now
	switch {
	case e.Running() && e.Start.After(now):
		s.invalid = append(s.invalid, "running from the future: "+span(e))
	case !e.Running() && e.Stop.Sub(e.Start) < time.Minute:
		s.invalid = append(s.invalid, "shorter than a minute: "+span(e))
	}
}

// checkGap notes in invalid an entry logged as "gap" that overlaps another.
func (s *tearService) checkGap(e toggl.TimeEntry) {
	now := s.now
	if e.Description != "gap" {
		return
	}
	for _, o := range s.entries {
		if o.ID != e.ID && o.Start.Before(e.Stop) && end(o, now).After(e.Start) {
			s.invalid = append(s.invalid, fmt.Sprintf("gap %s overlaps %q %s", span(e), o.Description, span(o)))
		}
	}
}

func span(e toggl.TimeEntry) string {
	if e.Running() {
		return e.Start.Format("Jan2 15:04:05") + "-running"
	}
	return e.Start.Format("Jan2 15:04:05") + "-" + e.Stop.Format("15:04:05")
}

// tearCall is a request the UI made: queued, then served, then delivered.
type tearCall struct {
	id    int
	name  string
	cmd   tea.Cmd
	reply tea.Msg // non-nil once served
}

type tearBridge struct {
	svc   *tearService
	m     Model
	calls []*tearCall
	next  int
	quit  bool
}

func newTearBridge(width, height int) *tearBridge {
	b := &tearBridge{svc: &tearService{now: fixedNow, nextID: 1000, entries: fixtureEntries(), projects: []toggl.Project{
		{ID: 101, Name: "ACME", Active: true}, {ID: 102, Name: "Internal", Active: true},
	}}}
	b.m = New(b.svc)
	b.send(tea.WindowSizeMsg{Width: width, Height: height})
	b.send(tickMsg(b.svc.now))
	entries, _ := b.svc.RecentEntries(context.Background())
	projects, _ := b.svc.Projects(context.Background())
	b.send(dataLoadedMsg{entries: entries, projects: projects})
	return b
}

func (b *tearBridge) send(msg tea.Msg) {
	mm, cmd := b.m.Update(msg)
	b.m = mm.(Model)
	b.exec(cmd)
}

// callNames maps a change (its first word) to the request the models know.
var callNames = map[string]string{"edit": "update", "resume": "start"}

// exec sorts a command by the function that made it: service calls are
// queued, dialog messages and batches run now, and timers (ticks, cursor
// blinks), which would sleep, are dropped: the test moves the clock.
func (b *tearBridge) exec(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	name := runtime.FuncForPC(reflect.ValueOf(cmd).Pointer()).Name()
	switch {
	case strings.Contains(name, "Tick"), strings.Contains(name, "bubbles/"):
		return
	case strings.Contains(name, "loadCmd"):
		b.next++
		b.calls = append(b.calls, &tearCall{id: b.next, name: "load", cmd: cmd})
		return
	case strings.Contains(name, "changeCmd"):
		what, _, _ := strings.Cut(b.m.sending.what, " ")
		if n, ok := callNames[what]; ok {
			what = n
		}
		b.next++
		b.calls = append(b.calls, &tearCall{id: b.next, name: what, cmd: cmd})
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			b.exec(c)
		}
	case tea.QuitMsg:
		b.quit = true
	default:
		if strings.Contains(fmt.Sprintf("%T", msg), "dialogs.") {
			b.send(msg)
		}
	}
}

func tearKey(s string) tea.KeyMsg {
	named := map[string]tea.KeyType{
		"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab, "shift+tab": tea.KeyShiftTab,
		"ctrl+u": tea.KeyCtrlU, "ctrl+a": tea.KeyCtrlA, "ctrl+x": tea.KeyCtrlX, "ctrl+d": tea.KeyCtrlD,
		"backspace": tea.KeyBackspace, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	}
	if t, ok := named[s]; ok {
		return tea.KeyMsg{Type: t}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

type tearRequest struct {
	Op     string   `json:"op"` // open, keys, serve, fail, deliver, wait, resize
	Keys   []string `json:"keys"`
	Call   int      `json:"call"`
	Secs   int      `json:"secs"`
	Width  int      `json:"width"`
	Height int      `json:"height"`
}

func (b *tearBridge) act(r tearRequest) error {
	switch r.Op {
	case "keys":
		for _, k := range r.Keys {
			b.send(tearKey(k))
		}
	case "resize":
		b.send(tea.WindowSizeMsg{Width: r.Width, Height: r.Height})
	case "wait":
		b.svc.now = b.svc.now.Add(time.Duration(r.Secs) * time.Second)
		b.send(tickMsg(b.svc.now))
	case "serve", "fail", "deliver":
		for i, c := range b.calls {
			if c.id != r.Call {
				continue
			}
			if r.Op == "deliver" {
				b.calls = append(b.calls[:i:i], b.calls[i+1:]...)
				b.send(c.reply)
				return nil
			}
			b.svc.fail = r.Op == "fail"
			c.reply = c.cmd()
			b.svc.fail = false
			return nil
		}
		return fmt.Errorf("no call %d", r.Call)
	default:
		return fmt.Errorf("unknown op %q", r.Op)
	}
	return nil
}

type tearEntry struct {
	ID      int64  `json:"id"`
	Desc    string `json:"desc"`
	Span    string `json:"span"`
	Project int64  `json:"project"`
	Start   int64  `json:"start"`
	Running bool   `json:"running"`
}

type tearCallSnap struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Served bool   `json:"served"`
}

type tearSnap struct {
	UI        []tearEntry    `json:"ui"` // in list order
	Server    []tearEntry    `json:"server"`
	Calls     []tearCallSnap `json:"calls"`
	Pending   int64          `json:"pending"`  // the delete u can undo, or 0
	Deleting  int            `json:"deleting"` // deletes in flight
	Paused    int64          `json:"paused"`
	Dialog    string         `json:"dialog"`
	Loading   bool           `json:"loading"`
	Status    string         `json:"status"`
	Rows      int            `json:"rows"`
	Cursor    string         `json:"cursor"` // what the cursor is on: none, header, entry, gap
	ViewSize  [2]int         `json:"viewSize"`
	Size      [2]int         `json:"size"`
	Clobbered []string       `json:"clobbered"`
	Invalid   []string       `json:"invalid"`
	Quit      bool           `json:"quit"`
	Quitting  bool           `json:"quitting"`
}

func tearEntries(in []toggl.TimeEntry) []tearEntry {
	out := []tearEntry{}
	for _, e := range in {
		out = append(out, tearEntry{e.ID, e.Description, span(e), e.ProjectID, e.Start.Unix(), e.Running()})
	}
	return out
}

func (b *tearBridge) snap() tearSnap {
	m := b.m
	view := m.View()
	s := tearSnap{
		UI: tearEntries(m.entries), Server: tearEntries(b.svc.entries), Calls: []tearCallSnap{},
		Deleting: len(m.deleting), Paused: m.pausedID, Loading: m.loading, Status: m.status,
		Cursor: "none", Clobbered: append([]string{}, b.svc.clobbered...), Invalid: append([]string{}, b.svc.invalid...), Quit: b.quit, Quitting: m.quitting,
		ViewSize: [2]int{lipgloss.Width(view), lipgloss.Height(view)}, Size: [2]int{m.width, m.height},
	}
	for _, c := range b.calls {
		s.Calls = append(s.Calls, tearCallSnap{c.id, c.name, c.reply != nil})
	}
	if m.pending != nil {
		s.Pending = m.pending.entry.ID
	}
	if m.dialog != nil {
		s.Dialog = fmt.Sprintf("%T", m.dialog)
	}
	rows := m.rows()
	s.Rows = len(rows)
	if r, ok := m.entriesPanel.Selected(rows); ok {
		s.Cursor = map[panels.RowKind]string{panels.RowHeader: "header", panels.RowEntry: "entry", panels.RowGap: "gap"}[r.Kind]
	}
	return s
}

func TestTearBridge(t *testing.T) {
	if os.Getenv("LAZYTOGGL_TEAR_BRIDGE") != "1" {
		t.Skip("only runs under tear (see tear/bridge.ts)")
	}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 1<<20)
	out := json.NewEncoder(os.Stdout)
	var b *tearBridge
	for in.Scan() {
		var r tearRequest
		reply := map[string]any{}
		err := json.Unmarshal(in.Bytes(), &r)
		if err == nil {
			err = func() (err error) {
				defer func() {
					if p := recover(); p != nil {
						buf := make([]byte, 4096)
						err = fmt.Errorf("panic: %v\n%s", p, buf[:runtime.Stack(buf, false)])
					}
				}()
				if r.Op == "open" {
					b = newTearBridge(r.Width, r.Height)
				} else if err := b.act(r); err != nil {
					return err
				}
				reply["snap"] = b.snap()
				return nil
			}()
		}
		if err != nil {
			reply["error"] = err.Error()
		}
		if err := out.Encode(reply); err != nil {
			t.Fatal(err)
		}
	}
}
