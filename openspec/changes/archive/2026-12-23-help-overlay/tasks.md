# Tasks

Test fixtures: `driver_test.go` pins `fixedNow` at 100×30. Rows: 1 running ID1, 2 ID2
"Standup", 4 ID3 "Yesterday task".

## 1. The help line

- [x] 1.1 `fitHelp`: whole items in priority order, `? help` last, never wider than the width, empty below `? help`'s width. Verify with `TestFitHelp`
- [x] 1.2 `helpItems` per context: Entries (`enter resume` / `stop`), Timer running / paused / idle, filter applied, delete pending, typing a filter. Verify with `TestHelpLineContexts`
- [x] 1.3 Replace `help.Model` in `View`; drop `ShortHelp` / `FullHelp` and the `bubbles/help` import. Verify with `TestHelpLineFitsEveryWidth` (widths 30–200 × contexts, every screen line within the width) and the existing `TestFilterHelpLine`, `TestLogKeyShownInHelp`

## 2. The popup

- [x] 2.1 `dialogs.Help`: sections, key labels from `Keys()`, one or two columns, scrolling with `j` / `k` / `g` / `G`, closing on `esc` / `?` / `q`, `Resize`. Verify with `TestHelpLayout`, `TestHelpScrolls`, `TestHelpCloses` (dialogs)
- [x] 2.2 `?` opens it from the app; `q` closes without quitting; `ctrl+c` quits; other keys don't leak; a resize re-lays it out. Verify with `TestHelpPopupOpensAndCloses`, `TestHelpPopupQDoesNotQuit`, `TestHelpPopupKeysDontLeak`, `TestHelpPopupShortTerminal`
- [x] 2.3 `helpSections` lists every `keyMap` binding. Verify with `TestHelpSectionsCoverEveryBinding` (reflection over `keyMap`)

## 3. Docs and integration

- [x] 3.1 Update `docs/REQUIREMENTS.md` (keymap `?` row, a help popup section, the UI sketch's help line), `README.md` (keys), and add a `docs/PLAN.md` decisions row citing this change. Verify by reading each key against `proposal.md`
- [x] 3.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l internal *.go`
- [x] 3.3 Run `-mock` in tmux at 130 and 70 columns: the help line in each context, `?`, scrolling in a short terminal, `q` closing it

## Notes from implementation

- `TestHelpLineFitsEveryWidth` sweeps 30–200 columns in five contexts and fails when
  the help line is allowed 3 cells over the width. It runs its contexts in parallel:
  855 renders under `-race` took 11s serially.
- The driver now runs every command the help popup returns (it has no text input, so
  no blink ticks); other dialogs keep the existing key allowlist.
- The filter line's keys (`enter apply`, `esc clear`, `↑/↓ move`) stay outside
  `keyMap`, since `handleFilterKey` matches them by name; they are help-line only.
- At 70 columns the Entries line shows `e edit` but not `d delete`: items drop in
  priority order, and the order puts edit first.
