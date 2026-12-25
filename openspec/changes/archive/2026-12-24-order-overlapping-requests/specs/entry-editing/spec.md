# Spec Delta

## ADDED Requirements

### Requirement: Saving changes only the edited fields
Saving an edit SHALL change only the fields the review listed; every other field SHALL keep the value the entry has when the save is sent, including one changed after the dialog opened. If the entry was stopped meanwhile and the edited start would leave it shorter than a minute, start SHALL be 1 minute before stop.

#### Scenario: Rename while pausing
- **WHEN** the user pauses the running entry and, before Toggl answers, renames it
- **THEN** the entry ends up stopped at the pause, with the new name

#### Scenario: Refreshed while editing
- **WHEN** a refresh brings a new project for the entry while its edit dialog is open, and the user saves a new description only
- **THEN** the entry has the new description and the project the refresh brought

#### Scenario: Clearing a field
- **WHEN** the user removes the entry's project and every tag and saves
- **THEN** the entry has no project and no tags

#### Scenario: Start moved past the stop
- **WHEN** a pause stops the entry at 12:00 while the user moves its start to 12:03, and the edit is saved
- **THEN** the entry runs 11:59–12:00
