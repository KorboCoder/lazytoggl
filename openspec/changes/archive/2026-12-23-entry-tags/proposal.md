# Proposal

## Why

Tags are the top item in the backlog. Toggl users tag entries to cut their time
across projects: `meeting`, `deep-work`, `bug`. lazytoggl drops them: the list doesn't
show them, a new entry can't have any, and editing an entry can't change them. Worse,
resuming a tagged entry starts an untagged copy, so lazytoggl quietly loses data the
web app would have kept.

Tags cost nothing extra to support. Every time entry Toggl returns already carries its
tag names, and the start, log, and edit requests take a `tags` list of names, creating
any tag that doesn't exist yet (Toggl's API docs). So tags need no tags endpoint, no
request at startup, and no extra request per action.

## What Changes

- **The list and the Timer panel show tags.** A tagged entry's row reads
  `Fix flaky tests #bug #deep-work`, the tags muted after the description, inside the
  description's column. The description keeps priority: tags that don't fit drop
  whole, and a `+N` counts the hidden ones. The Timer panel shows them the same way
  when there is room.
- **`#` in a description picks a tag, like `@` picks a project.** Typing `#` at a word
  start in the start, log, or edit dialog opens a tag dropdown. It lists the tags seen
  in the loaded entries, A–Z, filtered by the text after the `#`, plus
  `+ Create "#name"` for a new one. Picking adds the tag and removes `#search` from the
  description. An entry can have several tags.
- **A `tags` row shows the entry's tags** (`#bug #meeting`, or `(none)`) in all three
  dialogs, after the project row. `enter` on it opens a checklist of tags: `space`
  toggles, typing filters (with `+ Create "#name"` when nothing matches exactly),
  `enter` keeps the changes, and `esc` drops them. This is how a tag is removed.
- **Resuming carries tags.** `enter` on a past entry pre-fills its tags; `space` on a
  paused entry continues it with its tags; a description suggestion adds its entry's
  tags.
- **The edit review shows tag changes**: `tags  #bug -> #bug #meeting`.
- **The filter matches tag names.** A word of the filter can match a tag as well as the
  description or project. A word starting with `#` matches tags only (or that literal
  text in the description), so `/#meeting` shows the week's meetings and the Summary
  panel totals them.
- **Requests carry tags in the same single request.** Start and log send `tags` when
  there are any. Edit always sends the whole list, `[]` for none, so removing a tag
  removes it. No tags endpoint is ever called. Request cost is unchanged.

### Keybindings

| Context | Key | Action |
|---|---|---|
| Start, log, and edit dialogs, description, at the start or after a space | `#` | Open the tag dropdown; the text after `#` is its search (new) |
| Tag dropdown | letters, `backspace` | Edit the description and refilter; deleting the `#` or moving before it closes the dropdown (new) |
| Tag dropdown | `up` / `down`, `ctrl+p` / `ctrl+n` | Move the selection (new) |
| Tag dropdown | `enter`, `tab` | Add the selected tag (or create it) and remove `#search` from the description; never starts or saves (new) |
| Tag dropdown | `esc` | Close it, keeping the typed text (new) |
| Start, log, and edit dialogs, tags row | `enter` | Open the tag checklist (new) |
| Tag checklist | letters, `backspace` | Edit the checklist's search (new) |
| Tag checklist | `up` / `down`, `ctrl+p` / `ctrl+n` | Move the selection (new) |
| Tag checklist | `space` | Toggle the selected tag; on `+ Create "#name"`, add it (new) |
| Tag checklist | `enter` | Keep the changes and close; in the start and log dialogs focus returns to the description (new) |
| Tag checklist | `esc` | Close, tags unchanged (new) |
| Start dialog | `tab` / `down`, `shift+tab` / `up` | Move to the next / previous row, wrapping, over description, project, and tags **(changed: with two rows each key toggled between them)** |
| Filter line | `#word` | A filter word starting with `#` matches tags (new) |

## Capabilities

### New Capabilities

- `tags`: an entry's tags: how they are shown, picked with `#`, toggled in the
  checklist, carried by resume and suggestions, reviewed, filtered, and sent to Toggl.

### Modified Capabilities

- `entries-list`: "Filtering the list" matches tag names too.
- `project-picking`: "Project row in the start dialog" now has three rows: description,
  project, tags.
- `entry-editing`: "Edit form rows" adds the tags row after project; "Form navigation"
  says `enter` on the tags row opens the checklist.
- `description-suggestions`: "Selecting and picking": a pick also adds the suggestion's
  tags, and `up` with nothing selected moves to the tags row (the start dialog's last
  row now).

## Impact

- `internal/toggl`: `TimeEntry.Tags`, `StartRequest.Tags`, `LogRequest.Tags`,
  `NormalizeTags`; the client decodes and sends `tags`; the mock stores them and seeds a
  few.
- `internal/ui/dialogs`: `atsuggest.go` becomes `inline.go`, one dropdown for `@` and
  `#`; new `taglist.go` (the tag list behind the dropdown and the checklist) and
  `tagpicker.go`; `start.go`, `edit.go`, `suggest.go` gain the tags row and carry tags.
- `internal/ui/panels`: rows and the Timer panel render tags; `theme.Tags` lays them out.
- `internal/ui/filter.go`, `app.go`: filter by tag; resume and continue carry tags.
- Tests: `internal/toggl/client_test.go`, `mock_test.go`, dialog unit tests, driver
  flows in `internal/ui/tags_test.go`, the width sweep in `width_test.go`.
- Docs: `docs/REQUIREMENTS.md`, `docs/ARCHITECTURE.md`, `docs/PLAN.md`.
- API: no new endpoint or request. The start, log, and edit requests gain a `tags`
  field.
