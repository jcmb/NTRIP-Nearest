# Security

NTRIP-Nearest is a network proxy handling credentials and precise location data. Plan deployment accordingly.

## Network exposure

| Listener | Default | Risk |
|----------|---------|------|
| NTRIP `:2101` | All interfaces | Credential relay, upstream abuse, DoS |
| Admin `127.0.0.1:7009` | Localhost only | Unauthenticated session and position data |

**Recommendations:**

- Firewall NTRIP to trusted rover subnets (see [Deployment](deployment.md))
- Keep admin on localhost; use SSH to view `http://127.0.0.1:7009/`
- Do not bind admin to `0.0.0.0` without additional access control
- Run on a private network or VPN; NTRIP traffic is not encrypted by default

## Transport encryption

The proxy uses plain TCP for:

- Rover ↔ NTRIP-Nearest
- NTRIP-Nearest ↔ IBSS

Basic authentication and GGA positions traverse the network in cleartext. Use VPN or network isolation where untrusted paths exist.

## Authentication model

- **Nearest mode** — requires client credentials; rejected locally if missing
- **Pass-through and sourcetable** — credentials forwarded to IBSS; authorization enforced by upstream
- **Admin UI** — no authentication; anyone who can reach the admin port can read active rover data

IBSS validates credentials. The proxy does not store or manage user accounts.

## Position privacy

Last-known positions are stored in memory keyed by username (case-insensitive).

- Embedded in `.NEAREST` sourcetable STR only when IBSS accepts credentials and returns authorized streams
- Not embedded for failed auth or empty sourcetable responses
- Cleared when the process restarts (no persistent database)

Positions and usernames appear in Info-level logs (lat/lon, mountpoint). Restrict log access.

## Logging

| `--verbose` | Risk |
|-------------|------|
| 0 | Info logs include username, client IP, coordinates |
| 1 | Debug logs; `Authorization` redacted in `request` fields |
| 2 | Wire dumps include raw HTTP bytes; **credentials may appear in logs** |

Never use `--verbose=2` in production `EXTRA_OPTS`. Treat level 2 as credential-exposing debug.

## systemd hardening

The provided unit file includes:

- Dedicated `ntrip-nearest` user (non-root)
- `NoNewPrivileges`, `PrivateTmp`, `ProtectSystem=strict`, `ProtectHome`
- Restricted address families and SUID/SGID restrictions

`MemoryDenyWriteExecute` is intentionally omitted (incompatible with Go runtimes).

Re-run `scripts/install.sh` after upgrades to keep the unit file current.

## Abuse and resource limits

The proxy does not currently enforce:

- Global connection limits
- Per-IP rate limits
- Maximum sourcetable body size
- TTL on stored user positions

A hostile client can open many connections or send large headers (header lines capped at 64 KB per line). Mitigate with firewall, reverse-proxy limits, or future application limits.

Pass-through mode can relay traffic to IBSS using your server's trusted IP; restrict who can connect to `:2101`.

## Header forwarding

Most client HTTP headers are forwarded upstream. Hop-by-hop headers are stripped. Clients cannot override `Host` on the upstream wire (set from upstream config).

Avoid exposing the proxy to untrusted Internet clients without network-level controls.

## Upstream trust

The proxy trusts IBSS sourcetable content for mountpoint names and positions used in nearest selection. Compromised or spoofed upstream data could affect mountpoint choice within authorized streams.

## Security checklist

- [ ] Firewall `:2101` to rover networks only
- [ ] Admin on `127.0.0.1:7009` only
- [ ] Service runs as `ntrip-nearest`, not root
- [ ] `EXTRA_OPTS` does not include `--verbose=2`
- [ ] Journald / log files restricted to administrators
- [ ] VPN or private network for rover connectivity
- [ ] Regular binary updates from trusted builds

## Reporting issues

Report security vulnerabilities through the repository's preferred private channel (issue tracker or maintainer contact).
