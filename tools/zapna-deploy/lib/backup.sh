#!/usr/bin/env bash
set -euo pipefail
umask 077

ZAPNA_ROOT=${ZAPNA_ROOT:-/srv/zapna}
ZAPNA_RELEASE_ROOT=${ZAPNA_RELEASE_ROOT:-/opt/zapna/current}
ZAPNA_CONFIG=${ZAPNA_CONFIG:-$ZAPNA_ROOT/config/production.env}
ZAPNA_RUNTIME_ENV=$ZAPNA_ROOT/config/runtime.env
ZAPNA_SECRET_ROOT=$ZAPNA_ROOT/secrets
BASE_COMPOSE=$ZAPNA_RELEASE_ROOT/infra/v2-029-upload-evidence/compose.yaml
PRODUCTION_COMPOSE=$ZAPNA_RELEASE_ROOT/infra/zapna-production/compose.yaml
RESTORE_CONTAINER=
RESTORE_VOLUME=
RESTORE_DIRECTORY=

set -a
# shellcheck disable=SC1090
. "$ZAPNA_CONFIG"
set +a

compose() {
  docker compose --project-name zapna-production --env-file "$ZAPNA_RUNTIME_ENV" \
    -f "$BASE_COMPOSE" -f "$PRODUCTION_COMPOSE" "$@"
}

cleanup_restore_resources() {
  if [ -n "$RESTORE_CONTAINER" ]; then
    docker rm -f "$RESTORE_CONTAINER" >/dev/null 2>&1 || true
  fi
  if [ -n "$RESTORE_VOLUME" ]; then
    docker volume rm "$RESTORE_VOLUME" >/dev/null 2>&1 || true
  fi
  if [ -n "$RESTORE_DIRECTORY" ]; then
    rm -rf -- "$RESTORE_DIRECTORY"
  fi
  RESTORE_CONTAINER=
  RESTORE_VOLUME=
  RESTORE_DIRECTORY=
}

ensure_backup_key() {
  local key wrapped temporary
  key=$ZAPNA_SECRET_ROOT/backup_encryption_key
  wrapped=$ZAPNA_SECRET_ROOT/backup_encryption_key.kms
  if [ ! -s "$key" ]; then
    temporary=$(mktemp "$ZAPNA_SECRET_ROOT/.backup-key-wrapped.XXXXXX")
    if gcloud storage cp \
      "gs://${ZAPNA_BACKUP_BUCKET}/authority/backup-encryption-key.enc" \
      "$temporary" >/dev/null 2>&1
    then
      gcloud kms decrypt \
        --project "$ZAPNA_PROJECT_ID" \
        --location "$ZAPNA_BACKUP_KMS_LOCATION" \
        --keyring "$ZAPNA_BACKUP_KMS_KEYRING" \
        --key "$ZAPNA_BACKUP_KMS_KEY" \
        --ciphertext-file "$temporary" \
        --plaintext-file "$key" >/dev/null
      chmod 0400 "$key"
      mv -f -- "$temporary" "$wrapped"
      chmod 0400 "$wrapped"
    else
      rm -f -- "$temporary"
      openssl rand -base64 48 > "$key"
      chmod 0400 "$key"
    fi
  fi
  if [ ! -s "$wrapped" ]; then
    temporary=$(mktemp "$ZAPNA_SECRET_ROOT/.backup-key-wrapped.XXXXXX")
    gcloud kms encrypt \
      --project "$ZAPNA_PROJECT_ID" \
      --location "$ZAPNA_BACKUP_KMS_LOCATION" \
      --keyring "$ZAPNA_BACKUP_KMS_KEYRING" \
      --key "$ZAPNA_BACKUP_KMS_KEY" \
      --plaintext-file "$key" \
      --ciphertext-file "$temporary" >/dev/null
    gcloud storage cp \
      "$temporary" \
      "gs://${ZAPNA_BACKUP_BUCKET}/authority/backup-encryption-key.enc" >/dev/null
    mv -f -- "$temporary" "$wrapped"
    chmod 0400 "$wrapped"
  fi
}

