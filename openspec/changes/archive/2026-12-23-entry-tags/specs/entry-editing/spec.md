# Spec Delta

## MODIFIED Requirements

### Requirement: Edit form rows
The edit dialog SHALL show the entry as rows: description, start, stop, duration, project, and tags. Start and stop SHALL show their date read-only beside an `HH:MM` time. Duration SHALL show as `HH:MM`. The project row SHALL show the project's name, `(none)`, or `<name> (new)`. The tags row SHALL show the entry's tags as `#name`, or `(none)`. For a running entry the dialog SHALL show only description, start, project, and tags as editable; stop SHALL be absent and duration SHALL NOT be editable.

#### Scenario: Finished entry
- **WHEN** the user opens the edit dialog on a finished entry from 14:32 to 15:47 on 2026-11-08 with project ACME and tag `bug`
- **THEN** the form shows description, start `Sun 08 Nov 14:32`, stop `Sun 08 Nov 15:47`, duration `01:15`, project `ACME`, and tags `#bug`

#### Scenario: Running entry
- **WHEN** the user opens the edit dialog on a running entry
- **THEN** the form shows description, start, project, and tags as editable rows, and no stop or editable duration row

### Requirement: Form navigation
`tab`/`down` SHALL move to the next row and `shift+tab`/`up` to the previous one, wrapping at the ends. On the description row, typing SHALL edit the text and `enter` SHALL move to the next row, unless the project or tag dropdown is open. On a start, stop, or duration row, `enter` SHALL open that row's time field. On the project row, `enter` SHALL open the project picker. On the tags row, `enter` SHALL open the tag checklist.

#### Scenario: Enter on description moves on
- **WHEN** the description row is focused and the user presses `enter`
- **THEN** the start row is focused and nothing is saved

#### Scenario: Enter on a time row opens its field
- **WHEN** the stop row is focused and the user presses `enter`
- **THEN** an `HH:MM` time field opens holding the stop time, with the cursor on the first digit

#### Scenario: Enter on the project row opens the picker
- **WHEN** the project row is focused and the user presses `enter`
- **THEN** the project picker opens with an empty search

#### Scenario: Enter on the tags row opens the checklist
- **WHEN** the tags row is focused and the user presses `enter`
- **THEN** the tag checklist opens with an empty search
