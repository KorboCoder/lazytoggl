# lazytoggl — Architecture

## Package layout

```
lazytoggl/
├── main.go                 # -mock flag, onboarding gate, wires service + tea.Program
├── go.mod                  # module github.com/KorboCoder/lazytoggl
├── docs/                   # PLAN.md, REQUIREMENTS.md, ARCHITECTURE.md
└── internal/
    ├── toggl/
    │   ├── service.go      # Service interface: the seam between UI and data
    │   ├── types.go        # TimeEntry, Project, Workspace, Me, Quota
    │   ├── client.go       # real HTTP client (Phase 2) — net/http only
    │   └── mock.go         # in-memory fake with seeded data (Phase 1 prototype)
    ├── config/             # config.json (workspace id) + keychain token storage
    └── ui/
        ├── app.go          # root model: panel focus, dialog routing, global keys
        ├── changes.go      # the queue of changes to Toggl, and the refresh merge
        ├── keys.go         # key.Binding definitions (drives the help view)
        ├── panels/         # timer.go, entries.go, summary.go
        ├── dialogs/        # start.go, edit.go, confirm.go
        ├── theme/          # theme.go: lipgloss styles, Panel(), adaptive light/dark
        └── onboard/         # first-run token entry, run as its own tea.Program
```

**Dependencies:** `charmbracelet/bubbletea`, `charmbracelet/bubbles`,
`charmbracelet/lipgloss`, `zalando/go-keyring`. Standard library for HTTP and JSON.

## The service seam

The single most important design decision: the UI depends only on this interface.

```go
// internal/toggl/service.go
type Service interface {
    Me(ctx context.Context) (Me, error)
    RecentEntries(ctx context.Context) ([]TimeEntry, error) // includes the running entry
    Projects(ctx context.Context) ([]Project, error)         // archived included, Active marks them
    CreateProject(ctx context.Context, name string) (Project, error)
    Start(ctx context.Context, req StartRequest) (TimeEntry, error)
    Stop(ctx context.Context, entryID int64) (TimeEntry, error)
    Log(ctx context.Context, req LogRequest) (TimeEntry, error) // a finished entry; leaves the timer running
    Update(ctx context.Context, entry TimeEntry) (TimeEntry, error)
    Delete(ctx context.Context, entryID int64) error
    Quota() (Quota, bool) // latest request-budget reading from response headers; 0 requests
}
```

- **Phase 1** runs the whole TUI against `mock.go` — an in-memory implementation seeded
  with realistic fake entries, including a "running" one. The prototype is not throwaway;
  `main.go -mock` still runs it, unchanged, for UX iteration without a real account.
- **Phase 2** swaps in `client.go` (real HTTP) behind the same interface. `ui.Model`
  imports only `toggl.Service` — zero code in `internal/ui/...` changed to support it.
- Tests exercise the client against `net/http/httptest` fixtures (`internal/toggl/client_test.go`)
  and drive UI logic against the mock (`internal/ui/driver_test.go`).

## UI data flow (Elm architecture)

- The **root model** (`app.go`) owns panel focus and any open dialog, and delegates
  `Update`/`View` to child models (panels, dialogs).
- **All service calls are async `tea.Cmd`s** returning typed messages
  (`entriesLoadedMsg`, `entryStartedMsg`, `apiErrorMsg`, …). The UI never blocks on the
  network; in-flight actions show a spinner/status.
- A **1-second `tea.Tick`** drives the elapsed-time display. Elapsed time is computed
  locally as `now - entry.Start`; ticking costs zero API requests.
- **Optimistic local state:** the entries slice held by the root model is the source of
  truth for rendering. Mutation responses from the API replace/patch items in that slice
  directly — never followed by a refetch.
- **Changes go out one at a time** (`changes.go`). Bubble Tea runs every command on its
  own goroutine, so two requests at once could reach Toggl, and their replies the app,
  in any order. Handlers therefore `enqueue` a change instead of returning its command;
  the next is sent when the one before it is answered, success or failure. Creating a
  project and saving its entry are one change. A change is built when its turn comes,
  from the entries as they are then: an edit is only the edited fields
  (`dialogs.EntryEdit`) applied to the current entry, and a stop whose entry has already
  stopped sends nothing; a resume copies the paused entry as it is then. A repeated `space`, `enter` (stop), or `r` is dropped while the
  first is unanswered.
