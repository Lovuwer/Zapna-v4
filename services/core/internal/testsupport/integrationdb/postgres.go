//go:build integration

// Package integrationdb provides isolated PostgreSQL schemas for integration
// tests. It deliberately owns migration setup so feature packages do not grow
// slightly different copies of connection, migration, and cleanup logic.
package integrationdb

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var schemaPrefixPattern = regexp.MustCompile(`[^a-z0-9_]+`)

// OpenMigrated creates and migrates one fresh schema using a restricted test
// role. The returned cleanup closes the pool and removes only that schema.
func OpenMigrated(ctx context.Context, dsn string, migrationDir string, schemaPrefix string) (*pgxpool.Pool, func(context.Context) error, error) {
	if strings.TrimSpace(dsn) == "" || strings.TrimSpace(migrationDir) == "" {
		return nil, nil, errors.New("integrationdb: database URL and migration directory are required")
	}
	adminConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("integrationdb: parse database configuration: %w", err)
	}
	admin, err := pgx.ConnectConfig(ctx, adminConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("integrationdb: connect database: %w", err)
	}
	defer admin.Close(ctx) //nolint:errcheck -- the active operation result is authoritative

	var superuser, bypassRLS bool
	if err := admin.QueryRow(ctx, `SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&superuser, &bypassRLS); err != nil {
		return nil, nil, fmt.Errorf("integrationdb: inspect database role: %w", err)
	}
	if superuser || bypassRLS {
		return nil, nil, errors.New("integrationdb: database role must not have SUPERUSER or BYPASSRLS")
	}

	schema := freshSchemaName(schemaPrefix)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoteIdentifier(schema)); err != nil {
		return nil, nil, fmt.Errorf("integrationdb: create schema: %w", err)
	}
	created := true
	rollbackSchema := func() {
		if created {
			_, _ = admin.Exec(context.Background(), "DROP SCHEMA IF EXISTS "+quoteIdentifier(schema)+" CASCADE")
		}
	}
	defer rollbackSchema()

	migrationConfig := adminConfig.Copy()
	migrationConfig.RuntimeParams["search_path"] = schema + ",public"
	migrationDB := stdlib.OpenDB(*migrationConfig)
	migrationDB.SetMaxOpenConns(1)
	migrationDB.SetMaxIdleConns(1)
	defer migrationDB.Close() //nolint:errcheck -- migration errors are returned directly
	if err := setGooseDialect(); err != nil {
		return nil, nil, err
	}
	// A unique version table prevents search_path fallback from finding a
	// migrated public.goose_db_version and incorrectly treating this fresh
	// schema as migrated. The table is dropped with the schema during cleanup.
	goose.SetTableName(schemaGooseTableName(schema))
	defer goose.SetTableName("goose_db_version")
	if err := goose.Up(migrationDB, migrationDir); err != nil {
		return nil, nil, fmt.Errorf("integrationdb: run migrations: %w", err)
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("integrationdb: parse pool configuration: %w", err)
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	poolConfig.MaxConns = 16
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("integrationdb: create pool: %w", err)
	}
	created = false

	cleanup := func(cleanupContext context.Context) error {
		pool.Close()
		connection, err := pgx.ConnectConfig(cleanupContext, adminConfig)
		if err != nil {
			return fmt.Errorf("integrationdb: connect for cleanup: %w", err)
		}
		defer connection.Close(cleanupContext) //nolint:errcheck -- drop result is authoritative
		if _, err := connection.Exec(cleanupContext, "DROP SCHEMA IF EXISTS "+quoteIdentifier(schema)+" CASCADE"); err != nil {
			return fmt.Errorf("integrationdb: drop schema: %w", err)
		}
		return nil
	}
	return pool, cleanup, nil
}

func schemaGooseTableName(schema string) string {
	digest := strings.ReplaceAll(uuid.NewSHA1(uuid.NameSpaceOID, []byte(schema)).String(), "-", "")
	return "goose_v_" + digest
}

func setGooseDialect() error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("integrationdb: configure migrations: %w", err)
	}
	return nil
}

func freshSchemaName(prefix string) string {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	prefix = schemaPrefixPattern.ReplaceAllString(prefix, "_")
	prefix = strings.Trim(prefix, "_")
	if prefix == "" {
		prefix = "integration"
	}
	if len(prefix) > 30 {
		prefix = prefix[:30]
	}
	return prefix + "_" + strings.ReplaceAll(uuid.NewString(), "-", "")
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}
