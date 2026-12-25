# Proposal

## Why

Eight days of entries make a list of 40 to 60 rows, and `j` / `k` is the only way
through it: reaching last Monday means holding `j` and watching. lazygit, vim, and
less all answer that with `g` / `G`, half-page moves, and jumps by section; the list
has days for sections. Many terminal users also reach for the wheel and the mouse
first, and the app ignores both. And the app is a timer that lives in a tab most of
the day, yet the tab says nothing about it: a running timer is invisible until you
switch back.

Holding `j` also exposed a bug: keys that arrive in one read (key repeat, tmux
`send-keys`, a slow SSH link) reached the app as one `"jj"` message that matched no
binding, so fast presses were dropped. That fix landed first, in its own commit
(`6bff2ad`), and this change pins it in the spec.

## What Changes

- **Jumps**: `g` / `G` (and `home` / `end`) go to the first / last entry; `ctrl+d` /
  `ctrl+u` (and `pgdown` / `pgup`) move half a page, scrolling the view with the
  cursor; `]` goes to the next (older) day's first entry, `[` to the start of the
  current day, or of the previous (newer) day when already there. All of them act on
  the listed rows (under a filter, the matches) and never stop on a day header.
- **The view scrolls only when it must**: the list keeps its scroll position while
  the cursor moves inside it, instead of pinning the cursor to the bottom row after
  scrolling down. Moving back up no longer drags the view along.
- **Mouse**: the wheel moves the selection in the list; a left click on an entry
  selects it and focuses Entries; a click on the Timer panel focuses it. Clicks in an
  open dialog, on the filter line, or on the Summary panel do nothing.
- **Window title**: `▶ 00:12 Writing project plan · lazytoggl` while a timer runs
  (elapsed to the minute), `⏸ 00:12 …` while paused, `lazytoggl` when idle. It is sent
  only when its text changes, and the terminal's previous title comes back on quit
  where the terminal supports a title stack.
- **Keys typed in a burst act one at a time** outside text inputs (landed in
  `6bff2ad`).

### Keybindings

| Context | Key | Action |
|---|---|---|
| Outside dialogs and the filter line | `g`, `home` | First listed entry **(new)** |
| Outside dialogs and the filter line | `G`, `end` | Last listed entry **(new)** |
| Outside dialogs and the filter line | `ctrl+d`, `pgdown` | Half a page down, the view scrolling with the cursor **(new)** |
| Outside dialogs and the filter line | `ctrl+u`, `pgup` | Half a page up **(new)** |
| Outside dialogs and the filter line | `]` | First entry of the next (older) day **(new)** |
| Outside dialogs and the filter line | `[` | First entry of the current day; from there, of the previous (newer) day **(new)** |
| Entries list | mouse wheel | Move the selection one row per notch **(new)** |
| Entries list | left click | Select the clicked entry and focus Entries **(new)** |
| Timer panel | left click | Focus the Timer panel **(new)** |

The list keys act on the list from either panel, as `j` / `k` already do.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `entries-list`: keys in a burst, jumping through the list, scrolling, the mouse, and
  the terminal window title.

## Impact

- `internal/ui/panels/entries.go`: jump and page moves, the persisted scroll offset,
  and `RowAt`, the panel's own hit test.
- `internal/ui/app.go`: the new keys, `tea.MouseMsg` handling, the layout numbers
  shared by the view, paging, and the mouse, and the title sent from `Update`.
- `internal/ui/keys.go`: the new bindings and their help.
- `main.go`: `tea.WithMouseCellMotion()` and the title push/pop.
- Tests: `internal/ui/nav_test.go` (driver flows: keys, mouse, title),
  `internal/ui/panels/entries_test.go` (moves, scrolling, hit testing).
- Docs: `docs/REQUIREMENTS.md` (keymap, mouse, title), `README.md` (keys),
  `docs/PLAN.md` (decisions row).
- API: none. 0 requests at startup, per key or click, and per refresh.
