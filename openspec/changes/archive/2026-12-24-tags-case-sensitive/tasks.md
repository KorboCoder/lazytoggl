# Tasks

## 1. Data

- [x] 1.1 `NormalizeTags` keeps names that differ only in case, drops exact duplicates, sorts A–Z ignoring case then by exact text. Verify with `TestNormalizeTags` (updated) in `internal/toggl`
- [x] 1.2 The client decodes `["deep-work","bug","Bug","bug"]` as `Bug`, `bug`, `deep-work`. Verify with a `client_test.go` decode case

## 2. Dialogs

- [x] 2.1 `TagList.chosen` keyed by exact name: checklist rows for `Bug` and `bug` toggle apart; create stays suppressed for a case variant. Verify with `TestTagListCaseVariants` in `internal/ui/dialogs`
- [x] 2.2 Saving an edit of an entry tagged `Bug` and `bug` sends both. Verify with a driver test

## 3. Docs and integration

- [x] 3.1 Update `docs/ARCHITECTURE.md` ("open bug" note) and add a `docs/PLAN.md` decisions row
- [x] 3.2 Run `go test -race ./...`, `go vet ./...`, `gofmt -l .`
- [x] 3.3 Check both spellings in the real app. `-mock` has no fixture with two spellings and the UI never creates one, so this is covered by `TestTagListCaseVariants` and `TestEditKeepsBothSpellings`, plus the live run that found it
