# Development notes — connection history, problem devices and alerts

These notes describe the local changes made to WireGuard Portal 2.3.1 in `C:\wg-portal\wg-portal-2.3.1`. They are intended for future maintenance of the activity panel and disconnect statistics.

## Goal

Track why VPN peers disconnect, detect duplicated-key/session patterns and surface the most problematic devices in the UI. The original UI showed no data because the statistics query failed at runtime, not because the feature was absent.

## Root cause of the empty Top 5 panel

The container log contained GORM scan errors:

```text
sql: Scan error on column index 8, name "last_disconnect_at": unsupported Scan, storing driver.Value type string into type *time.Time
```

A similar error occurred for `AVG(...)`, which returns a floating-point value but was scanned into `int64`. The query used a correlated subquery with `ORDER BY ... LIMIT 1` and JSON `LIKE` matching, which was also unsafe across SQLite/MySQL/Postgres/MSSQL.

## Current design

### Database and aggregation

`internal/adapters/database_peer_problems.go` no longer relies on dialect-specific SQL for ranking. It selects disconnect events for the configured window and aggregates them in Go:

- disconnect count,
- average duration (only sessions with a positive duration),
- short-session count (`0 < duration < 300` seconds),
- per-reason counters,
- most frequent reason,
- last disconnect timestamp and reason.

Events with reason `admin_disabled` are excluded from the ranking but kept in the raw history. At most 20,000 events are scanned per report.

`parseDbTimestamp` handles the string timestamps returned by the SQLite driver as well as RFC3339 values.

### Configurable window

`internal/config/config.go` adds:

```yaml
statistics:
  problem_window: 168h
```

Environment variable: `WG_PORTAL_STATISTICS_PROBLEM_WINDOW`.

The API accepts `?hours=24`, `72`, `168`, `720` or any value from 1 to 8760. Invalid values fall back to the configured default.

### Reason detection

`internal/app/wireguard/statistics.go` and `statistics_events.go` implement:

- endpoint change detection between polls,
- rapid endpoint switching inside a two-minute window,
- duplicate endpoint detection by IP address only — the port is ignored,
- mass disconnect detection when several peers drop in the same poll,
- `admin_disabled` reason when the peer is disabled in the portal,
- `ping_timeout` reason when ping checks are disabled or no ping address is configured.

Endpoint matching uses `net.SplitHostPort`, strips IPv6 brackets and zones, and normalizes whitespace.

### Audit and alerts

- `DELETE /peer/iface/{iface}/history` publishes `audit:statistics:changed`.
- `internal/app/audit/recorder.go` stores the event with high severity.
- Mass disconnect and duplicate endpoint detections publish `peer:problem:detected`.
- `internal/app/webhooks/manager.go` sends those as webhook payloads with `entity: "peer_problem"` and `event: "alert"`.

### Prometheus

`internal/adapters/metrics.go` adds:

```text
wireguard_peer_problem_events_total{interface,event_type,reason}
```

`StatisticsMetricsServer` was extended with `RecordPeerProblemEvent`; every event with a non-empty reason increments the counter.

### Frontend

`frontend/src/components/ActivityPanel.vue`:

- collapsible Activity and Top 5 panels, remembered in `localStorage`,
- statistics window selector,
- most frequent reason and reason breakdown columns,
- CSV export for both tables,
- clickable problem-device rows that open `PeerViewModal`,
- explicit error messages instead of showing "No disconnects recorded yet." for API failures.

`frontend/src/views/InterfaceView.vue` remembers the collapsed state of the interface-status panel.

`frontend/src/helpers/utils.js` contains labels for the new reasons.

## API changes

| Endpoint | Change |
| --- | --- |
| `GET /api/v0/peer/iface/{iface}/problems` | Added optional `hours`; response now includes `MostFrequentReason`, `MostFrequentReasonCount` and `ReasonCounts`. |
| `DELETE /api/v0/peer/iface/{iface}/history` | Admin-only; clears all connection events for the interface and writes an audit entry. |

Swagger annotations for both endpoints were added and `make codegen` now runs `go run ./cmd/api_build_tool` instead of the obsolete `internal/server/docs` command. Generated assets live in `internal/app/api/core/assets/doc/` and `docs/documentation/rest-api/swagger.yaml`.

`internal/app/api/v1/models/models_peer_problem.go` was unused and removed.

## Tests

Added:

- `internal/app/wireguard/statistics_events_test.go` — reason classification and mass-disconnect thresholds.
- `internal/app/wireguard/statistics_detection_test.go` — endpoint normalization and duplicate-peer detection.
- `internal/adapters/database_peer_problems_test.go` — aggregation, reason counts, window filtering and `admin_disabled` exclusion.

Run tests on Linux/Docker. The local Windows environment has no Go toolchain and the local `node_modules` binaries are Linux-only.

```powershell
docker compose up --build -d
docker run --rm -v "${PWD}:/app" -w /app golang:1.25.7 go test ./internal/app/wireguard ./internal/adapters
```

## Verification

After rebuilding the container:

```powershell
docker compose up --build -d
$base = "http://localhost:8888/api/v0"
$headers = @{ Authorization = "Bearer <admin-api-token>" }
Invoke-RestMethod "$base/peer/iface/d2cw/problems?limit=5&hours=168" -Headers $headers
```

`d2cw` is the base64url encoding of `wg0`. The metrics counter is available at `http://localhost:8787/metrics`.

## Build notes

- Frontend source is not enough for a local Go build: `internal/app/api/core/frontend-dist` is generated by the Dockerfile and is gitignored.
- `docker compose up --build -d` is the reliable build path on this machine.
- `curl.exe -I http://localhost:8888` should return `HTTP/1.1 200 OK`.
- After frontend changes, use `Ctrl+F5` in the browser to bypass the cached bundle.
