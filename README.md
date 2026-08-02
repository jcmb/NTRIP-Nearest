# NTRIP-Nearest

NTRIP-Nearest is an NTRIP proxy that sits in front of Trimble IBSS (`ibss.trimbleos.com:2101`). Rover clients connect to the proxy instead of IBSS directly. The proxy adds a virtual mountpoint **`.NEAREST`** that automatically selects and streams corrections from the nearest authorized base station, while other mountpoints pass through unchanged.

**Current version:** 1.0.13

## Features

- Virtual mountpoints `.NEAREST` and `NEAREST` (case-insensitive) for automatic nearest-base selection
- Pass-through streaming for any other IBSS mountpoint
- Sourcetable merge: upstream IBSS sourcetable plus a `.NEAREST` STR entry
- GGA-driven selection with haversine distance; tie-break prefers **CMRx** then **RTCM 3**
- Automatic reselection when the rover moves more than 2 km and a different base becomes nearest
- Per-user last-known position stored (case-insensitive username) for sourcetable display
- Admin web UI and JSON API for active rover sessions
- Structured logging with optional debug and wire-level verbosity

## Quick start (development)

Requires Go 1.26+.

```bash
git clone https://github.com/gkirk/NTRIP-Nearest.git
cd NTRIP-Nearest
go run ./cmd/ntrip-nearest
```

By default:

| Service | Address | Notes |
|---------|---------|-------|
| NTRIP | `0.0.0.0:2101` | All IPv4 interfaces |
| Admin UI | `127.0.0.1:7009` | Localhost only |
| Upstream | `ibss.trimbleos.com:2101` | Trimble IBSS |

Connect a rover to mountpoint `.NEAREST` or `NEAREST` with valid IBSS credentials. The proxy waits up to 15 seconds for a GGA position (header or NMEA line), selects the nearest base, and relays RTCM.

## Documentation

| Document | Description |
|----------|-------------|
| [Architecture](docs/architecture.md) | Request flows, components, selection logic |
| [Configuration](docs/configuration.md) | Flags, defaults, logging levels |
| [Deployment](docs/deployment.md) | Build, install, systemd, firewall |
| [Client usage](docs/client-usage.md) | Rover connection examples |
| [Security](docs/security.md) | Hardening and operational security |

## Build

```bash
./scripts/build.sh              # linux amd64 + linux arm64 -> dist/
./scripts/build.sh --all        # also darwin amd64 + darwin arm64
```

Binaries embed the version from the `VERSION` file.

## Production install

```bash
./scripts/build.sh
sudo ./scripts/install.sh
sudo systemctl start ntrip-nearest
```

See [Deployment](docs/deployment.md) for systemd hardening, firewall guidance, and `/etc/default/ntrip-nearest` options.

## Rover connection summary

| Mountpoint | Behavior |
|------------|----------|
| `.NEAREST` / `NEAREST` | Auth required; nearest-base auto-selection |
| Any other IBSS mount | Pass-through to upstream with same path |
| `GET /` | Sourcetable from IBSS plus `.NEAREST` STR entry |

Example NTRIP URL:

```text
ntrip://username:password@your-server:2101/.NEAREST
```

## Admin UI

When running locally:

- **Dashboard:** http://127.0.0.1:7009/
- **JSON API:** http://127.0.0.1:7009/api/rovers

The admin interface shows connected rovers, mountpoints, positions, and distances. It has no built-in authentication; keep it bound to localhost in production.

## Testing

```bash
go test ./...
```

## Project layout

```text
cmd/ntrip-nearest/     Main entry point
internal/admin/        Admin HTTP UI and API
internal/config/       Defaults and configuration
internal/nmea/         GGA parsing
internal/ntrip/        NTRIP HTTP request/response handling
internal/registry/     Active sessions and per-user positions
internal/selection/    Nearest-base algorithm
internal/server/       NTRIP connection handling
internal/upstream/     IBSS TCP/HTTP client
scripts/               build.sh, install.sh, systemd unit
```

## License

See repository license file if present.
