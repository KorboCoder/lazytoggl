# entries-list Specification

## Purpose

Defines what the entries list and the Timer panel show for each entry and each day:
the entry's clock range, day headers with their date and total, the untracked gaps
between entries, when the Timer panel's entry started and today's total, which columns
drop on a narrow terminal, filtering the list with `/`, moving through it by key and mouse, and the
terminal window title.

## Requirements

### Requirement: Clock range on each entry
Each entry row SHALL show its start and stop as `HH:MM–HH:MM` in 24-hour local time, in a column between the project and the duration. A running entry SHALL show `HH:MM–now` in the running row's style. An entry whose stop falls on a later local day than its start SHALL append `+N`, the number of days later. The range column SHALL have one width for the whole list, so starts, ends, and durations line up in every row.

#### Scenario: Finished entry
- **WHEN** an entry ran from 10:00 to 10:15 today
- **THEN** its row shows `10:00–10:15` before its duration `00:15:00`

#### Scenario: Running entry
- **WHEN** the running entry started at 11:50
- **THEN** its row shows `11:50–now`

#### Scenario: Entry past midnight
- **WHEN** an entry ran from 23:30 to 00:45 the next day
- **THEN** its row shows `23:30–00:45+1`, and the durations of every row end in the same column

### Requirement: Day headers
Each day header SHALL show the day's label: `Today`, `Yesterday`, or the date as `Mon, Jan 2`. `Today` and `Yesterday` SHALL be followed by ` · ` and the date in muted text. The day's total SHALL be right-aligned so it ends in the same column as the entries' durations.

#### Scenario: Today's header
- **WHEN** today is Tue, Jul 14 and its entries total 25 minutes
- **THEN** the header reads `Today · Tue, Jul 14` and ends with `25m` in the durations' last column

#### Scenario: Older day
- **WHEN** a day five days ago is listed
- **THEN** its header shows only its date as the label, with its total right-aligned

### Requirement: Timer panel start time
The Timer panel SHALL show `since HH:MM`, the start of its running or paused entry in local time and muted text, between the project and the clock.

#### Scenario: Running timer
- **WHEN** the running entry started at 11:50
- **THEN** the Timer panel shows `since 11:50` before the elapsed clock

### Requirement: Narrow panels
Optional parts SHALL drop before the description gets fewer than 22 columns: in the list, the range first, then the project; in the Timer panel, `since`, then `today <total>`, after which a long project name SHALL be cut with `…`, to no fewer than 12 columns. No row SHALL wrap or be wider than the panel, and every visible row's duration SHALL end in the same column, measured in display width.

#### Scenario: 80-column terminal
- **WHEN** the terminal is 80 columns wide
- **THEN** rows show description, project, range, and duration, and the Timer panel shows `since` and `today`

#### Scenario: 60-column terminal
- **WHEN** the terminal is 60 columns wide
- **THEN** rows show description, project, and duration, with no range, and the Timer panel shows `today` but not `since`

#### Scenario: 50-column terminal
- **WHEN** the terminal is 50 columns wide
- **THEN** rows show only the description and the duration, and the Timer panel shows neither `since` nor `today`

#### Scenario: Wide characters
- **WHEN** an entry's description holds CJK characters wider than the description column
- **THEN** it is cut to the column's display width and the row's duration lines up with the others

