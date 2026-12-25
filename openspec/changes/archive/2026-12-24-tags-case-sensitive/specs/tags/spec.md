# Spec Delta

## MODIFIED Requirements

### Requirement: Tags on an entry
An entry SHALL have a set of tag names, read from the `tags` of the time entries Toggl returns. A set SHALL be normalized: names trimmed, blank names dropped, exact duplicates kept once, and sorted A–Z ignoring case, with names equal ignoring case ordered by their exact text. Names that differ only in case SHALL stay distinct tags, as they are in Toggl. Reading tags SHALL make no request beyond the entries fetch.

#### Scenario: Tags are read with the entries
- **WHEN** Toggl returns an entry with `"tags": ["deep-work", "bug", "Bug", "bug"]`
- **THEN** the entry's tags are `Bug`, `bug`, `deep-work`

#### Scenario: Null tags
- **WHEN** Toggl returns an entry with `"tags": null`
- **THEN** the entry has no tags

#### Scenario: Saving keeps both spellings
- **WHEN** an entry tagged `Bug` and `bug` is edited and saved with its tags untouched
- **THEN** the `PUT` sends `"tags": ["Bug", "bug"]`

### Requirement: Tag list
The dropdown SHALL list the known tags, the distinct tags of the loaded entries, A–Z ignoring case, leaving out the tags the entry already has by exact name. A non-empty search SHALL keep the tags containing it, ignoring case, and SHALL add `+ Create "#<name>"`, `<name>` the trimmed search, unless it equals a known or chosen tag ignoring case. When the search equals a tag the entry already has, the dropdown SHALL say `#<name> already added`. Building the list SHALL make no request.

#### Scenario: Known tags A–Z
- **WHEN** the loaded entries are tagged `meeting`, `bug`, and `deep-work`, and the user types `#`
- **THEN** the dropdown lists `#bug`, `#deep-work`, `#meeting`

#### Scenario: Filtered, with create
- **WHEN** the user types `#de`
- **THEN** the dropdown lists `#deep-work` and `+ Create "#de"`

#### Scenario: Exact match offers no create
- **WHEN** the user types `#bug`
- **THEN** the dropdown lists `#bug` and no create option

#### Scenario: A case variant offers the existing tag
- **WHEN** the known tags include `bug` and the user types `#BUG`
- **THEN** the dropdown lists `#bug` and no create option

#### Scenario: Checklist spellings toggle apart
- **WHEN** the checklist shows `[x] #Bug` and `[x] #bug` and the user toggles `#bug`
- **THEN** it shows `[x] #Bug` and `[ ] #bug`
