# Design

## Context

See `proposal.md` for the motivation and `specs/` for the behaviour.

- Every service call is a `tea.Cmd`, and Bubble Tea runs each on its own goroutine, so
  two calls can reach Toggl, and their replies the app, in any order. On quit those
  goroutines are abandoned.
- `updateCmd` sends a whole `TimeEntry`, copied when the edit dialog opened. The client's
  `PUT` always carries description, start, project, tags, and `duration: -1` for a
  running entry.
- Deletes already have some of this: `m.deleting`, `quitting`, `quitErrs`.
- Constraint: 30 requests an hour, and no refetch after a change.

Two related bugs with local causes are already fixed, outside this change: a failed
delete restoring an outdated copy, and a started entry listed twice after a refresh.

## Goals / Non-Goals

**Goals:**
- With every request answered, the list equals what Toggl has, whatever the timing.
- No added request, and no added delay when only one change is made at a time.

**Non-Goals:**
- Merging edits made elsewhere (the web app) to the same field: the last save wins.
- Persisting waiting changes across a crash or kill.
- Working offline: a change that fails is reported, not kept for later.

## Decisions

### 1. A queue of changes in the root model

```go
type change struct {
	key    string // "stop:1", "resume:1"; "" for changes that never repeat
	what   string // `pause "Standup"`, for the report after quitting
	status string // "pausing…", shown when it is sent
	build  func(Model) tea.Cmd // nil when there is nothing left to do
}
```

`Model` holds the change in flight and those waiting. Handlers call `enqueue` instead of
returning a service command. `build` runs when the change's turn comes, so it reads the
entries as they are then: a stop whose entry is no longer running returns nil and the
next change takes its turn, and a resume copies the paused entry with any edit made
before it. Every reply to a change, success or failure, ends it and
sends the next.

Creating a project keeps the slot: `projectCreatedMsg` runs its `next` as the same
change, so nothing slips in between the project and its entry.

Replies must say which request they answer, since `errMsg` is shared with the load. The
queue wraps its commands' replies in `changeDoneMsg{msg}` and the load's in
`loadDoneMsg{msg}`; `Update` unwraps them and handles the inner message as today.

- *Alternative: a version number per entry, dropping older replies.* It fixes the list,
  but not a rename that reaches Toggl after a pause and overwrites it, and a start
  touches two entries. Rejected.
- *Alternative: one queue per entry.* Less waiting, but a start also stops another
  entry, so starts would need every queue. Rejected.

### 2. A refresh runs beside the queue, and newer replies are applied again

While a load is in flight, the model records the reply of each change answered. When the
load arrives, it replaces the entries as today, then applies those replies again, in
order. Only the effect on entries is repeated (add, replace, remove, stop the previous
timer), never the status line, the selection, or the paused entry.

Changes are sent in order, so the load reflects some first part of them. A reply is
applied only where the loaded entry doesn't show the change yet: a start or log when the
load lacks the entry, a stop when it still has it running, a delete when it still has it.
An edit is always applied, but never sets a stopped entry running again, since the load
may already have the stop that came after it. A change still in flight patches the list
when its own reply comes. A failed load just drops the record.

- *Alternative: put the refresh in the queue.* Simplest, but a slow refresh would hold
  back a pause, and Toggl stamps the stop time when the request arrives. The client may
  retry for about 46 seconds on a bad connection. Rejected.
- *Alternative: ignore a refresh that a change overtook.* Simple too, but it spends one
  of 30 requests and shows nothing for it, and at startup it would leave the list
  empty. Rejected.

### 3. An edit is a set of fields

`EditSubmitMsg` carries the entry's ID, the original entry, and the edited fields:

```go
type EntryEdit struct {
	Description *string
	Start, Stop *time.Time
	ProjectID   *int64
	Tags        *[]string // a pointer: empty means remove them all
}
```

The dialog fills them from the same comparisons `changes()` makes, so the review and the
save can't disagree. `EntryEdit.Apply(entry)` returns the entry to save, keeping it at
least a minute long. `build` applies it to the current copy: listed, or hidden by a
delete, or the original when a refresh dropped it from the window. The `PUT` body is
unchanged.

The queue alone isn't enough here. In order, the pause is answered first, but the rename
would still send the copy the dialog opened with.

### 4. Repeated keys

`enqueue` drops a change whose `key` is already waiting or in flight. Pause and stop
share `stop:<id>`; resuming is `resume:<id>` with the paused entry's ID. `r` does nothing
while a load is in flight. Changes from dialogs have no key.

### 5. Quitting

`quit` enqueues a pending delete, then quits once the queue is empty; a load is ignored.
This replaces the delete-only `quitWhenDone`. The second `q` reports the change in
flight as possibly not saved and the waiting ones as not sent. A failure while quitting
is added to `quitErrs`, as failed deletes are today, and the queue goes on.

### API request cost

| | Requests |
|---|---|
| Startup | unchanged (2) |
| Per action | unchanged (1, or 2 with a new project) |
| Per refresh | unchanged (1) |
| Repeated `space`, `enter` (stop), `r` | 0 while the first is unanswered (was 1 each) |
| Stop of an entry a new timer already stopped | 0 (was 1) |

## Risks / Trade-offs

- [A change waits while the one before it is retried, up to about 46 seconds on a bad
  connection, and a stop is stamped late by that much] → Only when changes overlap. The
  usual wait is one round trip, and the status shows what is being sent.
- [A change or refresh made before an error came up would clear its popup a moment later,
  as any success does] → Its success leaves the popup up.
- [A change that times out may have been applied in Toggl] → As today; `r` shows the
  truth.
- [Applying a reply again can undo a change made elsewhere to that entry in the moment
  between that reply and the refresh] → The window is one round trip; the next `r`
  corrects it.
- [Whether Toggl restarts a stopped entry on a `PUT` with `duration: -1` and no `stop` was
  never checked live] → The app no longer sends that for an entry it knows has stopped,
  so nothing depends on the answer.
- [`q` can take longer to exit] → The status says why, and a second `q` quits at once.

## Migration Plan

No data or config change. Rollback is reverting the commits.
