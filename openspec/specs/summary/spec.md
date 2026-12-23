# summary Specification

## Purpose

Defines the Summary panel beside the entries list: when it shows, which day and week it
summarizes, the per-project and per-day totals it shows, and how days the app hasn't
loaded or that haven't happened yet look, and what it counts while the list is filtered.

## Requirements

### Requirement: Summary panel placement
The app SHALL show a 36-column Summary panel to the right of the Entries panel, the same height, when the terminal is wide enough that the Entries panel beside it still shows every column (description, project, clock range, duration) with an overnight range: 105 columns or more. Narrower terminals SHALL show no Summary panel and an unchanged layout. The panel SHALL never take focus.

#### Scenario: Wide terminal
- **WHEN** the terminal is 140 columns wide
- **THEN** the Summary panel shows beside the Entries panel, and the list rows still show their clock ranges

#### Scenario: Narrow terminal
- **WHEN** the terminal is 100 columns wide
- **THEN** no Summary panel shows and the Entries panel is the full width

#### Scenario: Focus
- **WHEN** the user presses `tab` with the Summary panel showing
- **THEN** focus moves between the Timer and Entries panels only

### Requirement: Summarized day follows the cursor
The Summary panel SHALL summarize the local day of the entry or gap row under the list cursor, and today when the list is empty. An entry SHALL count toward the day it starts on, in full, as in the list's day headers. No API request SHALL be made to compute it.

#### Scenario: Cursor on yesterday
- **WHEN** the user moves the cursor onto an entry from yesterday
- **THEN** the Summary panel's day header reads `Yesterday` with yesterday's date and total

#### Scenario: Cursor on a gap row
- **WHEN** the user moves the cursor onto a gap row under `Today`
- **THEN** the Summary panel summarizes today

#### Scenario: Entry past midnight
- **WHEN** an entry ran from 23:30 yesterday to 00:45 today
- **THEN** its full 1h 15m counts toward yesterday

### Requirement: Time per project
The day section SHALL show the day's label and date as the list headers do, its total, and one row per project with time that day, largest first: the project name in its color (`—` for no project), a bar in that color proportional to the day's largest project, and the time as `1h 05m`. The running entry's time SHALL count up to now and its project's time SHALL show in the running style. A day with nothing tracked SHALL say `nothing tracked`. Rows that don't fit the panel's height SHALL fold into one `+N more` row with their summed time.

#### Scenario: Two projects
- **WHEN** today has 1h 50m on ACME, 30m with no project, and 45m on Internal
- **THEN** the rows read ACME 1h 50m, Internal 45m, — 30m in that order, and the header total is 3h 05m

#### Scenario: Running entry
- **WHEN** an ACME entry has been running for 10 minutes and a second passes
- **THEN** ACME's time and the day total include the extra second, and ACME's time shows in the running style

### Requirement: Week overview
The week section SHALL cover Monday to Sunday of the summarized day's week: a header (`This week` or `Last week` with the dates, or the dates alone for older weeks) with the week's total, then one row per day with its label (`Mon 21`, or `Today`), a bar stacked from that day's project colors proportional to the week's largest day, and the day's total. The summarized day SHALL be marked `▸`. Days after today SHALL show no bar and no time.

#### Scenario: Selected day marked
- **WHEN** the summarized day is Tuesday of this week
- **THEN** Tuesday's row is marked `▸` and today's row is labelled `Today`

#### Scenario: Future days
- **WHEN** today is Wednesday
- **THEN** Thursday to Sunday show their labels with no bar and no time

### Requirement: Days outside the loaded window
A day that is not fully inside the 8-day fetch window SHALL show a muted `·` instead of a time in the week section, never `0m`, and the week section SHALL add a footnote that the week total is partial. When the summarized day is only partly in the window, its header SHALL say `partial`.

#### Scenario: Last week, partly loaded
- **WHEN** today is Wednesday and the user selects an entry from last Thursday
- **THEN** last Monday and Tuesday show `·`, the other days show their totals, and the footnote says the total is partial

#### Scenario: Fully loaded week
- **WHEN** the summarized day is in this week and today is Wednesday
- **THEN** no day shows `·` and there is no footnote

### Requirement: Fixed width rendering
Every line of the Summary panel SHALL fit its inner width, measured in display width, with names cut by `…` rather than wrapping.

#### Scenario: Long project name
- **WHEN** a project's name is wider than its column, or holds wide characters
- **THEN** it is cut to the column's display width and the times still end in the panel's last inner column

### Requirement: Summary under a filter
While a filter is applied or being typed, the Summary panel SHALL count only the entries the list shows, its title SHALL read `Summary · filtered`, and a day with no listed entries SHALL say `no matches` instead of `nothing tracked`.

#### Scenario: Filtered week
- **WHEN** the terminal is 140 columns wide and the filter `acme` is applied
- **THEN** the Summary panel's title reads `Summary · filtered` and its project rows show only ACME

#### Scenario: Unfiltered
- **WHEN** no filter is applied
- **THEN** the Summary panel's title reads `Summary`
