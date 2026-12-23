# Proposal

## Why

"How much have I tracked today?" is the question a timer app answers most. On a
terminal of 105 columns or more the Summary panel answers it; below that, the only
place is the `Today` header's total, which scrolls away and isn't where the eye goes
while a timer runs. The Timer panel is always on screen, at every width.

## What Changes

- **Today's total in the Timer panel**, muted, between the start time and the clock:
  `ACME  since 11:50 · today 1h 29m  00:12:01`. It ticks with the running entry, a
  minute at a time.
- **Also when idle:** `no timer running — press c to start · today 1h 29m`; on a narrow
  panel the hint shortens to `no timer running · today 1h 29m` before the total drops.
- **Same number as the `Today` header:** every loaded entry that starts today, the
  running one included, whatever the `/` filter shows. Paused and pending-delete
  entries count as the header counts them.
- **Narrow panels:** `since` drops first, then the total, and only then is a long project
  name cut, all before the description gets under 22 columns.

### Keybindings

None.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `entries-list`: the Timer panel shows today's total, and the narrow-panel drop order
  includes it.

## Impact

- `internal/ui/panels/timer.go`: `Timer` takes today's total; the running, paused, and
  idle lines lay it out.
- `internal/ui/app.go`: computes today's total from `m.entries` for the view.
- Tests: `internal/ui/panels/timer_test.go` (layout and drop order),
  `internal/ui/summary_test.go` or a driver test (the number, ticking, idle), the width
  sweep in `internal/ui/width_test.go`.
- Docs: `docs/REQUIREMENTS.md` (feature 5, the UI sketch, the idle note),
  `docs/PLAN.md` (decisions row).
- API: none. 0 requests at startup, per action, and per refresh.
