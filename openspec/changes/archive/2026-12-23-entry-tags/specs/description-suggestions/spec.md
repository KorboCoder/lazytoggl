# Spec Delta

## MODIFIED Requirements

### Requirement: Selecting and picking
The dropdown SHALL open with nothing selected. While it shows on the description row, `down`/`ctrl+n` SHALL select the first row, then the next; `up`/`ctrl+p` SHALL select the previous row, and from the first row return to nothing selected. With a row selected, `enter` or `tab` SHALL set the description and the project to the suggestion's, add the suggestion's tags to the dialog's tags, close the dropdown, and keep focus on the description. With nothing selected, `enter` SHALL start or log the typed text, and `tab`/`shift+tab` and `up`/`ctrl+p` SHALL do what they do without the dropdown (`up` moves to the previous row).

#### Scenario: Up with nothing selected
- **WHEN** in the start dialog the user types `stand` and presses `up` before selecting a suggestion
- **THEN** the suggestions close and focus moves to the tags row

#### Scenario: Pick, then start
- **WHEN** in the start dialog the user types `yest`, presses `down`, `enter`, then `enter`
- **THEN** a timer starts for `Yesterday task` on Internal

#### Scenario: Pick, then log
- **WHEN** in the log dialog the user types `yest`, presses `down`, `enter`, then `enter`
- **THEN** a finished entry `Yesterday task` on Internal is logged with one request

#### Scenario: Enter with nothing selected
- **WHEN** in the start dialog the user types `stand` and presses `enter` while the dropdown shows
- **THEN** a timer starts for `stand` with no project

#### Scenario: Up from the first row
- **WHEN** the user presses `down` then `up`, then `enter`
- **THEN** nothing was picked, and the typed text starts
