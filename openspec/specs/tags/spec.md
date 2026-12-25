# tags Specification

## Purpose

Defines an entry's tags: how they are read from Toggl and shown in the list and the
Timer panel, picked by typing `#` in a description or toggled in the tags row's
checklist, carried by resume, continue, and suggestions, shown in the edit review,
matched by the filter, and sent to Toggl in the entry's own request.

## Requirements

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

### Requirement: Tags in the list and the Timer panel
A tagged entry's row SHALL show its tags as `#name`, separated by spaces, muted, one space after the description and inside the description's column. The description SHALL keep priority: tags SHALL use only the width the description leaves, showing whole tags in order and then `+N` for the N hidden ones; when not even the first tag fits with its count, the first tag SHALL be cut with `…`, keeping the count when that leaves it 3 columns, and tags SHALL be dropped when fewer than 2 columns are left. The Timer panel SHALL show the entry's tags the same way after its description.

#### Scenario: Tags after the description
- **WHEN** the list shows `Standup` tagged `meeting` on a wide terminal
- **THEN** its row reads `Standup #meeting`, with `#meeting` muted

#### Scenario: Not enough room
- **WHEN** an entry tagged `bug` and `deep-work` has only room for `#bug` and a count after its description
- **THEN** its row shows `#bug +1`

#### Scenario: Description first
- **WHEN** an entry's description alone fills the description column
- **THEN** the description is truncated as before and no tag shows

### Requirement: Inline # opens a tag dropdown
Typing `#` in the description of the start, log, or edit dialog, at the very beginning or right after a space, SHALL open a tag dropdown below the description. The text after the `#`, up to the cursor, SHALL be the search. Typing `#` anywhere else, or pasting it, SHALL insert it as text with no dropdown. The `#` dropdown and the `@` project dropdown SHALL never be open at once, and either SHALL close the description suggestions.

#### Scenario: At a word start
- **WHEN** the description is `fix ` and the user types `#`
- **THEN** a tag dropdown opens listing the known tags

#### Scenario: Inside a word
- **WHEN** the description is `issue` and the user types `#`
- **THEN** the description is `issue#` and no dropdown opens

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

### Requirement: Picking a tag from the dropdown
While the tag dropdown is open, typed characters and `backspace` SHALL edit the description and refilter, `up`/`down` and `ctrl+p`/`ctrl+n` SHALL move the selection, and `esc` SHALL close only the dropdown, keeping the text. A typed space SHALL also close it, keeping the text, unless a known tag contains the search with that space, ignoring case (tag names may contain spaces). `enter` or `tab` SHALL add the selected tag (or the new one) to the entry's tags, remove the `#` and search from the description (collapsing the spaces around it), close the dropdown, and keep focus on the description. A pick SHALL never start, log, or save. Deleting the `#`, or moving the cursor before it, SHALL close the dropdown.

#### Scenario: Pick, then start
- **WHEN** in the start dialog the user types `fix #bu`, presses `enter`, then `enter` again
- **THEN** a timer starts with description `fix` and tags `bug`, in one request

#### Scenario: Several tags
- **WHEN** the user picks `#bug`, then types `#mee` and presses `enter`
- **THEN** the tags row shows `#bug #meeting`

#### Scenario: A new tag
- **WHEN** the user types `#urgent` and presses `enter`, then `enter` again
- **THEN** the timer starts with tags `urgent`, and no other request is made

#### Scenario: Esc keeps the text
- **WHEN** the dropdown is open for `#12` and the user presses `esc`
- **THEN** the dropdown closes, the description still ends with `#12`, and the dialog stays open

#### Scenario: An issue ref stays text
- **WHEN** in the start dialog the user types `Fix #123 flaky test` and presses `enter`
- **THEN** a timer starts with description `Fix #123 flaky test` and no tags

#### Scenario: A tag with a space
- **WHEN** a known tag is `deep work` and the user types `#deep w`
- **THEN** the dropdown stays open, listing `#deep work`

### Requirement: Tags row
The start, log, and edit dialogs SHALL show a `tags` row after the project row, reading the entry's tags as `#name` separated by spaces (cut with `…` when they don't fit), or `(none)`. Resuming an entry SHALL pre-fill its tags, and the edit dialog SHALL open on the entry's tags.

#### Scenario: Resume shows tags
- **WHEN** the user resumes `Yesterday task`, tagged `bug` and `deep-work`
- **THEN** the start dialog's tags row reads `#bug #deep-work`

