#!/bin/sh
set -eu
umask 077

require_safe_config_value() {
  name="$1"
  value="$2"
  sanitized="$(printf '%s' "$value" | tr -cd 'A-Za-z0-9._:/-')"
  if [ -z "$value" ] || [ "$sanitized" != "$value" ]; then
    echo "$name contains unsupported characters" >&2
    exit 78
  fi
}

require_safe_config_value "KRATOS_MSG91_BASE_URL" "$KRATOS_MSG91_BASE_URL"
require_safe_config_value "KRATOS_MSG91_AUTH_KEY" "$KRATOS_MSG91_AUTH_KEY"
require_safe_config_value "KRATOS_MSG91_TEMPLATE_ID" "$KRATOS_MSG91_TEMPLATE_ID"

sed \
  -e "s|__DSN__|$DSN|g" \
  -e "s|__KRATOS_COOKIE_SECRET__|$KRATOS_COOKIE_SECRET|g" \
  -e "s|__KRATOS_CIPHER_SECRET__|$KRATOS_CIPHER_SECRET|g" \
  -e "s|__MSG91_BASE_URL__|$KRATOS_MSG91_BASE_URL|g" \
  -e "s|__MSG91_AUTH_KEY__|$KRATOS_MSG91_AUTH_KEY|g" \
  /etc/kratos/kratos.template.yaml > /tmp/kratos.yaml
sed \
  -e "s|__MSG91_TEMPLATE_ID__|$KRATOS_MSG91_TEMPLATE_ID|g" \
  /etc/kratos/msg91-login-code.template.jsonnet > /tmp/msg91-login-code.jsonnet

case "${1:-serve}" in
  migrate)
    exec kratos migrate sql -e --yes --config /tmp/kratos.yaml
    ;;
  serve)
    exec kratos serve --dev --watch-courier --config /tmp/kratos.yaml
    ;;
  *)
    echo "unsupported kratos command: $1" >&2
    exit 64
    ;;
esac
