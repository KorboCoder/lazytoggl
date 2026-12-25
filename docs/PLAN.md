# lazytoggl — Project Plan

A lazygit-style TUI for [Toggl Track](https://toggl.com/track/), written in Go with
[Bubble Tea](https://github.com/charmbracelet/bubbletea).

**North star:** near feature-parity with the Toggl desktop/web apps, but the core loop
comes first and must be excellent: **start a task, stop the active task.**

See also: [REQUIREMENTS.md](REQUIREMENTS.md) · [ARCHITECTURE.md](ARCHITECTURE.md)

## Process

The project moves through phases, each ending in a checkpoint where Daniel reviews and
approves before the next phase begins.

### Phase 0 — Requirements & architecture (this doc set)

- Scaffold the repo (`git init`, `go mod init github.com/KorboCoder/lazytoggl`)
- Write REQUIREMENTS.md (feature spec, keymap, UI sketch, non-functional requirements)
- Write ARCHITECTURE.md (package layout, service seam, data flow, Toggl API + rate-limit notes)

**Checkpoint:** docs reviewed and approved. ✅ once approved, Phase 1 starts.

### Phase 1 — Interactive mock prototype (no API)

Build the *full* TUI running against an in-memory mock of the Toggl service, seeded with
realistic fake data. Every MVP flow works end-to-end against fake state:

- Start a new entry (dialog with description input)
- Stop the running entry
- Resume a past entry (pre-filled dialog)
- Edit and delete entries (with confirmation)
- Live-ticking elapsed time, day grouping with totals, help overlay

The prototype is **not throwaway**: the UI talks only to a `toggl.Service` interface, and
Phase 2 swaps the mock for the real HTTP client behind the same interface.

**Checkpoint:** Daniel runs `go run .`, exercises the UX, and either approves or requests
changes. Iterate here until the UX feels right — changing layouts/keybindings is cheapest
in this phase. ✅ Approved, with two rounds of keymap/behavior feedback folded in
(see decisions log) — Phase 2 started 2026-07-15.

### Phase 2 — MVP (real API)

- ✅ Real Toggl API v9 client (`internal/toggl/client.go`, `net/http` only), 18
  `httptest`-backed unit tests pinning every request/response shape
- ✅ First-run onboarding (`internal/ui/onboard`): a standalone Bubble Tea screen that
  prompts for the API token, validates it with `GET /me`, and hands back the
  authenticated user
- ✅ Token in the OS keychain via `zalando/go-keyring`; workspace id cached in
  `config.json` so normal launches skip `/me` entirely; `$TOGGL_API_TOKEN` env override
- ✅ `main.go` wires it all together; `-mock` flag keeps the Phase 1 prototype runnable
  for UX work without a real account
- ✅ Typed errors for rate-limiting (`ErrRateLimited`, HTTP 402) and bad tokens
  (`ErrInvalidToken`, 401/403), surfaced as status-bar/onboarding messages

**Checkpoint:** Daniel tracks real time with it; entries verified in the Toggl web app.
Not yet done — this needs Daniel's own API token and a live run, which I can't do myself.

### Phase 3 — Daily use & feedback loop

Daniel uses lazytoggl as his actual tracker and files feedback. Iterate on rough edges
first, then pull from the backlog (REQUIREMENTS.md) toward feature parity: project/tag
pickers, reports, multi-workspace, and beyond.

## Decisions log

| Decision | Choice | Why |
|---|---|---|
| Stack | Go + Bubble Tea (+ bubbles, lipgloss) | User requirement |
| MVP scope | start/stop, resume recent, edit/delete | User priority; pickers & reports deferred |
| Token storage | OS keychain (`zalando/go-keyring`) | Most secure; no plaintext token on disk |
| UI style | lazygit-style panels, vim keys, popup dialogs | User preference; fits the project name |
| Refresh model | Manual only, zero polling, optimistic state | Free plan allows only 30 req/hour |
| Start verbs | `c` create · `space` pause/resume · `enter` resume/stop selection | Prototype feedback (2026-07-15): `+ New entry` row and `x` removed as redundant |
| Timer-panel `e`/`d` | Act on the running entry, or the paused one, not the list selection | Prototype feedback (2026-07-15) |
| Pause via `space` | Stops the entry via the API but keeps it pinned in the Timer panel (⏸, frozen clock) instead of clearing to idle | Prototype feedback (2026-07-15): "shouldn't clear the Time bar." Toggl has no native pause, so this is UI-only state (`pausedID`) layered over the entries list — resuming starts a new entry copying the paused one |
| `space` on an idle Timer panel | No-op — never falls back to resuming something from history | Prototype feedback (2026-07-15): "I don't want it to do anything if the Timer panel doesn't have an entry active" |
| Running-entry detection | `stop == null` only, never the API's negative `duration` | The exact negative-duration convention for running entries is undocumented; `stop` nullability is the one signal confirmed across Toggl's own docs |
| `GET /me/time_entries` response shape | Decode defensively: try a bare array, fall back to `{"items": [...]}` | Toggl's own docs disagree on which shape this endpoint returns; couldn't be confirmed ahead of integration |
| Projects list | Never filtered by `active` | A past entry can reference an archived project; filtering it out of the lookup map would show "—" instead of its real name |
| Retry policy | Exponential backoff (500ms→1s→2s), max 3 attempts, transient failures only; 402/4xx never retry | Live rate-limit hit (2026-07-15): bounded retries for flaky networks without ever burning quota on an exhausted rate limit |
| Projects per session | Fetched once at startup; `r` refetches entries only | Live rate-limit hit (2026-07-15): halves the refresh cost against the 30/hour Free-plan quota |
| API errors | Floating top-right popup (esc dismiss, 10s TTL) in addition to the status bar | Live rate-limit hit (2026-07-15): status-bar-only errors were too easy to miss |
| Editing times | `HH:MM` time field popped over the edit form, with modeless vim motions (`h l ^ $ w b`, `ctrl+a`/`ctrl+x`); a duration row; dates added later (see "Editing dates") | Feedback (2026-11-08): retyping `2006-01-02 15:04` strings was tedious. The field only holds digits, so letters can be motions without vim modes; `0` types a digit, so `^` jumps to the first digit. OpenSpec change `edit-entry-time-fields` |
| Saving an edit | `esc` opens a before → after review (save / back / discard) instead of `enter` saving; no review and no request when nothing changed | Feedback (2026-11-08): see what's about to be saved before spending a request |
| Editing dates | The start/stop field shows its date beside the time; `tab` switches to it and `ctrl+a`/`ctrl+x` step ±1 day; time steps carry across midnight. Stepping start's date moves the whole entry, stop's date only stop. A typed time crosses midnight when the entry stays ≤ 12h. No date past today; a running start no earlier than 7 days back. Finished entries may leave the fetch window (older than 8 days, or starting after now), flagged `(outside list)` in the review and warned about in the status when the start moved. The list now re-sorts after a save, with the cursor following the entry | Feedback (2026-11-08): dates are rarely edited, so they live inside the time field instead of adding a row or a key; the 12h cutoff separates overnight entries from typos. The re-sort also fixes edits leaving the list out of order. OpenSpec change `edit-entry-dates` |
| Picking projects | A project row in the start and edit dialogs opens a picker; `@` at a word start in a description opens the same list inline, where `enter` picks (never starts or saves) and `esc` closes only the dropdown. "No project" first, then active projects A–Z; case-insensitive substring filtering with spaces; `+ Create` while no name, archived included, matches exactly. New projects are created on save, before the entry; the project row is last in the edit dialog | Feedback (2026-11-10): match the Toggl app's `@` flow and A–Z order. Creating on save keeps the request budget for committed actions and leaves no stray projects. The live API showed `project_id: null` clears a project and projects page at 151. OpenSpec change `pick-entry-project` |
| Logging past entries | `m` opens a log-entry dialog: the edit form for a new, finished entry, defaulting to the 30 minutes ending now (to the minute). `enter` on the description logs it with one `POST` (`Service.Log`), `esc` asks before discarding a changed draft, no review, no overlap warning | Feedback (2026-11-10): follow Toggl's manual mode (`M` key, 30-minute default ending now, Enter logs). A separate method from Start because logging must not stop a running timer, confirmed live. Follow-up done: vim-style `o`/`O` log into the gap below/above the selected entry, within its day (OpenSpec change `log-into-gap`). OpenSpec change `log-past-entry` |
| Deleting | `d` deletes at once and `u` undoes for 5 seconds, replacing the confirm dialog; the `DELETE` is sent when the grace period ends, so an undo costs nothing. One pending delete; refreshes keep it hidden; quitting sends it first (a second `q` quits now); a failure brings the entry back | Feedback (2026-11-21): follow Toggl's delete-then-undo instead of confirming. The grace period was the backlog's plan and suits the 30/hour budget. OpenSpec change `undo-delete` |
| Focus after a project pick | In the start and log dialogs, a pick from the project row's picker moves focus to the description, so `enter` right after starts or logs; `esc` and the edit dialog keep focus on the project row | Feedback (2026-11-25): the reflex "pick, then `enter`" reopened the picker. Matches the `@` dropdown and the Toggl app, where `enter` starts only from the text field. Opening the picker on focus was rejected: `tab` picks inside it, so tabbing past the row would set a project. OpenSpec change `pick-project-returns-focus` |
| Entry times in the list | Each row shows its clock range (`09:12–10:14`, `11:48–now`, `+1` past midnight) between the project and the duration; day headers add the date beside `Today`/`Yesterday` and right-align the total under the durations; the Timer panel shows `since HH:MM`. One column layout per frame; the range drops before the project, both before the description gets under 22 columns | Overnight UX pass (2026-12-23): the list said what and how long but not when, the first thing you need when checking a day or filling a gap. Rendering only, so no request cost. The range column widens for `+1` only when some listed entry crosses midnight, decided from all rows so scrolling never shifts columns. OpenSpec change `entry-time-ranges` |
| Summary panel | A 36-column panel beside the list on terminals of 105+ columns: the selected entry's day by project (bars in project colors, `+N more` when short) and its Mon–Sun week by day (stacked bars, `▸` selected, `Today`). Days not fully in the 8-day window show `·` with a "total is partial" footnote; future days are blank. Not focusable | Overnight UX pass (2026-12-23): wide terminals left the list stretched while "where did my time go" needed the web app. Computed from loaded entries every frame, so no request cost. The threshold is the list's full-column width (69, from its column constants) plus the panel, so the list never loses a column to it. An entry counts toward its start day, like the list headers. OpenSpec change `summary-panel` |
| Quota indicator | The status line shows Toggl's `X-Toggl-Quota-Remaining` right-aligned (`27 req left`; with `· resets 41m` in amber at ≤ 10, red at ≤ 3), and the `402` notice says when it resets. The client keeps one reading per bucket (`/me…`, `/workspaces/…`) and shows the tighter; the reading disappears once its reset passes; it gives way to the undo hint on narrow terminals | Live rate-limit hit: nothing warned before the `402`. The headers ride on every response, so it costs 0 requests. A stale count after the reset is dropped rather than guessed at, since the window may refill gradually. OpenSpec change `quota-indicator` |
| Description suggestions | Typing a description in the start and log dialogs lists past (description, project) pairs from the loaded entries, most recent first, prefix matches first, at most 5; archived projects and blank descriptions are left out. Nothing is selected until `down`, so `enter` and `tab` keep their meaning; a pick fills both fields and stays on the description. Matches the description only. The `@` dropdown wins; the edit dialog has none | Overnight run (2026-12-23): restarting a recurring task meant retyping it and re-picking its project. Toggl's apps suggest as you type; the loaded week costs no request. Matching project names was rejected: the typed text is what `enter` submits, so a row without it would swap in unrelated text, and `@` already searches projects. OpenSpec change `description-suggestions` |
| Filtering the list | `/` opens a filter line inside the Entries panel, from either panel; an entry matches when every word is in its description or project name, ignoring case. Day headers and the Summary panel (`Summary · filtered`) count only the matches. `enter` keeps it (`Entries · /q (n)`), `esc` clears it, after closing an error popup first. Keys typed go to the filter, except `ctrl+c`, `up`, `down`. Hidden new entries are reported in the status; `o` / `O` gaps use every entry | Overnight run (2026-12-23): "how long on ACME this week" meant adding up eight days by eye. Loaded entries hold the answer, so 0 requests. The Summary follows the filter because a whole-day summary beside a filtered list would contradict it, and the filtered week total is the answer the filter is for. One `rows()` helper builds the listed rows for the view and every handler, so the cursor can't index a hidden entry. OpenSpec change `filter-entries` |
| List navigation | `g` / `G` (`home` / `end`), half pages with `ctrl+d` / `ctrl+u` (`pgdown` / `pgup`) moving cursor and view together, and `]` / `[` by day with vim's `]]` / `[[` meaning (`[` goes to the current day's start first). Wheel moves the selection; a click selects an entry or focuses a panel, hit-tested by the panel from the scroll offset it drew with, now kept across frames. The window title shows the timer to the minute, sent only on change; `main.go` pushes and pops the terminal's title. Multi-rune key bursts act key by key outside text inputs when they are one key repeated or only navigation keys (any other burst may be an unbracketed paste) | Overnight run (2026-12-23): 40–60 rows took held `j`, and held `j` dropped keys (one `"jj"` msg matched no binding). The scroll offset lived on `View`'s copy of the model, so it reset every frame and dragged the view with the cursor; persisting it fixed that and gave clicks one source of truth. `[` points up because the list is newest-first. 0 requests. OpenSpec change `list-navigation` |
| Help line and `?` popup | The help line lists the keys that act in the current context (Entries vs Timer, filter typed or applied, delete pending), most useful first, ending in `? help`; items that don't fit drop whole from the end. `?` opens a `Keys` popup, a dialog built from the `keyMap` bindings in four groups, two columns when wide, scrolling when short; `esc` / `?` / `q` close it. A reflection test fails if a binding is missing from it. `bubbles/help` is gone | Overnight run (2026-12-23): the fixed line was cut below ~110 columns, and `help.Model` appends every remaining item when its `…` doesn't fit, so at some widths it overflowed the terminal; fitting whole items in priority order makes overflow impossible by construction. A dialog gives the popup key capture (`q` closes, doesn't quit), `ctrl+c`, and ignored clicks for free. `? help` is left off while typing a filter because `?` types there. OpenSpec change `help-overlay` |
| Tags | Tags show muted after the description in the list and the Timer panel (whole tags, then `+N`; the description is never cut for them). `#` at a word start opens a tag dropdown like `@` (known tags from the loaded entries, A–Z, substring, `+ Create "#name"`); a tags row opens a checklist (`space` toggles, `enter` keeps, `esc` drops). Resume, continue, and suggestions carry tags; the review shows them; `/#tag` filters by tag. Sent as `tags` names in the entry's own request (Update always sends the full list, `[]` for none) | Top backlog item; resuming a tagged entry used to drop its tags. Toggl creates tags named in `tags`, so tags add no request: no tags endpoint, nothing at startup |
| Gap rows | Untracked time of 5+ minutes between two consecutive entries of one day shows as a muted, indented `┄ 45m untracked` row with its range in the range column and no duration. It is exactly the gap `o` opens on the entry above (`listGap` wraps `gapBelow`, passed to `BuildRows` as a `GapFunc`), so none shows before a day's first entry, after its last, between days, or across an overlap. Selectable: `j` / `k`, the wheel, and clicks stop on it; `g` / `G` / `[` / `]` land on entries; `enter` / `o` / `O` open the log dialog on it; `e` / `d` only say `untracked gap · enter logs it`; `space` still acts on the timer. Hidden under a filter | Overnight run (2026-12-23): `o` / `O` filled gaps, but finding them meant subtracting clock ranges by eye. Reusing `gapBelow` keeps one source of truth with `o`; `gapBelow` over `gapAbove` because it measures from the latest end, so an earlier long entry can't hide a real hole. Filtered lists skip entries, so a gap there could be covered by a hidden one. 0 requests. OpenSpec change `gap-rows` |
| Today's total in the Timer panel | The Timer panel shows `since 11:50 · today 1h 29m` before the clock, and `no timer running — press c to start · today 1h 29m` when idle. The total is every loaded entry that starts today, unfiltered, so it equals the `Today` header; it ticks with the timer. Narrow panels drop `since`, then the total, then cut the project; the idle hint shortens to `no timer running · today …` first | Overnight run (2026-12-23): below 105 columns the Summary panel is hidden and the day's total was only in a header that scrolls away. The Timer panel is on screen at every width. ` · ` joins it to `since` because two-space gaps read as "since 11:50 today"; before the project it read as the project's total. 0 requests. OpenSpec change `timer-today-total` |
| Tag case | Tags differing only in case (`Bug`, `bug`) are distinct, as in Toggl: `NormalizeTags` drops exact duplicates only and sorts A–Z ignoring case, then by exact text; the checklist marks each spelling on its own. Typing a case variant of a known tag still offers that tag, never `+ Create` | Live check (2026-12-24): Toggl gave `lt-check-b` and `LT-CHECK-B` two `tag_ids`. Folding them showed one and made the next save drop the other. lazytoggl still never creates a second spelling itself. OpenSpec change `tags-case-sensitive` |
| Overlapping requests | Changes go to Toggl one at a time, in order; a refresh runs beside them and newer changes are put back on top of it; an edit saves only the edited fields, on the entry as it is when sent; repeated `space` / `enter` (stop) / `r` are ignored until answered; quitting waits for every change and prints the ones that failed | Tear models (2026-12-24, `tear/`) reproduced an old refresh undoing a pause, a rename undoing a pause, two running timers after replies crossed, and `q` dropping a pause. Queueing the refresh too was rejected: a slow one would make Toggl stamp a stop late. OpenSpec change `order-overlapping-requests` |
| Minimum entry length | 1 minute; a start/stop that crosses the other end lands 1 minute from it | Toggl rejects zero-length entries |
