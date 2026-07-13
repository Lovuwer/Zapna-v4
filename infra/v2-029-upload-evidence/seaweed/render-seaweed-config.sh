#!/bin/sh
set -eu

umask 077

. /opt/zapna/file-secret.lib
. /opt/zapna/provider-environment.lib
transit_token=$(read_bounded_file_secret /run/secrets/openbao_transit_token 16 4096) || {
  printf '%s\n' "OpenBao runtime token secret is invalid" >&2
  exit 78
}

access_key=
secret_key=
profile_seen=false
while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in
    "") ;;
    "[default]")
      [ "$profile_seen" = false ] || exit 78
      profile_seen=true
      ;;
    aws_access_key_id=*)
      [ -z "$access_key" ] || exit 78
      access_key=${line#aws_access_key_id=}
      ;;
    aws_secret_access_key=*)
      [ -z "$secret_key" ] || exit 78
      secret_key=${line#aws_secret_access_key=}
      ;;
    *) exit 78 ;;
  esac
done < /run/secrets/upload_s3_credentials

case "$access_key" in
  ""|*[!A-Z0-9]*) exit 78 ;;
esac
case "$secret_key" in
  ""|*[!A-Za-z0-9_-]*) exit 78 ;;
esac
[ "$profile_seen" = true ] || exit 78
[ "${#access_key}" -ge 20 ] && [ "${#access_key}" -le 64 ] || exit 78
[ "${#secret_key}" -ge 32 ] && [ "${#secret_key}" -le 128 ] || exit 78

read_upload_provider_environment /run/secrets/upload_provider_environment || exit 78
[ "$upload_provider_bucket" = "zapna-private-uploads" ] || exit 78
[ "$upload_provider_kms_key_id" = "zapna-v2-029-upload" ] || exit 78

config_path=/run/seaweed-config/s3.json
printf '%s' '{"identities":[{"name":"zapna-v2-029-upload-runtime","credentials":[{"accessKey":"' > "$config_path"
printf '%s' "$access_key" >> "$config_path"
printf '%s' '","secretKey":"' >> "$config_path"
printf '%s' "$secret_key" >> "$config_path"
printf '%s' '"}],"actions":["Read:zapna-private-uploads/raw/*","Write:zapna-private-uploads/raw/*","Read:zapna-private-uploads/variants/*","Write:zapna-private-uploads/variants/*"]}],"kms":{"default_provider":"openbao","providers":{"openbao":{"type":"openbao","address":"https://openbao:8200","token":"' >> "$config_path"
printf '%s' "$transit_token" >> "$config_path"
printf '%s\n' '","transit_path":"transit","ca_cert":"/run/secrets/internal_ca_cert","tls_skip_verify":false,"request_timeout":15}}}}' >> "$config_path"

unset transit_token access_key secret_key upload_provider_bucket upload_provider_kms_key_id
exec /bin/sh /opt/zapna/prepare-seaweed-data.sh "$@"
