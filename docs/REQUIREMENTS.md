# lazytoggl — Requirements

## P0 — MVP features

1. **Onboarding.** On first run (no token in the keychain), prompt for the Toggl API
   token, validate it with `GET /me`, store it in the OS keychain, and cache the default
   `workspace_id` in the config file. The token never touches disk in plaintext.
2. **Start a time entry** with a description and, optionally, a project.
3. **Stop the active entry.**
4. **Log a past entry** (`m`) — like Toggl's manual mode: a form for a finished
   entry that opens on the 30 minutes ending now, with the edit form's fields, rules,
   and project picker. `enter` on the description logs it (1 request); it never stops
   a running timer.
5. **Active-timer panel** showing the running entry's description, project, start
   time (`since 11:48`), today's tracked total (`· today 1h 29m`, the unfiltered
   `Today` header's number, ticking with the timer), and a live-ticking elapsed time
   (computed locally from the entry's start timestamp — no API calls to tick). On a
   narrow terminal `since` drops first, then the total, so the total stays visible
   where the Summary panel doesn't fit.
6. **Recent entries list** — today plus the past several days, grouped by day. Each row
   shows the description, project, clock range in 24-hour local time (`09:12–10:14`;
   `11:48–now` while running; `23:30–00:45+1` when it stops on a later day), and
   duration, with the entry's tags muted after the description (`Standup #meeting`;
   tags that don't fit drop whole behind a `+N`). Day headers show `Today` /
   `Yesterday` with the date beside them (`Today · Wed, Dec 23`), older days by date,
   and the day total right-aligned under the durations. On narrow terminals the range
   drops first, then the project, so the description keeps at least 22 columns.
   Untracked time of 5 minutes or more between two entries of one day shows as a muted
   gap row (`┄ 1h 35m untracked` with its range under the ranges), the same gap `o`
   opens on the entry above it; `enter` on it logs into it. Gap rows hide under a
   filter, and day totals count entries only. A deleted entry's slot stays taken
   until Toggl confirms the delete, so it never shows as a gap while `u` can undo it.
7. **Resume** — select a past entry and start a new entry pre-filled with its
   description/project/tags. Typing a description in the start or log dialog also
   suggests past entries, as in the Toggl app: distinct description + project pairs
   from the loaded entries, most recent first. Picking one fills in both and adds the
   entry's tags, at no request. A project that isn't loaded (deleted on the web) is left out of its
   suggestion, which then fills in the description alone.
8. **Projects** — pick, clear, or create an entry's project in the start, edit, and log
   dialogs, from a project row's picker or by typing `@` in the description (as in
   the Toggl app). The list is "No project" (when there is one to remove), then
   active projects A–Z; typing filters by substring and offers `+ Create "<name>"`
   when no name matches exactly. A new project is created only when the entry is
   saved (1 extra request).
9. **Edit** an entry's description, project, start/stop date and time, and duration (times are
   edited as `HH:MM`, with the date beside them in the same field), reviewing a
   before → after summary before saving; **delete** at once with a 5-second undo
   (`u`): the API call waits out the grace period, so an undo costs no request.
