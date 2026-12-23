# Tasks

Test fixtures: panel tests render `Entries.View` and `Timer` directly at a fixed
`now` (Tue 14 Jul 2026 12:00 local) and strip ANSI before asserting on the visible
text. Widths are terminal widths (the panel's outer width).

## 1. Display width

- [ ] 1.1 `theme.Truncate` cuts by display width. Verify with a CJK case in `TestTruncate`

## 2. Entries list

- [ ] 2.1 Introduce the per-frame `columns` layout and the range column: `HH:MM–HH:MM`, `HH:MM–now` on the running row, `+N` past midnight, one width for the whole list. Verify with `TestEntryRowShowsRange`, `TestRunningRowShowsNow`, `TestOvernightRangeKeepsAlignment`
- [ ] 2.2 Drop the range, then the project, below 22 columns of description; no line is wider than the panel. Verify with `TestNarrowDropOrder` (120, 80, 60, 50 columns) and `TestWideCharsKeepAlignment`
- [ ] 2.3 Day headers: date beside `Today`/`Yesterday` in muted text, total right-aligned to the duration column. Verify with `TestHeaderShowsDateAndAlignedTotal`; update `TestBuildRows` for `Row.Date`

## 3. Timer panel

- [ ] 3.1 Show `since HH:MM` for the running and paused entry, dropped on narrow panels. Verify with `TestTimerShowsSince` and `TestTimerDropsSinceWhenNarrow`; existing `TestTimerStates` keeps passing

## 4. Docs and integration

- [ ] 4.1 Update `docs/REQUIREMENTS.md` (features 5 and 6, the UI sketch) and add a `docs/PLAN.md` decisions row citing this change. Verify by reading them against `proposal.md`
- [ ] 4.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l .`
- [ ] 4.3 Run `-mock` in tmux at 120, 80, and 60 columns and check the list, headers, and Timer panel by eye
