# Design

## Context

- `panels.Timer(running, paused, projects, now, width, focused)` renders one line:
  `icon desc #tags … project  since HH:MM  clock`, or a muted idle hint.
  `renderTimerLine` drops `since` when the description would get under `minDescW` (22),
  then cuts a long project name down to `projW` (12).
- The `Today` header's total is the sum of `Elapsed(now)` over the listed entries that
  start on today's local date (`BuildRows`).

Requirements: `specs/entries-list/spec.md`. Motivation: `proposal.md`.

## Decisions

### 1. The number is the `Today` header's, over every loaded entry

`Model.todayTotal()` sums `Elapsed(m.now)` over `m.entries` that start today
(`sameDay`, the rule `o` / `O` already use for "the same day"). It ignores the filter:
the Timer panel isn't part of the list, and "today" filtered to `/acme` would read as
the day's total while being something else. An entry past midnight counts toward the
day it started, as in the header and the Summary panel, so the three never disagree.

- *Alternative:* count the overlap with today (an overnight entry's after-midnight
  part). Rejected: it would differ from the header right below it.

### 2. Placement: `since HH:MM · today 1h 29m`, then the clock

The clock stays rightmost, where it lines up with the list's durations. `since` and
the clock belong together (start, elapsed), and `today` is a separate figure, so it
sits between them, joined to `since` by ` · `: two-space gaps alone read as
`since 11:50 today`. When `since` drops, `today 1h 29m` stands alone between the
project and the clock.

- *Alternative:* in the panel's border title (`╭─ Timer ── today 1h 29m ─╮`). It
  would never compete with the description, but the border is where panels are named,
  and a muted figure inside the panel matches `since`.
- *Alternative:* before the project. Rejected: `ACME  today 1h 29m` reads as ACME's
  total for today.

### 3. Drop order

1. Everything: `project  since · today  clock`.
2. `since` drops: `project  today  clock`.
3. `today` drops; then a long project name is cut to no fewer than 12 columns.

Each step is taken only when the description would otherwise get under 22 columns.
`today` outlives `since` because it is the reason this change exists: narrow terminals,
where the Summary panel is hidden.

### 4. Idle line

The first that fits: `no timer running — press c to start · today 1h 29m`,
`no timer running · today 1h 29m`, then the bare hint cut with `…`. The `c` hint is
also in the help line, so it is the part to drop first.

## Risks / Trade-offs

- **The figure includes a paused entry's frozen time and excludes a pending delete**,
  as the header does. That is the header's number by design.
