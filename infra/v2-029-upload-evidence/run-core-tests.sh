#!/bin/sh
set -eu

. /usr/local/lib/zapna-file-secret.lib
. /usr/local/lib/zapna-provider-environment.lib
. /usr/local/lib/zapna-core-runtime-environment.lib
load_zapna_database_environment /run/secrets/postgres_app_password || {
  printf '%s\n' "Postgres app password secret is invalid" >&2
  exit 78
}

load_zapna_upload_provider_environment /run/secrets/upload_provider_environment || {
  printf '%s\n' "Provider environment secret is invalid" >&2
  exit 78
}

if [ -n "${ZAPNA_TEST_TERMINAL_EVENT:-}" ]; then
  case "$ZAPNA_TEST_TERMINAL_EVENT" in
    Test*[!A-Za-z0-9_]*)
      printf '%s\n' "Go test terminal event selector is invalid" >&2
      exit 78
      ;;
    Test*) ;;
    *)
      printf '%s\n' "Go test terminal event selector is invalid" >&2
      exit 78
      ;;
  esac
  umask 077
  terminal_event_status=$(mktemp)
  trap 'rm -f "$terminal_event_status"' EXIT HUP INT TERM
  (
    test_status=0
    go test -tags=integration "$@" -count=1 || test_status=$?
    printf '%s\n' "$test_status" >"$terminal_event_status"
  ) | awk -v expected="$ZAPNA_TEST_TERMINAL_EVENT" '
    index($0, "\"Test\":\"" expected "\"") &&
      ($0 ~ /\"Action\":\"pass\"/ || $0 ~ /\"Action\":\"skip\"/) { print }
  '
  test_status=$(cat "$terminal_event_status")
  exit "$test_status"
fi

exec go test -tags=integration "$@" -count=1
