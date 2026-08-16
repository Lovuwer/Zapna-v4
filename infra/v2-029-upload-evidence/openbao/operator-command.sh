#!/bin/sh
set -eu

read_secret() {
  IFS= read -r value || [ -n "$value" ]
  case "$value" in
    ""|*[!A-Za-z0-9._+/=:-]*) exit 78 ;;
  esac
  [ "${#value}" -ge 16 ] && [ "${#value}" -le 4096 ] || exit 78
  printf '%s' "$value"
}

read_operation_id() {
  IFS= read -r value || [ -n "$value" ]
  case "$value" in
    ""|*[!a-z0-9-]*) exit 78 ;;
  esac
  [ "${#value}" -ge 16 ] && [ "${#value}" -le 64 ] || exit 78
  printf '%s' "$value"
}

action=${1:-}
case "$action" in
  verify-uninitialized)
    set +e
    status=$(bao status -format=json 2>/dev/null)
    code=$?
    set -e
    [ "$code" -eq 2 ] || exit 69
    printf '%s' "$status" | grep -Eq '"initialized"[[:space:]]*:[[:space:]]*false' || exit 69
    printf '%s' "$status" | grep -Eq '"sealed"[[:space:]]*:[[:space:]]*true' || exit 69
    ;;
  initialize)
    exec bao operator init -key-shares=3 -key-threshold=2 -format=json
    ;;
  classify-restore-state)
    pre_restore_root=$(read_secret)
    restored_root=$(read_secret)
    [ "$pre_restore_root" != "$restored_root" ] || exit 78
    export BAO_TOKEN=$restored_root
    if bao list -format=json auth/token/accessors >/dev/null 2>&1; then
      printf '%s\n' RESTORED
      exit 0
    fi
    export BAO_TOKEN=$pre_restore_root
    if bao list -format=json auth/token/accessors >/dev/null 2>&1; then
      printf '%s\n' PRE_RESTORE
      exit 0
    fi
    exit 69
    ;;
  verify-restored-authority)
    restored_root=$(read_secret)
    export BAO_TOKEN=$restored_root
    exec bao list -format=json auth/token/accessors >/dev/null
    ;;
  create-provisioner)
    root_token=$(read_secret)
    operation_id=$(read_operation_id)
    export BAO_TOKEN=$root_token
    bao policy write zapna-v2-029-upload-provision /openbao/config/provision-policy.hcl >/dev/null
    exec bao token create -policy=zapna-v2-029-upload-provision -no-default-policy -ttl=15m -explicit-max-ttl=15m -renewable=false -orphan -metadata=zapna_scope=v2-029-provisioner -metadata=zapna_operation="$operation_id" -format=json
    ;;
  provision-runtime)
    provisioner_token=$(read_secret)
    operation_id=$(read_operation_id)
    export BAO_TOKEN=$provisioner_token
    if ! bao read -format=json sys/mounts/transit/tune >/dev/null 2>&1; then
      bao secrets enable -path=transit transit >/dev/null
    fi
    bao write -f transit/keys/zapna-v2-029-upload >/dev/null
    bao policy write zapna-v2-029-upload-runtime /openbao/config/transit-policy.hcl >/dev/null
    bao write auth/token/roles/zapna-v2-029-upload-runtime \
      allowed_policies=zapna-v2-029-upload-runtime \
      disallowed_policies=default \
      orphan=true \
      renewable=false \
      token_no_default_policy=true \
      token_explicit_max_ttl=720h >/dev/null
    exec bao token create -role=zapna-v2-029-upload-runtime -no-default-policy -ttl=720h -explicit-max-ttl=720h -renewable=false -metadata=zapna_scope=v2-029-runtime -metadata=zapna_operation="$operation_id" -format=json
    ;;
  list-accessors)
    root_token=$(read_secret)
    export BAO_TOKEN=$root_token
    exec bao list -format=json auth/token/accessors
    ;;
  lookup-accessor)
    root_token=$(read_secret)
    accessor=$(read_secret)
    export BAO_TOKEN=$root_token
    printf '%s' "$accessor" | exec bao write -format=json auth/token/lookup-accessor accessor=-
    ;;
  lookup-token)
    root_token=$(read_secret)
    runtime_token=$(read_secret)
    export BAO_TOKEN=$root_token
    printf '%s' "$runtime_token" | exec bao write -format=json auth/token/lookup token=-
    ;;
  verify-runtime)
    runtime_token=$(read_secret)
    export BAO_TOKEN=$runtime_token
    bao read -format=json transit/keys/zapna-v2-029-upload >/dev/null
    exec bao write -format=json transit/encrypt/zapna-v2-029-upload plaintext=Y2FwYWJpbGl0eS1wcm9iZQ==
    ;;
  revoke-accessor)
    root_token=$(read_secret)
    accessor=$(read_secret)
    export BAO_TOKEN=$root_token
    printf '%s' "$accessor" | exec bao write auth/token/revoke-accessor accessor=- >/dev/null
    ;;
  revoke-accessor-reconcile)
    root_token=$(read_secret)
    accessor=$(read_secret)
    export BAO_TOKEN=$root_token
    if printf '%s' "$accessor" | bao write -format=json auth/token/lookup-accessor accessor=- >/dev/null 2>&1; then
      printf '%s' "$accessor" | bao write auth/token/revoke-accessor accessor=- >/dev/null
    fi
    inventory=$(bao list -format=json auth/token/accessors)
    if printf '%s' "$inventory" | grep -F "\"$accessor\"" >/dev/null; then
      exit 69
    fi
    ;;
  revoke-self)
    root_token=$(read_secret)
    export BAO_TOKEN=$root_token
    exec bao token revoke -self >/dev/null
    ;;
  verify-sealed)
    set +e
    status=$(bao status -format=json 2>/dev/null)
    code=$?
    set -e
    { [ "$code" -eq 0 ] || [ "$code" -eq 2 ]; } || exit 69
    printf '%s' "$status" | grep -Eq '"sealed"[[:space:]]*:[[:space:]]*true' || exit 69
    ;;
  unseal-reconcile)
    root_token=$(read_secret)
    export BAO_TOKEN=$root_token
    if bao list -format=json auth/token/accessors >/dev/null 2>&1; then
      exit 0
    fi
    unset BAO_TOKEN
    unsealed=false
    while IFS= read -r share || [ -n "$share" ]; do
      case "$share" in
        ""|*[!A-Za-z0-9._+/=:-]*) exit 78 ;;
      esac
      [ "${#share}" -ge 16 ] && [ "${#share}" -le 4096 ] || exit 78
      state=$(printf '%s\n' "$share" | bao operator unseal -format=json)
      if printf '%s' "$state" | grep -Eq '"sealed"[[:space:]]*:[[:space:]]*false'; then
        unsealed=true
        break
      fi
    done
    [ "$unsealed" = true ] || exit 69
    export BAO_TOKEN=$root_token
    exec bao list -format=json auth/token/accessors >/dev/null
    ;;
  revoke-self-reconcile)
    root_token=$(read_secret)
    export BAO_TOKEN=$root_token
    if bao token lookup >/dev/null 2>&1; then
      exec bao token revoke -self >/dev/null
    fi
    unset BAO_TOKEN
    set +e
    bao status >/dev/null 2>&1
    code=$?
    set -e
    { [ "$code" -eq 0 ] || [ "$code" -eq 2 ]; } || exit 69
    ;;
  *) exit 64 ;;
esac
