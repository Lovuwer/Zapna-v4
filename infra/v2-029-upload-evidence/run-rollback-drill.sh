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

exec /usr/local/bin/upload-rollback-drill "$@"
