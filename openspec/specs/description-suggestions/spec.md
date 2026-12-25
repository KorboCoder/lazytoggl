# description-suggestions Specification

## Purpose

Defines how the start and log dialogs suggest past entries while the user types a
description: which entries are offered, how they are filtered, ordered, and shown, and
the keys that select, pick, and close them.

## Requirements

### Requirement: What is suggested
The start dialog (`c`, `enter` to resume) and the log dialog (`m`, `o`, `O`) SHALL suggest past entries for the description, taken from the entries already loaded and with no request. Each suggestion SHALL be a distinct pair of description and project, listed most recent first. Entries with a blank description, and entries whose project is archived, SHALL NOT be suggested. An entry whose project isn't among the loaded projects (deleted, or projects not loaded) SHALL be suggested with no project. The edit dialog SHALL show no suggestions.

#### Scenario: One row per description and project
- **WHEN** the loaded entries include `Standup` on Internal twice and `Standup` with no project once
- **THEN** the suggestions for `stand` are `Standup` on Internal and `Standup` with no project, each once, the more recent first

#### Scenario: Unknown project
- **WHEN** a loaded entry `Yesterday task` references a project that isn't among the loaded projects, and the user picks its suggestion and presses `enter`
- **THEN** the project row reads `(none)` after the pick, and the timer starts on `Yesterday task` with no project

#### Scenario: No request
- **WHEN** the user opens the start dialog, types, and picks a suggestion
- **THEN** no request is made until the timer starts

#### Scenario: Edit dialog
- **WHEN** the user types `stand` in the edit dialog's description
- **THEN** no suggestions show

### Requirement: Filtering and order
The dropdown SHALL open under the description once the user has typed in it and at least one suggestion matches. A suggestion SHALL match when its description contains the typed text, ignoring case and surrounding spaces. Suggestions whose description starts with the text SHALL come first, then the other matches, each group most recent first, and at most 5 SHALL show. The suggestion identical to the current description and project SHALL NOT show. Typing that changes the text SHALL refilter the dropdown, reopen it if it was closed, and select nothing. A description pre-filled by resuming SHALL show no dropdown until the user edits it.

#### Scenario: Prefix matches first
- **WHEN** the loaded entries are, newest first, `Code review` and `Review notes`, and the user types `rev`
- **THEN** the dropdown lists `Review notes`, then `Code review`

#### Scenario: Nothing matches
- **WHEN** the user types `zzz`
- **THEN** no dropdown shows

#### Scenario: Resume
- **WHEN** the user resumes `Standup`
- **THEN** the dialog opens with no dropdown

### Requirement: Rows
Each row SHALL show the suggestion's description, and its project's name in the project's colour when it has one. A long description SHALL be truncated before the project name.

#### Scenario: Project shown
- **WHEN** the dropdown lists `Yesterday task` on Internal
- **THEN** its row shows `Yesterday task` and `Internal`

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

### Requirement: Closing
`esc` SHALL close the dropdown and keep the typed text; a second `esc` SHALL act as `esc` on the form. Moving focus off the description SHALL close the dropdown.

#### Scenario: Esc closes only the dropdown
- **WHEN** the dropdown shows in the start dialog and the user presses `esc`
- **THEN** the dropdown closes, the dialog stays open with the typed text, and a second `esc` closes the dialog

### Requirement: The @ dropdown takes precedence
Typing `@` that opens the project dropdown SHALL close the suggestions, and while the project dropdown is open no suggestions SHALL show. A pick from the project dropdown SHALL NOT reopen them.

#### Scenario: @ while suggestions show
- **WHEN** the user types `stand`, then ` @`
- **THEN** the project dropdown shows and the suggestions don't
