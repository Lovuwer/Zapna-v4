#!/bin/sh
set -eu

. /docker-entrypoint-initdb.d/file-secret.lib
role_password=$(read_bounded_file_secret /run/secrets/postgres_app_password 32 128) || {
  printf '%s\n' "Postgres app password secret is invalid" >&2
  exit 78
}

{
  printf "\\set role_password '%s'\n" "$role_password"
  printf '%s\n' \
    "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_v2029_test') AS role_exists \\gset" \
    "\\if :role_exists" \
    "ALTER ROLE zapna_v2029_test LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS PASSWORD :'role_password';" \
    "\\else" \
    "CREATE ROLE zapna_v2029_test LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS PASSWORD :'role_password';" \
    "\\endif" \
    "SELECT 'CREATE DATABASE zapna_v2029_test OWNER zapna_v2029_test' WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'zapna_v2029_test') \\gexec"
} | psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB"
