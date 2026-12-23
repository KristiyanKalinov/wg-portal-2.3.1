# Peer connection history and problem devices

WireGuard Portal records connection changes for every peer. The data feeds two panels in the web UI:

- **Activity** — live connection state and the latest disconnects.
- **Top 5 problematic devices** — a ranked list of peers with repeated disconnects, short sessions and unstable endpoints.

Both panels are collapsible. Their state is stored in the browser (`localStorage`), so it is remembered between reloads.

## Reasons

Each disconnect event stores one of the following reasons:

| Reason | Meaning |
| --- | --- |
| `timeout` | The WireGuard handshake expired without a more specific cause. |
| `endpoint_roaming` | The peer endpoint changed between two polling intervals. |
| `rapid_endpoint_switch` | The endpoint changed twice within two minutes. This often indicates a duplicated/shared key or an unstable roaming client. |
| `duplicate_endpoint` | Two different peers were seen from the same endpoint IP in one polling interval, regardless of the port. |
| `mass_disconnect` | Several peers disconnected in the same polling interval. |
| `admin_disabled` | The peer was disabled by an administrator. These events stay in the history but are excluded from the problem-device ranking. |
| `ping_timeout` | The peer stopped responding to the configured ping check, or no ping address was configured. |

The UI shows human-readable labels for all reasons.

## Problem-device ranking

The ranking is calculated from disconnect events in a configurable time window:

- number of disconnects ("flaps"),
- average session duration,
- number of sessions shorter than five minutes,
- most frequent reason and a per-reason breakdown,
- timestamp and reason of the last disconnect.

The default window is 7 days. It can be changed with `statistics.problem_window` in `config.yaml` or with the `WG_PORTAL_STATISTICS_PROBLEM_WINDOW` environment variable. Values use Go duration syntax, for example `24h`, `168h` or `720h`.

In the UI, the window selector offers 24 hours, 72 hours, 7 days, 30 days and 90 days. The API also accepts an explicit `hours` query parameter.

```http
GET /api/v0/peer/iface/{base64url(iface)}/problems?limit=5&hours=168
```

The interface identifier is base64url-encoded. For example, `wg0` becomes `d2cw`.

Changing the window or opening the panel reloads the report. The CSV icons export the visible Activity table and the problem-device table.

## Resetting the history

An administrator can clear all recorded connection events for one interface:

```http
DELETE /api/v0/peer/iface/{base64url(iface)}/history
```

This clears both the Activity history and the problem-device ranking for that interface. The deletion is written to the audit log with high severity. It cannot be undone.

## Prometheus metrics

The metrics endpoint (`http://localhost:8787/metrics` by default) exposes a counter for recorded problem events:

```text
wireguard_peer_problem_events_total{interface="wg0",event_type="disconnect",reason="timeout"}
```

Labels are `interface`, `event_type` (`disconnect` or `endpoint_change`) and `reason`.

## Webhooks

When a mass disconnect or a duplicate-endpoint collision is detected, the portal publishes a `peer:problem:detected` event. If a webhook URL is configured, the payload uses `entity: "peer_problem"` and `event: "alert"`:

```json
{
  "event": "alert",
  "entity": "peer_problem",
  "identifier": "mass_disconnect",
  "payload": {
    "Interface": "wg0",
    "Reason": "mass_disconnect",
    "Peers": ["peer-a", "peer-b"],
    "Details": "multiple peers disconnected in the same polling interval",
    "DetectedAt": "2026-12-21T10:00:00Z"
  }
}
```
