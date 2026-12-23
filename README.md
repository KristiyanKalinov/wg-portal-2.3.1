# WireGuard Portal Custom v1.02

[![Docker Image](https://img.shields.io/docker/v/dielcho/wg-portal-custom?label=Docker%20Hub)](https://hub.docker.com/r/dielcho/wg-portal-custom)
[![Docker Pulls](https://img.shields.io/docker/pulls/dielcho/wg-portal-custom)](https://hub.docker.com/r/dielcho/wg-portal-custom)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE.txt)

**WireGuard Portal Custom** is an enhanced version of [WireGuard Portal v2](https://github.com/h44z/wg-portal), featuring advanced connection history, device diagnostics, disconnect analysis, security alerts, and monitoring capabilities.

This edition extends the original WireGuard Portal with additional tools for administrators who need better visibility into VPN activity, connection problems, and suspicious peer behavior.

## Docker Image

Official custom image:

```bash
docker pull dielcho/wg-portal-custom:v1.02
```

Docker Hub:

https://hub.docker.com/r/dielcho/wg-portal-custom

## Original WireGuard Portal Features

- Web-based WireGuard server management.
- Responsive multi-language interface.
- Dark mode.
- QR code generation for VPN clients.
- Client configuration management.
- Enable and disable VPN peers.
- SQLite, MySQL, MSSQL and PostgreSQL support.
- OAuth and LDAP authentication.
- Passkey support.
- IPv6 support.
- Multiple WireGuard interfaces.
- Multiple backends: wgctrl, MikroTik and pfSense.
- REST API.
- Prometheus metrics.
- Webhook integration.
- Peer expiration management.

## Custom Edition Features

### 1. Connection History

Track VPN peer connection and disconnection events.

- Connection activity history.
- Disconnect timestamps.
- Session duration tracking.
- Disconnect reason classification.
- Historical connection statistics.

### 2. Problem Devices – Top 5

Identify the devices with the most connection problems.

Statistics include:

- Total disconnect count.
- Average session duration.
- Short session count.
- Most frequent disconnect reason.
- Disconnect reason breakdown.
- Last disconnect timestamp.

### 3. Disconnect Reason Detection

The custom implementation identifies several connection problems:

- `endpoint_changed`
- `rapid_endpoint_switch`
- `duplicate_endpoint`
- `mass_disconnect`
- `admin_disabled`
- `ping_timeout`

### 4. Duplicate Endpoint Detection

Detect peers using the same endpoint IP address.

Endpoint comparison ignores the port number and normalizes IPv4 and IPv6 addresses.

### 5. Mass Disconnect Detection

Detect multiple peer disconnections occurring during the same polling cycle.

### 6. Security Alerts and Audit Logging

- High-severity audit events.
- Connection history deletion auditing.
- Duplicate endpoint alerts.
- Mass disconnect alerts.
- Webhook notifications for detected peer problems.

### 7. Prometheus Monitoring

Additional metric:

```text
wireguard_peer_problem_events_total{interface,event_type,reason}
```

Metrics endpoint:

```text
http://localhost:8787/metrics
```

### 8. Activity Panel Improvements

- Collapsible Activity panel.
- Collapsible Top 5 panel.
- Configurable statistics period.
- Reason breakdown.
- CSV export.
- Clickable device rows.
- Detailed API error messages.

### 9. Group Management

Administrators can create, edit, rename and delete peer groups from the web UI.

- Group names support Unicode, including Cyrillic.
- Renaming a group moves all assigned peers to the new name.
- Deleting a group clears the group assignment from its peers.
- Group changes are written to the container log and to the audit log.
- The group name is encoded as UTF-8 before base64url encoding, so non-Latin names work in edit/delete API calls.

## Statistics Configuration

Default configuration:

```yaml
statistics:
  problem_window: 168h
```

Environment variable:

```text
WG_PORTAL_STATISTICS_PROBLEM_WINDOW
```

Supported API statistics periods:

- 24 hours
- 72 hours
- 168 hours
- 720 hours
- Custom periods from 1 to 8760 hours.

## API Endpoints

### Problem Devices

```http
GET /api/v0/peer/iface/{iface}/problems
```

Optional parameter:

```text
?limit=5&hours=168
```

### Clear Connection History

```http
DELETE /api/v0/peer/iface/{iface}/history
```

Administrator privileges required.

The operation generates an audit event.

### Groups

```http
GET    /api/v0/group/all
GET    /api/v0/group/{id}
POST   /api/v0/group/new
PUT    /api/v0/group/{id}
DELETE /api/v0/group/{id}
```

Administrator privileges required. `{id}` is the UTF-8 group name encoded as
base64url (`+` → `.`, `/` → `_`, `=` → `-`). Create, update/rename and delete
operations are logged to the application log and generate audit entries.

## Installation with Docker

Pull the image:

```bash
docker pull dielcho/wg-portal-custom:v1.02
```

For existing installations, preserve your database, configuration, WireGuard access, and persistent volumes when updating the image.

Use your existing Docker Compose configuration and replace the image reference with:

```yaml
image: dielcho/wg-portal-custom:v1.02
```

Start the application:

```bash
docker compose up -d
```

## Development and Testing

Build the application:

```bash
docker compose up --build -d
```

Run Go tests:

```bash
docker run --rm -v "${PWD}:/app" -w /app golang:1.25.7 go test ./internal/app/wireguard ./internal/adapters
```

## Credits and Original Project

This project is based on the original **WireGuard Portal v2** developed by [h44z](https://github.com/h44z/wg-portal).

Original project:

https://github.com/h44z/wg-portal

The original project is distributed under the MIT License.

This Custom Edition maintains attribution to the original project and adds independent modifications and functionality.

## License

MIT License.

See [LICENSE.txt](LICENSE.txt) for details.

---

**WireGuard Portal Custom v1.02**

Enhanced VPN visibility. Better diagnostics. Smarter monitoring.