#!/bin/sh
set -eu

. /usr/local/lib/zapna-provider-environment.lib
read_upload_provider_environment /run/secrets/upload_provider_environment || {
  printf '%s\n' "Provider environment secret is invalid" >&2
  exit 78
}
export ZAPNA_TEST_S3_BUCKET=$upload_provider_bucket
export ZAPNA_TEST_S3_KMS_KEY_ID=$upload_provider_kms_key_id
unset upload_provider_bucket upload_provider_kms_key_id

exec go test -tags=integration "$@" -count=1
