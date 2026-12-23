## ADDED Requirements

### Requirement: Untracked gap rows
While no filter is typed or applied, the list SHALL show a gap row between two consecutive entries of the same local day when the time between them is untracked for at least 5 minutes. The gap SHALL be exactly the gap that `o` opens on the entry above it (see the `entry-logging` capability), computed by the same rule, so it starts at the latest end among the day's entries that started earlier and stops at the upper entry's start, and SHALL NOT overlap any entry. No gap row SHALL show before a day's first entry, after its last, or between days. The row SHALL read `┄ <length> untracked`, the length formatted like a day total, starting two columns into the description column, with the gap's `HH:MM–HH:MM` in the range column and nothing in the duration column, in a style dimmer than muted text. Day totals SHALL NOT change.

#### Scenario: Gap between two entries
- **WHEN** "Standup" ran 10:00–10:15 and the running entry started at 11:50, both today
- **THEN** a row `┄ 1h 35m untracked` with `10:15–11:50` in the range column sits between them, and the `Today` header's total is unchanged

#### Scenario: Short gap
- **WHEN** one entry stops at 10:00 and the next starts at 10:04
- **THEN** no gap row shows between them

#### Scenario: Overlapping entries
- **WHEN** one entry runs 09:00–10:30 and the next starts at 10:00
- **THEN** no gap row shows between them

#### Scenario: A longer earlier entry
- **WHEN** entries run 08:00–11:00, 09:00–09:30, and 11:30–12:00 on one day
- **THEN** the only gap row is `30m untracked` 11:00–11:30, above the 09:00 entry

#### Scenario: Day boundary
- **WHEN** yesterday's last entry stopped at 18:00 and today's first started at 09:00
- **THEN** no gap row shows between them

#### Scenario: Narrow panel
- **WHEN** the panel is too narrow for the range column
- **THEN** the gap row shows the range after the label if it fits, otherwise `┄ <length> untracked`, otherwise `┄ <length>`, and is never wider than the panel

### Requirement: Keys on a gap row
A gap row SHALL be selectable. `enter` on a gap row SHALL open the log-entry dialog on exactly the gap's start and stop, to the second; logging it SHALL remove the row. `e` and `d` on a gap row SHALL change nothing and set the status `untracked gap · enter logs it`. `space` SHALL act on the Timer panel as it does anywhere.

#### Scenario: Log a gap
- **WHEN** the gap row 10:15–11:50 is selected and the user presses `enter`, then `enter` again on the description
- **THEN** the dialog opened on 10:15–11:50, an entry 10:15–11:50 is logged, and the list shows no gap row between it and its neighbours

#### Scenario: Edit or delete on a gap
- **WHEN** a gap row is selected and the user presses `e`, then `d`
- **THEN** no dialog opens, no entry is deleted, and the status reads `untracked gap · enter logs it`

## MODIFIED Requirements

### Requirement: Jumping through the list
Outside dialogs and the filter input, from either panel, the following keys SHALL move the list selection among the listed rows, never onto a day header: `g` and `home` to the first entry; `G` and `end` to the last entry; `ctrl+d` and `pgdown` down by half the visible rows, and `ctrl+u` and `pgup` up by as much, onto the nearest entry or gap row, the view scrolling by the same amount so the cursor keeps its place on screen; `]` to the first entry of the next (older) day; `[` to the first entry of the cursor's day, or, when the cursor is already on it, to the first entry of the previous (newer) day. `j`, `k`, and the arrows SHALL stop on gap rows. At the ends of the list these keys SHALL leave the cursor where it is. No jump SHALL make an API request.

#### Scenario: Last and first
- **WHEN** the running entry is selected and the user presses `G`, then `g`
- **THEN** the oldest listed entry is selected, then the newest

#### Scenario: Half a page
- **WHEN** 20 rows fit in the panel, the first entry is selected, and the user presses `ctrl+d`
- **THEN** the selection moves about 10 rows down onto an entry or gap row, and `ctrl+u` brings it back

#### Scenario: Next day
- **WHEN** an entry in `Today` is selected and the user presses `]`
- **THEN** the first entry under `Yesterday` is selected

#### Scenario: Start of the day, then the day before
- **WHEN** the second entry under `Yesterday` is selected and the user presses `[` twice
- **THEN** the first press selects the first entry under `Yesterday` and the second the first entry under `Today`

#### Scenario: Day start from a gap row
- **WHEN** a gap row under `Today` is selected and the user presses `[`
- **THEN** the first entry under `Today` is selected

#### Scenario: Stepping onto a gap
- **WHEN** the running entry is selected, a gap row sits below it, and the user presses `j`
- **THEN** the gap row is selected

#### Scenario: Under a filter
- **WHEN** a filter is applied and the user presses `G`
- **THEN** the last listed match is selected

### Requirement: Mouse
The app SHALL turn on mouse reporting. Outside dialogs, the mouse wheel over the app SHALL move the list selection one row per wheel step, up or down, stopping on entries and gap rows. A left click on an entry row or a gap row SHALL select it and focus the Entries panel; a click on a day header or the Entries panel's border SHALL only focus it. A left click on the Timer panel SHALL focus it. A click SHALL select the row drawn under the pointer, including after the list has scrolled and when the Summary panel is shown. While a dialog is open, mouse input SHALL be ignored. While the filter input is open, a click on it or on the Timer panel SHALL do nothing, and the wheel and clicks on rows SHALL move the selection. Clicks on the Summary panel, the status line, and the help line SHALL do nothing.

#### Scenario: Click an entry
- **WHEN** the Timer panel is focused and the user clicks the row showing "Yesterday task"
- **THEN** "Yesterday task" is selected and the Entries panel is focused

#### Scenario: Click a gap row
- **WHEN** the user clicks the gap row between the running entry and "Standup"
- **THEN** the gap row is selected and the Entries panel is focused

#### Scenario: Click after scrolling
- **WHEN** the list has scrolled down and the user clicks the third visible row
- **THEN** the entry drawn on that row is selected

#### Scenario: Wheel
- **WHEN** the running entry is selected and the user scrolls the wheel down once
- **THEN** the next row is selected

#### Scenario: Click with a dialog open
- **WHEN** the start dialog is open and the user clicks where an entry row was drawn
- **THEN** the dialog stays open and the selection doesn't change
