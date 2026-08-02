# Configuration

All settings are command-line flags. There is no config file; production overrides use systemd environment or `/etc/default/ntrip-nearest` (see [Deployment](deployment.md)).

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--listen` | `0.0.0.0:2101` | NTRIP TCP listen address (`:2101` is treated as `0.0.0.0:2101` on IPv4) |
| `--admin` | `127.0.0.1:7009` | Admin HTTP listen address |
| `--upstream-host` | `ibss.trimbleos.com` | Upstream caster hostname |
| `--upstream-port` | `2101` | Upstream caster port |
| `--verbose` | `0` | Log verbosity (see below) |

Run `ntrip-nearest -help` for the full list.

## Built-in constants

These are not exposed as flags (defined in `internal/config`):

| Setting | Value | Description |
|---------|-------|-------------|
| Virtual mount | `.NEAREST` | Canonical sourcetable STR name |
| GGA timeout | 15 s | Wait for position before nearest selection |
| Reselect distance | 2000 m | Rover movement threshold for base change |
| User-Agent | `NTRIP-Nearest/1.0` | Default upstream User-Agent |

## Listen addresses

### NTRIP (`--listen`)

- `0.0.0.0:2101` — all IPv4 interfaces (default)
- `:2101` — shorthand; bound as `0.0.0.0:2101` (explicit IPv4, not IPv6-only)
- `127.0.0.1:2101` — localhost only
- `[::]:2101` — IPv6 only (use when you need IPv6 explicitly)

Use firewall rules to restrict who can reach NTRIP in production.

### Admin (`--admin`)

- Default `127.0.0.1:7009` — localhost only
- Binding to `0.0.0.0:7009` exposes the unauthenticated admin UI to the network; avoid unless protected elsewhere

## Logging verbosity (`--verbose`)

| Level | Usage | What is logged |
|-------|-------|----------------|
| 0 | (default) | Info: connections, mode, mountpoints, lat/lon at Info |
| 1 | `-verbose` or `-verbose=1` or `-verbose 1` | Debug: redacted HTTP requests, upstream dial details, per-line client data |
| 2 | `-verbose=2` or `-verbose 2` | Debug plus **wire** dumps (raw HTTP bytes on the wire) |

**Warning:** Level 2 can log credential material in Base64 on the wire. Use only for short-lived debugging, never in production systemd defaults.

Authorization headers in `request` log fields are redacted (`user:***`); wire dumps at level 2 are not redacted.

## Upstream URL

Upstream is always plain TCP HTTP to:

```text
http://<upstream-host>:<upstream-port>
```

TLS is not implemented; use network segmentation or a TLS wrapper if required.

## Production overrides via systemd

`/etc/default/ntrip-nearest`:

```bash
# Optional extra flags
EXTRA_OPTS="--listen :2101 --upstream-host ibss.trimbleos.com"

# Debug (not recommended in production)
# EXTRA_OPTS="-verbose"
```

The systemd unit always passes `--admin 127.0.0.1:7009`; override with care if you add `--admin` in `EXTRA_OPTS` (later flags depend on how the binary parses duplicates).

## Examples

Local development with debug logging:

```bash
go run ./cmd/ntrip-nearest -verbose
```

Listen only on localhost, custom upstream:

```bash
ntrip-nearest --listen 127.0.0.1:2101 --upstream-host ibss.trimbleos.com --upstream-port 2101
```

Wire-level debugging:

```bash
ntrip-nearest -verbose 2
```
