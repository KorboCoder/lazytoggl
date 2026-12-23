# Tasks

Test fixtures: the driver in `internal/ui/driver_test.go`, with entries `Writing project
plan` (ACME, running), `Standup` (no project), and `Yesterday task` (Internal), and
projects ACME (101) and Internal (102). Dialog unit tests use their own entries.

## 1. The suggestion list

- [x] 1.1 `buildSuggestions` keeps one pair per description and project, most recent first, and skips blank descriptions and archived projects. Prove with `TestSuggestionsDedupeNewestFirst`, `TestSuggestionsSkipBlankAndArchived` in `internal/ui/dialogs/suggest_test.go`
- [x] 1.2 `descSuggest.filter` matches the description ignoring case and surrounding spaces, puts prefix matches first, shows at most 5, leaves out the pair identical to the current text and project, and closes on no match or empty text. Prove with `TestSuggestFilterPrefixFirst`, `TestSuggestFilterCapsAtFive`, `TestSuggestFilterSkipsIdentical`, `TestSuggestFilterClosesWithoutMatch`
- [x] 1.3 Keys: nothing selected at first; `down`/`ctrl+n` and `up`/`ctrl+p` move, `up` from the first row returns to nothing selected; `enter`/`tab` pick only with a row selected; `esc` closes. Prove with `TestSuggestKeys`
- [x] 1.4 The view shows each description and its project name, truncating the description first. Prove with `TestSuggestViewShowsProject`, `TestSuggestViewTruncatesDescription`

## 2. Start dialog

- [x] 2.1 `NewStart` takes the loaded entries; the app passes `m.entries` for `c`, `enter` on an idle timer panel, and resume. Typing opens the dropdown; `down`, `enter`, `enter` starts the suggestion with its project. Prove with `TestStartSuggestionPickThenStart` in `internal/ui/suggest_test.go`
- [x] 2.2 `enter` with nothing selected starts the typed text; `down` then `up` returns to nothing selected. Prove with `TestStartSuggestionEnterWithoutSelectingStartsText`, `TestStartSuggestionUpFromTopDeselects`
- [x] 2.3 `esc` closes only the dropdown; `tab` with nothing selected moves to the project row and closes it; resume shows no dropdown until the text is edited. Prove with `TestStartSuggestionEscClosesOnlyDropdown`, `TestStartSuggestionTabMovesRow`, `TestResumeShowsNoSuggestionsUntilTyping`
- [x] 2.4 `@` takes precedence: typing ` @` closes the suggestions and shows the project dropdown; an `@` pick doesn't reopen them. Prove with `TestStartAtClosesSuggestions`

## 3. Log dialog

- [x] 3.1 `NewLog` and `NewLogAt` take the loaded entries; the app passes `m.entries` for `m`, `o`, and `O`. `m`, type, `down`, `enter`, `enter` logs the suggestion with one request. Prove with `TestLogSuggestionPickThenLog`
- [x] 3.2 `esc` closes only the suggestions, and a second `esc` asks to discard. The edit dialog shows no suggestions. Prove with `TestLogSuggestionEscThenDiscardPrompt`, `TestEditShowsNoSuggestions`

## 4. Docs and verification

- [x] 4.1 Update `docs/REQUIREMENTS.md`: a feature entry, and the Start dialog and Log-entry dialog keymap tables (`down`/`up`, `enter`/`tab`, `esc` with suggestions showing). Add a decisions row to `docs/PLAN.md`. Verify by reading them against `proposal.md`'s keybinding table
- [x] 4.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l .`, and verify they pass and print nothing
- [x] 4.3 Run the app with `-mock` in tmux at 120x32 and at 60 columns, and verify by hand:
  - `c`, type `code`, `down`, `enter`: the description is `Code review` and the project ACME; `enter` starts it.
  - `m`, type `stand`, `enter`: logs `stand` with no project.
  - `c`, type `stand`, `esc`: the dropdown closes and the dialog stays; `esc` closes it.
  - `e` on an entry, type: no dropdown.
