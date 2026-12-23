# entries-list Specification

## Purpose

Defines what the entries list and the Timer panel show for each entry and each day:
the entry's clock range, day headers with their date and total, when the Timer panel's
entry started, and which columns drop on a narrow terminal.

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
Optional parts SHALL drop before the description gets fewer than 22 columns: in the list, the range first, then the project; in the Timer panel, `since`. No row SHALL wrap or be wider than the panel, and every visible row's duration SHALL end in the same column, measured in display width.

#### Scenario: 80-column terminal
- **WHEN** the terminal is 80 columns wide
- **THEN** rows show description, project, range, and duration

#### Scenario: 60-column terminal
- **WHEN** the terminal is 60 columns wide
- **THEN** rows show description, project, and duration, with no range

#### Scenario: 50-column terminal
- **WHEN** the terminal is 50 columns wide
- **THEN** rows show only the description and the duration

#### Scenario: Wide characters
- **WHEN** an entry's description holds CJK characters wider than the description column
- **THEN** it is cut to the column's display width and the row's duration lines up with the others
