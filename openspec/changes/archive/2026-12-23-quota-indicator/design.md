# Design

## Context

- Every Toggl response carries `X-Toggl-Quota-Remaining` and `X-Toggl-Quota-Resets-In`
  (seconds), confirmed live on 2026-11-10. The client ignores them today.
- Toggl's support docs give user endpoints (`/me`, `/me/time_entries`) and workspace
  endpoints (`/workspaces/{wid}/…`) separate 30/hour limits on the Free plan.
- Service calls run on `tea.Cmd` goroutines, so the client is used from several
  goroutines at once.
- The app ticks once a second (`tickMsg` sets `m.now`); the status line is built by
  `statusTexts`, which keeps `u undo (Ns)` on screen at any width.

Requirements: `specs/api-quota/spec.md`. Motivation: `proposal.md`.

## Goals / Non-Goals

**Goals:**
- Show the budget left at zero request cost.
- Say when an exhausted quota comes back.

**Non-Goals:**
- Blocking or warning before an action that would exceed the quota.
- Inferring a reading from a `402` without headers: Toggl also answers `402` for
  features the plan lacks, so a bare `402` doesn't prove the quota is spent.

## Decisions

### 1. Data shape: a reading with an absolute reset time

```go
type Quota struct {
	Remaining int
	ResetsAt  time.Time // when the response arrived + X-Toggl-Quota-Resets-In
}

// Service
Quota() (Quota, bool) // false until a response carried the headers
```

The reset is stored as an absolute time so the UI counts it down from its own clock
without asking again.

### 2. The client keeps one reading per bucket, keyed by the path's first segment

`attempt` records the headers after every round trip, before it looks at the status,
so `402`s, `5xx`s, and retried attempts count. The bucket is the first path segment
(`me`, `workspaces`), which also gives any future `/organizations/…` call its own
bucket without code. A response missing either header, or with one that doesn't
parse, leaves the bucket's previous reading alone.

`Quota()` returns the reading with the fewest requests left among those whose reset
time hasn't passed. A bucket that has reset no longer limits anything, so it must
not hide a fresher, higher reading of the other. A `sync.Mutex` guards the map.

- *Alternative:* keep only the latest reading. Rejected: a refresh (`/me…`) would
  overwrite a low workspace count, and the next start would hit a `402` the status
  line said was 25 requests away.

### 3. The mock simulates a sliding hour

The mock records when each call was made and reports `30 − calls in the last hour`
(never below 0), resetting when the oldest of them is an hour old. Every method
counts as one request, as in the real client (one page of projects). It doesn't
refuse calls at 0: `-mock` is for trying the UI, and locking it for an hour would
get in the way. A clock field lets the tests move time.

### 4. The UI reads the reading on API replies, and expires it on its own clock

`Update` calls `svc.Quota()` when an API reply arrives (loaded, started, stopped,
paused, updated, logged, project created, deleted, delete failed, error). `View`
never calls the service. The reading is shown while `m.now` is before its reset
time; after that the number is stale (the quota has refilled, possibly not fully on
a sliding window), so the status line drops it until the next reply brings a new
one. Showing `quota reset` instead was rejected: it carries no number and lingers
until the next request.

### 5. Rendering

`27 req left` right-aligned with one space of margin, muted. At ≤ 10 it adds
` · resets <t>` and turns amber; at ≤ 3, red. `<t>` is whole minutes rounded up
(`41m`), or seconds in the last minute (`45s`).

The quota shows only when the status and the undo hint fit untruncated beside it
with a two-column gap. Otherwise it is dropped and `statusTexts` lays out the line
as today, so the quota can never shorten the status or push the undo hint off.

### 6. The rate-limit notice

With a current reading, the `402` notice ends "The quota resets in 41m." in place of
"Wait a bit before retrying." The reading comes from the `402` itself when Toggl
sent the headers, else from the last response.

### API request cost

| | Requests |
|---|---|
| Startup | unchanged (2) |
| Per action | unchanged |
| Per refresh | unchanged (1) |
| Reading the quota | 0: it comes from headers on responses already made |

## Risks / Trade-offs

- [The two buckets' exact semantics aren't confirmed live] → The client shows the
  tighter of the two, so a wrong guess errs towards showing fewer requests.
- [`X-Toggl-Quota-Resets-In` might mean "until one request frees" on a sliding
  window] → The UI then drops the reading early, which shows nothing rather than a
  wrong number.

## Migration Plan

No data or config change. Rollback is reverting the commits.
