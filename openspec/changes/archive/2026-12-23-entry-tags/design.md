# Design

## Context

- `toggl.TimeEntry` has no tags. The client's `timeEntryWire` ignores the `tags` and
  `tag_ids` that every v9 time entry carries, and Start, Log, and Update send none.
  An Update therefore leaves an entry's tags alone today (the PUT omits the field).
- The start dialog (`dialogs.Start`) and the edit and log dialogs (`dialogs.Edit`) send
  every description key through `atSuggest`, the inline `@` project dropdown, which
  forwards text keys to the input and owns `enter`/`tab`/`esc` while open. The project
  row opens a `ProjectPicker`: a search line over a `ProjectList`.
- The app holds the loaded entries in `m.entries` (the last 8 days plus whatever was
  started, logged, or edited since) and passes them to the start and log dialogs for
  description suggestions.

Requirements: `specs/tags/spec.md` and the modified specs beside it. Motivation:
`proposal.md`.

## Goals / Non-Goals

**Goals:**
- Tags round-trip: what Toggl has is shown, and resuming or editing never drops it.
- Adding a tag while typing takes `#`, a few letters, `enter`, as in Toggl's apps.
- No request is added, at startup or per action.

**Non-Goals:**
- A tags endpoint, or tags unused in the loaded 8 days. Typing such a tag's name adds
  it; Toggl matches the existing tag by name.
- Renaming or deleting tags in the workspace.
- Clients, billable, fuzzy matching.

## Decisions

### 1. The data: tag names, normalized

```go
type TimeEntry struct { …; Tags []string }   // names, NormalizeTags'd; nil for none
type StartRequest struct { …; Tags []string }
type LogRequest struct { …; Tags []string }

func NormalizeTags(tags []string) []string
```

Names, not IDs: the request's `tags` field takes names and creates missing ones, while
`tag_ids` would need a tags endpoint (a request) to turn IDs into names. `NormalizeTags`
trims each name, drops blanks, keeps the first spelling of names equal ignoring case,
and sorts A–Z ignoring case. The client and the mock normalize what they decode and
what they store, and the dialogs normalize every set they build, so two tag lists are
equal exactly when `slices.Equal` says so, and every view lists tags in one order.

- *Alternative:* keep insertion order. Rejected: the edit review would report a
  reordering as a change, and the same entry would read differently in the list and
  in a dialog.

### 2. Requests: one field, no extra request

| Request | `tags` |
|---|---|
| Start (`POST`) | sent when there are tags, left out otherwise |
| Log (`POST`) | sent when there are tags, left out otherwise |
| Update (`PUT`) | always sent: the full list, `[]` for none |

