#!/bin/sh
set -eu

pid_file=/run/caddy-bin/drain-test.pid
if [ ! -f "$pid_file" ]; then
  exit 0
fi
IFS= read -r pid < "$pid_file"
case "$pid" in
  ''|*[!0-9]*) exit 78 ;;
esac
kill "$pid" 2>/dev/null || true
attempt=0
while kill -0 "$pid" 2>/dev/null; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 100 ]; then
    exit 1
  fi
  sleep 0.1
done
rm -f "$pid_file"
