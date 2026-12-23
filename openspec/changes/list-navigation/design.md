# Design

## Context

- The cursor is an index into `m.rows()`, the listed rows (`filter-entries`). Headers
  are rows too; `Entries.Move` skips them.
- `Entries.View` keeps the cursor in view by adjusting `offset`, but `Model.View` has
  a value receiver, so the adjusted offset lives on a copy and is thrown away each
  frame. Every frame starts from 0 and scrolls just far enough: after scrolling down,
  the cursor sits on the bottom row and drags the view back up with it.
- The view stacks the Timer panel (3 rows), the Entries panel (with the Summary
  panel beside it on wide terminals), the status line, and the help line. The
  Entries panel's height is derived inside `View`.
- Bubble Tea v1 delivers printable keys read together as one `KeyRunes` msg.

Requirements: `specs/entries-list/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- One source of truth for where rows are on screen: what the view draws, what paging
  counts, and what a click hits come from the same numbers.
- The jumps behave like their vim and lazygit namesakes.

**Non-Goals:**
- Dragging, double-click to resume, right-click menus, clicks inside dialogs.
- Scrolling the view without moving the selection.
- A configurable title format.

## Decisions

### 1. Bursts are pressed one rune at a time, outside text inputs

In `Update`, a `KeyRunes` msg with several runes, not a paste, with no dialog and no
filter line open, is replayed through `Update` one rune at a time, batching the
commands. Replaying through `Update` rather than `handleKey` means a rune that opens a
dialog or the filter hands the rest of the burst to it, as separate key presses
would. Dialogs and the filter line keep receiving the msg whole: they are text inputs,
where a burst is text. A paste outside an input stays ignored, as before. (Landed in
`6bff2ad`.)

### 2. The panel keeps its scroll offset, synced after every update

```go
type Entries struct {
	Cursor int
	offset int // first visible row; kept across frames
}
func ListRows(height int, filterOpen bool) int        // rows that fit
func (m *Entries) Scroll(n, visible int)                // keep Cursor in view
func (m *Entries) RowAt(y, visible int) (int, bool)     // panel line → row index
```

`Model.Update` becomes a thin wrapper around the old body: after each msg it calls
`m.entriesPanel.Scroll(len(rows), visible)` on the real model, so the offset that
`View` draws with is the one stored. `View` still calls `Scroll` (a no-op then).
`Scroll` only moves the view when the cursor leaves it, which fixes the dragging.

`RowAt` maps a line of the panel (0 is the top border) to a row index from the stored
offset, so a click after scrolling hits the row drawn there.

- *Alternative:* compute the offset in `app.go` for the mouse. Rejected: two copies of
  the scroll rule drift apart, and the first click after a resize would miss.
- *Alternative:* make `Model.View` a pointer receiver. Rejected: Bubble Tea calls
  `View` on the value it holds, and mutating state in a render is how this bug started.

### 3. One set of layout numbers

`timerH` becomes a package constant and `m.entriesHeight()` computes the Entries
panel's height from the bottom lines, used by `View`, paging, the sync in decision 2,
and the mouse handler. The panel's top is row `timerH`; a click at screen row `y` is
panel line `y - timerH`.

### 4. Jumps

- `g` / `G`: the first / last selectable row.
- Half a page is `max(1, visible/2)` rows. The cursor and the offset move together,
  so the cursor keeps its place on screen, as in vim; `Scroll` then clamps both. The
  cursor snaps to the nearest entry in the direction of travel, else back.
- `]`: the first entry after the next header below the cursor. `[`: the first entry
  of the cursor's day; if the cursor is already on it, the first entry of the day
  above. This is vim's `[[` / `]]`: `[` from the middle of a day goes to its top, the
  usual "where did this day start" move, and the list reads newest-first, so up is
  newer and `[` points up. At the ends they stay put.
- They act from either panel, like `j` / `k`, and on the listed rows.

### 5. Mouse

`tea.WithMouseCellMotion()` turns reporting on. In `Update`:

- With a dialog open, or while quitting, mouse msgs are dropped (they no longer reach
  the dialog, which ignored them anyway).
- Wheel up / down: `Move(rows, ∓1)`, one row per event, the same step as `k` / `j`.
- Left press on the Timer panel: focus it (not while the filter line is open, which
  keeps focus on the list). On an Entries row: select it if it is an entry and focus
  Entries; on a header or the border, just focus Entries. On the filter line, the
  Summary panel, or the bottom lines: nothing.
- While the filter line is open, wheel and row clicks move the selection, as `up` /
  `down` do there.

Trade-off: with mouse reporting on, selecting text in the terminal needs `shift`
(most terminals) or `option` (macOS), as in lazygit.

### 6. Window title, sent only on change

`windowTitle(running, paused, now)` builds the text: `▶ HH:MM <desc> · lazytoggl`,
`⏸ HH:MM <desc> · lazytoggl` with the frozen elapsed time, or `lazytoggl`; an empty
description shows `(no description)`. `HH:MM` is the elapsed time cut to the minute
(the panel clock's first five characters), so it changes once a minute. The `Update`
wrapper compares it to `m.title`, the last one sent, and batches
`tea.SetWindowTitle` only when it differs: the first msg sends `lazytoggl`, a tick
inside the same minute sends nothing.

Bubble Tea doesn't restore the title on exit. `main.go` pushes the terminal's title
(`CSI 22;0 t`) before the program starts and pops it (`CSI 23;0 t`) after. xterm,
VTE, kitty, WezTerm, iTerm2, and others keep a title stack; terminals without one
ignore both, leaving `lazytoggl`.

### API request cost

| | Requests |
|---|---|
| Startup | unchanged |
| Any jump, wheel, click, title update | 0 |
| Refresh | unchanged |

## Risks / Trade-offs

- [Mouse reporting takes over plain click-drag text selection] → `shift`-drag still
  selects in common terminals; noted in the docs.
- [The title updates once a minute, so a tab can lag by up to 59 seconds] → Sending it
  every second would write an escape sequence per tick for a digit nobody sees.
- [A burst replayed key by key after `q`] → `q` returns `tea.Quit`; the remaining keys
  run on a model that is quitting anyway.

## Migration Plan

UI only, with no API, data, or config change. Rollback is reverting the commits.
