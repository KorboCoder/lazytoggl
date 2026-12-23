# Design

## Context

- `m.entries` is the source of truth. The list's rows are rebuilt every frame and in
  each key handler with `panels.BuildRows(m.entries, m.now)`, which also computes the
  day totals; the cursor is an index into those rows.
- `o` / `O` (`gapBelow`, `gapAbove`) already read `m.entries`, not the rows.
- The Summary panel is computed from `m.entries` and the selected row's day.
- `esc` outside dialogs only dismisses the error popup.

Requirements: `specs/entries-list/spec.md`, `specs/summary/spec.md`. Motivation:
`proposal.md`.

## Goals / Non-Goals

**Goals:**
- Every handler sees the same rows the panel draws, so an action never lands on an
  entry the user can't see.
- Totals under a filter are the totals of what's listed.

**Non-Goals:**
- Fuzzy matching, regexes, or field prefixes (`project:acme`).
- Filtering the Timer panel: it shows the running or paused entry whatever the filter.
- Remembering the filter across launches.

## Decisions

### 1. The filter is a string; the rows are derived from it

```go
filter    textinput.Model // its Value() is the query
filtering bool            // the filter line is open and takes the keys
```

`filterEntries(entries, query, projects)` is pure: it keeps the entries for which
every whitespace-separated term of `query`, lowercased, is a substring of the
lowercased description or project name. An empty query keeps them all. One helper
builds what is listed:

```go
func (m Model) rows() []panels.Row {
	return panels.BuildRows(m.listed(), m.now)
}
```

Every `BuildRows(m.entries, …)` call goes through it, so the cursor indexes the same
rows in `View`, `Move`, `Selected`, `SelectID`, and `Clamp`. A hidden entry has no row,
so the cursor can't sit on one. `BuildRows` already totals the entries it is given, so
the filtered day totals need no new code.

- *Alternative:* a `Hidden` flag on each `Row`, with `Move` skipping hidden rows.
  Rejected: totals, `Selected`, scrolling, and the empty state would each need to
  remember the flag.

States: closed (`!filtering`, empty value), typing (`filtering`), applied
(`!filtering`, non-empty value). `enter` with an empty value closes the line, so there
is no applied-but-empty state.

### 2. The input is a bubbles `textinput` with a static cursor

It gives cursor movement, word deletion, and paste for free, like the dialogs. Its
cursor doesn't blink (`cursor.CursorStatic`), so the app needs no blink routing for a
line that isn't a dialog, and the synchronous test driver stays synchronous.

### 3. `/` works from either panel

`/` opens the filter from the Timer panel too and moves focus to the list. The Timer
panel has nothing to filter, so a `/` that did nothing there would just be a dead key.

### 4. While typing, the filter owns the keyboard

`handleFilterKey` runs before the global keys: `enter` applies, `esc` clears,
`up` / `down` move the selection (they type nothing), `ctrl+c` quits through `quit()`
(which still sends a pending delete first), and everything else goes to the input.
`j` / `k` type letters, as they must for a word like "jira".

### 5. The cursor while filtering

After each edit, the entry that was selected stays selected if it still matches;
otherwise the cursor goes to the first match, as lazygit does. Clearing the filter
(`esc`) selects the same entry in the full list. When entries change (a start, a log,
an edit) and the changed entry doesn't match, the cursor clamps onto a listed row.

### 6. `esc` closes the topmost thing

In the list, `esc` dismisses the error popup if one shows, and otherwise clears an
applied filter. The popup floats over everything, so it goes first; one `esc` never
does both, which would throw away a filter the user may not have meant to drop.

### 7. The Summary panel follows the filter

`Summarize` gets the listed entries, and the title reads `Summary · filtered`; a day
with no matches says `no matches` instead of `nothing tracked`. The filter's question
is "how long on X", and the week total under a filter answers it in one place; the day
headers only answer it per day. The title keeps it from being read as the whole day,
and `esc` brings the full numbers back.

- *Alternative:* keep the summary unfiltered, as "the truth" beside a filtered list.
  Rejected: the panel follows the cursor's day, so it would show the whole day next to
  a list that hides most of it, and `/acme` would still not answer "ACME this week".

### 8. Hidden by the filter, but reported

A started, logged, or saved entry that doesn't match stays hidden, and its status gets
` · hidden by the filter`, so it doesn't seem lost. Gaps (`o` / `O`) keep using
`m.entries`: a gap must not overlap an entry just because the filter hides it.

### 9. The panel shows it

`Entries.View` takes the query and, while typing, the rendered input line:

- Title `Entries · /<query> (<matches>)` whenever the query isn't empty, typing or
  applied; the query is cut with `…` so the title fits the border.
- While typing, the panel's last line is the input (`/ stand▏`); the rows get one line
  fewer and scroll as before.
- No matches: `no entries match "<query>"`, muted, in place of the rows.

### API request cost

| | Requests |
|---|---|
| Startup | unchanged |
| `/`, typing, `enter`, `esc` | 0 |
| Refresh | unchanged; the filter applies to the new entries |

## Risks / Trade-offs

- [A filter hides an entry the user just started or logged] → The status line says it
  is hidden, and the Timer panel still shows a running entry.
- [The range column widens for `+1` only when a listed entry crosses midnight] → It is
  decided from the listed rows, so the column can change width when the filter changes;
  rows still line up in every frame.
- [`esc` no longer dismisses the popup and clears the filter together] → Two presses
  when both are showing; each press has one visible effect.

## Migration Plan

UI only, with no API, data, or config change. Rollback is reverting the commits.
