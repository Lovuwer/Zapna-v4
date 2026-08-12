#!/bin/sh
set -eu
umask 077

. /opt/zapna/file-secret.lib

read_secret() {
  name=$1
  minimum=$2
  maximum=$3
  value=$(read_bounded_file_secret "/run/secrets/$name" "$minimum" "$maximum") || {
    printf '%s\n' "$name secret is invalid" >&2
    exit 78
  }
  printf '%s' "$value"
}

database_password=$(read_secret kratos_database_password 32 128)
cookie_secret=$(read_secret kratos_cookie_secret 32 128)
cipher_secret=$(read_secret kratos_cipher_secret 32 128)
msg91_auth_key=$(read_secret msg91_auth_key 16 512)
msg91_template_id=$(read_secret kratos_msg91_template_id 4 256)

dsn="postgres://zapna_kratos:${database_password}@postgres:5432/zapna_kratos?sslmode=disable"
sed \
  -e "s|__DSN__|$dsn|g" \
  -e "s|__KRATOS_COOKIE_SECRET__|$cookie_secret|g" \
  -e "s|__KRATOS_CIPHER_SECRET__|$cipher_secret|g" \
  -e "s|__MSG91_AUTH_KEY__|$msg91_auth_key|g" \
  /etc/kratos/kratos.template.yaml > /run/kratos/kratos.yaml
sed \
  -e "s|__MSG91_TEMPLATE_ID__|$msg91_template_id|g" \
  /etc/kratos/msg91-login-code.template.jsonnet > /run/kratos/msg91-login-code.jsonnet

unset database_password cookie_secret cipher_secret msg91_auth_key msg91_template_id dsn

case "${1:-serve}" in
  migrate)
    exec kratos migrate sql -e --yes --config /run/kratos/kratos.yaml
    ;;
  serve)
    exec kratos serve --watch-courier --config /run/kratos/kratos.yaml
    ;;
  *)
    printf '%s\n' "unsupported Kratos command" >&2
    exit 64
    ;;
esac