Toggl's API docs (`https://engineering.toggl.com/docs/track/api/time_entries/`, read
2026-12-23) describe `tags` on both `POST` and `PUT` as "Names of tags to add/remove.
If name does not exist as tag, one will be created automatically", and a `tag_action`
of `add` or `delete` "used when updating an existing time entry". lazytoggl never sends
`tag_action`, so a PUT replaces the list. That a PUT without `tag_action` replaces the
list, and that `[]` clears it, is **not confirmed live** (the docs don't say, and the
user's quota is not spent on probing). The UI patches local state from the PUT's
response, so if Toggl kept a removed tag, the list would show it kept rather than
pretend it was removed.

Request cost: **0 at startup, 0 per refresh, 0 extra per action.** Start, log, and
save each stay 1 request (2 with a new project); `#` dropdowns, the checklist, and the
filter read loaded data only.

- *Alternative:* omit `tags` on a PUT when unchanged. Rejected: always sending the full
  list makes the PUT state-shaped (idempotent), the same as `project_id`.

### 3. Known tags come from the loaded entries

The dropdown and the checklist offer the distinct tags of `m.entries`, the same slice
the suggestions read. It is computed in the dialog's constructor, so it can't go stale
while the dialog is open. A tag only used before the 8-day window isn't offered; typing
its name offers `+ Create "#name"`, and Toggl reuses the existing tag of that name.

### 4. One inline dropdown for `@` and `#`

`atSuggest` forwards text keys to the input. Two independent suggesters would each type
the key, so they can't both see every key. `atSuggest` becomes `inlineSuggest`: one
component that tracks a trigger (`@` or `#`) at a word start, owns the list keys while
open, and splices `<trigger>search` out of the description on a pick. It holds either a
`ProjectList` or a `TagList` and reports a pick as

```go
type inlinePick struct {
	kind    inlineKind // inlineProject or inlineTag
	project Option     // inlineProject
	tag     string     // inlineTag
}
```

The dialogs keep one `Open()` check, one popup, and one help line for both.
`listKey` takes a small `pickList` interface (`Move`, `Empty`) so the project picker,
the tag checklist, and the dropdown share it.

- *Alternative:* a generic `inline[L]` type parameterized by its list. Rejected: the
  picks have different types, and the dialogs would still branch on which one is open.

### 5. `TagList` serves the dropdown and the checklist

`TagList` is to tags what `ProjectList` is to projects: the known tags A–Z, a substring
query, `+ Create "#name"` when the trimmed query matches no tag exactly (ignoring case),
selection, scrolling, and a view. It is told the entry's chosen tags. The dropdown hides
them (picking one would change nothing) and says `#name already added` when the query
is exactly one. The checklist lists them with the known tags, marked `[x]`.

### 6. The checklist: `space` toggles, `enter` keeps, `esc` drops

The checklist edits a copy of the tags; `enter` keeps it and `esc` throws it away, as
the project picker's `esc` leaves the project unchanged. `space` toggles, so the
checklist's search can't type a space: tags are matched by substring, so one word
finds them. Toggling `+ Create "#name"` adds the new tag checked, and the row becomes an
ordinary checked tag.

### 7. Where tags render

- **List rows:** inside the description column, after the description and one space,
  muted. The description is never cut for tags: tags fill the leftover width, whole
  tags first, then `+N` for the rest (`theme.Tags`). If not even the first tag fits
  with its count, the first is cut with `…`, keeping the count while that leaves it 3
  columns; below 2 columns no tag shows. No column moves, so the width rules of
  `entries-list` hold unchanged.
- **Edit review:** `tags  <before> -> <after>` on one line, or the after side on a
  line of its own when both don't fit.
- **Timer panel:** the same, in the space the description leaves.
- **Dialogs:** the tags row, the dropdown's and suggestions' rows, the review.

### 8. Filter semantics

A filter word now matches the description, the project's name, or a tag name. A word
starting with `#` matches a tag holding the rest of the word, or the literal word in the
description or project name. So `/#bug` doesn't list "debugging" entries, while
`/#123` still finds "Fix #123". `#` alone lists tagged entries.

### 9. Suggestions carry tags

Suggestions stay one per description and project. Each carries the tags of its most
recent entry, shows them muted after the description, and a pick adds them to the
dialog's tags (a union, so a tag picked with `#` before is kept). Distinct rows per tag
set were rejected: two `Standup` rows that differ only by tags would look the same in
a narrow popup.

### 10. Row order and navigation

Rows are description, project, tags in the start dialog, and description, start,
stop, duration, project, tags in the edit and log dialogs. With three rows the start
dialog's `tab`/`down` and `shift+tab`/`up` move and wrap instead of toggling. The
checklist opens upward from the tags row (the last row), as the project picker does.

## Risks / Trade-offs

- **`#123` at a word start opens the dropdown**, and `enter` would add tag `123`.
  This is Toggl's own behaviour; `esc` closes the dropdown and keeps the text, as with
  `@` today.
- **Replace semantics on PUT are unconfirmed live** (decision 2). The response is the
  source of truth, so a mismatch shows rather than hides.
- **Case.** `Bug` typed where the workspace has `bug` (unused in 8 days) is sent as
  `Bug`; whether Toggl matches it or creates a second tag is not checked.
