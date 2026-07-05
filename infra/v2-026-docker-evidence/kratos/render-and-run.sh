#!/bin/sh
set -eu

sed \
  -e "s|__DSN__|$DSN|g" \
  -e "s|__KRATOS_COOKIE_SECRET__|$KRATOS_COOKIE_SECRET|g" \
  -e "s|__KRATOS_CIPHER_SECRET__|$KRATOS_CIPHER_SECRET|g" \
  /etc/kratos/kratos.template.yaml > /tmp/kratos.yaml

case "${1:-serve}" in
  migrate)
    exec kratos migrate sql -e --yes --config /tmp/kratos.yaml
    ;;
  serve)
    exec kratos serve --dev --config /tmp/kratos.yaml
    ;;
  *)
    echo "unsupported kratos command: $1" >&2
    exit 64
    ;;
esac
