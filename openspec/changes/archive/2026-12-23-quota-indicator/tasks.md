# Tasks

Test fixtures: `newTestClient` in `internal/toggl/client_test.go` (an httptest server);
the driver in `internal/ui/driver_test.go`, with the app clock at `fixedNow`.
`quotaService` in `internal/ui/quota_test.go` wraps the mock with a set reading.

## 1. Client and service

- [x] 1.1 `toggl.Quota` and `Service.Quota() (Quota, bool)`; the client records both headers from every response, per bucket, and reports the tighter current reading under a mutex. Add to `client_test.go`: `TestQuotaFromHeaders`, `TestQuotaTighterBucket`, `TestQuotaResetBucketIgnored`, `TestQuotaMissingHeaders` (none, one, unparsable), `TestQuotaKeptWhenHeadersMissing`, `TestQuotaFrom402`, and `TestQuotaConcurrentReads` (run under `-race`)
- [x] 1.2 The mock simulates the hour: `TestMockQuotaCountsCalls` and `TestMockQuotaDropsOldCalls` in `mock_test.go`

## 2. Status line

- [x] 2.1 The app reads the reading on API replies and shows it right-aligned: `TestQuotaHiddenBeforeReading`, `TestQuotaShownAfterReply`, `TestQuotaResetShownWhenLow` (11 vs 10) in `internal/ui/quota_test.go`
- [x] 2.2 Colours: muted, amber at ≤ 10, red at ≤ 3: `TestQuotaColours` with an ANSI colour profile
- [x] 2.3 The countdown and expiry: `TestQuotaCountsDownAndExpires`
- [x] 2.4 The quota gives way to the undo hint: `TestQuotaDroppedForUndoHint` (60 columns), `TestQuotaDroppedForLongStatus`, and `TestQuotaBesideUndoHint` (120 columns)

## 3. Rate-limit notice

- [x] 3.1 `TestRateLimitNoticeSaysReset` and `TestRateLimitNoticeWithoutReading`

## 4. Docs and verification

- [x] 4.1 `docs/ARCHITECTURE.md`: the quota headers are read (cost 0) and `Service.Quota`; `docs/REQUIREMENTS.md`: the status bar's quota and the 402 notice; `docs/PLAN.md`: a decisions row. Verify by reading them against `proposal.md`
- [x] 4.2 `go test -race ./...`, `go vet ./...`, `gofmt -l .` clean
- [x] 4.3 Build and drive `-mock` in tmux at 120 and 60 columns: the count drops per action, and the undo hint wins on the narrow terminal
