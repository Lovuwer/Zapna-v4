// Package integrationdb allocates dedicated public-schema databases on a
// disposable authority-test cluster. It never mutates a caller-supplied/shared
// database or hides migrations in temporary schemas.
package integrationdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/databasemigrate"
)

const baselineVersion int64 = 202607190050
const authorityFixtureLeaseKey int64 = 20040001
const canonicalTestRuntimeLogin = "zapna_test_runtime"

var identifierPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

var ErrFixtureRollbackBoundary = errors.New("integrationdb: fixture is not at the exact rollback boundary")
var ErrStagedMigrationAlreadyApplied = errors.New("integrationdb: staged migration head apply was already invoked")
var ErrStagedMigrationFixtureClosed = errors.New("integrationdb: staged migration fixture is closed")

func acquireAuthorityFixtureLease(ctx context.Context, clusterConfig *pgx.ConnConfig) (func(context.Context) error, error) {
	lease, err := pgx.ConnectConfig(ctx, clusterConfig)
	if err != nil {
		return nil, fmt.Errorf("integrationdb: connect authority fixture lease: %w", err)
	}
	if _, err := lease.Exec(ctx, `SELECT pg_advisory_lock($1)`, authorityFixtureLeaseKey); err != nil {
		_ = lease.Close(ctx)
		return nil, fmt.Errorf("integrationdb: acquire authority fixture lease: %w", err)
	}
	var once sync.Once
	var releaseResult error
	return func(releaseContext context.Context) error {
		once.Do(func() {
			boundedContext, cancel := context.WithTimeout(context.WithoutCancel(releaseContext), 5*time.Second)
			defer cancel()
			var releaseErrors []error
			if _, err := lease.Exec(boundedContext, `SELECT pg_advisory_unlock($1)`, authorityFixtureLeaseKey); err != nil {
				releaseErrors = append(releaseErrors, fmt.Errorf("release authority fixture lease: %w", err))
			}
			if err := lease.Close(boundedContext); err != nil {
				releaseErrors = append(releaseErrors, fmt.Errorf("close authority fixture lease: %w", err))
			}
			releaseResult = errors.Join(releaseErrors...)
		})
		return releaseResult
	}, nil
}

