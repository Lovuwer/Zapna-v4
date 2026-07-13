#!/bin/sh
set -eu

umask 077
cp /usr/bin/caddy /run/caddy-bin/caddy-unprivileged
chmod 0500 /run/caddy-bin/caddy-unprivileged

exec /run/caddy-bin/caddy-unprivileged "$@"
