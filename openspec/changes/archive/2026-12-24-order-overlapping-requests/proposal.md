# Proposal

## Why

The app sends each request the moment a key is pressed and patches the list from each
reply as it lands, so two requests at once can leave the list wrong, or change the
wrong thing in Toggl. Nothing corrects it until the next `r`, because a change is never
followed by a refetch. Models written with Tear (`tear/`) reproduce four such bugs:

- An old refresh reply overwrites a pause or a delete answered after it.
- Renaming the running entry while its pause is in flight sends it as still running.
- Replies that arrive out of order show two running timers.
- `q` right after a pause, start, log, or edit exits before Toggl has the change.

## What Changes

- **Changes go to Toggl one at a time**, in the order they were made. The next is sent
  when the one before it is answered. A single action is sent at once, as today.
- **A refresh doesn't undo newer changes.** It still runs alongside them; changes
  answered while it was under way stay applied on top of what it brings.
- **Saving an edit changes only the edited fields**, on top of the entry as it is when
  the save is sent.
- **Quitting waits for every change**, not only deletes, and prints any that failed.
  The status while waiting becomes `saving before quitting… (q again to quit now)`.
- **A repeated key doesn't repeat its request:** a second pause or stop of the same
  entry, a second resume, or a second refresh sends nothing while the first is waiting
  or in flight. Today two quick `space`s on a paused timer start two entries.

### Keybindings

No key is added. `q` / `ctrl+c` now also wait for starts, stops, logs, and edits; a
second press still quits at once. `space`, `enter` (stop), and `r` ignore a repeat
while the first press is unanswered.

## Capabilities

### New Capabilities

- `request-ordering`: how overlapping requests to Toggl are ordered, how a refresh
  combines with changes made meanwhile, and what quitting waits for.

### Modified Capabilities

- `entry-editing`: a save changes only the edited fields.
- `entry-deleting`: the status shown while quitting waits.

## Impact

- `internal/ui/app.go`: a queue of changes, the refresh merge, quitting.
- `internal/ui/dialogs/edit.go`, `dialogs.go`: the edit dialog submits the edited
  fields rather than a whole entry.
- `main.go`: no change; it already prints `QuitError()`.
- `internal/toggl`: no change to `Service`, the client, or the mock.
- Docs: `docs/ARCHITECTURE.md`, `docs/REQUIREMENTS.md`, `docs/PLAN.md`.
- API: no request is added; repeated keys send fewer.