### Requirement: Filtering the list
`/`, pressed outside a dialog, SHALL open a one-line filter input at the bottom of the Entries panel, holding the current filter, and move focus to the list. While it is open, the list SHALL show only the entries for which every whitespace-separated word of the filter is contained, ignoring case, in the entry's description, its project's name, or one of its tag names (a word starting with `#` matches tags as the `tags` capability's "Filtering by tag" says), updated on every keystroke. Day headers SHALL show only days with a listed entry, and each header's total SHALL be the total of that day's listed entries. Filtering SHALL make no API request.

#### Scenario: Typing filters live
- **WHEN** the user presses `/` and types `stand`
- **THEN** the panel's last line reads `/ stand`, only "Standup" is listed under `Today`, and the `Today` header's total is 15m

#### Scenario: Words match description or project
- **WHEN** the user types `acme plan`
- **THEN** "Writing project plan" on ACME is listed, and entries on ACME without "plan" are not

#### Scenario: Words match tags
- **WHEN** the user types `meeting`
- **THEN** "Standup", tagged `meeting`, is listed

#### Scenario: From the Timer panel
- **WHEN** the Timer panel is focused and the user presses `/`
- **THEN** the filter input opens and the Entries panel is focused

### Requirement: Keys while typing a filter
While the filter input is open, keys SHALL edit the filter and SHALL NOT trigger list or global keys (`q`, `c`, `m`, `space`, `j`, `k`, `?`, and the rest type their letters). `enter` SHALL close the input and keep the filter; with an empty filter it SHALL just close. `esc` SHALL clear the filter and close the input, unless an error popup is showing, which `esc` closes first. `up` and `down` SHALL move the list selection. `ctrl+c` SHALL quit as it does everywhere.

#### Scenario: Global keys type letters
- **WHEN** the user presses `/` and types `q c `
- **THEN** the app is still running, no dialog opened, no timer changed, and the filter reads `q c `

#### Scenario: esc while typing
- **WHEN** the user types `stand`, no error popup shows, and the user presses `esc`
- **THEN** the input closes and every entry is listed again

#### Scenario: esc while typing with an error popup
- **WHEN** the user types `stand`, an error popup shows, and the user presses `esc`
- **THEN** the popup closes and the input stays open with `stand`; a second `esc` clears the filter and closes the input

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

### Requirement: Keys typed in a burst
When several printable keys arrive together as one key message (key repeat, a terminal multiplexer, a slow connection) and no dialog or filter input is open, the app SHALL act on each key in order, as if pressed one at a time, when every key is the same (a held key) or every key is a navigation key (`j`, `k`, `g`, `G`, `[`, `]`). Any other such message SHALL be ignored, since it may be text pasted without bracketed paste. A paste SHALL NOT be treated as keys. Inside a dialog or the filter input, a burst SHALL be typed as text, unchanged.

#### Scenario: Two moves in one message
- **WHEN** the running entry is selected and `jj` arrives as one message
- **THEN** the cursor moves down two entries, skipping the `Yesterday` header

#### Scenario: A held key
- **WHEN** the running entry is selected and `jjj` arrives as one message
- **THEN** the cursor moves down three entries

#### Scenario: Text in one message
- **WHEN** `do the thing` arrives as one message while no input is open
- **THEN** nothing is deleted, paused, refreshed, opened, or quit, and the cursor stays

#### Scenario: Paste outside an input
- **WHEN** the text `jjd` is pasted while no input is open
- **THEN** nothing moves and nothing is deleted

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

### Requirement: The selection across list changes
When the listed rows change without a list key (a refresh, a delete, its undo, landing, or failure, a timer started, an entry logged or saved), the selection SHALL stay on the entry it was on while that entry is listed, and on the gap row it was on while a gap with the same span is listed. When the selected entry or gap leaves the list, the selection SHALL move to the nearest entry that was below it (older), or, with none, above it. Such a change SHALL never move the selection onto a gap row. Where another requirement puts the cursor on a given entry (an undone delete, a logged or saved entry), that requirement SHALL win.

#### Scenario: Delete moves to the next entry
- **WHEN** entries A 11:00–11:30, B 10:30–11:00, and C 09:00–10:00 are listed today, B is selected, and the user presses `d`
- **THEN** C is selected

#### Scenario: The delete lands
- **WHEN** B was deleted with `d`, C is selected, and the delete lands, opening a gap row 10:00–11:00 above C
- **THEN** C is still selected, so a second `d` deletes C

#### Scenario: Last entry deleted
- **WHEN** C, the oldest listed entry, is selected and the user presses `d`
- **THEN** the entry listed above it is selected

#### Scenario: Refresh brings a newer entry
- **WHEN** "Standup" is selected and a refresh returns a new entry listed above it
- **THEN** "Standup" is still selected

#### Scenario: Timer started
- **WHEN** "Standup" is selected and a timer starts
- **THEN** the new timer is listed at the top and "Standup" is still selected

#### Scenario: Timer panel delete
- **WHEN** "Standup" is selected in the list and the user deletes the running entry from the Timer panel
- **THEN** "Standup" is still selected

### Requirement: Scrolling the list
The list SHALL scroll only as far as needed to keep the cursor visible, and SHALL keep its scroll position while the cursor moves within the visible rows.

#### Scenario: Moving back up
- **WHEN** the list has scrolled down so the cursor is on the bottom visible row, and the user presses `k`
- **THEN** the cursor moves up one row and the visible rows stay the same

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

### Requirement: Terminal window title
The app SHALL set the terminal window title to `▶ HH:MM <description> · lazytoggl` while an entry is running, where `HH:MM` is its elapsed time cut to the minute (hours in full past 99, never below `00:00`), to `⏸ HH:MM <description> · lazytoggl` while the Timer panel shows a paused entry, and to `lazytoggl` otherwise; an entry without a description SHALL show `(no description)`, and control characters (C0, DEL, C1, ESC among them) SHALL be removed from the description so it cannot end the title sequence. The app SHALL send the title only when its text changes. On quit, the app SHALL ask the terminal to restore the title it had before the app started.

#### Scenario: Running timer
- **WHEN** "Writing project plan" has run for 12 minutes and 30 seconds
- **THEN** the window title is `▶ 00:12 Writing project plan · lazytoggl`

#### Scenario: A long timer
- **WHEN** the running entry has run for 123 hours and 45 minutes
- **THEN** the window title starts `▶ 123:45`

#### Scenario: Control characters in the description
- **WHEN** the running entry's description contains an escape sequence
- **THEN** the title shows the description with its control characters removed

#### Scenario: Within the same minute
- **WHEN** the clock ticks from 12 minutes 30 seconds to 12 minutes 31 seconds of elapsed time
- **THEN** no title is sent

#### Scenario: Paused and idle
- **WHEN** the user pauses the running entry with `space`, then deletes it from the Timer panel
- **THEN** the title becomes `⏸ 00:12 Writing project plan · lazytoggl`, then `lazytoggl`

### Requirement: Untracked gap rows
While no filter is typed or applied, the list SHALL show a gap row between two consecutive entries of the same local day when the time between them is untracked for at least 5 minutes. The gap SHALL be exactly the gap that `o` opens on the entry above it (see the `entry-logging` capability), computed by the same rule, so it starts at the latest end among the day's entries that started earlier and stops at the upper entry's start, and SHALL NOT overlap any entry. No gap row SHALL show before a day's first entry, after its last, or between days. The row SHALL read `┄ <length> untracked`, the length formatted like a day total, starting two columns into the description column, with the gap's `HH:MM–HH:MM` in the range column and nothing in the duration column, in a style dimmer than muted text. Day totals SHALL NOT change. An entry whose delete can still be undone, or has been sent but not confirmed, SHALL still count as taken time: its slot SHALL become a gap row only once Toggl confirms the delete.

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

#### Scenario: Deleted entry's slot
- **WHEN** entries ran 09:00–10:00, 10:30–11:00, and 11:00–11:30 today and the user deletes the 10:30 one with `d`
- **THEN** no gap row shows between the 11:00 and 09:00 entries while the delete can be undone or is in flight, and once Toggl confirms it a row `┄ 1h 00m untracked` 10:00–11:00 shows there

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

### Requirement: Today's total in the Timer panel
The Timer panel SHALL show `today <total>` in muted text, where the total is the sum of the elapsed time of every loaded entry that starts on today's local date, the running entry included, formatted like a day total, regardless of the list's filter. It SHALL equal the unfiltered `Today` header's total. With an entry running or paused it SHALL sit between `since HH:MM` and the clock, joined to `since` by ` · `. When idle the panel SHALL read `no timer running — press c to start · today <total>`, or `no timer running · today <total>` when that doesn't fit, or the hint alone cut with `…`. It SHALL make no API request and SHALL follow the running entry as the clock ticks.

#### Scenario: Running timer
- **WHEN** the running entry started at 11:50, it is 12:00, and today's other entry ran 15 minutes
- **THEN** the Timer panel shows `since 11:50 · today 25m` before the clock `00:10:00`

#### Scenario: Ticking
- **WHEN** a minute passes
- **THEN** the panel shows `today 26m`

#### Scenario: Idle
- **WHEN** nothing runs or is paused and today's entries total 25 minutes
- **THEN** the panel reads `no timer running — press c to start · today 25m`

#### Scenario: Under a filter
- **WHEN** the filter `stand` is applied
- **THEN** the panel still shows `today 25m`, today's total over every entry
