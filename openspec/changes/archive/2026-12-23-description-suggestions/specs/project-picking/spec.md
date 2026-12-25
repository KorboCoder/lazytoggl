# Spec Delta

## MODIFIED Requirements

### Requirement: Project row in the start dialog
The start dialog SHALL show two rows: description, then project. `tab`/`down` and `shift+tab`/`up` SHALL move between them, except that while description suggestions show, `down` and `up` SHALL move in the suggestions instead. The project row SHALL show the chosen project's name, or `(none)`. Resuming an entry SHALL pre-fill its project. `enter` on the description row SHALL start the timer while no project dropdown is open and no suggestion is selected.

#### Scenario: Resume shows the project
- **WHEN** the user resumes an entry whose project is ACME
- **THEN** the start dialog's project row shows `ACME`

#### Scenario: Enter on the description starts
- **WHEN** the start dialog's description holds `fix login bug`, no dropdown is open, and the user presses `enter`
- **THEN** a timer starts with that description and the dialog's project

#### Scenario: Down with suggestions showing
- **WHEN** the description's suggestions show and the user presses `down`
- **THEN** the first suggestion is selected and focus stays on the description
