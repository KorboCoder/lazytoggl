# Spec Delta

## MODIFIED Requirements

### Requirement: Project row in the start dialog
The start dialog SHALL show three rows: description, project, then tags. `tab`/`down` SHALL move to the next row and `shift+tab`/`up` to the previous one, wrapping at the ends, except that while description suggestions show, `down`, and `up` while a suggestion is selected, SHALL move in the suggestions instead. The project row SHALL show the chosen project's name, or `(none)`. Resuming an entry SHALL pre-fill its project. `enter` on the description row SHALL start the timer while no project or tag dropdown is open and no suggestion is selected.

#### Scenario: Resume shows the project
- **WHEN** the user resumes an entry whose project is ACME
- **THEN** the start dialog's project row shows `ACME`

#### Scenario: Enter on the description starts
- **WHEN** the start dialog's description holds `fix login bug`, no dropdown is open, and the user presses `enter`
- **THEN** a timer starts with that description and the dialog's project

#### Scenario: Down with suggestions showing
- **WHEN** the description's suggestions show and the user presses `down`
- **THEN** the first suggestion is selected and focus stays on the description

#### Scenario: Rows wrap
- **WHEN** the tags row is focused and the user presses `tab`
- **THEN** the description row is focused
