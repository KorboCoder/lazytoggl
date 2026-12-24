# lazytoggl

A lazygit-style TUI for [Toggl Track](https://toggl.com/track/), built with Go and
[Bubble Tea](https://github.com/charmbracelet/bubbletea).

**Status: Phase 2 — MVP.** Talks to the real Toggl API. See [docs/PLAN.md](docs/PLAN.md)
for the roadmap.

## Run

```sh
go run .
```

On first run, it prompts for your Toggl API token (find it at
track.toggl.com → Profile settings → API Token), validates it, and stores it in your
OS keychain — it's never written to disk in plaintext. Subsequent runs skip this.

To run against seeded fake data instead of the real API (no account needed):

```sh
go run . -mock
```

`$TOGGL_API_TOKEN` overrides the keychain if set, for headless/dev use. On Linux the
keychain is the Secret Service (gnome-keyring or KeePassXC). Without one, lazytoggl still
onboards but can't save the token, so set `$TOGGL_API_TOKEN` there.

## Test

```sh
go test -race ./...
```

UI flows are covered two ways: `teatest` drives the real Bubble Tea event loop
end-to-end, and a synchronous driver (`internal/ui/driver_test.go`) exercises
every dialog flow deterministically against fixture data pinned to a fixed
clock.

## Keys

| Key | Action |
|---|---|
| `c` | Create a new time entry (from anywhere) |
| `m` | Log a finished entry, like Toggl's manual mode: opens on the last 30 minutes; `enter` on the description logs it |
| `o` / `O` | Log into the gap below / above the selected entry (vim's open-line): opens on the exact gap to its neighbour that day. The list also shows each gap of 5 minutes or more between two entries as a muted `┄ 45m untracked` row |
| `space` | Pause/resume: toggles whatever the Timer panel already shows (running → pause, paused → resume); a no-op when the panel is idle |
| `enter` | Resume the selected entry (pre-filled dialog), or stop it if running; on a gap row, log into that gap |
| `e` | Edit — the selection in the list, or whatever the Timer panel shows (running, else paused) when it's focused |
| `d` | Delete — same targeting as `e`; immediate, undoable for 5 seconds |
| `u` | Undo the pending delete (nothing has been sent yet) |
| `j`/`k`, arrows | Navigate |
| `g`/`G`, `home`/`end` | First / last entry |
| `ctrl+d`/`ctrl+u`, `pgdown`/`pgup` | Half a page down / up |
| `]` / `[` | Next (older) day / start of this day, then the previous (newer) day |
| mouse | Wheel moves the selection; click an entry or gap row to select it, a panel to focus it |
| `/` | Filter the list as you type (description or project, every word); `enter` keeps it, `esc` clears it. Day totals and the Summary panel count only the matches |
| `tab` | Switch panel focus |
| `r` | Refresh |
| `?` | Help popup: every key, grouped (`esc`/`?`/`q` close it) |
| `q` | Quit (sends a pending delete first) |

Full spec: [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md) ·
Architecture: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
