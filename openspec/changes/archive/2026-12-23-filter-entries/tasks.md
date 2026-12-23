# Tasks

Test fixtures: `driver_test.go` pins `fixedNow` to Tue 14 Jul 2026 12:00. ID1 "Writing
project plan" runs on ACME, ID2 "Standup" (15m, no project) is today, ID3 "Yesterday
task" is on Internal. Panel tests use `viewEntries` at `viewNow`.

## 1. Matching and rows

- [x] 1.1 `filterEntries`: every whitespace-separated term, ignoring case, in the description or the project name; empty query keeps all. Verify with `TestFilterEntries` (table: case, two terms across fields, no project, no match, blank query)
- [x] 1.2 `Model.rows()` builds the listed rows from the filter; every `BuildRows(m.entries, …)` call in the app goes through it. Verify with `TestFilterTypingNarrowsLive` (rows and the `Today` total while typing)

## 2. The filter line

- [x] 2.1 `/` opens the line from either panel, focusing the list; typed keys edit the filter, not global keys; `ctrl+c` quits; `up` / `down` move. Verify with `TestFilterFromTimerPanelFocusesList`, `TestFilterSwallowsGlobalKeys`, `TestFilterCtrlCQuits`, `TestFilterArrowsMoveSelection`
- [x] 2.2 `enter` keeps the filter (empty: closes), `esc` clears; `/` again edits the current filter. Verify with `TestFilterEnterKeepsAndActs`, `TestFilterEscWhileTypingClears`, `TestFilterSlashEditsCurrent`, `TestFilterEnterEmptyCloses`
- [x] 2.3 `esc` in the list: the error popup first, then the filter. Verify with `TestEscClearsAppliedFilter`, `TestEscDismissesNoticeBeforeFilter`

## 3. Cursor and actions

- [x] 3.1 Selection stays on the selected entry while it matches, else the first match; clearing keeps it. Verify with `TestFilterKeepsOrMovesSelection`, `TestFilterClearKeepsSelection`
- [x] 3.2 `e` / `d` / `enter` act on filtered rows. Verify with `TestFilterActionsUseListedRows`
- [x] 3.3 Hidden started/logged/saved entries: the cursor stays on a listed row and the status adds `· hidden by the filter`. Verify with `TestFilterHiddenLogReported`, `TestFilterHiddenStartReported`, `TestFilterHiddenEditReported`
- [x] 3.4 `o` / `O` measure against every entry. Verify with `TestFilterGapRespectsHiddenEntries`

## 4. Rendering

- [x] 4.1 Entries panel: title `Entries · /q (n)` cut to fit, the input on the last line while typing, `no entries match "q"`. Verify with `TestEntriesFilterTitle`, `TestEntriesFilterTitleFits`, `TestEntriesFilterInputLine`, `TestEntriesFilterNoMatches`
- [x] 4.2 Summary panel: `Summary · filtered`, `no matches`, and filtered totals in the app. Verify with `TestSummaryViewFiltered` and `TestSummaryFollowsFilter` (driver)
- [x] 4.3 The help line shows the filter's keys while typing and `/` otherwise. Verify with `TestFilterHelpLine`

## 5. Docs and integration

- [x] 5.1 Update `docs/REQUIREMENTS.md` (feature, keymap, a filter section), `README.md` (keys), and add a `docs/PLAN.md` decisions row citing this change. Verify by reading each key against `proposal.md`
- [x] 5.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l internal *.go`
- [x] 5.3 Run `-mock` in tmux at 130 and 70 columns: type a filter, apply it, act on a row, clear it

## Notes from implementation

- The short help line was already full at 100 columns, so `/ filter` goes after
  `? help` (which reveals it in the full help); with a filter applied it reads
  `/ edit filter • esc clear filter`.
- `TestFilterGapRespectsHiddenEntries` puts the hidden entry 20 minutes after the
  selected one, so it can't pass on the 30-minute fallback; checked by pointing
  `openGap` at the listed entries, which fails it.
