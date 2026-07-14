#!/bin/sh
set -eu

. /usr/local/lib/zapna-file-secret.lib
. /usr/local/lib/zapna-provider-environment.lib

database_password=$(read_bounded_file_secret /run/secrets/postgres_app_password 32 128) || {
  printf '%s\n' "Postgres app password secret is invalid" >&2
  exit 78
}
export ZAPNA_DATABASE_URL="postgres://zapna_v2029_test:${database_password}@postgres:5432/zapna_v2029_test?sslmode=disable"
unset database_password

read_upload_provider_environment /run/secrets/upload_provider_environment || {
  printf '%s\n' "Provider environment secret is invalid" >&2
  exit 78
}
export ZAPNA_CORE_UPLOAD_S3_BUCKET=$upload_provider_bucket
export ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID=$upload_provider_kms_key_id
unset upload_provider_bucket upload_provider_kms_key_id

origin_token=$(read_bounded_file_secret /run/secrets/upload_variant_origin_token 32 128) || {
  printf '%s\n' "Variant-origin service token secret is invalid" >&2
  exit 78
}
origin_token_hash=$(printf '%s' "$origin_token" | sha256sum)
origin_token_hash=${origin_token_hash%% *}
case "$origin_token_hash" in
  *[!a-f0-9]*|"")
    printf '%s\n' "Variant-origin service token hash is invalid" >&2
    exit 78
    ;;
esac
[ "${#origin_token_hash}" -eq 64 ] || {
  printf '%s\n' "Variant-origin service token hash is invalid" >&2
  exit 78
}
export ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SERVICE_TOKEN_SHA256=$origin_token_hash
unset origin_token origin_token_hash

exec /usr/local/bin/core "$@"