10. **Manual refresh only** (`r`). No background polling. Every mutation updates local
   state from the API response, so normal usage costs 1 request per action plus 1 fetch
   at startup. This is a hard requirement from the Free-plan rate limit
   (see [ARCHITECTURE.md](ARCHITECTURE.md#rate-limits)).
11. **Summary panel** — on terminals of 105 columns or more, a 36-column panel beside
   the entries list shows where the time went for the day of the selected entry
   (today when the list is empty): time per project, largest first, with bars in the
   project colors, then that day's week (Mon–Sun) day by day, with the selected day
   marked `▸` and today labelled. Days before the 8-day list window show a muted `·`
   and a footnote says the week total is partial; days after today are blank. It is
   computed from the loaded entries (zero requests), ticks with the running entry, and
   never takes focus. The threshold keeps every list column beside it; narrower
   terminals don't show it.
12. **Filter** (`/`) — lazygit-style: a filter line at the bottom of the Entries panel
   narrows the list as you type to entries whose description, project name, or a tag
   holds every word (ignoring case); a word starting with `#` matches tags only, so
   `/#meeting` totals the week's meetings. Day headers show only days with matches, with the
   matches' totals, and the Summary panel counts only the matches (`Summary ·
   filtered`), so `/acme` answers "how long on ACME this week". `enter` keeps it
   (title `Entries · /acme (5)`) and the list keys act on what's listed; `esc` clears
   it. Zero requests. An entry started, logged, or saved that doesn't match stays
   hidden, and the status says `· hidden by the filter`; `o` / `O` still measure gaps
   against every entry.
13. **Tags** — shown after the description in the list and the Timer panel, and
   picked in the start, log, and edit dialogs by typing `#` in the description (as in
   the Toggl app) or from a tags row's checklist. The dropdown lists the tags of the
   loaded entries A–Z, filtered by substring, with `+ Create "#name"` for a new one;
   picking adds the tag and removes `#search` from the description. The checklist
   (`enter` on the tags row) toggles tags with `space`, which is how one is removed.
   Resume, `space` on a paused entry, and suggestions carry tags; the edit review
   shows them. No request is added: tags ride in the entry's own request, and Toggl
   creates a new tag from its name.

## Non-functional requirements

- Perceived startup under ~100 ms: render immediately from cached/empty state, load
  entries async.
- Graceful offline/error behavior: failures surface in the status bar; the UI never
  crashes or blocks on the network.
- Strict API request budget (Free plan: 30 requests/hour). Rate-limit responses
  (HTTP 402) show a "rate limited — try again later" message with no automatic retries;
  the notice says when the quota resets when it's known.
- The status bar shows the budget left, right-aligned, from Toggl's quota headers (no
  extra request): `27 req left` muted; at 10 or fewer `4 req left · resets 41m` in
  amber, at 3 or fewer red. Nothing before the first response; once the shown reading
  resets, the next-tightest bucket still counting down (`/me` or `/workspaces`), or
  nothing. On a narrow terminal it is dropped before the status or the undo hint
  is shortened.
- Adaptive styling for light and dark terminals.
- The terminal window title shows the timer: `▶ 00:12 Writing project plan ·
  lazytoggl` while running (elapsed to the minute, `123:45` past 99 hours), `⏸ 00:12 …`
  while paused, `lazytoggl` when idle. Control characters in the description are
  dropped, so a description can't inject escape sequences. It is sent only when its text changes, and the terminal's own
  title comes back on quit where the terminal keeps a title stack.

## Keymap

Refined after the Phase 1 prototype review (2026-07-15): `c` creates, `space`
toggles, `enter` acts on the selection.

