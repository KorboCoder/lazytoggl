# Design

## Context

- `Entries.View` renders every row through `renderRow`, which works out its widths
  inline per row: a fixed 8-column duration, a 12-column project that drops below 50
  inner columns, and the description taking the rest. Widths are counted in runes.
- Header rows carry `Label` (`Today`, `Yesterday`, or `Mon, Jan 2`) and `Total`, and
  render as `Label · Total` in `HeaderStyle`.
- `Timer` renders `icon desc … project  clock`, also counting runes.
- `toggl.TimeEntry` has `Start` and `Stop` (zero while running). Everything this change
  shows is already in memory.

Requirements: `specs/entries-list/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- See every entry's start and end at a glance, and which day a header is.
- Columns line up in every row at every width; nothing wraps.

**Non-Goals:**
- Showing gaps between entries as rows (a separate idea; `o` / `O` already find them).
- Seconds in the range, or a 12-hour clock setting.

## Decisions

### 1. A column layout decided once per frame

```go
type columns struct {
	inner, desc, proj, rng int // display widths; proj and rng are 0 when dropped
}

func layoutColumns(iw int, overnight bool) columns
```

`View` computes it once from the inner width and hands it to every row, so rows can't
disagree about widths. A row is `cursor(2) run(2) desc [2 proj] [2 range] 2 dur(8)`,
which fills the inner width exactly. (The old arithmetic left 2 columns unused at the
right and no gap between the description and the project.)

- *Alternative:* keep inline arithmetic in `renderRow` and add the range to it. Rejected:
  the header also needs the duration column's position, and the drop rules would be
  repeated in both.

### 2. Drop order: range, then project, keeping 22 columns of description

The description is what identifies an entry, so it never drops. Optional columns are
added only while the description keeps at least 22 columns: the project (needs 14 more
columns), then the range (13 or 15 more). 22 is what keeps the existing rule that the
project drops below 50 inner columns. The range therefore shows from 63 inner columns
(a 67-column terminal), or 65 when some entry crosses midnight.

| Terminal | Columns shown |
|---|---|
| 120, 80 | description, project, range, duration |
| 60 | description, project, duration |
| 50 | description, duration |

- *Alternative:* drop the project before the range. Rejected by the brief's order and
  because the project is colored, so it identifies entries at a glance even when cut.

### 3. The range column's width depends on the data, not on what is scrolled into view

The range is `HH:MM–HH:MM` (11 columns), left-aligned so starts and ends line up. A
`+N` suffix needs 2 more. The column is 13 wide when any listed entry stops on a later
day than it starts, otherwise 11. It is decided from all rows, not the visible ones, so
scrolling never shifts the columns.

- *Alternative:* always 13. Rejected: 2 columns of permanent padding between the range
  and the duration for a case most days never have.
- *Alternative:* decide from the visible rows. Rejected: the layout would jump while
  scrolling.

The day offset compares local calendar dates, so DST days count as one day.

### 4. Header rows

`Row` gains `Date string`, set only when the label is relative (`Today`, `Yesterday`)
to the `Mon, Jan 2` form older headers already use as their label. The header renders
the label in `HeaderStyle`, then ` · <date>` in `MutedStyle`, then the total in
`HeaderStyle`, right-aligned to the inner width, which is where the duration column
ends. When the line is too narrow, the date goes first, then the label is truncated;
the total always stays.

### 5. Timer panel `since`

`since HH:MM` (start, local) sits between the project and the clock in `MutedStyle`,
for the running and the paused entry. It drops when the description would get fewer
than 22 columns with it, the same rule as the list.

### 6. Display width everywhere these panels measure

`theme.Truncate` cuts by display width (`ansi.Truncate`) instead of runes, and the
panels pad with `lipgloss.Width`. Other callers of `Truncate` (dialogs) get the same
fix for free; for ASCII and Latin text the result is unchanged.

### API request cost

| | Requests |
|---|---|
| Startup | unchanged |
| Per action | 0 (rendering only) |
| Per refresh | unchanged |

## Risks / Trade-offs

- [The en dash and ellipsis are East Asian "ambiguous" width] → The app already renders
  `—`, `…`, and `·` in its rows; terminals in a CJK locale that draw them double-wide
  are already off by the same amount.
- [An entry longer than 9 days would show `+10`, 3 columns] → Toggl entries that long
  are not realistic here (the list covers 8 days); it would only push the duration
  right by one column on that row.

## Migration Plan

Rendering only, with no API, data, or config change. Rollback is reverting the commits.
