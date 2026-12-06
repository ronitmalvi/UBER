# Monitoring: Prometheus + Grafana

Both services expose metrics at `GET /metrics`:

- ride-service on http://localhost:8080/metrics
- user-auth on http://localhost:4000/metrics

Prometheus collects them every 15 s and evaluates `alerts.yml`. Grafana draws the
**Uber Backend** dashboard from Prometheus. No Docker needed: both run as normal
Windows programs.

## What is measured

| Metric | Service | Meaning |
|---|---|---|
| `http_requests_total{method,route,status}` | both | requests by route template and status code |
| `http_request_duration_seconds` | both | latency histogram per route |
| `ride_status_changes_total{status}` | ride | rides reaching DRIVER_ASSIGNED / ARRIVED / STARTED / COMPLETED / CANCELLED |
| `ride_time_to_assign_seconds` | ride | booking → driver assigned |
| `ride_completed_fare` | ride | final fares of completed rides |
| `ride_expired_total` | ride | rides cancelled because no driver was found in time |
| `drivers_available` | ride | free drivers right now (-1 = Redis unreachable) |
| `websocket_connections` | ride | open live-update connections |
| `auth_events_total{action,result}` | auth | register / login / refresh / logout, success or failure |
| `process_*`, `go_*`, `nodejs_*` | both | CPU, memory, runtime |

## Alerts (`alerts.yml`)

ServiceDown · HighErrorRate (>5% 5xx) · SlowRequests (p95 > 1 s) ·
SlowDriverAssignment (p95 > 60 s) · RidesExpiring · DriverIndexUnavailable ·
LoginFailureSpike. See them at http://localhost:9090/alerts.
Test the rules with `promtool test rules alerts_test.yml`.

## Run on Windows

1. **Prometheus**: download the `windows-amd64` zip from
   https://prometheus.io/download/ and extract it, e.g. to `C:\tools\prometheus`.
   Then:
   ```powershell
   cd D:\Projects\Uber-backend\UBER\deployments\monitoring
   C:\tools\prometheus\prometheus.exe --config.file=prometheus.yml
   ```
   Open http://localhost:9090/targets: `ride-service` and `user-auth` should be **UP**
   (start both services first).

2. **Grafana**: install from https://grafana.com/grafana/download?platform=windows
   (the installer runs it as a Windows service). Open http://localhost:3000 and
   log in with `admin` / `admin` (it asks you to set a new password).

3. **Connect and import** (one time):
   - Connections → Data sources → Add data source → **Prometheus** →
     URL `http://localhost:9090` → **Save & test**.
   - Dashboards → New → **Import** → upload `grafana/dashboards/uber-backend.json`
     → choose the Prometheus data source → Import.

   (Or copy the files in `grafana/provisioning/` into Grafana's
   `conf/provisioning/` folders to set both up automatically.)

4. Run the smoke test to create some traffic, then watch the dashboard fill.

## Protecting /metrics

Set `METRICS_TOKEN` in both services' `.env`, then uncomment the
`authorization` blocks in `prometheus.yml` with the same value. Leave it empty
for local development.
