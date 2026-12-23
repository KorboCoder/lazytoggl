# help Specification

## Purpose

Defines how the app tells the user which keys exist: the bottom help line, which lists
the keys that act in the current context and always fits the terminal, and the `?`
popup, which lists every key binding.

## Requirements

### Requirement: Context-aware help line
The bottom line SHALL list the keys that act in the current context, most useful first, each as `key description`, separated by ` • `, and SHALL end with `? help` except while the filter input is open. On the Entries panel it SHALL describe `enter` as `stop` when the running entry is selected, `log gap` when a gap row is selected, and `resume` otherwise; on a gap row it SHALL leave out `e`, `d`, and `o/O`. On the Timer panel it SHALL describe `enter` as `stop` while an entry runs and `new entry` when idle, and SHALL leave out `space`, `e`, and `d` when the panel is idle. `space` SHALL read `pause` while an entry runs and `resume` while one is paused. With a filter applied, `esc clear filter` and `/ edit filter` SHALL come first. While a delete can be undone, `u undo` SHALL come first. While the filter input is open, the line SHALL show the filter's keys: `enter apply`, `esc clear`, `↑/↓ move`.

#### Scenario: Entries panel
- **WHEN** the Entries panel is focused on a finished entry at 130 columns
- **THEN** the line starts with `enter resume` and ends with `? help`

#### Scenario: Gap row
- **WHEN** the Entries panel is focused on a gap row
- **THEN** the line starts with `enter log gap` and holds no `e edit`, `d delete`, or `o/O log gap`

#### Scenario: Idle Timer panel
- **WHEN** the Timer panel is focused and nothing runs or is paused
- **THEN** the line starts with `enter new entry` and holds no `space`, `e edit`, or `d delete`

#### Scenario: Delete pending
- **WHEN** an entry was just deleted and can be undone
- **THEN** the line starts with `u undo`

#### Scenario: Typing a filter
- **WHEN** the filter input is open
- **THEN** the line reads `enter apply • esc clear • ↑/↓ move` and holds no `? help`

### Requirement: The help line fits
The help line SHALL never be wider than the terminal, never wrap, and never cut an item: items that don't fit SHALL be dropped whole, starting with the lowest priority, keeping `? help` at the end. An item SHALL NOT show while an item of higher priority is dropped.

#### Scenario: Narrow terminal
- **WHEN** the terminal is 60 columns wide and the Entries panel is focused
- **THEN** the line holds the first few items, whole, and ends with `? help`, within 60 columns

#### Scenario: Every width
- **WHEN** the terminal is any width from 30 to 200 columns, in any context
- **THEN** no line of the screen is wider than the terminal

### Requirement: Help popup
`?`, outside a dialog and the filter input, SHALL open a centered popup titled `Keys` that lists every key binding in groups: Timer, Entries, Navigation (including the mouse wheel and clicks), and Global, each key with all its alternates (`g/home`) and its description, and a line saying that dialogs show their own keys on their help line. The popup SHALL be generated from the same bindings the app matches keys against. When the terminal is wide enough it SHALL lay the groups out in two columns. When the popup is taller than the terminal it SHALL scroll with `j` / `k` and `down` / `up`, and `g` / `G` SHALL go to its top / bottom. `esc`, `?`, and `q` SHALL close it; `q` SHALL NOT quit while it is open; `ctrl+c` SHALL quit. Other keys SHALL do nothing while it is open.

#### Scenario: Open
- **WHEN** the user presses `?`
- **THEN** a popup titled `Keys` shows the groups Timer, Entries, Navigation, and Global, with `g/home` among the Navigation keys

#### Scenario: q closes without quitting
- **WHEN** the popup is open and the user presses `q`
- **THEN** the popup closes and the app keeps running

#### Scenario: Short terminal
- **WHEN** the terminal is 14 rows tall and the user opens the popup and presses `j`
- **THEN** the popup fits in 14 rows and its body scrolls down one line

#### Scenario: Keys don't leak
- **WHEN** the popup is open and the user presses `d`
- **THEN** nothing is deleted and the popup stays open
