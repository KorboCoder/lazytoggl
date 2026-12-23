# Tasks

Test fixtures: panel tests call `Summarize` and `SummaryView` at a fixed `now` (Wed 23
Dec 2026 12:00 local) and strip ANSI before asserting on the visible text.

## 1. Aggregation

- [x] 1.1 `Summarize` builds the Mon–Sun week holding the day, groups each day's entries by project (largest first, then name), counts an entry toward its start day, and includes the running entry up to now. Verify with `TestSummarizeGroupsAndSorts`, `TestSummarizeRunningEntry`, `TestSummarizeOvernightCountsToStartDay`, `TestSummarizeWeekBounds`
- [x] 1.2 Day states: loaded, partial (window starts mid-day), not loaded, future. Verify with `TestSummarizeDayStates`

## 2. Rendering

- [x] 2.1 `SummaryView` renders the day header, project rows with bars, the week header and rows with `▸` and `Today`, `·` for unloaded days with the partial footnote, blanks for future days, `nothing tracked`, and `loading…`. Verify with `TestSummaryViewDay`, `TestSummaryViewRunningStyle`, `TestSummaryViewWeek`, `TestSummaryViewPartialWeek`, `TestSummaryViewEmpty`
- [x] 2.2 Every line is exactly the panel width; long and wide names truncate; too many projects fold into `+N more`. Verify with `TestSummaryViewWidths`, `TestSummaryViewFoldsProjects`

## 3. App layout

- [x] 3.1 The panel shows from 105 columns, computed from the list's column layout, beside Entries at its height; below that nothing changes. Verify with `TestSummaryFitsKeepsListColumns` and `TestSummaryPanelShowsWhenWide` (driver)
- [x] 3.2 Moving the cursor to yesterday's entry changes the summarized day. Verify with `TestSummaryFollowsCursorDay` (driver)

## 4. Docs and integration

- [x] 4.1 Update `docs/REQUIREMENTS.md` (feature list, a wide UI sketch, the backlog's reports item) and add a `docs/PLAN.md` decisions row citing this change. Verify by reading them against `proposal.md`
- [x] 4.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l internal *.go`
- [x] 4.3 Run `-mock` in tmux at 140, 110, and 100 columns, with `-e` for colors, and check by eye