- **A refresh runs beside the queue**, so a slow one never holds back a stop, which Toggl
  stamps on arrival. Its reply may be older than changes answered since it was sent;
  those are put back on top of it (`reapply`), at no request.
- **Quitting** waits for the queue, not for a refresh; what didn't get through is printed
  after exit (`QuitError`).
- Errors land in a status bar; a failed optimistic update rolls back to the previous
  state and shows the error.

## Toggl API v9

Base URL `https://api.track.toggl.com/api/v9`. HTTP Basic auth: **username is the
API token, password is the literal string `"api_token"`** — not the token in the
password field, a common integration mistake. Confirmed against Toggl's engineering
docs and community API reference during Phase 2 implementation (`internal/toggl/client.go`).

| Purpose | Endpoint |
|---|---|
| Validate token, default workspace | `GET /me` → `default_workspace_id` (falls back to legacy `default_wid` if absent) |
| Recent entries | `GET /me/time_entries?start_date=...&end_date=...` (the window is `[toggl.RecentEntriesSince(now), now]`, i.e. the last 192h set by the exported `toggl.RecentEntriesLookback`; `toggl.InRecentWindow(start, now)` tests membership. The mock filters its entries with it, plus the running entry, so `-mock` behaves like the API on refresh, and the UI uses it to warn when an edit moves an entry's start out of the window, including past now. That the API leaves out entries starting after `end_date` is assumed from the parameter, not confirmed live). Confirmed live: the API 400s ("start_date and end_date are both required") if either is sent without the other |
| Projects (for name/color lookup and the picker) | `GET /workspaces/{workspace_id}/projects` — **not** filtered by `active`; a past entry can reference an archived project, and filtering it out would break its display. The picker hides projects whose `active` is false. Paged at 151: the client asks for `?page=2…` only while a page comes back full of projects it hasn't seen, and at most 5 pages per call |
| Create project | `POST /workspaces/{workspace_id}/projects` with `{"name", "active": true}`; only when an entry is saved with a `(new)` project, right before the entry's own request. A taken name is a `400` |
| Start | `POST /workspaces/{workspace_id}/time_entries` with `description`, `start` (RFC3339), `duration: -1`, `created_with: "lazytoggl"`, optional `project_id`, `tags` (names) only when there are some |
| Stop | `PATCH /workspaces/{workspace_id}/time_entries/{id}/stop` (no body) |
| Log entry | `POST /workspaces/{workspace_id}/time_entries` with `description`, `start`, `stop` (RFC3339), `duration` (seconds), `created_with`, optional `project_id`, `tags` only when there are some. A finished entry: unlike Start, it leaves a running entry running (confirmed live) |
| Edit | `PUT /workspaces/{workspace_id}/time_entries/{id}`; `stop`/`duration` only sent when the entry is finished, omitted while running; `project_id` always sent, `null` for no project (leaving it out would keep the old project); `tags` always sent, the full list, `[]` for none |
| Delete | `DELETE /workspaces/{workspace_id}/time_entries/{id}` |

**Tags** (change `entry-tags`): entries carry `tags`, a list of names (and `tag_ids`,
which the client ignores; naming them would need a tags request). The client
normalizes them (`toggl.NormalizeTags`: trimmed, deduped ignoring case, A–Z), and a
`null` is no tags. Start and Log send `tags` when there are any; Update always sends
the whole list. Toggl's docs (`https://engineering.toggl.com/docs/track/api/time_entries/`,
read 2026-12-23) say of `tags` on both `POST` and `PUT`: "Names of tags to add/remove.
If name does not exist as tag, one will be created automatically", with a `tag_action`
(`add`/`delete`) "used when updating an existing time entry", which lazytoggl never
sends. So a new tag costs no request of its own, and no tags endpoint is called: the
dialogs offer the tags of the loaded entries.

**Checked live (2026-12-24, on a test entry):**

- `POST` with `"tags": ["x"]` creates a tag Toggl hasn't seen, and the response
  carries it in `tags` and `tag_ids`.
- A `PUT` without `tag_action` replaces the list: `["a"]` then `["b"]` leaves `["b"]`.
- A `PUT` with `"tags": []` clears every tag, and a later `GET` shows `[]`.
- Names differing only in case are distinct tags: `["lt-check-b", "LT-CHECK-B"]`
  came back with two `tag_ids`. The client keeps both spellings to match
  (`toggl.NormalizeTags` drops exact duplicates only), so saving never drops one.
