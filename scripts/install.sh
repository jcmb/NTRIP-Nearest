#!/usr/bin/env bash
set -euo pipefail

if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
	echo "Run as root: sudo $0"
	exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

INSTALL_BIN="${INSTALL_BIN:-/usr/local/bin/ntrip-nearest}"
SYSTEMD_UNIT="${SYSTEMD_UNIT:-/etc/systemd/system/ntrip-nearest.service}"
DEFAULTS_FILE="${DEFAULTS_FILE:-/etc/default/ntrip-nearest}"
SERVICE_USER="${SERVICE_USER:-ntrip-nearest}"
BINARY_SRC="${BINARY_SRC:-}"

if [[ -z "$BINARY_SRC" ]]; then
	host_os="$(uname -s | tr '[:upper:]' '[:lower:]')"
	case "$host_os" in
	linux) host_os="linux" ;;
	darwin) host_os="darwin" ;;
	*)
		echo "Unsupported OS: $host_os"
		exit 1
		;;
	esac
	host_arch="$(uname -m)"
	case "$host_arch" in
	x86_64) host_arch="amd64" ;;
	aarch64 | arm64) host_arch="arm64" ;;
	*)
		echo "Unsupported architecture: $host_arch"
		exit 1
		;;
	esac
	candidate="$ROOT/dist/ntrip-nearest-${host_os}-${host_arch}"
	if [[ -f "$candidate" ]]; then
		BINARY_SRC="$candidate"
	else
		BINARY_SRC="$ROOT/dist/ntrip-nearest"
	fi
fi

if [[ ! -f "$BINARY_SRC" ]]; then
	echo "Binary not found at: $BINARY_SRC"
	echo "Build first: ./scripts/build.sh"
	exit 1
fi

if ! id "$SERVICE_USER" &>/dev/null; then
	useradd --system --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
	echo "Created system user: $SERVICE_USER"
fi

install -d -m 755 "$(dirname "$INSTALL_BIN")"
install -m 755 "$BINARY_SRC" "$INSTALL_BIN"

if [[ ! -f "$DEFAULTS_FILE" ]]; then
	cat >"$DEFAULTS_FILE" <<'EOF'
# Extra flags passed to ntrip-nearest.
# Debug logging: EXTRA_OPTS="--verbose=1"
# Wire HTTP dumps (includes sensitive data): EXTRA_OPTS="--verbose=2"
EXTRA_OPTS=
EOF
	chmod 644 "$DEFAULTS_FILE"
fi

install -m 644 "$SCRIPT_DIR/ntrip-nearest.service" "$SYSTEMD_UNIT"

systemctl daemon-reload
systemctl enable ntrip-nearest.service

echo "Installed ${INSTALL_BIN}"
echo "Service user: ${SERVICE_USER}"
echo "Defaults: ${DEFAULTS_FILE}"
echo "Start: systemctl start ntrip-nearest"
echo "Status: systemctl status ntrip-nearest"
echo ""
echo "Firewall: restrict NTRIP port 2101 to trusted clients, e.g.:"
echo "  ufw allow from 10.0.0.0/8 to any port 2101 proto tcp"
echo "Admin UI stays on 127.0.0.1:7009 (localhost only)."
