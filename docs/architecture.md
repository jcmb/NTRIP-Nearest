# Architecture

NTRIP-Nearest runs two network listeners in one process:

1. **NTRIP server** — TCP on the listen address (default `:2101`)
2. **Admin HTTP server** — default `127.0.0.1:7009`

Both share a **registry** that tracks active rover sessions and last-known positions per username.

## High-level flow

```text
Rover client                    NTRIP-Nearest                    Trimble IBSS
     |                                |                                |
     |  GET /.NEAREST + Auth + GGA    |                                |
     |------------------------------->|  GET / (sourcetable)           |
     |                                |------------------------------->|
     |                                |  STR entries                   |
     |                                |<-------------------------------|
     |                                |  select nearest STR            |
     |                                |  GET /MOUNTPOINT + Auth        |
     |                                |------------------------------->|
     |                                |  RTCM stream                   |
     |  RTCM stream                   |<-------------------------------|
     |<-------------------------------|                                |
     |  GGA (periodic)                |  GGA forwarded upstream        |
     |------------------------------->|------------------------------->|
```

## Connection modes

### Nearest mode (`.NEAREST` / `NEAREST`)

Triggered when the client mountpoint matches `.NEAREST` or `NEAREST` (case-insensitive).

1. **Authenticate** — credentials required; missing auth returns 401.
2. **Fetch sourcetable** — `GET /` from IBSS with client credentials.
3. **Wait for GGA** — up to 15 seconds from:
   - `Ntrip-GGA` request header, or
   - First valid `$...GGA` NMEA line on the connection
4. **Select nearest** — haversine distance to each STR lat/lon; skip entries without valid position.
5. **Connect upstream** — `GET /<selected-mountpoint>` with credentials and GGA.
6. **Relay** — upstream RTCM to client; client GGA to upstream.
7. **Reselect** — if rover moves more than 2 km from the position at selection time and a different mountpoint would be nearest, reconnect upstream to the new base.

The canonical sourcetable mount name is `.NEAREST`; both `.NEAREST` and `NEAREST` are accepted on connect.

### Pass-through mode

Any mountpoint that is not a virtual nearest alias is forwarded to IBSS:

- Same request path (e.g. `/BASE1`)
- Client headers forwarded upstream (except hop-by-hop)
- `Authorization` built from client credentials if not already present
- Bidirectional stream: upstream RTCM to client, client GGA to upstream

### Sourcetable (`GET /` or `GET /?...`)

1. Fetch sourcetable from IBSS (optional query filters `auth=1` and `match=STR` are stripped before upstream).
2. Remove any existing `STR;NEAREST` / `STR;.NEAREST` lines from upstream body.
3. Append a synthetic `STR;.NEAREST;...` line.
4. Return merged sourcetable to the client.

If the client credentials are accepted by IBSS (authorized streams in the response), the `.NEAREST` STR lat/lon fields reflect that user's last known position from prior sessions. Otherwise lat/lon are `0;0`.

## Nearest-base selection

Implemented in `internal/selection/nearest.go`:

- Distance: haversine via `github.com/peinser/go-ntrip`
- STR entries whose **Identifier** is a Trimble serial (`NNNNLNNNNN`, e.g. `5346K47153`) and appears in the username (case-insensitive) are excluded
- STR entries without valid lat/lon (including `0;0`) are skipped
- Mountpoints within 0.5 m of the minimum distance are treated as tied
- Tie-break at the same position: **CMRx** preferred over **RTCM 3**, then other formats

## Header forwarding

Client headers are merged for upstream requests except:

- `Host`, `Connection`, hop-by-hop headers (`Transfer-Encoding`, `Upgrade`, etc.)
- `Authorization` added from parsed Basic auth if not sent by client
- `Ntrip-Version: Ntrip/2.0` and `User-Agent` defaults applied when missing

Overrides (e.g. refreshed `Ntrip-GGA`) win over client headers.

## Components

| Package | Role |
|---------|------|
| `cmd/ntrip-nearest` | Flags, logging, graceful shutdown |
| `internal/server` | Accept loop, mode routing, streaming, reselection |
| `internal/upstream` | TCP dial, HTTP GET, stream relay, auth checks |
| `internal/ntrip` | Parse client NTRIP requests, write responses |
| `internal/nmea` | GGA detection and parsing |
| `internal/selection` | Nearest mountpoint algorithm |
| `internal/registry` | `RoverState` per session; `UserPosition` per username |
| `internal/admin` | HTML dashboard and `/api/rovers` JSON |
| `internal/config` | Default addresses, timeouts, distances |

## Concurrency

- One goroutine per accepted TCP connection
- Nearest sessions use a mutex around upstream stream swaps during reselection
- Registry uses `sync.RWMutex` for session and position maps

## Dependencies

- **github.com/peinser/go-ntrip** — sourcetable parse, GGA validation, distance calculation
