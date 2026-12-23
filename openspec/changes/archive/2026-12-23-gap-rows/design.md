# Design

## Context

- `panels.BuildRows(entries, now)` flattens the newest-first entries into day headers
  and entry rows; every handler and the view build rows through `Model.rows()`, which
  applies the `/` filter first.
- `internal/ui/gaps.go` holds the gap rules for `o` / `O`: `gapBelow(entries, sel, now)`
  is the stretch from the latest end among `sel`'s day's earlier entries up to `sel`'s
  start, clipped clear of entries on other days and refused when it overlaps any entry
  or is under a minute.
- `panels.Entries` moves the cursor over "selectable" rows: today every row that is not
  a header.

Requirements: `specs/*/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- One source of truth: a gap row and `o` on the entry above it always show the same
  span, to the second.
- A gap row reads as an annotation on the day, never as a fourth kind of entry.

**Non-Goals:**
- Gaps before a day's first entry, after its last, or up to now. Those have no second
  entry to bound them; `o` / `O` and `m` cover them.
- A setting for the threshold. 5 minutes is a constant.

## Decisions

### 1. A gap row is the gap `o` opens on the entry above it

`BuildRows` gains a `GapFunc` parameter:

```go
type GapFunc func(above, below toggl.TimeEntry) (from, to time.Time, ok bool)
```

Between two consecutive entries of one day it asks for the gap and, when `ok`, adds a
`RowGap` row holding `From` / `To`. `nil` adds none. The rule lives in `gaps.go`:

```go
func listGap(entries []toggl.TimeEntry, now time.Time) panels.GapFunc {
	return func(above, below toggl.TimeEntry) (time.Time, time.Time, bool) {
		from, to, ok := gapBelow(entries, above, now)
		return from, to, ok && from.After(below.Start) && to.Sub(from) >= minGapRow
	}
}
```

`gapBelow` already takes the latest end among *all* of the day's earlier entries, so an
earlier long entry that overlaps `below` closes the gap correctly, and its overlap check
refuses any span that touches an entry. `from.After(below.Start)` rejects the one case
where `gapBelow` falls back to its 30-minute default instead of measuring against
`below`: two entries starting at the same instant.

- *Alternative:* `gapAbove(below)`. Rejected: when an earlier, longer entry outlasts
  `below`, `gapAbove` starts at `below`'s stop, overlaps that entry, and is refused,
  hiding a real hole. `gapBelow(above)` measures from the latest end.
- *Alternative:* move the gap rules into `panels`. Rejected: they are the domain rules
  of `o` / `O`, and the panel only needs to know where to put the rows.

### 2. Gap rows are selectable; jumps land on entries

`RowGap` is selectable, so `j` / `k`, the wheel, and clicks reach it with no new code
in `Move` or `RowAt`. `g` / `G` and `]` / `[` already aim at a day's first or last row,
and a gap row is never either, so they keep landing on entries. `ctrl+d` / `ctrl+u`
seek the nearest selectable row and may stop on a gap, like `j` would.

- *Alternative:* skip gap rows like headers and reach them only with `o` / `O`.
  Rejected: then the row is something you see but cannot act on, and `o` / `O` already
  reach every gap without a row.

### 3. What keys do on a gap row

- `enter`, `o`, `O` open `dialogs.NewLogAt(from, to, …)`. The row's span is already
  the `o` span, so `o` and `O` agree with `enter` instead of measuring from a missing
  entry.
- `e`, `d` set the status `untracked gap · enter logs it`: the key does nothing, but
  says why and points at what does.
- `space` keeps toggling the Timer panel. It acts "anywhere" today, independent of the
  selection; making it dead on a gap row would break that rule for no gain.

### 4. Hidden under a filter

`rows()` passes `listGap(m.entries, m.now)` only when the query is empty. A filtered
list skips entries, so a gap between two listed entries may be covered by a hidden one.
Measuring gaps against every entry and showing them in the filtered list would be
truthful but confusing (a gap row between two rows that don't touch the gap's ends),
and the filter is for totals, not for filling holes.

### 5. Rendering

```
│ > ▶ Writing project plan #deep-work  ACME          11:50–now    00:10:00 │
│       ┄ 1h 35m untracked                           10:15–11:50           │
│     Standup #meeting                 —             10:00–10:15  00:15:00 │
```

The label starts two columns into the description column, and the range sits in the
range column, so a gap's ends line up with the neighbouring entries' ends. The
duration column stays empty: it holds only tracked time. `┄`, `untracked`, and the
range use a new `theme.Faint` colour, dimmer than muted text; the length uses the
muted colour so the number is the first thing read.

When the range column is dropped (narrow panels), the range follows the label if the
row has room; otherwise it drops, then ` untracked`, so the row shortens to `┄ 1h 35m`
and never wraps. The label's length uses `theme.FormatTotal`, like day totals.

### 6. Summary day and help line

The Summary panel summarizes the day of the selected row: a gap row's `From` day.
The help line on a gap row lists `enter log gap`, then the keys that don't depend on
an entry (`space`, `c`, `m`, `/`, `tab`).

## Risks / Trade-offs

- **More rows to step through.** A day with many short holes gets longer. The 5-minute
  floor keeps switching slop (a minute here and there) out.
- **Cost per frame.** `gapBelow` is linear in the loaded entries and runs once per
  consecutive pair, so building rows is quadratic: about 3,600 comparisons for 60
  entries, per frame. Negligible next to rendering.
- **Existing tests.** The fixtures have a 1h 35m hole between "Standup" and the running
  entry, so tests that step from the running entry to "Standup" with `j` now step over
  a gap row.
