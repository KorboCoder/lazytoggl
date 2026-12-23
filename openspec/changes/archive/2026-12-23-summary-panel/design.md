# Design

## Context

- `View` stacks the Timer panel, the Entries panel, the status line, and the help bar,
  each the full terminal width. `Entries.View` decides its columns per frame from its
  inner width with `layoutColumns`: the range shows from 63 inner columns, 65 when an
  entry crosses midnight, so from a 69-column panel it always shows.
- `m.entries` holds the 8-day window (`toggl.RecentEntriesSince`), newest first, with
  the running entry's `Elapsed` computed from `now`. List headers attribute an entry to
  the local day it starts on.
- `projectLabel` maps a project ID to its name and color, `—` and no color for none.

Requirements: `specs/summary/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- Answer "where did my day / week go" at a glance, without a request.
- Use the empty width of wide terminals without costing the list a column.

**Non-Goals:**
- A daily or weekly goal (needs config).
- Fetching older weeks to fill unloaded days (costs requests; the list doesn't have
  them either).
- Focusing or navigating inside the summary.

## Decisions

### 1. A pure aggregation, then a renderer

```go
type DayState int // DayLoaded, DayPartial, DayNotLoaded, DayFuture

type ProjectTotal struct {
	ProjectID   int64 // 0: no project
	Name, Color string
	Total       time.Duration
	Running     bool // holds the running entry
}

type DayTotal struct {
	Date     time.Time // local midnight
	State    DayState
	Total    time.Duration
	Projects []ProjectTotal // largest first
}

type Summary struct {
	Week     [7]DayTotal // Monday first
	Selected int         // index of the summarized day
}

func Summarize(entries []toggl.TimeEntry, projects map[int64]toggl.Project, day, now time.Time) Summary
func SummaryView(s Summary, now time.Time, width, height int, loading bool) string
```

The day section is `Week[Selected]`, so the day and its week row can't disagree, and
the week total is the sum of the rows. `app.go` only picks `day` (the start of the
entry under the cursor, or `now`) and joins the panel.

- *Alternative:* a stateful panel like `Entries`. Rejected: the summary has no cursor or
  scroll, so there is no state to own.

### 2. Day attribution and ordering

An entry counts toward the local day it starts on, in full, like the list headers, so
a day header and the summary always agree. Projects sort by total, largest first, then
by name, so ties don't flicker between frames.

### 3. Loaded, partial, not loaded, future

The window starts at `now − 8 days`, which falls mid-day.

| State | When | Week row | Day section |
|---|---|---|---|
| Loaded | the day starts in the window and isn't after today | bar and total, `0m` when empty | header and projects |
| Partial | the window starts during the day | muted `·` | projects so far, `partial` beside the date |
| Not loaded | the day ends before the window | muted `·` | never selected (no entries) |
| Future | after today | blank | `nothing tracked` |

A partial day shows `·` in the week rather than its partial total: a number there would
read as the day's real total. Any `·` adds a muted footnote `· not loaded; total is
partial`. The week total still sums everything loaded, as a lower bound.

- *Alternative:* show `0m` for unloaded days. Rejected by the goal: it reads as a day
  with nothing tracked.

### 4. Layout and threshold

The panel is 36 columns (32 inside). It shows when the terminal is at least
`fullListWidth + 36` = 105 columns, where `fullListWidth` (69) is computed from the
list's column constants: the narrowest panel that keeps the description at 22 columns
with project and an overnight range. The threshold therefore follows the list layout
if its constants change, and the list never loses a column to the summary.

Inside (32 columns):

```
Today · Wed, Dec 23       3h 05m      header: label, muted date, total
ACME         ███████████  1h 50m      name 12, bar 11, time 7
—            ██▌             30m
                                      blank
This week · Dec 21–27    12h 40m
  Mon 21  ███████████████ 6h 10m      gutter 2, label 6, bar 15, time 7
▸ Today   ████████        3h 05m
  Thu 24
```

Project bars use eighth blocks for a smooth length; week bars are stacked by project
color with cumulative rounding to whole cells, so segments never leave gaps. Every
line is built to exactly the inner width with `lipgloss.Width` and `theme.Truncate`;
`theme.Panel` draws the box.

Projects that don't fit fold into a muted `+N more` row with their summed time, leaving
the week whole. The day always keeps three project rows (two and the fold, or three
projects): on a shorter panel the week's last days are cut instead, as `theme.Panel`
does for any panel, because the day is the summary's main answer and the last rows of a
week are most often days that haven't happened yet.

- *Alternative:* a 7-column vertical chart for the week. Rejected: it needs several rows
  of height for a coarse resolution and can't show per-day totals as text.
- *Alternative:* a summary below the list. Rejected: height is the scarce dimension in a
  list; width is what wide terminals waste.

### API request cost

| | Requests |
|---|---|
| Startup | unchanged |
| Per action | 0 (rendering only) |
| Per refresh | unchanged |

## Risks / Trade-offs

- [Block elements and `▸` are East Asian ambiguous width] → Same caveat as the `—` and
  `…` the app already draws; terminals that render them double-wide are already off.
- [Computed every frame] → One pass over at most a few hundred entries per second-tick;
  negligible.
- [Unknown project IDs (projects not yet loaded) all show as `—`] → Grouped by ID, so
  they stay separate rows; projects load with the first fetch.

## Migration Plan

Rendering only, with no API, data, or config change. Rollback is reverting the commits.
