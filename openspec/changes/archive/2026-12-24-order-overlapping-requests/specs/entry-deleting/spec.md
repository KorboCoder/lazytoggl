# Spec Delta

## MODIFIED Requirements

### Requirement: Quitting sends a pending delete
Quitting with `q` or `ctrl+c` during the grace period, or while a delete is in flight, SHALL send the pending delete, wait for Toggl's answers, and then quit. While waiting, the status line SHALL show `saving before quitting… (q again to quit now)`, a second `q` or `ctrl+c` SHALL quit at once, and other keys SHALL do nothing. A delete that failed or went unanswered SHALL be reported after the app exits.

#### Scenario: Quit right after deleting
- **WHEN** the user deletes an entry and presses `q` at once
- **THEN** one delete request is sent and then the app quits

#### Scenario: Delete fails while quitting
- **WHEN** the user quits with a pending delete and the delete request fails
- **THEN** the app quits and then prints that the entry couldn't be deleted and is still in Toggl
