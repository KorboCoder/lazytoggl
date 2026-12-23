# Proposal

## Why

The help line lists the same nine keys whatever you are doing, and it no longer fits:
at 100 columns it ends in `…` before `? help`, and below about 110 it is cut. Worse,
bubbles' `help.Model` adds every remaining key when its `…` doesn't fit, so at some
widths (40–42, 60–62, 69–71, 80–82, 89–91; 105–107 with a filter) the line is wider
than the terminal. And `?` only toggled a longer version of the same line, which
can't hold the keys tonight's changes added (`g`, `G`, `ctrl+d`, `[`, `]`, the mouse)
and never mentioned `o`, `u`, or the dialogs.

lazygit solves both with a short, context-aware options bar and a `?` popup that
lists every binding by panel.

## What Changes

- **The help line follows the context and always fits.** It shows the keys that act
  in the current context, most useful first, and ends with `? help`: on the Entries
  panel the list's actions (`enter resume`, or `enter stop` on the running entry),
  on the Timer panel the timer's (`enter stop` or `enter new entry`, `space pause` or
  `space resume`), with a filter applied `esc clear filter` first, with a delete
  pending `u undo` first, and while typing a filter the filter's keys. Items that don't
  fit are dropped whole, from the lowest priority, so the line never wraps, never
  exceeds the terminal, and never ends mid-word.
- **`?` opens a help popup** centered like the other dialogs, listing every key in
  four groups: Timer, Entries, Navigation (with the mouse), and Global, with a pointer
  that dialogs show their own keys. It lays out in two columns when the terminal is
  wide enough and scrolls with `j` / `k` when it is too short. `esc`, `?`, and `q`
  close it; `q` does not quit while it is open, and `ctrl+c` still does.
- **The popup is generated from the key bindings**, the same ones the app matches
  keys against, so it can't drift from what the keys do. A test fails if a binding is
  missing from it.

### Keybindings

| Context | Key | Action |
|---|---|---|
| Outside dialogs and the filter line | `?` | Open the help popup **(changed: toggled the full help line)** |
| Help popup | `esc`, `?`, `q` | Close it **(new)** |
| Help popup | `j` / `k`, `down` / `up` | Scroll, when it is taller than the terminal **(new)** |
| Help popup | `g` / `G` | Scroll to the top / bottom **(new)** |
| Help popup | `ctrl+c` | Quit, as everywhere **(unchanged)** |

## Capabilities

### New Capabilities

- `help`: the context-aware help line and the help popup.

### Modified Capabilities

None. The keymap in `docs/REQUIREMENTS.md` changes for `?`.

## Impact

- `internal/ui/keys.go`: the help line's items per context, the popup's groups, and a
  fit-to-width renderer; `ShortHelp` / `FullHelp` and the `bubbles/help` dependency go.
- `internal/ui/dialogs/help.go` (new): the popup, a `Dialog`.
- `internal/ui/app.go`: `?` opens the popup; resizes reach it; the help line comes
  from the new renderer.
- `internal/ui/filter.go`: the filter's help keys become plain bindings.
- Tests: `internal/ui/help_test.go` (help line per context, a width sweep, the popup's
  keys and its coverage of every binding), `internal/ui/dialogs/help_test.go` (layout,
  scrolling, closing).
- Docs: `docs/REQUIREMENTS.md` (keymap, UI sketch), `README.md` (keys),
  `docs/PLAN.md` (decisions row).
- API: none. 0 requests.
