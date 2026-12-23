# Proposal

## Why

"How long did I spend on ACME this week?" and "when did I last do the standup?" mean
scrolling eight days of entries and adding numbers in your head. lazygit answers the
same kind of question with `/`: type a few letters and the panel narrows to what
matches. Everything needed is already in the loaded entries, so filtering costs no
request under the 30-requests/hour budget.

## What Changes

- **`/` opens a filter line at the bottom of the Entries panel** (`/ stand▏`) and moves
  focus to the list, from either panel. Typing filters live: an entry is listed when
  every word typed appears, ignoring case, in its description or its project's name.
- **Day headers show only days with matches, and their totals count only the matches**,
  so `/acme` reads as "time on ACME per day".
- **The Summary panel follows the filter** and says so in its title, `Summary ·
  filtered`: its per-project rows and week total count only matching entries, which
  turns `/acme` into "ACME this week".
- **`enter` keeps the filter and returns keys to the list.** Moving, `enter`, `e`, `d`,
  `o`, and `O` act on the listed rows. The title shows the filter and the match count,
  `Entries · /stand (3)`. `/` again edits it.
- **`esc` while typing clears the filter and closes the line. In the list, `esc` clears
  an applied filter** once no error popup is showing: the first `esc` closes the popup,
  the topmost thing on screen, as it does today; the next clears the filter.
- **No matches shows `no entries match "xyz"`** instead of an empty box. The cursor
  stays on a listed entry: on the one it was on if that still matches, otherwise the
  first match; clearing the filter keeps the selected entry selected.
- **Entries that don't match stay hidden, even ones just started, logged, or saved**,
  and the status line says so (`entry logged · hidden by the filter`). `o` / `O` still
  measure gaps against every entry, listed or not, so a logged gap never overlaps a
  hidden entry.
- **While typing, keys go to the filter**: `q`, `c`, `space`, and the rest type
  letters. `ctrl+c` still quits; `up` / `down` move the list selection. The help line
  shows the filter's keys while it is open.

### Keybindings

| Context | Key | Action |
|---|---|---|
| Anywhere outside dialogs | `/` | Open the filter line (with the current filter, to edit it) and focus the list **(new)** |
| Filter line | letters, `backspace`, … | Edit the filter; the list follows live **(new)** |
| Filter line | `enter` | Keep the filter, return keys to the list (an empty filter just closes) **(new)** |
| Filter line | `esc` | Clear the filter and close the line **(new)** |
| Filter line | `up` / `down` | Move the list selection **(new)** |
| Filter line | `ctrl+c` | Quit, as everywhere **(unchanged)** |
| Entries list, filter applied | `esc` | Clear the filter, keeping the selected entry selected; an error popup showing closes first **(changed: only dismissed the popup)** |

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `entries-list`: filtering the list with `/`, the filtered day headers, the title,
  the empty state, and the cursor under a filter.
- `summary`: the panel counts only matching entries while a filter is applied, and
  says so in its title.

## Impact

- `internal/ui/filter.go` (new): the pure `filterEntries`, the filter line's keys, and
  `rows()`, the one place every handler gets the listed rows from.
- `internal/ui/app.go`: `/`, the filter state on `Model`, every `BuildRows(m.entries…)`
  call replaced by `m.rows()`, `esc`'s order, the hidden-by-filter status.
- `internal/ui/keys.go`: the `/` binding and the filter line's help keys.
- `internal/ui/panels/entries.go`: the title, the input line, the no-match line.
- `internal/ui/panels/summary.go`: the `filtered` title and empty text.
- Tests: `internal/ui/filter_test.go` (driver flows), `panels/entries_test.go` and
  `panels/summary_test.go` (title, input line, empty state).
- Docs: `docs/REQUIREMENTS.md` (feature, keymap), `README.md` (keys), `docs/PLAN.md`
  (decisions row).
- API: none. Filtering, its totals, and its summary are computed from loaded entries:
  0 requests at startup, per keystroke, and per refresh.
