# Proposal

## Why

The entries list shows each entry's description, project, and duration, but not *when*
it happened. That is the first thing you look for when checking a day or filling a gap
before `o` / `O`: was the standup at 10:00 or 11:00, and what ran until lunch? Today the
only way to see an entry's times is to open it with `e`. The day headers have the same
gap: `Today · 1h 29m` names the day but not its date, and the total sits wherever the
label ends instead of under the durations it adds up.

## What Changes

- **Each entry row shows its clock range** in 24-hour local time, in its own column
  between the project and the duration: `09:12–10:14`.
  - A running entry shows `11:48–now`, styled like the rest of the running row.
  - An entry that stops on a later day than it starts marks it: `23:30–00:45+1`. The
    column keeps its width so every row stays aligned.
- **Day headers show the date and line up the total.** `Today` and `Yesterday` keep
  their labels, followed by the date in muted text (`Today · Wed, Dec 23`); older days
  already show it as their label. The day total is right-aligned under the duration
  column instead of following the label inline.
- **The Timer panel shows when its entry started**: `since 11:48` in muted text between
  the project and the clock, for the running and the paused entry.
- **Narrow panels drop columns before the description gets cramped**: the range goes
  first, then the project (which already drops below 50 inner columns). The Timer
  panel drops `since` the same way. Nothing wraps or misaligns.
- Descriptions and project names are measured by display width, so wide characters
  (CJK, emoji) no longer push a row's columns out of line.

### Keybindings

None. This change only alters rendering.

## Capabilities

### New Capabilities

- `entries-list`: what the entries list and the Timer panel show for each entry and day:
  the clock range, day headers with dates and right-aligned totals, the Timer panel's
  start time, and which columns drop on narrow terminals.

### Modified Capabilities

None. No existing spec covers the list's rendering.

## Impact

- `internal/ui/panels/entries.go`: a per-frame column layout, the range column, and the
  new header rendering. `Row` gains the date shown beside a relative day label.
- `internal/ui/panels/timer.go`: the `since` part and its narrow-width drop.
- `internal/ui/theme/theme.go`: `Truncate` measures display width instead of runes.
- Tests: new cases in `internal/ui/panels/entries_test.go`, `timer_test.go`, and
  `internal/ui/theme/theme_test.go`.
- Docs: `docs/REQUIREMENTS.md` (features 5 and 6, the UI sketch), `docs/PLAN.md`
  (decisions log).
- API: none. Zero requests at startup, per action, and per refresh; everything shown is
  already in the loaded entries.
