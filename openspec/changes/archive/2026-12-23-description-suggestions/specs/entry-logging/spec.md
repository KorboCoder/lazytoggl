# Spec Delta

## MODIFIED Requirements

### Requirement: Logging with enter
`enter` on the description row, while no project dropdown is open and no description suggestion is selected, SHALL create the finished entry in Toggl with one request (preceded by one to create a project marked `(new)`), close the dialog, and add the entry to the list. An empty description SHALL be allowed. On any other row, `enter` SHALL do what it does in the edit dialog.

#### Scenario: Log the defaults
- **WHEN** the dialog shows 11:10–11:40, the user types `standup`, and presses `enter`
- **THEN** a finished entry `standup` from 11:10 to 11:40 is created with one request and the dialog closes

#### Scenario: Log with a new project
- **WHEN** the project row shows `newclient (new)` and the user presses `enter` on the description
- **THEN** the project is created with one request, then the entry is created on it with one request

#### Scenario: Enter on a time row
- **WHEN** the stop row is focused and the user presses `enter`
- **THEN** the stop field opens and nothing is logged

#### Scenario: Enter with a suggestion selected
- **WHEN** the description's suggestions show with `Yesterday task` on Internal selected and the user presses `enter`
- **THEN** the description becomes `Yesterday task`, the project row shows `Internal`, and nothing is logged

### Requirement: Cancelling
`esc` on the form SHALL close the dialog without any request when nothing differs from the defaults the dialog opened with. Otherwise it SHALL ask `Discard this entry?`, where `d` SHALL discard and close, `esc` SHALL return to the form with its values intact, and every other key SHALL do nothing. While the `@` dropdown or the description suggestions show, `esc` SHALL only close them.

#### Scenario: Nothing changed
- **WHEN** the user opens the dialog and presses `esc`
- **THEN** the dialog closes and no request is made

#### Scenario: Discard after typing
- **WHEN** the user types `standup` and presses `esc`, then `d`
- **THEN** the dialog closes and no request is made

#### Scenario: y does not discard
- **WHEN** the discard prompt is showing and the user presses `y` or `n`
- **THEN** the prompt stays and nothing is discarded or logged

#### Scenario: Esc with the dropdown open
- **WHEN** the `@` dropdown is open and the user presses `esc`
- **THEN** only the dropdown closes, and a second `esc` shows the discard prompt

#### Scenario: Esc with suggestions showing
- **WHEN** the description's suggestions show and the user presses `esc`
- **THEN** only the suggestions close, and a second `esc` shows the discard prompt

#### Scenario: Keep editing
- **WHEN** the user types `standup`, presses `esc`, then `esc` again
- **THEN** the form returns with `standup` still in the description