func suspendCanonicalTestRuntimeMembership(ctx context.Context, admin *pgx.Conn) (func(context.Context) error, error) {
	restoreConfig := admin.Config().Copy()
	var roleExists bool
	if err := admin.QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = $1)`,
		canonicalTestRuntimeLogin,
	).Scan(&roleExists); err != nil {
		return nil, fmt.Errorf("integrationdb: inspect canonical test runtime role: %w", err)
	}
	if !roleExists {
		return func(context.Context) error { return nil }, nil
	}
	var (
		canLogin, superuser, bypassRLS, createDB, createRole, replication bool
		adminOption, inheritOption, setOption                             bool
		membershipCount                                                   int
	)
	err := admin.QueryRow(ctx, `
		SELECT member.rolcanlogin, member.rolsuper, member.rolbypassrls,
			member.rolcreatedb, member.rolcreaterole, member.rolreplication,
			membership.admin_option, membership.inherit_option, membership.set_option,
			(SELECT count(*)
			 FROM pg_catalog.pg_auth_members AS all_membership
			 WHERE all_membership.member = member.oid)
		FROM pg_catalog.pg_roles AS member
		JOIN pg_catalog.pg_auth_members AS membership ON membership.member = member.oid
		JOIN pg_catalog.pg_roles AS granted ON granted.oid = membership.roleid
		WHERE member.rolname = $1
		  AND granted.rolname = 'zapna_core_runtime'
	`, canonicalTestRuntimeLogin).Scan(
		&canLogin, &superuser, &bypassRLS, &createDB, &createRole, &replication,
		&adminOption, &inheritOption, &setOption, &membershipCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("integrationdb: canonical test runtime membership is required")
	}
	if err != nil {
		return nil, fmt.Errorf("integrationdb: inspect canonical test runtime membership: %w", err)
	}
	if !canLogin || superuser || bypassRLS || createDB || createRole || replication ||
		adminOption || !inheritOption || setOption || membershipCount != 1 {
		return nil, errors.New("integrationdb: canonical test runtime membership contract drifted")
	}
	if _, err := admin.Exec(ctx, "REVOKE zapna_core_runtime FROM "+quoteIdentifier(canonicalTestRuntimeLogin)); err != nil {
		return nil, fmt.Errorf("integrationdb: suspend canonical test runtime membership: %w", err)
	}
	return func(restoreContext context.Context) error {
		boundedContext, cancel := context.WithTimeout(context.WithoutCancel(restoreContext), 5*time.Second)
		defer cancel()
		restoreAdmin, err := pgx.ConnectConfig(boundedContext, restoreConfig)
		if err != nil {
			return fmt.Errorf("integrationdb: connect canonical test runtime restore: %w", err)
		}
		_, grantErr := restoreAdmin.Exec(
			boundedContext,
			"GRANT zapna_core_runtime TO "+quoteIdentifier(canonicalTestRuntimeLogin)+" WITH ADMIN FALSE, INHERIT TRUE, SET FALSE",
		)
		closeErr := restoreAdmin.Close(boundedContext)
		if grantErr != nil {
			grantErr = fmt.Errorf("integrationdb: restore canonical test runtime membership: %w", grantErr)
		}
		if closeErr != nil {
			closeErr = fmt.Errorf("integrationdb: close canonical test runtime restore: %w", closeErr)
		}
		return errors.Join(grantErr, closeErr)
	}, nil
}

type migrationApplyMode uint8

const (
	applyAcceptedBaseline migrationApplyMode = iota
	applyRepositoryHead
)

// DownOneAtExactHeadForFixture permits one test-only rollback only after
// proving that the fixture is at the caller's exact, reviewed migration head.
func DownOneAtExactHeadForFixture(ctx context.Context, database *sql.DB, migrationDir string, exactHead int64) error {
	if exactHead <= 0 {
		return fmt.Errorf("%w: invalid exact head", ErrFixtureRollbackBoundary)
	}
	current, err := goose.GetDBVersionContext(ctx, database)
	if err != nil {
		return fmt.Errorf("integrationdb: read fixture migration head: %w", err)
	}
	if current != exactHead {
		return fmt.Errorf("%w: current=%d expected=%d", ErrFixtureRollbackBoundary, current, exactHead)
	}
	if err := goose.DownContext(ctx, database, filepath.Clean(migrationDir)); err != nil {
		return fmt.Errorf("integrationdb: roll back exact fixture head: %w", err)
	}
	return nil
}

// ReapplyOneAtExactHeadForFixture permits one test-only down/up cycle after
// proving that the disposable fixture is at the caller's exact reviewed head.
func ReapplyOneAtExactHeadForFixture(
	ctx context.Context,
	database *sql.DB,
	migrationDir string,
	whileRolledBack func() error,
	exactHead int64,
) error {
	if err := DownOneAtExactHeadForFixture(ctx, database, migrationDir, exactHead); err != nil {
		return err
	}
	if whileRolledBack != nil {
		if err := whileRolledBack(); err != nil {
			return fmt.Errorf("integrationdb: exercise rolled-back fixture: %w", err)
		}
	}
	if err := goose.UpByOneContext(ctx, database, filepath.Clean(migrationDir)); err != nil {
		return fmt.Errorf("integrationdb: reapply exact fixture head: %w", err)
	}
	current, err := goose.GetDBVersionContext(ctx, database)
	if err != nil {
		return fmt.Errorf("integrationdb: read reapplied fixture head: %w", err)
	}
	if current != exactHead {
		return fmt.Errorf("%w: current=%d expected=%d", ErrFixtureRollbackBoundary, current, exactHead)
	}
	return nil
}

// OpenDedicatedPreCutoverFixture allocates one empty database owned by a
// unique NOBYPASS login for a bounded legacy migration replay. It never opens
// or mutates a caller-supplied database.
func OpenDedicatedPreCutoverFixture(ctx context.Context) (resultDB *sql.DB, cleanupFn func(context.Context) error, resultErr error) {
	clusterURL := strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if clusterURL == "" {
		return nil, nil, errors.New("integrationdb: ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	clusterConfig, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		return nil, nil, fmt.Errorf("integrationdb: parse authority cluster: %w", err)
	}
	admin, err := pgx.ConnectConfig(ctx, clusterConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("integrationdb: connect authority cluster: %w", err)
	}
	defer admin.Close(ctx) //nolint:errcheck -- setup error is authoritative
	suffix, err := randomHex(16)
	if err != nil {
		return nil, nil, err
	}
	databaseName := "zapna_legacy_" + suffix
	applicationRole := "zapna_legacy_app_" + suffix[:24]
	applicationPassword, err := randomHex(24)
	if err != nil {
		return nil, nil, err
	}
	createdRole := false
	createdDatabase := false
	cleanup := func(cleanupContext context.Context) error {
		var cleanupErrors []error
		if resultDB != nil {
			if closeErr := resultDB.Close(); closeErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("close pre-cutover fixture: %w", closeErr))
			}
		}
		cleanupAdmin, connectErr := pgx.ConnectConfig(cleanupContext, clusterConfig)
		if connectErr != nil {
			return errors.Join(append(cleanupErrors, connectErr)...)
		}
		defer cleanupAdmin.Close(cleanupContext) //nolint:errcheck -- cleanup result is authoritative
		if createdDatabase {
			if _, dropErr := cleanupAdmin.Exec(cleanupContext, "DROP DATABASE IF EXISTS "+quoteIdentifier(databaseName)+" WITH (FORCE)"); dropErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("drop pre-cutover database: %w", dropErr))
			}
		}
		if createdRole {
			if _, dropErr := cleanupAdmin.Exec(cleanupContext, "DROP ROLE IF EXISTS "+quoteIdentifier(applicationRole)); dropErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("drop pre-cutover role: %w", dropErr))
			}
		}
		return errors.Join(cleanupErrors...)
	}
	setupFailed := true
	defer func() {
		if setupFailed {
			resultErr = errors.Join(resultErr, cleanup(context.Background()))
		}
	}()
	if _, err := admin.Exec(ctx, "CREATE ROLE "+quoteIdentifier(applicationRole)+
		" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION INHERIT PASSWORD "+quoteLiteral(applicationPassword)); err != nil {
		return nil, nil, fmt.Errorf("integrationdb: create pre-cutover role: %w", err)
	}
	createdRole = true
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoteIdentifier(databaseName)+" OWNER "+quoteIdentifier(applicationRole)); err != nil {
		return nil, nil, fmt.Errorf("integrationdb: create pre-cutover database: %w", err)
	}
	createdDatabase = true
	targetConfig := clusterConfig.Copy()
	targetConfig.Database = databaseName
	targetConfig.User = applicationRole
	targetConfig.Password = applicationPassword
	resultDB = stdlib.OpenDB(*targetConfig)
	resultDB.SetMaxOpenConns(1)
	resultDB.SetMaxIdleConns(1)
	if err := resultDB.PingContext(ctx); err != nil {
		return nil, nil, fmt.Errorf("integrationdb: connect pre-cutover fixture: %w", err)
	}
	setupFailed = false
	return resultDB, cleanup, nil
}

// V2033PrivilegeFixture exposes only the four NOBYPASS pools required by the
// V2-033 privilege regression. Credentials and privileged URLs remain private
// to the allocator.
type V2033PrivilegeFixture struct {
	Fixture     *pgxpool.Pool
	Runtime     *pgxpool.Pool
	Raw         *pgxpool.Pool
	Maintenance *pgxpool.Pool
}

// StagedMigrationFixture exposes only the NOBYPASS runtime pool and an opaque,
// single-use operation that advances the private owner-switching migration
// connection from the accepted baseline to the repository head.
type StagedMigrationFixture struct {
	Runtime             *pgxpool.Pool
	ApplyRepositoryHead func(context.Context) error
}

// OpenMigrated creates one cryptographically unique database, applies the
// accepted baseline as the legacy application owner, cuts over authority, and
// returns only the NOBYPASS application/runtime pool.
func OpenMigrated(ctx context.Context, _ string, migrationDir string, schemaPrefix string) (resultPool *pgxpool.Pool, cleanupFn func(context.Context) error, resultErr error) {
	resultPool, _, cleanupFn, resultErr = openMigrated(ctx, migrationDir, schemaPrefix, applyAcceptedBaseline, baselineVersion)
	return
}

// OpenMigratedHead allocates the same isolated authority fixture as
// OpenMigrated, then applies every migration through the repository head.
func OpenMigratedHead(ctx context.Context, migrationDir string, schemaPrefix string) (resultPool *pgxpool.Pool, cleanupFn func(context.Context) error, resultErr error) {
	resultPool, _, cleanupFn, resultErr = openMigrated(ctx, migrationDir, schemaPrefix, applyRepositoryHead, 0)
	return
}

// OpenMigratedStaged allocates the same isolated authority fixture as
// OpenMigrated, leaves it at the accepted baseline for runtime-only fixture
// seeding, and returns a single-use operation that applies the repository head.
// Privileged connection material remains captured inside the operation.
func OpenMigratedStaged(ctx context.Context, migrationDir string, schemaPrefix string) (result StagedMigrationFixture, cleanupFn func(context.Context) error, resultErr error) {
	return OpenMigratedStagedAtVersion(ctx, migrationDir, schemaPrefix, baselineVersion)
}

// OpenMigratedStagedAtVersion allocates an isolated authority fixture at the
// exact accepted pre-migration version supplied by the caller, then exposes a
// single-use operation that advances it to repository head.
func OpenMigratedStagedAtVersion(ctx context.Context, migrationDir string, schemaPrefix string, version int64) (result StagedMigrationFixture, cleanupFn func(context.Context) error, resultErr error) {
	if version <= 0 {
		return result, nil, errors.New("integrationdb: staged migration version must be positive")
	}
	runtimePool, applyRepositoryHead, cleanup, err := openMigrated(ctx, migrationDir, schemaPrefix, applyAcceptedBaseline, version)
	if err != nil {
		return result, nil, err
	}
	return newStagedMigrationFixture(runtimePool, applyRepositoryHead, cleanup)
}

func newStagedMigrationFixture(
	runtimePool *pgxpool.Pool,
	applyRepositoryHead func(context.Context) error,
	cleanup func(context.Context) error,
) (StagedMigrationFixture, func(context.Context) error, error) {
	if runtimePool == nil || applyRepositoryHead == nil || cleanup == nil {
		return StagedMigrationFixture{}, nil, errors.New("integrationdb: staged migration fixture dependencies are required")
	}
	var (
		lifecycleMu   sync.Mutex
		applyInvoked  bool
		cleanupOnce   sync.Once
		cleanupResult error
		closed        bool
	)
	apply := func(ctx context.Context) error {
		lifecycleMu.Lock()
		defer lifecycleMu.Unlock()
		if closed {
			return ErrStagedMigrationFixtureClosed
		}
		if applyInvoked {
			return ErrStagedMigrationAlreadyApplied
		}
		applyInvoked = true
		return applyRepositoryHead(ctx)
	}
	cleanupFixture := func(ctx context.Context) error {
		cleanupOnce.Do(func() {
			lifecycleMu.Lock()
			defer lifecycleMu.Unlock()
			closed = true
			cleanupResult = cleanup(ctx)
		})
		return cleanupResult
	}
	return StagedMigrationFixture{
		Runtime:             runtimePool,
		ApplyRepositoryHead: apply,
	}, cleanupFixture, nil
}

func openMigrated(
	ctx context.Context,
	migrationDir string,
	schemaPrefix string,
	applyMode migrationApplyMode,
	targetVersion int64,
) (resultPool *pgxpool.Pool, applyHeadFn func(context.Context) error, cleanupFn func(context.Context) error, resultErr error) {
	clusterURL := strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if clusterURL == "" || strings.TrimSpace(migrationDir) == "" {
		return nil, nil, nil, errors.New("integrationdb: ZAPNA_AUTHORITY_TEST_CLUSTER_URL and migration directory are required")
	}
	migrationDir, err := filepath.Abs(migrationDir)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("integrationdb: migration directory: %w", err)
	}
	clusterConfig, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("integrationdb: parse authority cluster: %w", err)
	}
	releaseLease, err := acquireAuthorityFixtureLease(ctx, clusterConfig)
	if err != nil {
		return nil, nil, nil, err
	}
	leaseReturned := false
	defer func() {
		if !leaseReturned {
			resultErr = errors.Join(resultErr, releaseLease(context.Background()))
		}
	}()
	admin, err := pgx.ConnectConfig(ctx, clusterConfig)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("integrationdb: connect authority cluster: %w", err)
	}
	defer admin.Close(ctx) //nolint:errcheck -- setup error is authoritative
	suffix, err := randomHex(16)
	if err != nil {
		return nil, nil, nil, err
	}
	prefix := sanitizePrefix(schemaPrefix)
	databaseName := "zapna_it_" + suffix
	applicationRole := "zapna_it_app_" + suffix[:24]
	applicationPassword, err := randomHex(24)
	if err != nil {
		return nil, nil, nil, err
	}
	migratorPassword, err := randomHex(24)
	if err != nil {
		return nil, nil, nil, err
	}
	created := false
	cleanupDatabase := func(cleanupContext context.Context) error {
		cleanupAdmin, connectErr := pgx.ConnectConfig(cleanupContext, clusterConfig)
		if connectErr != nil {
			return connectErr
		}
		defer cleanupAdmin.Close(cleanupContext) //nolint:errcheck -- cleanup result is authoritative
		var cleanupErrors []error
		if created {
			if _, dropErr := cleanupAdmin.Exec(cleanupContext, "DROP DATABASE IF EXISTS "+quoteIdentifier(databaseName)+" WITH (FORCE)"); dropErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("drop database: %w", dropErr))
			}
		}
		var authorityRolesExist bool
		if roleErr := cleanupAdmin.QueryRow(cleanupContext, `
			SELECT count(*) = 2
			FROM pg_catalog.pg_roles
			WHERE rolname IN ('zapna_core_owner', 'zapna_core_migrator')
		`).Scan(&authorityRolesExist); roleErr != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("inspect authority-test roles: %w", roleErr))
		} else if authorityRolesExist {
			if _, revokeErr := cleanupAdmin.Exec(cleanupContext, "REVOKE zapna_core_owner FROM zapna_core_migrator"); revokeErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("restore authority-test membership baseline: %w", revokeErr))
			}
		}
		if _, revokeErr := cleanupAdmin.Exec(cleanupContext, "REVOKE zapna_core_runtime FROM "+quoteIdentifier(applicationRole)); revokeErr != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("revoke runtime role: %w", revokeErr))
		}
		_, dropRoleErr := cleanupAdmin.Exec(cleanupContext, "DROP ROLE IF EXISTS "+quoteIdentifier(applicationRole))
		if dropRoleErr != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("drop application role: %w", dropRoleErr))
		}
		return errors.Join(cleanupErrors...)
	}
	setupFailed := true
	defer func() {
		if setupFailed {
			resultErr = errors.Join(resultErr, cleanupDatabase(context.Background()))
		}
	}()
	if err := provisionBaselineRoles(ctx, admin, applicationRole, applicationPassword); err != nil {
		return nil, nil, nil, err
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoteIdentifier(databaseName)+" OWNER "+quoteIdentifier(applicationRole)); err != nil {
		return nil, nil, nil, fmt.Errorf("integrationdb: create database: %w", err)
	}
	created = true
	applicationURL := connectionString(clusterConfig, databaseName, applicationRole, applicationPassword)
	legacyConnection, err := pgx.Connect(ctx, applicationURL)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("integrationdb: connect legacy baseline: %w", err)
	}
	if _, err := legacyConnection.Exec(ctx, "ALTER SCHEMA public OWNER TO "+quoteIdentifier(applicationRole)); err != nil {
		_ = legacyConnection.Close(ctx)
		return nil, nil, nil, fmt.Errorf("integrationdb: establish accepted legacy schema owner: %w", err)
	}
	if err := legacyConnection.Close(ctx); err != nil {
		return nil, nil, nil, err
	}
	if err := databasemigrate.PrepareLegacyBaselineForFixture(ctx, applicationURL, migrationDir); err != nil {
		return nil, nil, nil, fmt.Errorf("integrationdb: prepare legacy baseline: %w", err)
	}
	evidenceDir, err := os.MkdirTemp("", prefix+"-authority-")
	if err != nil {
		return nil, nil, nil, err
	}
	implementationDir := filepath.Join(evidenceDir, "implementation")
	if err := os.Mkdir(implementationDir, 0o700); err != nil {
		_ = os.RemoveAll(evidenceDir)
		return nil, nil, nil, err
	}
	releaseID := "integration-" + prefix
	attemptDir := filepath.Join(implementationDir, releaseID)
	adminTargetURL := connectionString(clusterConfig, databaseName, clusterConfig.User, clusterConfig.Password)
	restoreCanonicalRuntime, err := suspendCanonicalTestRuntimeMembership(ctx, admin)
	if err != nil {
		_ = os.RemoveAll(evidenceDir)
		return nil, nil, nil, err
	}
	canonicalRuntimeSuspended := true
	defer func() {
		if setupFailed && canonicalRuntimeSuspended {
			resultErr = errors.Join(resultErr, restoreCanonicalRuntime(context.Background()))
		}
	}()
	if err := databasemigrate.Cutover(ctx, databasemigrate.AuthorityConfig{
		AdminDatabaseURL: adminTargetURL, MigratorPassword: migratorPassword, ApplicationRole: applicationRole,
		CandidateSHA: strings.Repeat("0", 40), ReleaseID: releaseID,
		EvidenceHashSalt: strings.Repeat("i", 32), EvidenceOut: filepath.Join(attemptDir, "authority.json"),
	}); err != nil {
		_ = os.RemoveAll(evidenceDir)
		return nil, nil, nil, fmt.Errorf("integrationdb: cut over authority: %w", err)
	}
	migratorURL := connectionString(clusterConfig, databaseName, "zapna_core_migrator", migratorPassword)
	var migrateErr error
	switch applyMode {
	case applyAcceptedBaseline:
		if targetVersion <= baselineVersion {
			migrateErr = databasemigrate.UpToForFixture(ctx, migratorURL, migrationDir, targetVersion)
		} else {
			migrateErr = databasemigrate.UpToForStagedFixture(ctx, migratorURL, migrationDir, targetVersion)
		}
		applyHeadFn = func(applyContext context.Context) error {
			return databasemigrate.Up(applyContext, migratorURL, migrationDir)
		}
	case applyRepositoryHead:
		migrateErr = databasemigrate.Up(ctx, migratorURL, migrationDir)
	default:
		migrateErr = errors.New("integrationdb: unknown migration apply mode")
	}
	if migrateErr != nil {
		_ = os.RemoveAll(evidenceDir)
		return nil, nil, nil, fmt.Errorf("integrationdb: validate owner-switching migration: %w", migrateErr)
	}
	poolConfig, err := pgxpool.ParseConfig(applicationURL)
	if err != nil {
		_ = os.RemoveAll(evidenceDir)
		return nil, nil, nil, err
	}
	poolConfig.MaxConns = 16
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		_ = os.RemoveAll(evidenceDir)
		return nil, nil, nil, err
	}
	setupFailed = false
	leaseReturned = true
	cleanup := func(cleanupContext context.Context) error {
		boundedContext, cancel := context.WithTimeout(context.WithoutCancel(cleanupContext), 30*time.Second)
		defer cancel()
		pool.Close()
		_ = os.RemoveAll(evidenceDir)
		restoreErr := restoreCanonicalRuntime(boundedContext)
		if restoreErr == nil {
			canonicalRuntimeSuspended = false
		}
		cleanupErr := cleanupDatabase(boundedContext)
		releaseErr := releaseLease(boundedContext)
		return errors.Join(restoreErr, cleanupErr, releaseErr)
	}
	return pool, applyHeadFn, cleanup, nil
}

// OpenV2033PrivilegeFixture builds the exact V2-033 login surface on one
// cryptographically unique database allocated through OpenMigrated.
func OpenV2033PrivilegeFixture(ctx context.Context, migrationDir string) (result V2033PrivilegeFixture, cleanupFn func(context.Context) error, resultErr error) {
	return openV2033PrivilegeFixture(ctx, migrationDir, false)
}

// OpenV2033PrivilegeFixtureHead builds the V2-033 login surface after applying
// every repository migration. Historical privilege tests retain the accepted
// baseline inventory through OpenV2033PrivilegeFixture.
func OpenV2033PrivilegeFixtureHead(ctx context.Context, migrationDir string) (result V2033PrivilegeFixture, cleanupFn func(context.Context) error, resultErr error) {
	return openV2033PrivilegeFixture(ctx, migrationDir, true)
}

func openV2033PrivilegeFixture(ctx context.Context, migrationDir string, repositoryHead bool) (result V2033PrivilegeFixture, cleanupFn func(context.Context) error, resultErr error) {
	var (
		fixture     *pgxpool.Pool
		baseCleanup func(context.Context) error
		err         error
	)
	if repositoryHead {
		fixture, baseCleanup, err = OpenMigratedHead(ctx, migrationDir, "v2033-privileges")
	} else {
		fixture, baseCleanup, err = OpenMigrated(ctx, "", migrationDir, "v2033-privileges")
	}
	if err != nil {
		return result, nil, err
	}
	result.Fixture = fixture
	clusterConfig, err := pgx.ParseConfig(strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")))
	if err != nil {
		return result, nil, errors.Join(err, baseCleanup(context.Background()))
	}
	databaseName := fixture.Config().ConnConfig.Database
	suffix, err := randomHex(12)
	if err != nil {
		return result, nil, errors.Join(err, baseCleanup(context.Background()))
	}
	type loginSpec struct {
		name, password, group string
		pool                  **pgxpool.Pool
	}
	logins := []loginSpec{
		{"zapna_it_runtime_" + suffix, "", "zapna_core_runtime", &result.Runtime},
		{"zapna_it_raw_" + suffix, "", "zapna_import_parser_raw_executor", &result.Raw},
		{"zapna_it_maintenance_" + suffix, "", "zapna_import_parser_maintenance", &result.Maintenance},
	}
	for index := range logins {
		logins[index].password, err = randomHex(24)
		if err != nil {
			return result, nil, errors.Join(err, baseCleanup(context.Background()))
		}
	}

	cleanup := func(cleanupContext context.Context) error {
		boundedContext, cancel := context.WithTimeout(context.WithoutCancel(cleanupContext), 30*time.Second)
		defer cancel()
		for _, pool := range []*pgxpool.Pool{result.Runtime, result.Raw, result.Maintenance} {
			if pool != nil {
				pool.Close()
			}
		}
		var cleanupErrors []error
		admin, connectErr := pgx.ConnectConfig(boundedContext, clusterConfig)
		if connectErr != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: connect V2-033 cleanup: %w", connectErr))
		} else {
			targetConfig := clusterConfig.Copy()
			targetConfig.Database = databaseName
			targetAdmin, targetConnectErr := pgx.ConnectConfig(boundedContext, targetConfig)
			if targetConnectErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: connect V2-033 target cleanup: %w", targetConnectErr))
			}
			for _, login := range logins {
				if targetAdmin != nil {
					if _, revokeErr := targetAdmin.Exec(boundedContext, "REVOKE ALL PRIVILEGES ON SCHEMA public FROM "+quoteIdentifier(login.name)); revokeErr != nil {
						cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: revoke V2-033 schema login: %w", revokeErr))
					}
				}
				if _, revokeErr := admin.Exec(boundedContext, "REVOKE CONNECT ON DATABASE "+quoteIdentifier(databaseName)+" FROM "+quoteIdentifier(login.name)); revokeErr != nil {
					cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: revoke V2-033 database login: %w", revokeErr))
				}
				if _, revokeErr := admin.Exec(boundedContext, "REVOKE "+quoteIdentifier(login.group)+" FROM "+quoteIdentifier(login.name)); revokeErr != nil {
					cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: revoke V2-033 login: %w", revokeErr))
				}
				if _, dropErr := admin.Exec(boundedContext, "DROP ROLE IF EXISTS "+quoteIdentifier(login.name)); dropErr != nil {
					cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: drop V2-033 login: %w", dropErr))
				}
			}
			if targetAdmin != nil {
				if closeErr := targetAdmin.Close(boundedContext); closeErr != nil {
					cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: close V2-033 target cleanup: %w", closeErr))
				}
			}
			if closeErr := admin.Close(boundedContext); closeErr != nil {
				cleanupErrors = append(cleanupErrors, fmt.Errorf("integrationdb: close V2-033 cleanup: %w", closeErr))
			}
		}
		// baseCleanup drops the database/application role and releases the
		// shared advisory lease, so it must remain outermost.
		if err := baseCleanup(boundedContext); err != nil {
			cleanupErrors = append(cleanupErrors, err)
		}
		return errors.Join(cleanupErrors...)
	}
	setupFailed := true
	defer func() {
		if setupFailed {
			resultErr = errors.Join(resultErr, cleanup(context.Background()))
		}
	}()

	admin, err := pgx.ConnectConfig(ctx, clusterConfig)
	if err != nil {
		return result, nil, fmt.Errorf("integrationdb: connect V2-033 role allocator: %w", err)
	}
	for _, login := range logins {
		for _, statement := range []string{
			"CREATE ROLE " + quoteIdentifier(login.name) + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION INHERIT PASSWORD " + quoteLiteral(login.password),
			"GRANT " + quoteIdentifier(login.group) + " TO " + quoteIdentifier(login.name) + " WITH ADMIN FALSE, INHERIT TRUE, SET FALSE",
			"GRANT CONNECT ON DATABASE " + quoteIdentifier(databaseName) + " TO " + quoteIdentifier(login.name),
		} {
			if _, err := admin.Exec(ctx, statement); err != nil {
				_ = admin.Close(ctx)
				return result, nil, fmt.Errorf("integrationdb: provision V2-033 login: %w", err)
			}
		}
	}
	if err := admin.Close(ctx); err != nil {
		return result, nil, err
	}
	targetConfig := clusterConfig.Copy()
	targetConfig.Database = databaseName
	targetAdmin, err := pgx.ConnectConfig(ctx, targetConfig)
	if err != nil {
		return result, nil, fmt.Errorf("integrationdb: connect V2-033 target: %w", err)
	}
	for _, login := range logins {
		if _, err := targetAdmin.Exec(ctx, "GRANT USAGE ON SCHEMA public TO "+quoteIdentifier(login.name)); err != nil {
			_ = targetAdmin.Close(ctx)
			return result, nil, fmt.Errorf("integrationdb: grant V2-033 schema usage: %w", err)
		}
	}
	if err := targetAdmin.Close(ctx); err != nil {
		return result, nil, err
	}
	for index := range logins {
		poolConfig, err := pgxpool.ParseConfig(connectionString(clusterConfig, databaseName, logins[index].name, logins[index].password))
		if err != nil {
			return result, nil, err
		}
		poolConfig.MaxConns = 4
		pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
		if err != nil {
			return result, nil, err
		}
		*logins[index].pool = pool
	}
	setupFailed = false
	return result, cleanup, nil
}

func provisionBaselineRoles(ctx context.Context, admin *pgx.Conn, applicationRole, applicationPassword string) error {
	for _, statement := range []string{
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_runtime') THEN CREATE ROLE zapna_core_runtime; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_raw_executor') THEN CREATE ROLE zapna_import_parser_raw_executor; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_maintenance') THEN CREATE ROLE zapna_import_parser_maintenance; END IF; END $$`,
		`ALTER ROLE zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_raw_executor NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_maintenance NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		"CREATE ROLE " + quoteIdentifier(applicationRole) + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION INHERIT PASSWORD " + quoteLiteral(applicationPassword),
		"GRANT zapna_core_runtime TO " + quoteIdentifier(applicationRole) + " WITH ADMIN FALSE, INHERIT TRUE, SET FALSE",
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			return fmt.Errorf("integrationdb: provision role: %w", err)
		}
	}
	return nil
}

func connectionString(base *pgx.ConnConfig, database, user, password string) string {
	parsed, err := url.Parse(base.ConnString())
	if err != nil {
		panic(err)
	}
	parsed.User = url.UserPassword(user, password)
	parsed.Path = "/" + url.PathEscape(database)
	parsed.RawPath = ""
	return parsed.String()
}

func randomHex(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

func sanitizePrefix(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if value == "" {
		return "integration"
	}
	if len(value) > 24 {
		return value[:24]
	}
	return value
}

func quoteIdentifier(value string) string {
	if !identifierPattern.MatchString(value) {
		panic("invalid identifier")
	}
	return `"` + value + `"`
}

func quoteLiteral(value string) string { return `'` + strings.ReplaceAll(value, `'`, `''`) + `'` }
