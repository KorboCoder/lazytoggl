# Spec Delta

## MODIFIED Requirements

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