| Key | Context | Action |
|---|---|---|
| `c` | anywhere | Create: open an empty start dialog |
| `m` | anywhere | Log a finished entry (Toggl's manual mode): open the log-entry dialog on the last 30 minutes |
| `o` / `O` | entries list | Log into the gap below (earlier) / above (later) the selected entry, like vim's open-line: the log-entry dialog opens on the exact gap between it and its neighbour that day. No gap → a status line instead. On a gap row, both open on that gap |
| `space` | anywhere | Pause/resume: toggles whatever the Timer panel already shows. Running → stops it via the API but keeps it **pinned** to the panel (⏸, frozen clock) instead of clearing to idle. Paused → continues it (Toggl has no true pause — resume starts a new entry copying the paused one, like the desktop app's "continue" button). Idle (nothing running or paused) → **no-op**; it never reaches into history to resume something on its own. A repeat is ignored until Toggl answers the first |
| `enter` | on a past entry | Open start dialog **pre-filled** from that entry (resume); `enter` again to go |
| `enter` | on the running entry | Stop it (clears the Timer panel to idle — unlike `space`). Like `space`, a repeat is ignored until Toggl answers |
| `enter` | on a gap row | Open the log-entry dialog on exactly that gap; logging it removes the row |
| `enter` | Timer panel | Stop the running timer; open the create dialog when idle |
| `e` / `d` | entries list | Edit / delete the selected entry (delete is immediate, undoable for 5 seconds). On a gap row: nothing, and the status says `untracked gap · enter logs it` |
| `u` | anywhere | Undo the pending delete: the entry comes back as it was (running or paused too), and nothing is sent. The status line shows `deleted "<desc>" · u undo (Ns)` while it can be undone; after 5 seconds the `DELETE` is sent (1 request). One pending delete at a time: deleting another sends the first at once. A refresh keeps it hidden; a failed delete brings it back with the error |
| `e` / `d` | Timer panel | Edit / delete whatever the panel is showing — the **running** entry, or the **paused** one if nothing is running — regardless of list selection |
| `j` / `k`, arrows | list | Navigate, stopping on gap rows |
| `g` / `G`, `home` / `end` | list | First / last entry |
| `ctrl+d` / `ctrl+u`, `pgdown` / `pgup` | list | Half a page down / up, onto an entry or gap row; the view scrolls with the cursor, which keeps its place on screen |
| `]` / `[` | list | Next (older) day's first entry / the current day's first entry, then the previous (newer) day's: vim's `]]` / `[[`, with up meaning newer in the newest-first list |
| `/` | anywhere | Filter the list: opens the filter line (on the current filter, to edit it) and focuses the list; see [Filter](#filter) |
| `esc` | entries list, filter applied | Clear the filter, keeping the selected entry selected (an error popup showing closes first) |
| `tab` | anywhere | Cycle panel focus |
| `r` | anywhere | Refresh from API; ignored while a refresh is under way. Changes made meanwhile stay applied |
| `?` | outside dialogs and the filter line | Open the help popup: every key, grouped; see [Help](#help) |
| `q` / `ctrl+c` | anywhere | Quit (`esc` closes dialogs). Changes still waiting or in flight, a pending delete included, are sent first and the app quits once they're answered (other keys wait; a change that didn't go through is printed after exit); `q` again quits at once |

The list keys (`j` / `k` through `[` / `]`) move the list selection from either panel,
act on the listed rows under a filter, and never stop on a day header; `g` / `G` and
`[` / `]` land on entries. When entries come and go under the cursor (a refresh, a
delete landing, a new timer), the selection stays on its entry; a deleted entry's
selection moves to the next entry below it (above it at the end of the list), never
onto a gap row. Keys that arrive
in one burst (key repeat, `tmux send-keys`, a slow SSH link) act one at a time outside
dialogs and the filter line when they are one key repeated or only `j` `k` `g` `G` `[`
`]`; any other burst could be pasted text (a terminal without bracketed paste), so it
does nothing. Inside dialogs and the filter line a burst is typed as text.

### Help

The bottom line lists the keys that act right now, most useful first, and ends with
`? help`: the list's actions on the Entries panel (`enter resume`, or `enter stop` on
the running entry, `enter log gap` on a gap row), the timer's on the Timer panel (`enter stop` or `enter new entry`;
`space`, `e`, `d` only when it shows an entry), with `esc clear filter` first under a
filter and `u undo` first while a delete can be undone. While typing a filter it shows
the filter's keys and no `? help`, since `?` types there. Keys that don't fit are
dropped whole, lowest priority first: the line never wraps, overflows, or ends
mid-word.

`?` opens a `Keys` popup listing every binding in groups (Timer, Entries, Navigation
with the mouse, Global), each with all its keys (`g/home`), and a note that dialogs
show their own keys. It is built from the same bindings the app matches, lays out in
two columns when the terminal is wide enough, and scrolls when it is too short.

| Key | Context | Action |
|---|---|---|
| `esc`, `?`, `q` | help popup | Close it (`q` doesn't quit here) |
| `j` / `k`, `down` / `up` | help popup | Scroll, when taller than the terminal |
| `g` / `G` | help popup | Scroll to the top / bottom |
| `ctrl+c` | help popup | Quit, as anywhere |

### Mouse

| Input | Where | Action |
|---|---|---|
| wheel | anywhere outside dialogs | Move the list selection one row per step, gap rows included |
| left click | an entry or gap row | Select it and focus Entries |
| left click | a day header or the Entries border | Focus Entries |
| left click | Timer panel | Focus it (not while the filter line is open) |

Clicks in a dialog, on the filter line, on the Summary panel, or on the bottom lines do
nothing. With mouse reporting on, selecting text in the terminal takes `shift`-drag
(`option`-drag on macOS), as in lazygit.

### Filter

While the filter line is open, keys edit it and no other key acts (`q`, `c`,
`space`, `j`, … type letters). The help line shows its keys.

| Key | Context | Action |
|---|---|---|
| letters, `backspace`, … | filter line | Edit the filter (a word matches the description, project, or a tag; `#word` matches tags only); the list, its day totals, and the Summary panel follow live. The cursor stays on its entry while it matches, else moves to the first match. No match → `no entries match "xyz"` |
| `enter` | filter line | Keep the filter and give the keys back to the list (an empty filter just closes) |
| `esc` | filter line | Clear the filter and close the line (an error popup showing closes first) |
| `up` / `down` | filter line | Move the list selection |
| `ctrl+c` | filter line | Quit, as anywhere |

### Start dialog

| Key | Context | Action |
|---|---|---|
| `tab` / `shift+tab`, `down` / `up` | form | Move to the next / previous row of description, project, and tags, wrapping (while suggestions show, `down`, and `up` with one selected, move in them instead) |
| `enter` | description | Start the timer (while no `@` or `#` dropdown is open and no suggestion is selected) |
| `enter` | project row | Open the project picker; a pick returns focus to the description, so `enter` again starts |
| `enter` | tags row | Open the tag checklist; `enter` there returns focus to the description |
| `esc` | form | Cancel (while suggestions show, the first `esc` only closes them) |

### Log-entry dialog

The edit form for a new, finished entry: the same rows, fields, keys, and project
picker as the edit dialog, with these differences. `m` opens it on the last 30
minutes; `o` / `O` open it on the gap below / above the selected entry: from the latest
end before it (or 30 minutes before, at the start of a day) to its start, or from its
end to the next entry's start (the running timer's start, now for today's newest
entry, or 30 minutes after on a past day). Gaps are within the entry's day, keep exact
seconds, and never overlap another entry, a delete still undoable or in flight
included; `O` on the running entry has nothing after it.

| Key | Context | Action |
|---|---|---|
| `down` / `up` | description, suggestions showing | Move in the suggestions instead of between rows (`up` only with one selected) |
| `enter` | description | Log the entry (while no `@` or `#` dropdown is open and no suggestion is selected); 1 request, 2 with a `(new)` project |
| `enter` | project row | Open the project picker; unlike the edit dialog, a pick returns focus to the description, so `enter` again logs |
| `enter` | tags row | Open the tag checklist; unlike the edit dialog, `enter` there returns focus to the description |
| `esc` | form | Cancel: closes at once if nothing changed from the defaults, otherwise asks `Discard this entry?` (while suggestions show, the first `esc` only closes them) |
| `d` | discard prompt | Discard and close (not `y`: in the edit review `y` saves) |
| `esc` | discard prompt | Back to the form |

### Suggestions (start and log dialogs)

Typing in the description lists up to 5 past entries whose description contains the
text (ignoring case), those starting with it first, each with its tags (muted) and its
project in the project's colour. A resumed description shows none until it is edited; the edit dialog
has none.

| Key | Context | Action |
|---|---|---|
| letters, `backspace` | description | Edit the text and refilter; nothing is selected, so `enter`, `tab`, and `up` act as usual |
| `down` / `up`, `ctrl+n` / `ctrl+p` | suggestions | Move the selection; `up` from the first row selects nothing again |
| `enter`, `tab` | suggestions, a row selected | Pick: set the description and project, add its tags, and close the list; focus stays on the description, so the next `enter` starts or logs |
| `esc` | suggestions | Close them, keeping the text |
| `@`, `#` | description | Opens the project or tag dropdown, which closes the suggestions |

### Projects (start, edit, and log dialogs)

| Key | Context | Action |
|---|---|---|
| `@` | description, at the start or after a space | Open the project dropdown below the description; the text after `@` is its search (spaces included). `@` inside a word types normally |
| letters, `backspace` | dropdown | Edit the description and refilter; deleting the `@` or moving the cursor before it closes the dropdown |
| letters, `backspace` | picker | Edit the picker's own search |
| `up` / `down`, `ctrl+p` / `ctrl+n` | dropdown, picker | Move the selection |
| `enter`, `tab` | dropdown, picker | Pick: set the project row (the dropdown also removes `@search` from the description). Never starts or saves. In the start and log dialogs a pick from the row's picker moves focus to the description, so the next `enter` starts or logs; the edit dialog stays on the project row |
| `esc` | dropdown | Close it, keeping the typed text |
| `esc` | picker | Close it, project unchanged |

### Tags (start, edit, and log dialogs)

The `#` dropdown lists the tags of the loaded entries (no tags request), A–Z, leaving
out the entry's own; typing filters by substring and offers `+ Create "#name"` when
no tag matches exactly. The tags row reads `#bug #meeting`, or `(none)`. Its checklist
lists the known tags with the entry's own, marked `[x]`.

| Key | Context | Action |
|---|---|---|
| `#` | description, at the start or after a space | Open the tag dropdown below the description; the text after `#` is its search. `#` inside a word, or pasted, types normally |
| letters, `backspace` | tag dropdown | Edit the description and refilter; deleting the `#` or moving the cursor before it closes the dropdown |
| `space` | tag dropdown | Close it, keeping the text, so `Fix #123 flaky test` starts as typed; stays open when a known tag has that space (`#deep w` for `deep work`) |
| `up` / `down`, `ctrl+p` / `ctrl+n` | tag dropdown, checklist | Move the selection |
| `enter`, `tab` | tag dropdown | Add the tag (or create it) and remove `#search` from the description. Never starts or saves; focus stays on the description |
| `esc` | tag dropdown | Close it, keeping the typed text (so `Fix #123` can be started as typed) |
| `enter` | tags row | Open the checklist, with its own search line |
| letters, `backspace` | checklist | Edit the checklist's search (one word: `space` toggles) |
| `space` | checklist | Toggle the selected tag; on `+ Create "#name"`, add the new tag checked |
| `enter` | checklist | Keep the changes and close. Until something is toggled, it first checks the selected row if unchecked (so `urgent`, `enter` adds `#urgent`); the help reads `enter pick` then, `enter done` otherwise. The start and log dialogs move focus to the description, the edit dialog stays on the tags row |
| `esc` | checklist | Close it, tags unchanged |

### Edit dialog

| Key | Context | Action |
|---|---|---|
| `tab` / `shift+tab`, `down` / `up` | form | Move between rows (wraps) |
| `enter` | description row | Move to the next row |
| `enter` | start / stop / duration row | Open that row's field: date + `HH:MM` for start / stop, `HH:MM` for duration |
| `enter` | project row | Open the project picker |
| `enter` | tags row (last row) | Open the tag checklist |
| `esc` | form | Close: no changes → closes with no API call; otherwise opens the review, tag changes included (while the `@` or `#` dropdown is open, `esc` only closes the dropdown) |
| `0`–`9` | time field | Overwrite the digit under the cursor and advance (skips the `:`) |
| `h` / `l`, `^` / `$`, `w` / `b` | time field | Move one digit; first / last digit; minutes / hours |
| `tab` / `shift+tab` | start / stop field | Switch between the date and the time (opens on the time; no effect in the duration field) |
| `ctrl+a` / `ctrl+x` | time field | +1 / −1 on the hours or minutes under the cursor (minutes carry into hours; on start / stop, hours carry across midnight into the date; duration stays within 00:01–23:59) |
| `ctrl+a` / `ctrl+x` | date (start / stop field) | +1 / −1 day (digits and motions do nothing here) |
| `enter` / `esc` | time field | Accept (hours 00–23, minutes 00–59) / revert the field |
| `y` / `enter` | review | Save (one API request; two when it creates a `(new)` project first) |
| `esc` | review | Back to the form, edits intact |
| `n` | review | Discard all edits and close |

Editing start keeps stop fixed; editing stop or duration keeps start fixed. Stepping
**start's date** moves the whole entry (stop moves by the same days); stepping stop's
date moves only stop. A typed time crosses midnight when that makes sense: a stop lands
on its first occurrence after start, a start on its last occurrence before stop (or
now, for a running entry), if the entry is then 12 hours or shorter; otherwise it stays
on the field's date. The field's date updates live as you type, and a date you changed
by hand is kept. An entry is never shorter than 1 minute (Toggl rejects zero-length
entries): a time that would cross the other end lands 1 minute from it. No date goes past
today. A running entry's stop and duration can't be edited, its start can be at most 1
minute before now, and its start date no earlier than 7 days ago (so a refresh still
finds it). A finished entry can move outside the list's window (before the last 8 days, or to a
start later than now): the review marks it `(outside list)` and the status line warns
that it drops off on the next refresh.

