# Tasks

Driver fixtures: the running "Writing project plan" from 11:50, "Standup" 10:00–10:15
today, "Yesterday task" yesterday 12:00–13:00, at a fixed 12:00. Their one gap row is
10:15–11:50 (1h 35m), between the running entry and "Standup".

## 1. Gap rule and rows

- [x] 1.1 `listGap` in `gaps.go`: the `o` gap of the entry above, at least 5 minutes, only between two entries of one day; overlap gives none. Verify with `TestListGap` (threshold, overlap, overlap by an earlier long entry, equal starts, day boundary, running entry)
- [x] 1.2 `RowGap` and the `GapFunc` parameter on `panels.BuildRows`. Verify with `TestBuildRowsAddsGapRows` (gaps only between same-day pairs, nil adds none, headers' totals unchanged)

## 2. Rendering

- [x] 2.1 Render a gap row: indented label, range in the range column, empty duration column, faint style; shortens on narrow panels. Verify with `TestGapRowAlignsWithRanges` and `TestGapRowNarrow` (120, 60, 50, 40 columns)
- [x] 2.2 Moves over gap rows: `Move` stops on them, `Top` / `Bottom` / `Day` land on entries. Verify with `TestMovesOverGapRows`

## 3. App

- [x] 3.1 `rows()` adds gap rows unless a filter is typed or applied. Verify with `TestGapRowsHiddenUnderFilter`
- [x] 3.2 `enter` / `o` / `O` on a gap row open the log dialog on its exact span; logging removes the row. Verify with `TestEnterOnGapRowLogsIt` and `TestGapKeysOnGapRow`
- [x] 3.3 `e` / `d` on a gap row change nothing and say `untracked gap · enter logs it`. Verify with `TestEditDeleteOnGapRow`
- [x] 3.4 A click selects a gap row; the Summary panel summarizes its day; the help line reads `enter log gap`. Verify with `TestClickSelectsGapRow`, `TestGapRowHelpLine`, `TestSummaryFollowsGapRow`
- [x] 3.5 Existing driver tests step over the fixtures' gap row. Verify with `go test -race ./internal/ui/`
- [x] 3.6 The width sweep covers a selected gap row. Verify with `TestViewFitsTerminal` (new state "gap selected")

## 4. Docs and integration

- [x] 4.1 Update `docs/REQUIREMENTS.md` (feature 6, keymap, mouse table, help, UI sketch) and add a `docs/PLAN.md` decisions row. Verify by reading them against `proposal.md`
- [x] 4.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l .`
- [x] 4.3 Run `-mock` in tmux at 120 and 60 columns: select a gap row, `enter`, log it, see the row disappear
