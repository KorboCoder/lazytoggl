## ADDED Requirements

### Requirement: Keys typed in a burst
When several printable keys arrive together as one key message (key repeat, a terminal multiplexer, a slow connection) and no dialog or filter input is open, the app SHALL act on each key in order, as if pressed one at a time. A key in the burst that opens a dialog or the filter input SHALL hand it the rest of the burst. A paste SHALL NOT be treated as keys. Inside a dialog or the filter input, a burst SHALL be typed as text, unchanged.

#### Scenario: Two moves in one message
- **WHEN** the running entry is selected and `jj` arrives as one message
- **THEN** the cursor moves down two entries, skipping the `Yesterday` header

#### Scenario: Burst that opens a dialog
- **WHEN** `cfoo` arrives as one message
- **THEN** the start dialog is open with `foo` typed in the description

#### Scenario: Paste outside an input
- **WHEN** the text `jjd` is pasted while no input is open
- **THEN** nothing moves and nothing is deleted

### Requirement: Jumping through the list
Outside dialogs and the filter input, from either panel, the following keys SHALL move the list selection among the listed entries, never onto a day header: `g` and `home` to the first entry; `G` and `end` to the last; `ctrl+d` and `pgdown` down by half the visible rows, and `ctrl+u` and `pgup` up by as much, the view scrolling by the same amount so the cursor keeps its place on screen; `]` to the first entry of the next (older) day; `[` to the first entry of the cursor's day, or, when the cursor is already on it, to the first entry of the previous (newer) day. At the ends of the list these keys SHALL leave the cursor where it is. No jump SHALL make an API request.

#### Scenario: Last and first
- **WHEN** the running entry is selected and the user presses `G`, then `g`
- **THEN** the oldest listed entry is selected, then the newest

#### Scenario: Half a page
- **WHEN** 20 rows fit in the panel, the first entry is selected, and the user presses `ctrl+d`
- **THEN** the selection moves about 10 rows down onto an entry, and `ctrl+u` brings it back

#### Scenario: Next day
- **WHEN** an entry in `Today` is selected and the user presses `]`
- **THEN** the first entry under `Yesterday` is selected

#### Scenario: Start of the day, then the day before
- **WHEN** the second entry under `Yesterday` is selected and the user presses `[` twice
- **THEN** the first press selects the first entry under `Yesterday` and the second the first entry under `Today`

#### Scenario: Under a filter
- **WHEN** a filter is applied and the user presses `G`
- **THEN** the last listed match is selected

### Requirement: Scrolling the list
The list SHALL scroll only as far as needed to keep the cursor visible, and SHALL keep its scroll position while the cursor moves within the visible rows.

#### Scenario: Moving back up
- **WHEN** the list has scrolled down so the cursor is on the bottom visible row, and the user presses `k`
- **THEN** the cursor moves up one row and the visible rows stay the same

### Requirement: Mouse
The app SHALL turn on mouse reporting. Outside dialogs, the mouse wheel over the app SHALL move the list selection one entry per wheel step, up or down. A left click on an entry row SHALL select that entry and focus the Entries panel; a click on a day header or the Entries panel's border SHALL only focus it. A left click on the Timer panel SHALL focus it. A click SHALL select the row drawn under the pointer, including after the list has scrolled and when the Summary panel is shown. While a dialog is open, mouse input SHALL be ignored. While the filter input is open, a click on it or on the Timer panel SHALL do nothing, and the wheel and clicks on rows SHALL move the selection. Clicks on the Summary panel, the status line, and the help line SHALL do nothing.

#### Scenario: Click an entry
- **WHEN** the Timer panel is focused and the user clicks the row showing "Yesterday task"
- **THEN** "Yesterday task" is selected and the Entries panel is focused

#### Scenario: Click after scrolling
- **WHEN** the list has scrolled down and the user clicks the third visible row
- **THEN** the entry drawn on that row is selected

#### Scenario: Wheel
- **WHEN** the running entry is selected and the user scrolls the wheel down once
- **THEN** the next entry is selected

#### Scenario: Click with a dialog open
- **WHEN** the start dialog is open and the user clicks where an entry row was drawn
- **THEN** the dialog stays open and the selection doesn't change

### Requirement: Terminal window title
The app SHALL set the terminal window title to `▶ HH:MM <description> · lazytoggl` while an entry is running, where `HH:MM` is its elapsed time cut to the minute, to `⏸ HH:MM <description> · lazytoggl` while the Timer panel shows a paused entry, and to `lazytoggl` otherwise; an entry without a description SHALL show `(no description)`. The app SHALL send the title only when its text changes. On quit, the app SHALL ask the terminal to restore the title it had before the app started.

#### Scenario: Running timer
- **WHEN** "Writing project plan" has run for 12 minutes and 30 seconds
- **THEN** the window title is `▶ 00:12 Writing project plan · lazytoggl`

#### Scenario: Within the same minute
- **WHEN** the clock ticks from 12 minutes 30 seconds to 12 minutes 31 seconds of elapsed time
- **THEN** no title is sent

#### Scenario: Paused and idle
- **WHEN** the user pauses the running entry with `space`, then stops nothing else and deletes it
- **THEN** the title becomes `⏸ 00:12 Writing project plan · lazytoggl`, then `lazytoggl`
