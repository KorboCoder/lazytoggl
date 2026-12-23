# Proposal

## Why

Filling a timesheet means finding the holes in a day. `o` / `O` already log into the
gap next to an entry, but the user has to spot the gap first, by reading clock ranges
row against row and subtracting in their head. The list knows where every hole is;
it should say so.

## What Changes

- **Gap rows.** Between two consecutive entries of the same day, an untracked stretch
  of 5 minutes or more shows as its own muted row, indented under the descriptions,
  with its length and its range in the range column:
  `┄ 1h 35m untracked  10:15–11:50`. It reads as a note on the day, not an entry: no
  duration in the duration column, no project, dimmer than the rows around it.
- **Same gaps as `o` / `O`.** A gap row is exactly the gap `o` opens on the entry
  above it, computed by the same function, so the row and the key can never disagree.
  Overlapping entries leave no gap; nothing shows before a day's first entry, after
  its last, or between days.
- **Gap rows are selectable.** `j` / `k` and the wheel stop on them; a click selects
  one. `enter`, `o`, or `O` on a gap row opens the log dialog on exactly that gap;
  logging it fills the hole and the row disappears. `e` and `d` do nothing there but
  say `untracked gap · enter logs it`.
- **Jumps land on entries.** `g` / `G` and `]` / `[` go to entries, as before (a gap
  is never a day's first or last row); a half page may stop on a gap row like `j`.
- **Hidden under a filter.** While a filter is typed or applied, no gap rows show:
  a gap measured against hidden entries would mislead.
- **Unchanged:** day totals, the Summary panel's numbers (a selected gap summarizes
  its day), and every API cost.

### Keybindings

| Context | Key | Action |
|---|---|---|
| Entries list, gap row | `enter` | Open the log dialog on that gap **(new)** |
| Entries list, gap row | `o` / `O` | Same as `enter` on a gap row **(new)** |
| Entries list, gap row | `e` / `d` | Nothing; status `untracked gap · enter logs it` **(new)** |
| Entries list | `j` / `k`, arrows, wheel | Move one row, gap rows included **(changed: entries only)** |
| Entries list | left click | Select the clicked entry or gap row **(changed: entries only)** |

`space` keeps acting on the Timer panel wherever the cursor is, as it does anywhere.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `entries-list`: gap rows, how keys and the mouse move over them, and what keys do
  on them.
- `entry-logging`: `o` / `O` on a gap row.
- `help`: `enter log gap` in the help line.
- `summary`: the day a selected gap row summarizes.

## Impact

- `internal/ui/panels/entries.go`: `RowGap`, a `GapFunc` parameter on `BuildRows`, and
  the gap row's rendering.
- `internal/ui/gaps.go`: `listGap`, the gap row rule built on `gapBelow`, and the
  5-minute threshold.
- `internal/ui/app.go`, `filter.go`, `help.go`: `rows()` passes the gap rule unless a
  filter is set; `enter` / `o` / `O` / `e` / `d`, clicks, the Summary day, and the help
  line handle gap rows.
- Tests: `internal/ui/gaps_test.go` (the rule), `internal/ui/panels/entries_test.go`
  (rendering and moves), `internal/ui/gaprows_test.go` (driver flows), the width
  sweep in `internal/ui/width_test.go`; existing driver tests that step from the
  running entry to "Standup" now step over the fixtures' gap row.
- Docs: `docs/REQUIREMENTS.md` (features, keymap, UI sketch), `docs/PLAN.md`
  (decisions row).
- API: none. 0 requests at startup, per key or click, and per refresh.
