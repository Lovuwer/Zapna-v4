#!/bin/sh
set -eu
umask 077

. /usr/local/lib/zapna-file-secret.lib

database_password=$(read_bounded_file_secret /run/secrets/postgres_app_password 32 128) || {
  printf '%s\n' "Owner invitation database authority is invalid" >&2
  exit 78
}
phone_hmac_key=$(read_bounded_file_secret /run/secrets/core_auth_reference_hmac_secret 32 128) || {
  printf '%s\n' "Owner invitation phone authority is invalid" >&2
  exit 78
}
owner_phone=$(read_bounded_file_secret /run/zapna-owner-phone 8 32) || {
  printf '%s\n' "Owner invitation phone input is invalid" >&2
  exit 78
}

export ZAPNA_CORE_DATABASE_URL="postgres://zapna_v2029_test:${database_password}@postgres:5432/zapna_v2029_test?sslmode=disable"
export ZAPNA_OWNER_INVITE_PHONE_HMAC_KEY_B64
ZAPNA_OWNER_INVITE_PHONE_HMAC_KEY_B64=$(printf '%s' "$phone_hmac_key" | base64 | tr -d '\r\n')
export ZAPNA_PILOT_OWNER_PHONE_E164=$owner_phone
unset database_password phone_hmac_key owner_phone

exec /usr/local/bin/owner-invite "$@"
