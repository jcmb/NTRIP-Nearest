# Deployment

## Requirements

- Linux (recommended for production) or macOS for development
- Network access to `ibss.trimbleos.com:2101` (or your upstream caster)
- Port 2101 reachable by rover clients (if not using localhost only)

## Build

From the repository root:

```bash
./scripts/build.sh
```

Output:

- `dist/ntrip-nearest-linux-amd64`
- `dist/ntrip-nearest-linux-arm64`

Optional macOS binaries:

```bash
./scripts/build.sh --all
# also dist/ntrip-nearest-darwin-amd64, dist/ntrip-nearest-darwin-arm64
```

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `OUT_DIR` | `./dist` | Binary output directory |
| `BUILD_ALL` | — | Set to `1` (or use `--all`) to also build darwin amd64/arm64 |

## Install (systemd)

```bash
./scripts/build.sh
sudo ./scripts/install.sh
sudo systemctl start ntrip-nearest
sudo systemctl status ntrip-nearest
```

The install script:

1. Creates system user `ntrip-nearest` (no login shell, no home)
2. Installs binary to `/usr/local/bin/ntrip-nearest`
3. Installs `/etc/systemd/system/ntrip-nearest.service`
4. Creates `/etc/default/ntrip-nearest` if missing
5. Enables the systemd unit

Override paths with environment variables when running install:

```bash
sudo INSTALL_BIN=/opt/bin/ntrip-nearest ./scripts/install.sh
```

## systemd service

The unit runs as unprivileged `ntrip-nearest` with hardening options:

- `NoNewPrivileges`, `PrivateTmp`, `ProtectSystem=strict`, `ProtectHome`
- Kernel and cgroup protection, `RestrictAddressFamilies=AF_INET AF_INET6`
- Admin bound to localhost via `ExecStart`

Default command:

```text
/usr/local/bin/ntrip-nearest --admin 127.0.0.1:7009 ${EXTRA_OPTS}
```

Manage the service:

```bash
sudo systemctl start ntrip-nearest
sudo systemctl stop ntrip-nearest
sudo systemctl restart ntrip-nearest
sudo journalctl -u ntrip-nearest -f
```

## Firewall

NTRIP defaults to `:2101` on all interfaces. Restrict access to trusted rover networks.

**ufw example** — allow only an internal subnet:

```bash
sudo ufw allow from 10.0.0.0/8 to any port 2101 proto tcp
sudo ufw deny 2101/tcp
```

**firewalld example**:

```bash
sudo firewall-cmd --permanent --add-rich-rule='rule family="ipv4" source address="10.0.0.0/8" port protocol="tcp" port="2101" accept'
sudo firewall-cmd --reload
```

The admin UI on port 7009 should remain localhost-only; do not expose it without additional access control.

## Manual install (without script)

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin ntrip-nearest
sudo install -m 755 dist/ntrip-nearest /usr/local/bin/ntrip-nearest
sudo install -m 644 scripts/ntrip-nearest.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now ntrip-nearest
```

## Upgrades

```bash
./scripts/build.sh
sudo install -m 755 dist/ntrip-nearest /usr/local/bin/ntrip-nearest
sudo systemctl restart ntrip-nearest
```

Or re-run `sudo ./scripts/install.sh` after building.

## Health checks

- **Process:** `systemctl is-active ntrip-nearest`
- **NTRIP:** sourcetable request to `host:2101` — expect `SOURCETABLE` or HTTP 200 with `STR;` lines and `STR;.NEAREST;`
- **Admin:** `curl -s http://127.0.0.1:7009/api/rovers`

## Logs

Structured text logs to stdout (journald when using systemd):

```bash
sudo journalctl -u ntrip-nearest -f
```

Do not set `--verbose=2` in `EXTRA_OPTS` for production; see [Configuration](configuration.md).

## Troubleshooting

| Symptom | Check |
|---------|--------|
| 401 on `.NEAREST` | Valid IBSS username/password; credentials required for nearest mode |
| GGA timeout | Rover sending GGA via `Ntrip-GGA` header or NMEA within 15 s |
| No base found | Sourcetable has STR entries with valid lat/lon near rover |
| Upstream 502 | Outbound connectivity to upstream host/port; DNS |
| Admin not reachable | Binding is `127.0.0.1:7009`; use SSH tunnel or local curl |
| Permission errors after hardening | Service runs as `ntrip-nearest`; binary must be readable/executable |
