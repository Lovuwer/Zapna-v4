#!/bin/sh
set -eu

. /opt/zapna/file-secret.lib

umask 077

token=$(read_bounded_file_secret /run/secrets/upload_variant_origin_token 32 512)
template=/opt/zapna/origin-proxy-common.conf
target=/etc/nginx/conf.d/v2-029-origin-proxy-common.conf
temporary=$(mktemp /etc/nginx/conf.d/.v2-029-origin-proxy-common.XXXXXX)
trap 'rm -f "$temporary"' EXIT HUP INT TERM

[ "$(grep -Foc '${ORIGIN_SERVICE_TOKEN}' "$template")" -eq 1 ]
ORIGIN_SERVICE_TOKEN=$token
export ORIGIN_SERVICE_TOKEN
envsubst '${ORIGIN_SERVICE_TOKEN}' <"$template" >"$temporary"
unset ORIGIN_SERVICE_TOKEN token
grep -Fq '${ORIGIN_SERVICE_TOKEN}' "$temporary" && exit 1
chmod 0600 "$temporary"
mv "$temporary" "$target"
trap - EXIT HUP INT TERM

/bin/sh /opt/zapna/render-cache-config.sh "$ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL" /opt/zapna/nginx.conf /run/zapna-nginx/nginx.conf
unset ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL
nginx -t -c /run/zapna-nginx/nginx.conf >/dev/null 2>&1
exec nginx -c /run/zapna-nginx/nginx.conf -g 'daemon off;'
