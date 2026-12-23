# Proposal

## Why

Most time entries repeat: "Standup" on Internal, "Code review" on ACME. Starting one
again means typing the description in full and then picking the project, every time.
`enter` on a past entry resumes it, but only when that entry is the one selected in the
list. Toggl's apps suggest past entries as you type a description, and picking one fills
in both the description and the project. lazytoggl already holds the recent entries in
memory, so it can offer the same thing without any request.

## What Changes

- **The start dialog (`c`, `enter` resume) and the log dialog (`m`, `o`, `O`) suggest
  past entries while you type the description.** Once the typed text matches the
  description of a loaded entry, a dropdown opens under the description. Each row shows
  the description and its project's name in the project's colour.
- **Nothing is selected at first, so typing and `enter` work exactly as before.**
  `enter` starts or logs the typed text and `tab` moves to the next row. `down` (or
  `ctrl+n`) moves into the list, and `up` (or `ctrl+p`) moves back, past the top to
  "nothing selected".
- **With a row selected, `enter` or `tab` picks it.** The pick sets the description and
  the project, closes the dropdown, and keeps focus on the description, so the next
  `enter` starts or logs.
- **`esc` closes the dropdown and keeps the text.** A second `esc` cancels as today.
  Typing again refilters and reopens it.
- **The `@` project dropdown wins.** Typing `@` closes the suggestions, and they never
  show at the same time.
- **The edit dialog (`e`) gets no suggestions.** It edits one entry; turning its
  description into another entry's is not what editing is for.
- No request is added. Suggestions come from the entries already loaded.

### Keybindings

| Context | Key | Action |
|---|---|---|
| Start and log dialogs, description, suggestions showing | `down` / `ctrl+n` | Move into the suggestions, then down them **(changed: in the start dialog `down` used to move to the project row; in the log dialog, to the start row)** |
| Start and log dialogs, description, suggestions showing | `up` / `ctrl+p` | Move up the suggestions; from the first, back to nothing selected **(changed: `up` used to move to the previous row)** |
| Start and log dialogs, description, a suggestion selected | `enter` / `tab` | Pick it: set the description and the project, close the dropdown, stay on the description (new) |
| Start and log dialogs, description, nothing selected | `enter` | Start or log the typed text (unchanged) |
| Start and log dialogs, description, nothing selected | `tab` / `shift+tab` | Move to the next / previous row, closing the dropdown (unchanged) |
| Start and log dialogs, description, suggestions showing | `esc` | Close the dropdown, keeping the text; a second `esc` cancels **(changed: `esc` used to cancel at once)** |

With no suggestions showing, `down` and `up` move between rows as before.

## Capabilities

### New Capabilities

- `description-suggestions`: past entries offered as you type a description in the start
  and log dialogs: what is offered, in what order, how it is shown, and its keys.

### Modified Capabilities

- `project-picking`: "Project row in the start dialog" now says `down`/`up` go to the
  suggestions while they show, and that `enter` starts only while no suggestion is
  selected.
- `entry-logging`: "Logging with enter" and "Cancelling" now account for the
  suggestions: `enter` logs only while no suggestion is selected, and `esc` first closes
  the suggestions.

## Impact

- `internal/ui/dialogs/suggest.go` (new): the suggestion list, its filtering, keys, and
  view.
- `internal/ui/dialogs/start.go`, `edit.go`: route description keys through the
  dropdown, and draw it. `NewStart`, `NewLog`, and `NewLogAt` take the loaded entries.
- `internal/ui/app.go`: pass `m.entries` to those constructors. Nothing else.
- Tests: `internal/ui/dialogs/suggest_test.go` (new) and
  `internal/ui/suggest_test.go` (new) for the flows through the app.
- Docs: `docs/REQUIREMENTS.md` (features, Start and Log-entry dialog keymaps) and
  `docs/PLAN.md` (decisions log).
- API: none. No request is added or removed.
