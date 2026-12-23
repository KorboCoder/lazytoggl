# Tasks

Test fixtures: `driver_test.go` pins `fixedNow` to Tue 14 Jul 2026 12:00 at 100×30.
Rows: 0 `Today` · 1 running ID1 "Writing project plan" (10m) · 2 ID2 "Standup" ·
3 `Yesterday` · 4 ID3 "Yesterday task". Paging and scrolling tests load a longer list
(`manyEntries`) so the list scrolls.

## 1. Bursts

- [ ] 1.1 Replay a multi-rune, non-paste `KeyRunes` msg one rune at a time outside dialogs and the filter line (landed in `6bff2ad`). Verify with `TestBurstOfKeysActsAsEachKey`, `TestBurstOpeningDialogTypesTheRest`, `TestBurstOpeningFilterTypesTheRest`, `TestPasteOutsideInputIsNotKeys`, `TestBurstInDialogStaysText`

## 2. Panel moves and scrolling

- [ ] 2.1 `Entries.Top`, `Bottom`, `Page`, `Day` on rows with headers, including the ends. Verify with `TestEntriesJumps` (panels)
- [ ] 2.2 Persisted offset: `ListRows`, `Scroll`, and `View` keep the view still while the cursor moves inside it. Verify with `TestEntriesScrollKeepsView` (panels) and `TestMovingUpKeepsView` (driver)
- [ ] 2.3 `RowAt` maps panel lines to rows from the stored offset, and the filter line to nothing. Verify with `TestEntriesRowAt` (panels)

## 3. Keys

- [ ] 3.1 `g`/`home`, `G`/`end`, `ctrl+d`/`pgdown`, `ctrl+u`/`pgup`, `[`, `]` from either panel, on the listed rows. Verify with `TestJumpKeys`, `TestHalfPageKeys`, `TestDayJumpKeys`, `TestJumpKeysUnderFilter`

## 4. Mouse

- [ ] 4.1 `tea.WithMouseCellMotion()` in `main.go`; wheel moves the selection; left click selects an entry and focuses Entries, or focuses the Timer panel; header click only focuses. Verify with `TestClickSelectsEntry`, `TestClickTimerFocuses`, `TestWheelMovesSelection`
- [ ] 4.2 Clicks map through the stored offset with the Summary panel shown; dialogs, the filter line, and the Summary panel ignore clicks. Verify with `TestClickAfterScrolling`, `TestClickWithSummaryPanel`, `TestClickIgnoredWithDialog`, `TestClickWhileFiltering`

## 5. Window title

- [ ] 5.1 `windowTitle` for running, paused, idle, and no description; sent from `Update` only when it changes; push/pop in `main.go`. Verify with `TestWindowTitleFollowsTimer`, `TestWindowTitleSentOnlyOnChange`

## 6. Docs and integration

- [ ] 6.1 Update `docs/REQUIREMENTS.md` (keymap, mouse, title), `README.md` (keys), and add a `docs/PLAN.md` decisions row citing this change. Verify by reading each key against `proposal.md`
- [ ] 6.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l internal *.go`
- [ ] 6.3 Run `-mock` in tmux at 130 and 70 columns: a `jjj` burst, `G`, `g`, `]`, `[`, `ctrl+d`, mouse clicks and wheel via `tmux send-keys -M` if it works
