# Tasks

Panel tests render `Timer` at the fixed `viewNow` (Tue 14 Jul 2026 12:00 local) with
ANSI stripped; driver tests use the fixtures (running from 11:50, Standup 10:00–10:15),
so today's total is 25m.

## 1. Timer panel

- [x] 1.1 `Timer` takes today's total and shows `since HH:MM · today <total>` before the clock, for running and paused entries. Verify with `TestTimerShowsTodayTotal`
- [x] 1.2 Drop `since`, then `today`, then cut the project. Verify with `TestTimerDropsTodayAfterSince` (80, 60, 50 columns) and the existing `TestTimerDropsSinceWhenNarrow`, `TestTimerTruncatesLongProject`
- [x] 1.3 Idle line with the total, shortening the hint first. Verify with `TestTimerIdleShowsTodayTotal` (60, 40, 30 columns)

## 2. App

- [x] 2.1 `todayTotal` over every loaded entry that starts today, unfiltered, ticking. Verify with `TestTimerTodayTotal` (fixtures: 25m, 26m a minute later, unchanged under `/stand`, shown when idle)
- [x] 2.2 The width sweep keeps passing with the longer Timer line. Verify with `TestViewFitsTerminal`

## 3. Docs and integration

- [x] 3.1 Update `docs/REQUIREMENTS.md` (feature 5, the idle note, the UI sketches) and add a `docs/PLAN.md` decisions row. Verify by reading them against `proposal.md`
- [x] 3.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l .`
- [x] 3.3 Run `-mock` in tmux at 120 and 60 columns, running and idle
