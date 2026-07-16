#!/bin/sh
set -eu

. /opt/zapna/file-secret.lib

umask 077

set_cache_mode() {
  case "$1" in
    on|off) ;;
    *) exit 1 ;;
  esac
  source=/opt/zapna/cache-mode-$1.conf
  temporary=$(mktemp /run/zapna-nginx/.cache-mode.XXXXXX)
  trap 'rm -f "$temporary"' EXIT HUP INT TERM
  cp "$source" "$temporary"
  chmod 0600 "$temporary"
  mv "$temporary" /run/zapna-nginx/cache-mode.conf
  trap - EXIT HUP INT TERM
}

case "${1:-serve}" in
  cache-on)
    set_cache_mode on
    nginx -t -c /run/zapna-nginx/nginx.conf >/dev/null 2>&1
    nginx -s reload -c /run/zapna-nginx/nginx.conf >/dev/null 2>&1
    printf 'restored\n'
    exit 0
    ;;
  cache-off)
    set_cache_mode off
    nginx -t -c /run/zapna-nginx/nginx.conf >/dev/null 2>&1
    nginx -s reload -c /run/zapna-nginx/nginx.conf >/dev/null 2>&1
    printf 'disabled\n'
    exit 0
    ;;
  purge)
    find /var/cache/nginx/v2-029 -type f -delete
    exit 0
    ;;
  serve) ;;
  *) exit 1 ;;
esac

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

set_cache_mode on
/bin/sh /opt/zapna/render-cache-config.sh "$ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL" /opt/zapna/nginx.conf /run/zapna-nginx/nginx.conf
unset ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL
nginx -t -c /run/zapna-nginx/nginx.conf >/dev/null 2>&1
exec nginx -c /run/zapna-nginx/nginx.conf -g 'daemon off;'
