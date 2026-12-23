# Design

## Context

- The start dialog (`dialogs.Start`) and the log dialog (`dialogs.Edit` in log mode)
  each have a description `textinput` whose keys go through `atSuggest`, the inline `@`
  project dropdown. While the `@` dropdown is open it owns `enter`, `tab`, `esc`, and the
  selection keys.
- The app keeps the loaded entries in `m.entries`, newest first: today plus the past
  week (the `RecentEntries` window), and whatever was started, logged, or edited since.
  Entries waiting to be deleted are already removed from it.
- Projects are passed to the dialogs as `[]toggl.Project`, archived ones included.

Requirements: `specs/description-suggestions/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- Restarting a recurring entry takes a few letters, `down`, `enter`, `enter`.
- A user who never looks at the dropdown sees no change: `enter` and `tab` do what they
  did.
- No request.

**Non-Goals:**
- Fetching older history for suggestions. The loaded week is what's offered.
- Suggestions in the edit dialog.
- Tags, clients, or fuzzy matching.

## Decisions

### 1. The data: a list of (description, project) pairs, built when the dialog opens

```go
type suggestion struct {
	Description string
	ProjectID   int64
}
```

`buildSuggestions(entries, projects)` makes one pass over the entries newest first and
keeps the first of each distinct pair, so the list is unique and most recent first.
Blank descriptions are skipped. A pair whose project is archived is skipped too: the
project lists never offer an archived project, and starting on one would fail.

It is built once, in the dialog's constructor, from the `m.entries` the app passes.
The list doesn't change while the dialog is open, so there is nothing to keep in sync.

- *Alternative:* the app builds the list and passes `[]suggestion`. Rejected: five call
  sites would each need the same call, and the app has no other use for it.

### 2. Matching: the description only, prefix first

The query is the typed text with surrounding spaces trimmed. A pair matches when its
description contains the query, ignoring case. Pairs whose description starts with the
query come first, then the rest; each group keeps recency order. At most 5 rows show.
The pair identical to the dialog's current text and project is left out, since picking
it would change nothing.

- *Alternative:* also match the project name, as Toggl's web app does. Rejected: the
  typed text is what `enter` submits, so a row whose description doesn't contain it
  would replace the text with something unrelated. `@` already searches projects.

### 3. A component beside `atSuggest`, with nothing selected as its own state

`descSuggest` holds the built list, the shown matches, and `sel`, where `-1` means
nothing is selected. It is open exactly when it shows matches, so there is no separate
`open` flag to keep in step:

- `filter(text, projectID)` recomputes the matches and resets `sel` to `-1`. No match
  closes it.
- `close()` empties the matches.
- `key(k)` handles `down`/`ctrl+n`, `up`/`ctrl+p`, `esc`, and `enter`/`tab` while a row
  is selected, and reports whether it took the key. With nothing selected, `enter` and
  `tab` are not its keys, so the dialog handles them as before.

The dialogs call `filter` after a description key that changed the text, as long as the
`@` dropdown didn't open or pick on that key. An `@` that opens the project dropdown
closes the suggestions, so the two never show together. Moving focus off the
description closes them as well.

Since `filter` runs only when typing changes the text, a resumed entry's pre-filled
description shows nothing until the user edits it. A pick or an `@` pick sets the text
without reopening the dropdown.

- *Alternative:* booleans on `Start` and `Edit` (`suggestOpen`, `suggestSel`).
  Rejected: both dialogs would repeat them and the precedence checks.

### 4. Drawing

The dropdown is a bordered popup titled `suggestions`, drawn by the same
`overlayInBox` that places the `@` dropdown under the description. It is wider than the
project popup (the dialog's content width), because each row holds a description and a
project name: the description on the left, truncated first, and the project name on
the right in its colour. The selected row has the `>` marker and the accent colour,
like the project lists.

While it shows, the help line reads `↓ suggestions · enter start · esc close` (`enter
log` in the log dialog); with a row selected, `↑/↓ choose · enter pick · esc close`.

## Request cost

- At startup: none added.
- Per action: none. Opening a dialog, filtering, and picking are local.
- Per refresh: none added.

## Risks / Trade-offs

- **[Only the loaded week is offered]** → An entry not touched in eight days is not
  suggested. Fetching more history would spend the request budget.
- **[`down` changes meaning while the dropdown shows]** → `tab` still moves rows in
  every state, and `esc` closes the dropdown so `down` moves rows again.
