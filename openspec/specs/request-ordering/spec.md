# request-ordering Specification

## Purpose

Defines how requests that overlap are ordered, so the list shows what Toggl has
whatever order replies arrive in, and so quitting never silently drops a change.

## Requirements

### Requirement: Changes are sent one at a time
The app SHALL send changes (start, resume, stop, pause, log, edit, delete) to Toggl one at a time, in the order they were made, sending the next once the one before it is answered, whether it succeeded or failed. A change made while none is waiting or in flight SHALL be sent at once. Creating a project and saving the entry that needs it SHALL count as one change.

#### Scenario: A single change
- **WHEN** no change is waiting or in flight and the user presses `space` on the running entry
- **THEN** the stop request is sent at once

#### Scenario: Two changes in a row
- **WHEN** the user renames the running entry and starts a new timer before the rename is answered
- **THEN** the start is sent only after the rename is answered, and then only the new timer shows as running

#### Scenario: The first change fails
- **WHEN** a log is waiting behind a rename and the rename fails
- **THEN** the error is shown and the log is sent

#### Scenario: Rename then resume
- **WHEN** the user renames the paused entry and presses `space` before the rename is answered
- **THEN** the timer started has the new name

#### Scenario: A new project
- **WHEN** the user starts an entry in a new project and then logs another entry
- **THEN** the project is created, the entry is started, and only then is the log sent

### Requirement: Waiting changes stay visible
While a change waits its turn, the app SHALL keep responding to keys. When a waiting change is sent, the status line SHALL show its status (such as `pausing…`), as if it had just been made.

#### Scenario: Status of a waiting change
- **WHEN** a pause is waiting behind a rename and the rename is answered
- **THEN** the status line shows `pausing…`

### Requirement: Stopping an entry that already stopped
When the turn of a waiting stop or pause comes and its entry is no longer running, the app SHALL send nothing for it.

#### Scenario: A new timer already stopped it
- **WHEN** the user starts a new timer and presses `space` before the start is answered, while the old entry still shows as running
- **THEN** no stop request is sent once the start is answered, and the new timer keeps running

### Requirement: Refreshing while changes are made
A refresh SHALL be sent at once, without waiting for changes or holding them back. When it is answered, the list SHALL show what it brought with every change answered since it was sent still applied. This SHALL hold for the load at startup too, and SHALL cost no further request.

#### Scenario: Pause during a refresh
- **WHEN** the user presses `r`, then pauses the timer, and the pause is answered before a refresh that still has the entry running
- **THEN** the entry shows as paused

#### Scenario: Delete during a refresh
- **WHEN** a delete is answered while a refresh is in flight, and the refresh still returns the entry
- **THEN** the entry is not listed

#### Scenario: Start during the first load
- **WHEN** the user starts a timer before the entries have loaded, and the start is answered first
- **THEN** the loaded list has the new timer running, once, and no other timer running

#### Scenario: Refresh fails
- **WHEN** a refresh fails after a pause was answered
- **THEN** the entry stays paused and the error is shown

### Requirement: Repeated keys
A second stop or pause of an entry, a second resume of the paused entry, or a second refresh SHALL send nothing while the first is waiting or in flight. Starting or logging from a dialog SHALL never be treated as a repeat.

#### Scenario: Resume pressed twice
- **WHEN** the user presses `space` twice on a paused timer before Toggl answers
- **THEN** one entry is started, with one request

#### Scenario: Refresh pressed twice
- **WHEN** the user presses `r` twice before Toggl answers
- **THEN** one refresh request is sent

#### Scenario: Refresh after an answer
- **WHEN** a refresh has been answered, with entries or an error, and the user presses `r`
- **THEN** a new refresh request is sent

### Requirement: Quitting finishes changes
Quitting with `q` or `ctrl+c` while a change is waiting or in flight SHALL send what is waiting, wait for Toggl's answers, and then quit. While it waits, the status line SHALL show `saving before quitting… (q again to quit now)`, other keys SHALL do nothing, and a second `q` or `ctrl+c` SHALL quit at once. A refresh SHALL NOT hold up quitting.

#### Scenario: Quit right after pausing
- **WHEN** the user pauses the timer and presses `q` before Toggl answers
- **THEN** the app quits once the pause is answered

#### Scenario: Quit with changes waiting
- **WHEN** a log is waiting behind a rename and the user presses `q`
- **THEN** both are sent, in order, and then the app quits

#### Scenario: Quit during a refresh
- **WHEN** only a refresh is in flight and the user presses `q`
- **THEN** the app quits at once

### Requirement: Changes lost on quitting are reported
After quitting, the app SHALL print each change that failed while it was quitting, each in flight and unanswered when a second `q` quit (it may not have gone through), and each never sent, naming the change and its entry, and SHALL exit with status 1.

#### Scenario: A change fails while quitting
- **WHEN** the user quits with a pause of "Standup" in flight and it fails
- **THEN** the app quits and prints that "Standup" couldn't be paused, with the error

#### Scenario: Quit at once
- **WHEN** a rename is in flight, a log is waiting, and the user presses `q` twice
- **THEN** the app quits and prints that the rename may not have gone through and that the log was not sent
