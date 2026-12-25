# Tasks

Test fixtures: the driver in `internal/ui/driver_test.go` gains tags: `Writing project
plan` (running, ACME) `deep-work`, `Standup` `meeting`, `Yesterday task` (Internal)
`bug` and `deep-work`. The mock seeds `meeting`, `deep-work`, and `bug` on a few
entries. Dialog unit tests use their own entries.

## 1. Data and API

- [x] 1.1 `toggl.NormalizeTags` trims, drops blanks, dedupes ignoring case keeping the first spelling, and sorts A–Z ignoring case. Prove with `TestNormalizeTags` in `internal/toggl/types_test.go`
- [x] 1.2 The client decodes `tags` (null → none, normalized). Prove with `TestRecentEntriesDecodesTags` in `internal/toggl/client_test.go`
- [x] 1.3 Start and Log send `tags` when there are some and leave it out otherwise; Update always sends the list, `[]` for none. Pin exact bodies with `TestStartSendsTags`, `TestStartOmitsTagsWhenNone`, `TestLogSendsTags`, `TestUpdateSendsTags`, `TestUpdateClearsTagsWithEmptyList` (and the existing exact-body Log fixture stays exact)
- [x] 1.4 The mock stores normalized tags on Start, Log, and Update, and seeds some. Prove with `TestMockKeepsTags` in `internal/toggl/mock_test.go`

## 2. Showing tags

- [x] 2.1 `theme.Tags` lays out `#a #b` in a width: whole tags, then `+N`, then `…`. Prove with `TestTags` in `internal/ui/theme/theme_test.go`
- [x] 2.2 List rows show muted tags after the description, inside its column, the description first. Prove with `TestRowShowsTags`, `TestRowTagsGiveWayToDescription` in `internal/ui/panels/entries_test.go`
- [x] 2.3 The Timer panel shows tags after the description when there is room. Prove with `TestTimerShowsTags` in `internal/ui/panels/timer_test.go`

## 3. Dialogs

- [x] 3.1 `TagList`: known tags A–Z minus chosen (dropdown) or with chosen marked (checklist), substring filter, create option, `already added`. Prove with tests in `internal/ui/dialogs/taglist_test.go`
- [x] 3.2 `atSuggest` becomes `inlineSuggest` for `@` and `#`, keeping every `@` behaviour; `#` opens at a word start, picks add a tag and splice the search. Prove with `internal/ui/dialogs/inline_test.go` (the old `atsuggest_test.go` cases plus `#` cases)
- [x] 3.3 `TagPicker`: search line over a checklist; `space` toggles, `enter` keeps, `esc` drops. Prove with `internal/ui/dialogs/tagpicker_test.go`
- [x] 3.4 Start dialog: tags row, three wrapping rows, `#` flow, checklist, submit carries tags; resume pre-fills them. Prove with `TestStartHashPicksTagThenStarts` (`c`, `fix #bu`, `enter`, `enter` → Start with tags `[bug]`, description `fix`), `TestStartNewTag`, `TestResumeCarriesTags`, `TestStartRowsWrap` in `internal/ui/tags_test.go`
- [x] 3.5 Edit and log dialogs: tags row, checklist, review line, submit carries tags. Prove with `TestEditRemoveTagSendsRemaining` (Update body has the remaining tags), `TestEditReviewShowsTagChange`, `TestLogWithTag`
- [x] 3.6 Suggestions carry and show tags; a pick adds them. Prove with `TestSuggestionPickAddsTags` and the dialog unit test `TestSuggestionsCarryNewestTags`

## 4. App

- [x] 4.1 The filter matches tag names, and `#word` matches tags only (or the literal text). Prove with `TestFilterMatchesTags`, `TestFilterHashMatchesTagsOnly` in `internal/ui/filter_test.go`
- [x] 4.2 `space` continues a paused entry with its tags. Prove with `TestContinueCarriesTags` in `internal/ui/tags_test.go`
- [x] 4.3 No request is made for tags: opening dialogs, `#`, the checklist, and starting with a new tag cost only the entry's request. Prove with request counts in `TestStartNewTag`
- [x] 4.4 The width sweep covers tagged rows, the `#` dropdown, and the checklist. Prove with new states in `internal/ui/width_test.go`

## 5. Docs and verification

- [x] 5.1 Update `docs/REQUIREMENTS.md` (features; Start, Log-entry, Edit dialog and Filter keymaps; a Tags section; remove tags from the backlog), `docs/ARCHITECTURE.md` (API table: `tags` on start, log, edit; the docs quote and the unconfirmed replace semantics; cost unchanged), and a `docs/PLAN.md` decisions row. Verify by reading them against `proposal.md`
- [x] 5.2 Run `go test -race ./...`, `go vet ./...`, and `gofmt -l .`; all pass and print nothing
- [x] 5.3 Run `-mock` in tmux at 120x32 and 60 columns: tagged rows, `c` `fix #bu` `enter` `enter`, `e` on a tagged entry, checklist toggle, review, `/#meeting`
