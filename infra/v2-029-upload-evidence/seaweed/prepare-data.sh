#!/bin/sh
set -eu

umask 077
mkdir -p /data/master
chmod 0700 /data/master

exec /entrypoint.sh "$@"
