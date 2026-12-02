#!/usr/bin/env bash
set -euo pipefail

SERVICE_NAME="quote"
BINARY_PATH="/usr/local/bin/quote"
UNIT_PATH="/etc/systemd/system/${SERVICE_NAME}.service"
SERVICE_USER="quote"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

if [[ "${EUID}" -ne 0 ]]; then
	SUDO="sudo"
else
	SUDO=""
fi

echo "==> Building ${SERVICE_NAME}"
cd "${PROJECT_DIR}"
CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "${PROJECT_DIR}/${SERVICE_NAME}" .

echo "==> Installing binary to ${BINARY_PATH}"
${SUDO} install -Dm0755 "${PROJECT_DIR}/${SERVICE_NAME}" "${BINARY_PATH}"

echo "==> Creating system user ${SERVICE_USER}"
if ! id -u "${SERVICE_USER}" >/dev/null 2>&1; then
	${SUDO} useradd --system --no-create-home --shell /usr/sbin/nologin "${SERVICE_USER}"
fi

echo "==> Installing systemd unit to ${UNIT_PATH}"
${SUDO} install -Dm0644 "${SCRIPT_DIR}/${SERVICE_NAME}.service" "${UNIT_PATH}"

echo "==> Enabling and starting ${SERVICE_NAME}"
${SUDO} systemctl daemon-reload
${SUDO} systemctl enable "${SERVICE_NAME}"
${SUDO} systemctl restart "${SERVICE_NAME}"

echo "==> Service status"
${SUDO} systemctl --no-pager --full status "${SERVICE_NAME}" || true

echo
echo "Done. Try: curl http://localhost:8080/api/v1/quotes/random"
