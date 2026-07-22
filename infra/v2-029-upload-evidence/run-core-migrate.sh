#!/bin/sh
set -eu

. /usr/local/lib/zapna-file-secret.lib

mode=${1:-migrate}
case "$mode" in
  baseline-fixture)
    application_password=$(read_bounded_file_secret /run/secrets/postgres_app_password 32 128) || {
      printf '%s\n' "Database baseline configuration is invalid" >&2
      exit 78
    }
    export ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL="postgres://zapna_v2029_test:${application_password}@postgres:5432/zapna_v2029_test?sslmode=disable"
    unset application_password
    exec /usr/local/bin/core-migrate baseline-fixture
    ;;
  authority|migrate) ;;
  *)
    printf '%s\n' "Database migration mode is invalid" >&2
    exit 64
    ;;
esac

candidate_sha=$(read_bounded_file_secret /run/secrets/candidate_sha 40 40) || exit 78
release_id=$(read_bounded_file_secret /run/secrets/release_id 1 128) || exit 78
evidence_hash_salt=$(read_bounded_file_secret /run/secrets/migration_evidence_hash_salt 32 128) || exit 78
export ZAPNA_CANDIDATE_SHA=$candidate_sha
export ZAPNA_RELEASE_ID=$release_id
export ZAPNA_EVIDENCE_HASH_SALT=$evidence_hash_salt
unset candidate_sha release_id evidence_hash_salt

if [ "$mode" = authority ]; then
  admin_password=$(read_bounded_file_secret /run/secrets/postgres_password 32 128) || exit 78
  migrator_password=$(read_bounded_file_secret /run/secrets/postgres_migrator_password 32 128) || exit 78
  export ZAPNA_DATABASE_ADMIN_URL="postgres://postgres:${admin_password}@postgres:5432/zapna_v2029_test?sslmode=disable"
  export ZAPNA_MIGRATOR_PASSWORD=$migrator_password
  export ZAPNA_APPLICATION_ROLE=zapna_v2029_test
  export ZAPNA_AUTHORITY_EVIDENCE_OUT=/run/zapna-migration-evidence/implementation/authority.json
  unset admin_password migrator_password
  exec /usr/local/bin/core-db-authority cutover
fi

migrator_password=$(read_bounded_file_secret /run/secrets/postgres_migrator_password 32 128) || exit 78
export ZAPNA_MIGRATOR_DATABASE_URL="postgres://zapna_core_migrator:${migrator_password}@postgres:5432/zapna_v2029_test?sslmode=disable"
export ZAPNA_MIGRATION_EVIDENCE_OUT=/run/zapna-migration-evidence/implementation/migration.json
unset migrator_password
exec /usr/local/bin/core-migrate
