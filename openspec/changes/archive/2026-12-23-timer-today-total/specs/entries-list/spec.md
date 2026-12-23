## ADDED Requirements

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

## MODIFIED Requirements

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
