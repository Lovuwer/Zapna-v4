#!/bin/sh
set -eu

. /usr/local/lib/zapna-file-secret.lib
. /usr/local/lib/zapna-provider-environment.lib
database_password=$(read_bounded_file_secret /run/secrets/postgres_app_password 32 128) || {
  printf '%s\n' "Postgres app password secret is invalid" >&2
  exit 78
}
export ZAPNA_TEST_DATABASE_URL="postgres://zapna_v2029_test:${database_password}@postgres:5432/zapna_v2029_test?sslmode=disable"
unset database_password

read_upload_provider_environment /run/secrets/upload_provider_environment || {
  printf '%s\n' "Provider environment secret is invalid" >&2
  exit 78
}
export ZAPNA_TEST_S3_BUCKET=$upload_provider_bucket
export ZAPNA_TEST_S3_KMS_KEY_ID=$upload_provider_kms_key_id
unset upload_provider_bucket upload_provider_kms_key_id

exec go test -tags=integration "$@" -count=1