## UI sketch (80 columns)

```
╭─ Timer ──────────────────────────────────────────────────────────────────────╮
│ ▶ Writing project plan            ACME  since 17:43 · today 1h 29m  00:12:01 │
╰──────────────────────────────────────────────────────────────────────────────╯
╭─ Entries ────────────────────────────────────────────────────────────────────╮
│   Today · Wed, Dec 23                                                 1h 29m │
│ > ▶ Writing project plan                 ACME          17:43–now    00:12:01 │
│       ┄ 26m untracked                                  17:17–17:43           │
│     Code review                          ACME          16:15–17:17  01:02:00 │
│       ┄ 35m untracked                                  15:40–16:15           │
│     Standup #meeting                     —             15:25–15:40  00:15:00 │
│   Yesterday · Tue, Dec 22                                             3h 56m │
│     Fix flaky tests                      ACME          14:00–15:50  01:50:00 │
│   Mon, Dec 21                                                         1h 20m │
│     ...                                                                      │
╰──────────────────────────────────────────────────────────────────────────────╯
 enter stop • space pause • c new entry • m log • e edit • d delete • ? help
```

At 110 columns the Summary panel sits beside the list (cursor on yesterday's entry):

```
╭─ Entries ──────────────────────────────────────────────────────────────╮╭─ Summary ────────────────────────╮
│   Today · Wed, Dec 23                                           1h 29m ││ Yesterday · Tue, Dec 22   3h 56m │
│   ▶ Writing project plan           ACME          17:52–now    00:12:11 ││ ACME         ███████████  3h 26m │
│       ┄ 26m untracked                            17:26–17:52           ││ Internal     █▋              30m │
│     Code review                    ACME          16:24–17:26  01:02:00 ││                                  │
│       ┄ 35m untracked                            15:49–16:24           ││ This week · Dec 21–27     6h 45m │
│     Standup                        —             15:34–15:49  00:15:00 ││   Mon 21 █████            1h 20m │
│   Yesterday · Tue, Dec 22                                       3h 56m ││ ▸ Tue 22 ███████████████  3h 56m │
│ >   Fix flaky tests                ACME          14:00–15:50  01:50:00 ││   Today  ██████           1h 29m │
│       ┄ 30m untracked                            13:30–14:00           ││   Thu 24                         │
│     1:1 with manager               Internal      13:00–13:30  00:30:00 ││   ...                            │
│       ┄ 2h 09m untracked                         10:51–13:00           ││                                  │
│     API integration spike          ACME          09:15–10:51  01:36:00 ││                                  │
│   Mon, Dec 21                                                   1h 20m ││                                  │
│     ...                                                                ││                                  │
╰────────────────────────────────────────────────────────────────────────╯╰──────────────────────────────────╯
```

- When idle, the Timer panel shows a muted "no timer running — press c to start ·
  today 1h 29m" (on a narrow terminal "no timer running · today 1h 29m").
- Dialogs (start, edit, log, help) render as centered popups over the panels,
  lazygit-style.

## Backlog (post-MVP, toward feature parity)

Roughly in expected priority order; reordered by feedback during Phase 3.

- Client picker when starting or editing an entry (projects and tags are done; fuzzy
  matching for the project and tag lists is a possible follow-up)
- Billable flag
- Reports beyond the loaded 8 days (Reports API); the Summary panel covers day and
  week totals within them
- Multi-workspace switching
- Offline queue (start/stop while offline, sync later)
- Pomodoro mode
- Calendar/timeline view