create_backup() {
  ensure_backup_key
  local id directory dump encrypted manifest
  id=$(date -u +%Y%m%dT%H%M%SZ)
  directory="$ZAPNA_ROOT/backups/$id"
  install -d -m 0700 "$directory"
  dump="$directory/postgres.dump"
  encrypted="$directory/postgres.dump.enc"
  compose exec -T postgres pg_dump -U postgres -d zapna_v2029_test -Fc > "$dump"
  openssl enc -aes-256-cbc -pbkdf2 -iter 250000 -salt \
    -pass "file:$ZAPNA_SECRET_ROOT/backup_encryption_key" \
    -in "$dump" -out "$encrypted"
  rm -f -- "$dump"
  manifest="$directory/manifest.json"
  jq -n \
    --arg id "$id" \
    --arg runtime_identity_sha256 "$(sha256sum "$ZAPNA_ROOT/runtime/identity.json" | cut -d' ' -f1)" \
    --arg database_sha256 "$(sha256sum "$encrypted" | cut -d' ' -f1)" \
    '{
      schema_version:"zapna.backup.v1",
      backup_id:$id,
      runtime_identity_sha256:$runtime_identity_sha256,
      encrypted_database_sha256:$database_sha256
    }' > "$manifest"
  gcloud storage cp \
    "$encrypted" \
    "$manifest" \
    "$ZAPNA_ROOT/runtime/identity.json" \
    "gs://${ZAPNA_BACKUP_BUCKET}/${id}/" >/dev/null
  printf '%s\n' "{\"schema_version\":\"zapna.backup-result.v1\",\"backup_id\":\"$id\",\"state\":\"uploaded\"}"
}

validate_restore() {
  ensure_backup_key
  local source=${1:-}
  [ -n "$source" ] || {
    printf '%s\n' "zapna restore requires a gs://.../postgres.dump.enc source" >&2
    exit 64
  }
  case "$source" in gs://*/postgres.dump.enc) ;; *) printf '%s\n' "invalid backup source" >&2; exit 64 ;; esac
  local id nonce directory encrypted dump container volume role
  id=$(date -u +%Y%m%dT%H%M%SZ)
  nonce=$(openssl rand -hex 8)
  directory="$ZAPNA_ROOT/backups/restore-$id-$nonce"
  container="zapna-restore-validation-$id-$nonce"
  volume="zapna-restore-validation-$id-$nonce"
  mkdir -m 0700 "$directory"
  RESTORE_DIRECTORY=$directory
  trap cleanup_restore_resources EXIT
  encrypted="$directory/postgres.dump.enc"
  dump="$directory/postgres.dump"
  gcloud storage cp "$source" "$encrypted" >/dev/null
  openssl enc -d -aes-256-cbc -pbkdf2 -iter 250000 \
    -pass "file:$ZAPNA_SECRET_ROOT/backup_encryption_key" \
    -in "$encrypted" -out "$dump"
  docker volume create "$volume" >/dev/null
  RESTORE_VOLUME=$volume
  docker run -d --name "$container" \
    -e POSTGRES_PASSWORD="$(openssl rand -base64 36)" \
    -v "$volume:/var/lib/postgresql/data" \
    postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1 >/dev/null
  RESTORE_CONTAINER=$container
  for _ in $(seq 1 60); do
    docker exec "$container" pg_isready -U postgres >/dev/null 2>&1 && break
    sleep 1
  done
  for role in \
    zapna_core_migrator \
    zapna_core_owner \
    zapna_core_runtime \
    zapna_import_parser_maintenance \
    zapna_import_parser_raw_executor
  do
    docker exec "$container" psql -U postgres -d postgres \
      -v ON_ERROR_STOP=1 \
      -c "CREATE ROLE \"$role\" NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS" \
      >/dev/null
  done
  docker exec -i "$container" pg_restore -U postgres -d postgres \
    --clean --if-exists --no-owner --no-privileges < "$dump"
  docker exec "$container" psql -U postgres -d postgres -Atqc 'SELECT 1' | grep -Fx 1 >/dev/null
  cleanup_restore_resources
  trap - EXIT
  printf '%s\n' "{\"schema_version\":\"zapna.restore-validation.v1\",\"state\":\"passed\"}"
}

case "${1:-}" in
  create) create_backup ;;
  restore) validate_restore "${2:-}" ;;
  *) exit 64 ;;
esac
