# Tasks

Go tests go in `internal/ui/ordering_test.go` unless noted, with the driver in
`driver_test.go` and a helper that holds a command's reply until the test delivers it.
The Tear models are in `tear/`; build them with `npm run build` there, and run each with
`npx tear test <file> --runs 1500`.

## 1. The queue

- [x] 1.1 Changes go through a queue, one at a time, a new project and its entry as one change: `TestSecondChangeWaitsForFirst`, `TestFailedChangeSendsNext`, `TestNewProjectAndEntryStayTogether`, `TestWaitingChangeShowsItsStatus`, `TestResumeUsesNameBeingSaved`, `TestFailedRefreshErrorOutlivesEarlierChanges`
- [x] 1.2 A waiting stop or pause is dropped when its entry has stopped: `TestStopDroppedAfterNewStart`
- [x] 1.3 Repeated keys send nothing while the first is unanswered: `TestResumeTwiceStartsOnce`, `TestPauseThenStopSendsOne`, `TestRefreshTwiceSendsOne`, `TestRefreshAgainAfterError`; `tear/double-press.tear.ts` passes
- [x] 1.4 `docs/ARCHITECTURE.md` (UI data flow and rate limits) describes the queue, and `docs/REQUIREMENTS.md` the repeated keys (`space`, `enter`, `r`); verify by reading them against `specs/request-ordering/spec.md`

## 2. Edits

- [x] 2.1 `EntryEdit` and `Apply`: `TestEntryEditApply` in `internal/ui/dialogs/edit_dialog_test.go` (each field alone, clearing the project and tags, a start past the stop)
- [x] 2.2 The dialog submits only edited fields, applied when the save is sent: `TestRenameWhilePausingKeepsStop`, `TestEditKeepsRefreshedFields`, `TestEditOfEntryGoneFromWindow`; `tear/rename.tear.ts` and `tear/mutations.tear.ts` pass

## 3. Refresh

- [x] 3.1 Replies answered during a load are applied again on top of it: `TestPauseSurvivesOlderRefresh`, `TestDeleteSurvivesOlderRefresh`, `TestStartDuringFirstLoad`, `TestFailedRefreshKeepsChanges`; `tear/sync.tear.ts` and `tear/refresh.tear.ts` pass
- [x] 3.2 `docs/ARCHITECTURE.md` describes how a refresh and newer changes combine; verify by reading it against design decision 2

## 4. Quitting

- [x] 4.1 Quitting waits for every change and ignores a load: `TestQuitWaitsForPause`, `TestQuitSendsWaitingChanges`, `TestQuitDuringRefreshIsImmediate`; the existing quit tests in `delete_test.go` pass with the new status text; `tear/quit.tear.ts` passes, updated for that text
- [x] 4.2 Failed, unanswered, and unsent changes are reported: `TestFailedPauseOnQuitIsReported`, `TestQuitNowReportsUnansweredAndUnsent`
- [x] 4.3 `docs/REQUIREMENTS.md` (`q` / `ctrl+c`) and a `docs/PLAN.md` decisions row; verify by reading them against `proposal.md`

## 5. Integration

- [x] 5.1 Every model in `tear/` passes 1,500 runs on three seeds, `ordered`, `times`, `view`, `delete-fails`, and `everything` (all actions at once) included
- [x] 5.2 `go test -race ./...`, `go vet ./...`, and `gofmt -l .` are clean
- [x] 5.3 With `go run . -mock` in a terminal: pause then rename at once, `space` twice on a paused timer, and pause then `q`; each behaves as specified
