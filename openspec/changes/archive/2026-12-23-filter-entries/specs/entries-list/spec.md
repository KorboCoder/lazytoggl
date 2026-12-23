# Spec Delta

## ADDED Requirements

### Requirement: Filtering the list
`/`, pressed outside a dialog, SHALL open a one-line filter input at the bottom of the Entries panel, holding the current filter, and move focus to the list. While it is open, the list SHALL show only the entries for which every whitespace-separated word of the filter is contained, ignoring case, in the entry's description or its project's name, updated on every keystroke. Day headers SHALL show only days with a listed entry, and each header's total SHALL be the total of that day's listed entries. Filtering SHALL make no API request.

#### Scenario: Typing filters live
- **WHEN** the user presses `/` and types `stand`
- **THEN** the panel's last line reads `/ stand`, only "Standup" is listed under `Today`, and the `Today` header's total is 15m

#### Scenario: Words match description or project
- **WHEN** the user types `acme plan`
- **THEN** "Writing project plan" on ACME is listed, and entries on ACME without "plan" are not

#### Scenario: From the Timer panel
- **WHEN** the Timer panel is focused and the user presses `/`
- **THEN** the filter input opens and the Entries panel is focused

### Requirement: Keys while typing a filter
While the filter input is open, keys SHALL edit the filter and SHALL NOT trigger list or global keys (`q`, `c`, `m`, `space`, `j`, `k`, `?`, and the rest type their letters). `enter` SHALL close the input and keep the filter; with an empty filter it SHALL just close. `esc` SHALL clear the filter and close the input. `up` and `down` SHALL move the list selection. `ctrl+c` SHALL quit as it does everywhere.

#### Scenario: Global keys type letters
- **WHEN** the user presses `/` and types `q c `
- **THEN** the app is still running, no dialog opened, no timer changed, and the filter reads `q c `

#### Scenario: esc while typing
- **WHEN** the user types `stand` and presses `esc`
- **THEN** the input closes and every entry is listed again

### Requirement: An applied filter
After `enter`, the list SHALL keep the filter, and the Entries panel's title SHALL read `Entries · /<filter> (<number of listed entries>)`, cut with `…` to fit the border. Moving, `enter`, `e`, `d`, `o`, and `O` SHALL act on the listed entries. `/` SHALL reopen the input with the filter to edit it. `esc` in the list SHALL clear the filter, unless an error popup is showing, which `esc` closes first.

#### Scenario: Title
- **WHEN** the user types `stand` and presses `enter`
- **THEN** the panel's title reads `Entries · /stand (1)`

#### Scenario: Acting on a filtered row
- **WHEN** the filter `yesterday` is applied and the user presses `e`
- **THEN** the edit dialog opens on "Yesterday task", the only listed entry

#### Scenario: esc clears an applied filter
- **WHEN** a filter is applied, no error popup shows, and the user presses `esc`
- **THEN** every entry is listed again and the title reads `Entries`

#### Scenario: esc with an error popup
- **WHEN** a filter is applied, an error popup shows, and the user presses `esc`
- **THEN** the popup closes and the filter stays; a second `esc` clears it

### Requirement: The cursor under a filter
The cursor SHALL always be on a listed entry when there is one. When the filter changes, the selected entry SHALL stay selected if it is still listed; otherwise the first listed entry SHALL be selected. Clearing the filter SHALL keep the selected entry selected.

#### Scenario: Selection falls out of the filter
- **WHEN** the running entry is selected and the user types `yesterday`
- **THEN** "Yesterday task" is selected

#### Scenario: Clearing keeps the selection
- **WHEN** the filter `stand` is applied with "Standup" selected and the user presses `esc`
- **THEN** every entry is listed and "Standup" is still selected

### Requirement: No matches
When a filter lists no entry, the Entries panel SHALL show a muted `no entries match "<filter>"` line instead of rows.

#### Scenario: Nothing matches
- **WHEN** the user types `xyz`
- **THEN** the panel shows `no entries match "xyz"` and its title ends in `(0)`

### Requirement: Entries hidden by a filter
An entry that doesn't match the filter SHALL stay hidden from the list even right after it is started, logged, or saved, and the status line SHALL add ` · hidden by the filter` to that action's status. `o` and `O` SHALL compute gaps against every loaded entry, listed or not.

#### Scenario: Logging a hidden entry
- **WHEN** the filter `stand` is applied and the user logs an entry "Review"
- **THEN** "Review" is not listed and the status reads `entry logged · hidden by the filter`

#### Scenario: Gap next to a hidden entry
- **WHEN** the filter `yesterday` is applied and the user presses `O` on "Yesterday task", which has a hidden entry starting 30 minutes after it ends
- **THEN** the log dialog opens on the gap up to the hidden entry's start, not past it