#### Scenario: No tags
- **WHEN** the user opens the start dialog with `c`
- **THEN** the tags row reads `(none)`

### Requirement: Tag checklist
`enter` on the tags row SHALL open a checklist of the known tags together with the entry's tags, A–Z, each marked `[x]` when the entry has it and `[ ]` otherwise, under a search line. Typing SHALL filter the checklist by substring and offer `+ Create "#<name>"` as the tag list does. `up`/`down` and `ctrl+p`/`ctrl+n` SHALL move the selection; `space` SHALL toggle the selected tag, or add the new tag checked on the create option. `enter` SHALL keep the changes and close the checklist; when nothing has been toggled since the checklist opened and the selected row is unchecked, `enter` SHALL first check it (on the create option, add the new tag), and it SHALL never uncheck a row. The help line SHALL say `enter pick` when `enter` would check the selected row and `enter done` otherwise. `esc` SHALL close the checklist with the tags unchanged. In the start and log dialogs closing with `enter` SHALL return focus to the description; the edit dialog SHALL stay on the tags row.

#### Scenario: Remove a tag
- **WHEN** in the edit dialog on `Yesterday task` (tags `bug`, `deep-work`) the user opens the checklist, moves to `#bug`, presses `space`, then `enter`
- **THEN** the tags row reads `#deep-work`

#### Scenario: Esc drops the changes
- **WHEN** the user toggles a tag in the checklist and presses `esc`
- **THEN** the tags row is unchanged

#### Scenario: Enter picks the typed tag
- **WHEN** in the start dialog the user opens the checklist, types `urgent`, and presses `enter`
- **THEN** the checklist closes and the tags row reads `#urgent`

#### Scenario: Enter after a toggle only keeps
- **WHEN** the user toggles `#bug` on, moves to `#deep-work`, and presses `enter`
- **THEN** the tags row reads `#bug`

### Requirement: Tags in the edit review
When the tags changed, the edit review SHALL list `tags  <before> -> <after>`, each side as the tags row reads them, using `(none)` for no tags.

#### Scenario: Tag removed
- **WHEN** the user removes `bug` from `Yesterday task` and presses `esc`
- **THEN** the review shows `tags` with `#bug #deep-work -> #deep-work`

### Requirement: Tags are sent in the entry's own request
Starting and logging SHALL send the entry's tag names as `tags` in the same request, and leave the field out when there are none. Saving an edit SHALL always send the full list as `tags`, `[]` when the entry has none, so a removed tag is removed. No tags endpoint SHALL be called, at startup or for any action, and adding a new tag SHALL make no request of its own. The entry SHALL then show the tags of the API's response.

#### Scenario: Save after removing a tag
- **WHEN** the user removes `bug` from `Yesterday task` and saves
- **THEN** one `PUT` is sent whose `tags` is `["deep-work"]`

#### Scenario: Clearing every tag
- **WHEN** the user removes every tag from an entry and saves
- **THEN** the `PUT` body's `tags` is `[]`

### Requirement: Resume and continue carry tags
Resuming a past entry with `enter`, and continuing a paused entry with `space`, SHALL start the new entry with the original's tags.

#### Scenario: Continue a paused entry
- **WHEN** the paused entry is tagged `deep-work` and the user presses `space`
- **THEN** the new running entry is started with tags `deep-work`

### Requirement: Suggestions carry tags
Each description suggestion SHALL carry the tags of the most recent entry it stands for and show them muted after its description when there is room. Picking a suggestion SHALL add its tags to the dialog's tags.

#### Scenario: Pick adds tags
- **WHEN** in the start dialog the user types `yest`, presses `down`, `enter`, then `enter`
- **THEN** a timer starts for `Yesterday task` on Internal with tags `bug`, `deep-work`

### Requirement: Filtering by tag
A filter word SHALL also match an entry when a tag name contains it, ignoring case. A word starting with `#` SHALL match an entry with a tag containing the rest of the word, or whose description or project name contains the word itself, `#` included.

#### Scenario: Filter by tag
- **WHEN** the user types `/#meet`
- **THEN** only entries tagged with a tag containing `meet` are listed, and the day totals and the Summary panel count only them

#### Scenario: A literal # in a description
- **WHEN** an entry is described `Fix #123` and the user types `/#123`
- **THEN** that entry is listed