- Quota buckets: a `GET /me/…` lowered the readout from 21 to 20 while three
  `PUT`/`POST`s to `/workspaces/…` had left it at 21, consistent with separate
  user and workspace buckets.
- Deleting a tag is `DELETE /workspaces/{wid}/tags/{id}`, `200`.

The entry is patched from the `PUT`'s response, so a tag Toggl kept would show as kept
rather than looking removed.

A running entry is identified by a null/absent `"stop"` field. Toggl's own docs
describe the running entry's `"duration"` as a negative number encoding the start
time, but the exact convention is undocumented and **not relied on** — `stop == null`
is the only signal the client trusts; a running entry's `Duration` is always stored
internally as the sentinel `-1` regardless of what the API sent, matching `mock.go`.

`GET /me/time_entries`'s exact response shape (bare JSON array vs. an
`{"items": [...]}` envelope) could not be pinned down with certainty from
documentation alone — different Toggl doc sources show each. `decodeTimeEntryList`
in `client.go` tries the bare array first, then falls back to the envelope, so
either shape works.

**Confirmed live (2026-11-10, change `pick-entry-project`):**

- **Auth:** HTTP Basic, the API token as the username and the literal `api_token`
  as the password. A token sent as a Bearer header gets `401`; a wrong Basic login
  gets `403` with the body `Incorrect username and/or password`. Failed logins did
  not reduce the quota.
- **Quota headers:** every response carries `X-Toggl-Quota-Remaining` and
  `X-Toggl-Quota-Resets-In` (seconds). The client reads them (see "Quota
  indicator" below).
- **Projects are paged:** `GET /workspaces/{wid}/projects` returns a bare array with
  `X-Page: 1` and `X-Page-Size: 151`. A workspace with 151 or more projects needs
  further pages; the client asks for them with `?page=2…`. Each project carries `active`, `color`, `is_private`, `client_id`,
  `client_name`, and more.
- **Creating a project:** `POST /workspaces/{wid}/projects` with only
  `{"name", "active": true}` succeeds (`200`). The response is the project, with a
  colour Toggl picked (`#0b83d9` here) and `is_private: true` by default.
- **Duplicate name:** the same `POST` with an existing name is a `400` with the body
  `"a project with the name '<name>' already exists"`.
- **Clearing a project:** `PUT /workspaces/{wid}/time_entries/{id}` with
  `"project_id": null` (and the usual `workspace_id`, `description`, `start`,
  `stop`, `duration`) removes the project; the response has `project_id: null`.
- **Deleting:** `DELETE` on a time entry or a project returns `200`.
- **Logging a finished entry doesn't stop a running one** (confirmed live
  2026-11-10, change `log-past-entry`): with a timer running, `POST .../time_entries`
  with `start`, `stop`, and `duration` created the finished entry, and
  `GET /me/time_entries/current` still returned the running entry with `stop: null`.
  Only a new *running* entry (`duration: -1`) stops the current one.
- **Not checked:** whether `GET .../projects` without parameters includes archived
  projects (this workspace had none), and that `?page=N` is the paging parameter
  (this workspace has 3 projects). The client stops as soon as a page brings no new
  projects, so a server that ignored `page` costs one extra request, not the quota.

## Rate limits

Per https://support.toggl.com/en-us/article/api-webhook-limits-85auc8/ — and Daniel is on
the **Free plan**:

- Workspace/organization endpoints: Free = **30 requests/hour** per user per org
  (Starter 240, Premium 600).
- User endpoints (`/me`, `/me/time_entries`): 30 requests/hour on all non-Enterprise plans.
- Exceeding the quota returns **HTTP 402**; sliding 60-minute window.

Design consequences (these are architectural constraints, not optimizations):

1. **Zero polling.** One `GET /me/time_entries` at startup populates the list *and* the
   running entry — no separate `/current` call. Elapsed time ticks locally.
2. **Optimistic local state.** Start/stop/edit/delete each cost exactly 1 request; the
   response updates local state; never refetch after a mutation. Starting or saving
   with a new project costs 2: the project is created first and added to the
   session's project map from the response, then the entry is saved with its ID.
   Browsing, filtering, or picking projects or tags costs nothing, and tags (new ones
   included) ride in the entry's own request. Logging a past entry (`m`)
   costs 1, or 2 with a new project; opening or cancelling the dialog costs nothing.
