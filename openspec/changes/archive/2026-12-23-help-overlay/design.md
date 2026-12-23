# Design

## Context

- `keyMap` (`keys.go`) holds every binding the app matches keys against, and
  implements bubbles' `help.KeyMap`. `View` renders `m.help.View(keys)`, one fixed
  `ShortHelp` list; `?` flips `help.ShowAll` to render `FullHelp` as columns.
- `help.Model` truncates with `…` but appends every remaining item when the `…`
  doesn't fit (`shouldAddItem`), so the line can exceed the width.
- Dialogs are `dialogs.Dialog` values the app opens and closes through `CloseMsg`.
  While one is open, keys go to it, `ctrl+c` still quits, mouse input is dropped, and
  `View` centers it on the screen.

Requirements: `specs/help/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- One list of bindings feeds key matching, the help line, and the popup.
- The help line fits every width, by construction rather than by a truncation pass.

**Non-Goals:**
- Rebindable keys, a searchable keybindings menu, or listing each dialog's keys in the
  popup (every dialog already shows its own help line).

## Decisions

### 1. The help line is a priority list, fitted by dropping whole items

`helpItems()` returns the bindings for the current context, most useful first:

| Context | Items, in priority order |
|---|---|
| Typing a filter | `enter apply`, `esc clear`, `↑/↓ move` |
| Delete pending | `u undo` first, then the panel's items |
| Filter applied | `esc clear filter`, `/ edit filter` first (after `u`) |
| Entries panel | `enter resume` (`enter stop` on the running entry), `space pause`/`resume` when the Timer panel shows something, `c new entry`, `m log`, `e edit`, `d delete`, `o gap`, `/ filter`, `tab timer` |
| Timer panel | `enter stop` (running) or `enter new entry` (idle), `space pause`/`resume`, `e edit`, `d delete` (not when idle), `c new entry`, `m log`, `/ filter`, `tab entries` |

`fitHelp(items, width)` renders `key desc` pairs joined by ` • `, always ending with
`? help`: it adds items in order while the line, with `? help`, still fits, and stops at
the first that doesn't. Items are never cut, so nothing ends mid-word, and nothing
lower in priority shows while something higher is dropped. Below the width of
`? help` itself the line is empty.

Context descriptions (`enter stop` vs `enter resume`) are set on a copy of the
binding with `SetHelp`, as the filter's `/ edit filter` already was, so the keys
still come from the binding.

While typing a filter, `? help` is left off: `?` types a `?` there, and the line must
not advertise a key that doesn't do what it says.

- *Alternative:* keep `help.Model` and fix its overflow with a width check. Rejected:
  its truncation is per item with a trailing `…`, which is what cuts the line mid-list,
  and the fixed `ShortHelp` order can't express contexts.

### 2. The popup is a dialog built from grouped bindings

```go
type HelpSection struct {
	Title string
	Keys  []key.Binding // label from Keys(), description from Help().Desc
	Notes [][2]string   // rows that aren't bindings: the mouse
}
func NewHelp(sections []HelpSection, width, height int) *Help
func (h *Help) Resize(width, height int)
```

`ui.helpSections()` groups the `keyMap` fields: Timer (`space`, `c`, `m`, and
`enter` / `e` / `d` described for the Timer panel), Entries (`enter`, `e`, `d`, `u`,
`o`, `O`, `/`, `esc`), Navigation (`↑/k`, `↓/j`, `g`, `G`, `ctrl+d`, `ctrl+u`, `]`,
`[`, `tab`, then the wheel and click), Global (`r`, `?`, `q`). The key column shows
every key of a binding, from `Keys()` (`g/home`, `ctrl+d/pgdown`, `q/ctrl+c`), so the
popup also names the alternates the help line has no room for.

Being a `Dialog` gives the popup the behaviour it needs for free: keys go to it (so
`q` closes it instead of quitting), `ctrl+c` quits, clicks are ignored, and it is
centered like the others.

A test walks the `keyMap` struct by reflection and fails if any binding is missing
from `helpSections()`, so a new key can't be added without documenting it.

### 3. Layout and scrolling

Sections render as a header and `key  desc` rows, with the key column as wide as the
longest key. When two columns (Timer and Entries left, Navigation and Global right)
fit in the terminal width minus a margin, they sit side by side; otherwise one
column. The body scrolls inside a `theme.Panel` titled `Keys` as tall as the terminal
allows; the last line is muted: `in dialogs: see the dialog's own help line`, then
`j/k scroll · esc close` (just `esc close` when it all fits). A resize reaches the
popup through `Resize`, so it re-lays out without closing.

### API request cost

None: rendering only.

## Risks / Trade-offs

- [The help line shows fewer keys at 80 columns than the old full line tried to] →
  It shows the ones that act here, and `? help` is always there for the rest.
- [Context-specific descriptions are set in code, not in `defaultKeys`] → The keys
  still come from the bindings; only the verb changes with the context.

## Migration Plan

UI only, with no API, data, or config change. Rollback is reverting the commits.
