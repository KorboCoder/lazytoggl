# Proposal

## Why

On Toggl's Free plan the app gets 30 requests an hour, and the operator has run out
live. Today nothing shows how much of the budget is left until a `402` arrives, and
the rate-limit notice then says only "Wait a bit". Toggl already reports the budget on
every response, in `X-Toggl-Quota-Remaining` and `X-Toggl-Quota-Resets-In` (seconds,
confirmed live, `docs/ARCHITECTURE.md`). Reading them costs no request.

## What Changes

- **The status line shows the request budget, right-aligned:** `27 req left`, muted.
  At 10 or fewer it adds the reset time, `4 req left · resets 41m`, in amber; at 3 or
  fewer it turns red. The countdown ticks locally.
- **Nothing shows before the first response** that carries the headers, and the
  reading disappears once its reset time passes: the count is then stale, and the
  next response brings a fresh one.
- **The quota gives way first.** When the line is too narrow for the status, the undo
  hint, and the quota together, the quota is dropped; `u undo (Ns)` and the status
  keep their current behaviour.
- **The rate-limit notice says when the quota resets** when it's known
  ("…The quota resets in 41m."), instead of "Wait a bit before retrying."
- **The client keeps one reading per quota bucket.** Toggl limits user endpoints
  (`/me…`) and workspace endpoints (`/workspaces/…`) separately, so the client
  remembers the latest reading of each and reports the tighter one.
- **`-mock` simulates the Free-plan budget** from its own calls in the last hour, so
  the count drops as you act.

### Keybindings

None. No key is added or changed.

## Capabilities

### New Capabilities

- `api-quota`: reading Toggl's request quota from response headers and showing it in
  the status line and the rate-limit notice.

### Modified Capabilities

None.

## Impact

- `internal/toggl/types.go`: a `Quota` value (`Remaining`, `ResetsAt`).
- `internal/toggl/service.go`: `Service.Quota() (Quota, bool)`.
- `internal/toggl/client.go`: record the headers from every response, errors
  included, per bucket.
- `internal/toggl/mock.go`: a simulated hourly budget.
- `internal/ui/app.go`: read the reading after each API reply; render it in the
  status line; the rate-limit notice's wording.
- Docs: `docs/ARCHITECTURE.md` (the quota headers are now used),
  `docs/REQUIREMENTS.md` (the status bar), `docs/PLAN.md` (decisions log).
- API: no request is added or removed.