3. `workspace_id` (from onboarding's `GET /me`) is cached in the config file so later
   launches skip `/me` entirely.
4. **Projects are fetched once per session** (at startup). A manual refresh (`r`)
   refetches entries only and reuses the session's project map — so startup costs 2
   requests and each refresh costs 1 (2 only while projects have never loaded, e.g.
   after a startup that failed, until they do). (New projects created mid-session on the web app
   appear after a restart. Workspaces with 151 or more projects pay one request per
   extra page at startup, at most 4 more.)
5. On HTTP 402: never retried automatically (retrying an exhausted hourly quota just
   burns more of it), surfaced prominently via the error notice (below).

**Quota indicator** (change `quota-indicator`): `attempt` records both quota headers
from every response that carries them, error responses included (a `402` too), as a
`toggl.Quota{Remaining, ResetsAt}` with the reset made absolute (arrival + resets-in).
It keeps the latest reading per bucket, keyed by the path's first segment (`me`,
`workspaces`), since Toggl limits user and workspace endpoints separately, and
`Service.Quota()` returns the bucket with the fewest left among those not yet reset.
A response missing either header leaves the earlier reading alone. A mutex guards
the readings: requests run on the UI's command goroutines. Cost: **0 requests**; it
only reads responses the app already gets. The UI takes the reading when an API
reply arrives (never while rendering), shows it in the status line, and drops it
once `ResetsAt` passes. A `402` without the headers isn't taken as "0 left": Toggl
also answers `402` for features the plan lacks. The mock simulates a sliding hour:
30 less its calls in the last hour, resetting when the oldest is an hour old, and it
never refuses a call.

**Retry policy** (`client.go`): transient failures — network errors, 5xx, 408, 429 —
retry with exponential backoff (500ms → 1s → 2s), hard-capped at 3 total attempts so
retries can never run indefinitely. Deterministic failures (400s, 402 rate limits,
401/403 auth) never retry. A retried POST resends the identical body.

**Auth errors:** 401 is `ErrInvalidToken`; 403 is `ErrForbidden`. Toggl answers a wrong
Basic login with 403 and also uses 403 for an action the user may not take (e.g. a
workspace where only admins may create projects). Onboarding treats both as "token
rejected"; the main app reports a 403 as a refused request, not a bad token.

**Error notice UI** (`app.go`): any failed API call raises a floating red-bordered
popup in the top-right corner (composited over the panels via `theme.Overlay`,
ANSI-aware splicing) in addition to the status-bar line, so errors can't be missed or
silently overwritten by the next status change. Rate-limit errors get a message
explaining the Free-plan quota, and when the quota resets if a current reading is
known ("The quota resets in 41m."). Dismissed with `esc`, cleared by the next successful
API call (unless the request was made before the error came up), or auto-expires
after 10s.

Typical day budget: 2 startup requests + ~10–20 start/stop/edit actions ≈ well under
limits, as long as nothing polls. Note when testing: repeated launches add up fast —
each launch costs 2 requests against the 30/hour window.

## Config & secrets

- **API token:** OS keychain via `zalando/go-keyring` (service `lazytoggl`), written by
  `internal/config.SaveToken`. Never written to the config file. `$TOGGL_API_TOKEN`
  overrides the keychain when set (checked first in `config.LoadToken`), for
  headless/dev use. On Linux the keychain is the D-Bus Secret Service
  (gnome-keyring, KeePassXC). When none is running, every keychain failure other than
  "not found" wraps `config.ErrNoKeychain`. `main.go` then warns, onboards anyway, and
  keeps the token in memory for that run only. It never falls back to a file.
- **Config file:** `os.UserConfigDir()/lazytoggl/config.json` (e.g.
  `~/Library/Application Support/lazytoggl/config.json` on macOS) — non-secret settings
  only (`workspace_id`, future preferences). Created with 0600.
- **Onboarding** (`internal/ui/onboard`): a standalone `tea.Program`, run once from
  `main.go` before the main app, when no token is found. It collects the token,
  validates it via `Client.Me`, and returns the token plus the authenticated `Me` —
  `main.go` then saves both and launches the real app. Kept separate from `ui.Model` so
  onboarding state never leaks into the main app's state machine.
- **`-mock` flag:** bypasses config/keychain/onboarding entirely and runs directly
  against `toggl.NewMock()`, for UX work and demos without a real account.
