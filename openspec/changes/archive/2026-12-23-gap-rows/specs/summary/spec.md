## MODIFIED Requirements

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
