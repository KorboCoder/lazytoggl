# api-quota Specification

## Purpose

Defines how lazytoggl reads Toggl's request quota from the headers of responses it
already gets, at no request cost, and shows it: the budget left in the status line,
and when an exhausted quota resets in the rate-limit notice.

## Requirements

### Requirement: Reading the quota from responses
The client SHALL record `X-Toggl-Quota-Remaining` and `X-Toggl-Quota-Resets-In` from every response that carries both, error responses included, as a reading of the requests left and the absolute time the quota resets. It SHALL keep the latest reading per bucket (user endpoints under `/me`, workspace endpoints under `/workspaces`) and report the reading with the fewest requests left among those whose reset time hasn't passed. Before any response carried the headers, there SHALL be no reading. Reading the quota SHALL cost no request.

#### Scenario: Headers on a response
- **WHEN** a response carries `X-Toggl-Quota-Remaining: 27` and `X-Toggl-Quota-Resets-In: 2460`
- **THEN** the reading is 27 requests left, resetting 41 minutes after the response

#### Scenario: The tighter bucket
- **WHEN** the last `/me…` response reported 20 left and the last `/workspaces/…` response reported 12 left
- **THEN** the reading is 12 left, with the workspace bucket's reset time

#### Scenario: A reset bucket no longer counts
- **WHEN** the user bucket's reading has passed its reset time and the workspace bucket reports 20 left
- **THEN** the reading is 20 left

#### Scenario: No headers
- **WHEN** no response has carried both headers
- **THEN** there is no reading

#### Scenario: A rate-limited response with headers
- **WHEN** a `402` carries `X-Toggl-Quota-Remaining: 0` and `X-Toggl-Quota-Resets-In: 600`
- **THEN** the call fails as rate limited, and the reading is 0 left, resetting in 10 minutes

### Requirement: Simulated quota in mock mode
In `-mock` mode the service SHALL report 30 minus its calls within the last hour, never below 0, resetting when the oldest of those calls is an hour old. Before any call there SHALL be no reading.

#### Scenario: The count drops as you act
- **WHEN** three calls have been made in the last hour
- **THEN** the reading is 27 left, resetting an hour after the first of them

#### Scenario: Old calls drop out
- **WHEN** a call was made more than an hour ago and two since
- **THEN** the reading is 28 left

### Requirement: Quota in the status line
The status line SHALL show the latest reading right-aligned as `<n> req left`, muted. At 10 or fewer it SHALL add ` · resets <t>` (whole minutes rounded up, or seconds in the last minute), in amber; at 3 or fewer, in red. It SHALL show nothing before the first reading. Once the reading's reset time has passed, the app SHALL read the service again, with no request, and show the reading it reports, which another bucket may still limit, or nothing when no bucket's reading is current. The app SHALL take the reading when an API reply arrives or the shown reading's reset time passes, never while rendering.

#### Scenario: Plenty left
- **WHEN** the latest reading is 27 left
- **THEN** the status line ends with `27 req left`, with no reset time

#### Scenario: Running low
- **WHEN** the latest reading is 4 left, resetting in 41 minutes
- **THEN** the status line ends with `4 req left · resets 41m`, in amber

#### Scenario: The countdown
- **WHEN** the reading resets in 41 minutes and 40 minutes pass
- **THEN** the status line shows `resets 1m`

#### Scenario: After the reset
- **WHEN** the reading's reset time passes and no other bucket's reading is current
- **THEN** the status line shows no quota

#### Scenario: Another bucket still limits
- **WHEN** the reading is 2 left resetting in 10 minutes, the workspace bucket has 8 left resetting in 50 minutes, and 10 minutes pass
- **THEN** the status line ends with `8 req left · resets 40m`, with no request made

#### Scenario: Before any reading
- **WHEN** no API reply has brought a reading
- **THEN** the status line shows no quota

### Requirement: The quota gives way on a narrow line
The quota SHALL show only when the status and the undo hint fit beside it untruncated, with a gap of two columns. Otherwise it SHALL be dropped, and the status and the undo hint SHALL be laid out as without it.

#### Scenario: Undo hint on a narrow terminal
- **WHEN** a delete is pending on a 60-column terminal and the reading is 4 left
- **THEN** the status line shows `u undo (5s)` within 60 columns and no quota

### Requirement: Reset time in the rate-limit notice
When a request is rate limited and a current reading is known, the notice SHALL say when the quota resets (`The quota resets in 41m.`) instead of `Wait a bit before retrying.`

#### Scenario: Rate limited with a known reset
- **WHEN** a request is rate limited and the reading resets in 41 minutes
- **THEN** the notice says `The quota resets in 41m.`

#### Scenario: Rate limited without a reading
- **WHEN** a request is rate limited and there is no current reading
- **THEN** the notice says `Wait a bit before retrying.`
