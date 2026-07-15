#!/bin/sh
set -eu

[ "$#" -eq 3 ] || exit 1
public_base_url=$1
template=$2
target=$3

case "$public_base_url" in
  https://*) ;;
  *) exit 1 ;;
esac
case "$public_base_url" in
  *[[:space:]]*|*'?'*|*'#'*) exit 1 ;;
esac

authority_and_path=${public_base_url#https://}
authority=${authority_and_path%%/*}
[ -n "$authority" ] || exit 1
case "$authority" in
  *@*|*[!A-Za-z0-9.:-]*) exit 1 ;;
esac
canonical_authority=$(printf '%s' "$authority" | tr '[:upper:]' '[:lower:]')
canonical_host=${canonical_authority%%:*}
case "$canonical_host" in
  localhost|*.localhost|127.*) exit 1 ;;
esac

if [ "$authority_and_path" = "$authority" ]; then
  path_prefix=
else
  path_prefix=/${authority_and_path#*/}
fi
while [ -n "$path_prefix" ] && [ "${path_prefix%/}" != "$path_prefix" ]; do
  path_prefix=${path_prefix%/}
done
case "$path_prefix" in
  *[!A-Za-z0-9._~/-]*|*//*|*/./*|*/../*) exit 1 ;;
esac

escaped_prefix=$(printf '%s' "$path_prefix" | sed 's/\./\\./g')
temporary=$(mktemp "${target}.XXXXXX")
trap 'rm -f "$temporary"' EXIT HUP INT TERM
awk -v replacement="        location ~ ^${escaped_prefix}/variants/staging/([0-9a-f]{64})$ {" '
  $0 == "        location ~ ^/variants/staging/([0-9a-f]{64})$ {" {
    count++
    print replacement
    next
  }
  { print }
  END { if (count != 1) exit 1 }
' "$template" >"$temporary"
chmod 0600 "$temporary"
mv "$temporary" "$target"
trap - EXIT HUP INT TERM
