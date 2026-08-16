#!/bin/sh
set -eu

. /docker-entrypoint-initdb.d/file-secret.lib
role_password=$(read_bounded_file_secret /run/secrets/postgres_app_password 32 128) || {
  printf '%s\n' "Postgres app password secret is invalid" >&2
  exit 78
}
kratos_password=$(read_bounded_file_secret /run/secrets/kratos_database_password 32 128) || {
  printf '%s\n' "Kratos database password secret is invalid" >&2
  exit 78
}
{
  printf "\\set role_password '%s'\n" "$role_password"
  printf "\\set kratos_password '%s'\n" "$kratos_password"
  printf '%s\n' \
    "SELECT 'CREATE ROLE zapna_core_owner' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_core_owner') \\gexec" \
    "SELECT 'CREATE ROLE zapna_core_migrator' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_core_migrator') \\gexec" \
    "SELECT 'CREATE ROLE zapna_core_runtime' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_core_runtime') \\gexec" \
    "SELECT 'CREATE ROLE zapna_import_parser_raw_executor' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_import_parser_raw_executor') \\gexec" \
    "SELECT 'CREATE ROLE zapna_import_parser_maintenance' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_import_parser_maintenance') \\gexec" \
    "SELECT 'CREATE ROLE zapna_kratos' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_kratos') \\gexec" \
    "ALTER ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT;" \
    "ALTER ROLE zapna_core_migrator LOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT PASSWORD NULL;" \
    "ALTER ROLE zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT;" \
    "ALTER ROLE zapna_import_parser_raw_executor NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT;" \
    "ALTER ROLE zapna_import_parser_maintenance NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT;" \
    "ALTER ROLE zapna_kratos LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT PASSWORD :'kratos_password';" \
    "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zapna_v2029_test') AS role_exists \\gset" \
    "\\if :role_exists" \
    "ALTER ROLE zapna_v2029_test LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE INHERIT NOBYPASSRLS PASSWORD :'role_password';" \
    "\\else" \
    "CREATE ROLE zapna_v2029_test LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE INHERIT NOBYPASSRLS PASSWORD :'role_password';" \
    "\\endif" \
    "GRANT zapna_core_runtime TO zapna_v2029_test WITH ADMIN FALSE, INHERIT TRUE, SET FALSE;" \
    "SELECT 'CREATE DATABASE zapna_v2029_test OWNER zapna_v2029_test' WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'zapna_v2029_test') \\gexec" \
    "SELECT 'CREATE DATABASE zapna_kratos OWNER zapna_kratos' WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'zapna_kratos') \\gexec" \
    "REVOKE CONNECT, TEMPORARY ON DATABASE zapna_kratos FROM PUBLIC;" \
    "GRANT CONNECT, TEMPORARY ON DATABASE zapna_kratos TO zapna_kratos;"
} | psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB"

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname zapna_v2029_test \
  -c 'ALTER SCHEMA public OWNER TO zapna_v2029_test'

unset role_password kratos_password
