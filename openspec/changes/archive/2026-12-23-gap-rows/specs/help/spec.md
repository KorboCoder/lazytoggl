## MODIFIED Requirements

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
