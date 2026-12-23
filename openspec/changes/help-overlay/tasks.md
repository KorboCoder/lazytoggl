# Tasks

Test fixtures: `driver_test.go` pins `fixedNow` at 100×30. Rows: 1 running ID1, 2 ID2
"Standup", 4 ID3 "Yesterday task".

## 1. The help line

- [ ] 1.1 `fitHelp`: whole items in priority order, `? help` last, never wider than the width, empty below `? help`'s width. Verify with `TestFitHelp`
- [ ] 1.2 `helpItems` per context: Entries (`enter resume` / `stop`), Timer running / paused / idle, filter applied, delete pending, typing a filter. Verify with `TestHelpLineContexts`
- [ ] 1.3 Replace `help.Model` in `View`; drop `ShortHelp` / `FullHelp` and the `bubbles/help` import. Verify with `TestHelpLineFitsEveryWidth` (widths 30–200 × contexts, every screen line within the width) and the existing `TestFilterHelpLine`, `TestLogKeyShownInHelp`

## 2. The popup

- [ ] 2.1 `dialogs.Help`: sections, key labels from `Keys()`, one or two columns, scrolling with `j` / `k` / `g` / `G`, closing on `esc` / `?` / `q`, `Resize`. Verify with `TestHelpLayout`, `TestHelpScrolls`, `TestHelpCloses` (dialogs)
- [ ] 2.2 `?` opens it from the app; `q` closes without quitting; `ctrl+c` quits; other keys don't leak; a resize re-lays it out. Verify with `TestHelpPopupOpensAndCloses`, `TestHelpPopupQDoesNotQuit`, `TestHelpPopupKeysDontLeak`, `TestHelpPopupShortTerminal`
- [ ] 2.3 `helpSections` lists every `keyMap` binding. Verify with `TestHelpSectionsCoverEveryBinding` (reflection over `keyMap`)

## 3. Docs and integration

- [ ] 3.1 Update `docs/REQUIREMENTS.md` (keymap `?` row, a help popup section, the UI sketch's help line), `README.md` (keys), and add a `docs/PLAN.md` decisions row citing this change. Verify by reading each key against `proposal.md`
- [ ] 3.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l internal *.go`
- [ ] 3.3 Run `-mock` in tmux at 130 and 70 columns: the help line in each context, `?`, scrolling in a short terminal, `q` closing it
