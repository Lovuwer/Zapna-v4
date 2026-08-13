#!/bin/sh
set -eu

. /usr/local/lib/zapna-file-secret.lib
. /usr/local/lib/zapna-core-runtime-environment.lib

load_zapna_database_environment /run/secrets/postgres_app_password || {
  printf '%s\n' "Postgres app password secret is invalid" >&2
  exit 78
}

exec /usr/local/bin/staff-provision
