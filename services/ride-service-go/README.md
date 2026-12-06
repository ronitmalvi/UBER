# ride-service-go

Ride booking, driver matching and the ride lifecycle. Go + Gin + GORM (PostgreSQL) + Redis GEO.

## Run locally

```bash
docker compose up -d postgres redis   # infra only
cp .env.example .env                  # first time
go run ./cmd/server
```

Or run everything in containers: `docker compose up --build`.

Config comes from `.env` (optional) and environment variables (env wins).

## How a ride flows

```
POST /rides ──► RideRequested ──► DriverService finds nearest free drivers (Redis GEO)
                                   └─ atomically reserves one in Postgres
                                   └─► DriverAssigned ──► ride = DRIVER_ASSIGNED
No free driver? Ride stays REQUESTED; the dispatcher retries every 10s and
cancels it after 5 min ("no drivers available").

DRIVER_ASSIGNED ─arrive─► DRIVER_ARRIVED ─start─► STARTED ─complete─► COMPLETED
      └──────────── cancel (rider or driver) ──────────┘          (RideCompleted)
                         (RideCancelled)
RideCompleted / RideCancelled ──► driver is marked available again.
```

Redis keys: `drivers:available` (matching index, free drivers only) and
`drivers:locations` (last position of every online driver).

## Authentication

Every endpoint except `/health` needs `Authorization: Bearer <access_token>`
from the **user-auth** service (`services/user-auth`). Both services must share
the same `JWT_SECRET`. The rider and driver are taken from the token, never
from the request body.

## API

| Method | Path | Who | Body |
|---|---|---|---|
| GET | `/health` | anyone | |
| POST | `/drivers` | DRIVER | `name, phone, license_number, vehicle_number, vehicle_type (BIKE/AUTO/CAR/SUV)` (once per driver) |
| GET | `/drivers/me` | DRIVER | |
| POST | `/drivers/me/online` | DRIVER | |
| POST | `/drivers/me/offline` | DRIVER | |
| PUT | `/drivers/me/location` | DRIVER | `latitude, longitude` |
| GET | `/drivers/:id` | signed in | public profile (name, vehicle) |
| POST | `/drivers/nearby` | signed in | `latitude, longitude, radius_km` |
| POST | `/rides` | RIDER | `pickup_latitude, pickup_longitude, destination_latitude, destination_longitude` |
| GET | `/rides?status=&limit=` | signed in | own rides (rider) or driven rides (driver) |
| GET | `/rides/:id` | rider or assigned driver | |
| POST | `/rides/:id/arrive` | assigned driver | |
| POST | `/rides/:id/start` | assigned driver | |
| POST | `/rides/:id/complete` | assigned driver | |
| POST | `/rides/:id/cancel` | rider or assigned driver | optional `reason` |

A rider can have only one active ride at a time.
Errors: 400 validation, 401 missing/invalid token, 403 wrong role / not your ride,
404 not found, 409 invalid state change or duplicate.

## Live updates (WebSocket)

Connect to `ws://localhost:8080/ws?token=<access_token>` (or send the
`Authorization: Bearer` header from non-browser clients). Riders and drivers
receive JSON messages `{"type": ..., "data": ...}`:

| type | who gets it | when |
|---|---|---|
| `connected` | the caller | right after connecting; includes `active_ride` (or `null`) so an app can resume after reconnecting |
| `ride.status` | rider and assigned driver | DRIVER_ASSIGNED, DRIVER_ARRIVED, STARTED, COMPLETED, CANCELLED |
| `driver.location` | rider | every driver location update while the driver is on that rider's trip |

The server pings every 25 s and drops connections that stop answering.
Connections are kept in memory, so with more than one ride-service instance
you will need Redis pub/sub (or Kafka) to fan updates out across instances.

## Metrics

`GET /metrics` serves Prometheus metrics: requests and latency per route, ride
state changes, time to find a driver, fares, expired rides, available drivers
and live connections. Set `METRICS_TOKEN` to require a bearer token.
Prometheus config, alert rules and the Grafana dashboard are in
`deployments/monitoring/` at the repo root.

## Try it

Start both services, then run the end-to-end script (PowerShell):

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\smoke-test.ps1
```

## Tests

```bash
go test ./...                                   # unit tests, no infra needed
RUN_INTEGRATION_TESTS=1 go test ./internal/ride/service/ -run Integration   # needs Postgres + Redis
```
