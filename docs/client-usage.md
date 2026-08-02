# Client usage

Rover clients connect to NTRIP-Nearest as they would to any NTRIP caster. Use your proxy hostname and port instead of IBSS directly.

## Connection modes

### Automatic nearest base (`.NEAREST`)

Use mountpoint `.NEAREST` or `NEAREST` (case-insensitive).

**Requirements:**

- Valid Trimble IBSS credentials (same as direct IBSS login)
- GGA position within 15 seconds of connect:
  - `Ntrip-GGA` HTTP header (NTRIP 2.0), or
  - NMEA GGA sentences on the TCP connection

**Behavior:**

- Proxy selects nearest authorized STR from IBSS sourcetable
- Streams corrections from that mountpoint
- Forwards your GGA upstream
- Reselects if you move more than 2 km and another base becomes nearest

**NTRIP URL format:**

```text
ntrip://USERNAME:PASSWORD@proxy.example.com:2101/.NEAREST
```

**NTRIP 2.0 HTTP example:**

```http
GET /.NEAREST HTTP/1.1
Host: proxy.example.com:2101
Ntrip-Version: Ntrip/2.0
User-Agent: NTRIP Client
Authorization: Basic <base64(user:pass)>
Ntrip-GGA: $GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*47
```

### Specific mountpoint (pass-through)

Connect to any IBSS mountpoint name as usual:

```text
ntrip://USERNAME:PASSWORD@proxy.example.com:2101/BASE_MOUNT_NAME
```

The proxy forwards the connection to IBSS with the same path and relays RTCM and GGA. No nearest selection is performed.

### Sourcetable

Request the caster list:

```http
GET / HTTP/1.1
Host: proxy.example.com:2101
Ntrip-Version: Ntrip/2.0
Authorization: Basic <base64(user:pass)>
```

Response includes all upstream STR entries plus:

```text
STR;.NEAREST;Nearest Base Auto;CMRx;;2;GPS;;USA;<lat>;<lon>;1;0;NTRIP-Nearest;none;B;N;500;Auto-select nearest base
```

Lat/lon in the `.NEAREST` line:

- Last known position for the authenticated user (if IBSS accepted credentials and returned authorized streams)
- `0;0` if no position stored or credentials not accepted

Query parameters `auth=1` and `match=STR` on sourcetable URLs are stripped before the upstream IBSS request.

## NTRIP version support

- **NTRIP 1.0** — ICY responses, no chunked encoding to client
- **NTRIP 2.0** — HTTP/1.1 responses, chunked encoding for correction streams

Detection is based on the client request line (HTTP version present = NTRIP 2.0).

## Typical rover workflow

1. (Optional) `GET /` to discover mountpoints including `.NEAREST`
2. `GET /.NEAREST` with credentials and initial GGA
3. Receive RTCM stream
4. Continue sending GGA at rover update rate (proxy forwards upstream)

## Errors

| Response | Meaning |
|----------|---------|
| 401 Unauthorized | Missing or rejected credentials (nearest mode) |
| 404 No base station found | No STR with valid position in authorized sourcetable |
| 502 Bad Gateway | Upstream IBSS unreachable or sourcetable error |
| GGA timeout (connection closed) | No valid GGA within 15 seconds |

NTRIP 1.0 auth failure may return `ERROR - Bad Password` instead of HTTP 401.

## Testing with curl

Sourcetable (may show binary/plain sourcetable text):

```bash
curl -v --user 'USER:PASS' 'http://proxy:2101/'
```

Note: full stream testing requires an NTRIP-aware client; raw curl to a mountpoint leaves a long-lived connection.

## Position in sourcetable vs live session

- **Sourcetable `.NEAREST` lat/lon** — last GGA recorded for that username across sessions (when auth succeeds)
- **Live stream** — uses current GGA for selection and reselection; updates stored position as GGA arrives
