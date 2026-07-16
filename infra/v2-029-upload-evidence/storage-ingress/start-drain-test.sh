#!/bin/sh
set -eu

[ "${ZAPNA_STORAGE_PORT:-}" = "18333" ] || exit 78
[ "${ZAPNA_STORAGE_DRAIN_PORT:-}" = "19443" ] || exit 78
[ "${ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT:-}" = "2s" ] || exit 78

pid_file=/run/caddy-bin/drain-test.pid
if [ -e "$pid_file" ]; then
  exit 78
fi

umask 077
printf '%s\n' "$$" > "$pid_file"
exec /run/caddy-bin/caddy-unprivileged run --config /etc/caddy/Caddyfile --adapter caddyfile
