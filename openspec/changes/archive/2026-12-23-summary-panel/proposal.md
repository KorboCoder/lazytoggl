# Proposal

## Why

The list answers "what did I do and when", but not "where did my time go". To see
today's split by project, or how this week is adding up, you have to leave for the
Toggl web app. Meanwhile a wide terminal leaves the Entries panel stretched over far
more columns than its rows need. Everything a day or week summary needs is already in
the loaded entries, so it can be shown for free under the 30-requests/hour budget.

## What Changes

- **A Summary panel appears to the right of the Entries panel** on terminals wide
  enough that the list still keeps all its columns (description, project, range,
  duration) beside it: 105 columns and up. It is 36 columns wide and as tall as the
  Entries panel. Narrower terminals look exactly as they do today.
- **It follows the list cursor's day.** Moving the cursor onto yesterday's entry shows
  yesterday; with no entries it shows today.
- **The day:** a header like the list's (`Today · Wed, Dec 23`, total on the right),
  then one row per project, the largest first: the name in the project's color (`—`
  for no project), a bar in that color scaled to the day's largest project, and the
  time (`1h 05m`). The project with the running entry shows its time in the running
  style and ticks with it. Projects that don't fit are folded into `+N more`.
- **The week (Mon–Sun) holding that day:** a header (`This week · Dec 21–27`,
  `Last week · …`, or the dates for older weeks) with the week total, then one row per
  day with a bar stacked from that day's project colors, scaled to the week's largest
  day, and the day's total. The selected day is marked `▸` in the accent color; today is
  labelled `Today`. Days after today are left blank.
- **Days the app hasn't loaded don't read as zero.** A day that starts before the
  8-day fetch window shows a muted `·` instead of a time, and a footnote says the week
  total is partial. A selected day that is only partly in the window says `partial`.
- The panel never takes focus; `tab` cycles Timer and Entries as before.

### Keybindings

None. The panel is display-only and not focusable.

## Capabilities

### New Capabilities

- `summary`: the Summary panel: when it shows, which day and week it covers, the
  per-project and per-day totals, how unloaded and future days look, and its layout.

### Modified Capabilities

None. The Entries panel's columns are unchanged at every width where the summary shows.

## Impact

- `internal/ui/panels/summary.go` (new): `Summarize`, a pure aggregation into
  `Summary`, `DayTotal`, and `ProjectTotal`, and `SummaryView`, its renderer.
- `internal/ui/panels/entries.go`: exports the width at which the list keeps all its
  columns, so the summary's threshold follows the list's layout.
- `internal/ui/app.go`: `View` picks the selected entry's day and joins the panel
  beside Entries when it fits.
- Tests: `internal/ui/panels/summary_test.go` (new), a driver case in
  `internal/ui/driver_test.go`.
- Docs: `docs/REQUIREMENTS.md` (feature list, UI sketch, backlog), `docs/PLAN.md`
  (decisions log).
- API: none. Zero requests at startup, per action, and per refresh.
