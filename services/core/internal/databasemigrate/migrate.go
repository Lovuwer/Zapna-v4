package databasemigrate

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

const advisoryLockID = 202607140029

var (
	ErrConfiguration                          = errors.New("database migration configuration is invalid")
	ErrMigrationCommittedEvidencePending      = errors.New("migration committed but evidence is pending")
	errMigrationPhysicalConnectionReplacement = errors.New("migration physical connection replacement rejected")
)

type singleConnectionConnector struct {
	connector driver.Connector
	mu        sync.Mutex
	claimed   bool
}

func newSingleConnectionConnector(connector driver.Connector) driver.Connector {
	return &singleConnectionConnector{connector: connector}
}

func (connector *singleConnectionConnector) Connect(ctx context.Context) (driver.Conn, error) {
	connector.mu.Lock()
	if connector.claimed {
		connector.mu.Unlock()
		return nil, errMigrationPhysicalConnectionReplacement
	}
	connector.claimed = true
	connector.mu.Unlock()
	return connector.connector.Connect(ctx)
}

func (connector *singleConnectionConnector) Driver() driver.Driver {
	return connector.connector.Driver()
}

func openSingleConnectionDatabase(databaseURL string) (*sql.DB, error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(newSingleConnectionConnector(stdlib.GetConnector(*config))), nil
}

type MigrationConfig struct {
	DatabaseURL        string
	MigrationDirectory string
	CandidateSHA       string
	ReleaseID          string
	EvidenceHashSalt   string
	EvidenceOut        string
}

func (config MigrationConfig) validate() error {
	if err := config.validateCore(); err != nil || !hex40Pattern.MatchString(config.CandidateSHA) ||
		!releaseIDPattern.MatchString(config.ReleaseID) || len(config.EvidenceHashSalt) < 32 || !filepath.IsAbs(config.EvidenceOut) {
		return ErrConfiguration
	}
	return nil
}

func (config MigrationConfig) validateCore() error {
	config.DatabaseURL = strings.TrimSpace(config.DatabaseURL)
	config.MigrationDirectory = filepath.Clean(strings.TrimSpace(config.MigrationDirectory))
	if validateDatabaseURL(config.DatabaseURL) != nil || config.MigrationDirectory == "." || !filepath.IsAbs(config.MigrationDirectory) {
		return ErrConfiguration
	}
	return nil
}

// Up is the only Goose seam for test fixtures and repository callers. It
// applies migrations through the same owner-switching contract as the CLI but
// leaves release evidence to the deployment command.
func Up(ctx context.Context, databaseURL string, migrationDirectory string) error {
	_, _, _, _, err := migrate(ctx, MigrationConfig{DatabaseURL: databaseURL, MigrationDirectory: migrationDirectory}, nil)
	return err
}

// UpToForFixture is restricted to version-bounded integration fixtures. The
// production CLI never accepts a maximum version.
func UpToForFixture(ctx context.Context, databaseURL string, migrationDirectory string, maximumVersion int64) error {
	if maximumVersion <= 0 || maximumVersion > cutoverVersion {
		return ErrConfiguration
	}
	_, _, _, _, err := migrate(ctx, MigrationConfig{DatabaseURL: databaseURL, MigrationDirectory: migrationDirectory}, &maximumVersion)
	return err
}

// UpToForStagedFixture advances an owner-switched disposable integration
// database to an explicit post-cutover product migration. Production callers
// and accepted-foundation fixtures remain restricted to Up and UpToForFixture.
func UpToForStagedFixture(ctx context.Context, databaseURL string, migrationDirectory string, maximumVersion int64) error {
	if maximumVersion <= cutoverVersion {
		return ErrConfiguration
	}
	_, _, _, _, err := migrate(ctx, MigrationConfig{DatabaseURL: databaseURL, MigrationDirectory: migrationDirectory}, &maximumVersion)
	return err
}

// PrepareLegacyBaselineForFixture is the only pre-cutover seam for a fresh
// disposable evidence database. It accepts either an empty application-owned
// database or the exact accepted boundary, never advances an intermediate or
// later database, and never authenticates as the deployment migrator.
func PrepareLegacyBaselineForFixture(ctx context.Context, databaseURL, migrationDirectory string) error {
	config := MigrationConfig{DatabaseURL: databaseURL, MigrationDirectory: migrationDirectory}
	if err := config.validateCore(); err != nil {
		return err
	}
	database, err := sql.Open("pgx", strings.TrimSpace(databaseURL))
	if err != nil {
		return err
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	defer database.Close()
	if err := database.PingContext(ctx); err != nil {
		return err
	}
	var sessionUser, currentUser, databaseOwner, schemaOwner string
	var canLogin, superuser, bypassRLS bool
	var gooseTableExists bool
	if err := database.QueryRowContext(ctx, `
		SELECT session_user, current_user, role.rolcanlogin, role.rolsuper, role.rolbypassrls,
			database_owner.rolname, schema_owner.rolname,
			pg_catalog.to_regclass('public.goose_db_version') IS NOT NULL
		FROM pg_catalog.pg_roles AS role
		JOIN pg_catalog.pg_database AS database ON database.datname = pg_catalog.current_database()
		JOIN pg_catalog.pg_roles AS database_owner ON database_owner.oid = database.datdba
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.nspname = 'public'
		JOIN pg_catalog.pg_roles AS schema_owner ON schema_owner.oid = namespace.nspowner
		WHERE role.rolname = current_user
	`).Scan(&sessionUser, &currentUser, &canLogin, &superuser, &bypassRLS, &databaseOwner, &schemaOwner, &gooseTableExists); err != nil {
		return fmt.Errorf("inspect legacy baseline: %w", err)
	}
	if sessionUser != currentUser || !canLogin || superuser || bypassRLS {
		return errors.New("legacy baseline requires one NOBYPASS application login")
	}
	var version *int64
	if gooseTableExists {
		version, err = gooseVersion(ctx, database)
		if err != nil {
			return err
		}
	}
	if databaseOwner == ownerRole {
		if version == nil || *version != cutoverVersion {
			return errors.New("cut-over database is not at the accepted fixture boundary")
		}
		return verifyLegacyRiverBaseline(ctx, database)
	}
	if databaseOwner != currentUser || schemaOwner != currentUser {
		return errors.New("fresh legacy baseline ownership contract failed")
	}
	if version != nil {
		if *version != cutoverVersion {
			return errors.New("legacy baseline refuses an intermediate or later goose version")
		}
		return verifyLegacyRiverBaseline(ctx, database)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.UpToContext(ctx, database, filepath.Clean(migrationDirectory), cutoverVersion); err != nil {
		return fmt.Errorf("apply accepted legacy baseline: %w", err)
	}
	pool, err := pgxpool.New(ctx, strings.TrimSpace(databaseURL))
	if err != nil {
		return fmt.Errorf("open legacy River baseline: %w", err)
	}
	defer pool.Close()
	riverMigrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("construct legacy River baseline: %w", err)
	}
	if _, err := riverMigrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("apply legacy River baseline: %w", err)
	}
	return nil
}

func verifyLegacyRiverBaseline(ctx context.Context, database *sql.DB) error {
	var present bool
	if err := database.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass('public.river_job') IS NOT NULL`).Scan(&present); err != nil {
		return err
	}
	if !present {
		return errors.New("cut-over fixture database is missing its legacy River baseline")
	}
	return nil
}

// Run applies migrations and writes the exact deployment evidence atomically.
func Run(ctx context.Context, config MigrationConfig) error {
	return runWithMaximumVersion(ctx, config, nil)
}

// RunToForFixture emits the production evidence schema while staying at an
// explicitly bounded accepted foundation version. It exists only for the
// foundation harness, which must not read or apply later product migrations.
func RunToForFixture(ctx context.Context, config MigrationConfig, maximumVersion int64) error {
	if maximumVersion <= 0 || maximumVersion > cutoverVersion {
		return ErrConfiguration
	}
	return runWithMaximumVersion(ctx, config, &maximumVersion)
}

func runWithMaximumVersion(ctx context.Context, config MigrationConfig, maximumVersion *int64) error {
	if err := config.validate(); err != nil {
		return err
	}
	if err := validateMigrationEvidencePrerequisite(config.EvidenceOut, config.CandidateSHA, config.ReleaseID); err != nil {
		return err
	}
	started := time.Now().UTC()
	prior, final, committed, connectionBoundaryPassed, err := migrate(ctx, config, maximumVersion)
	ended := time.Now().UTC()
	status := "passed"
	exitCode := 0
	var errorClass *string
	if err != nil {
		status, exitCode = "failed", 1
		class := classifyFailure(err, committed, true)
		errorClass = &class
	}
	connectionBoundaryStatus := "failed"
	if connectionBoundaryPassed {
		connectionBoundaryStatus = "passed"
	}
	record := evidenceRecord{
		SchemaVersion: "v2-004.migration-run.v1", CandidateSHA: config.CandidateSHA, ReleaseID: config.ReleaseID,
		CommandKind: "migration_up", StartedAt: started.Format(time.RFC3339Nano), EndedAt: ended.Format(time.RFC3339Nano),
		DurationMS: ended.Sub(started).Milliseconds(), PriorGooseVersion: prior, FinalGooseVersion: final,
		EndpointSHA256: endpointHash(config.DatabaseURL, config.EvidenceHashSalt), RoleContract: status,
		ConnectionBoundaryContract: connectionBoundaryStatus, OwnerACLContract: status, SecurityDefinerContract: status,
		ExitCode: exitCode, ErrorClass: errorClass,
	}
	if evidenceErr := writeEvidence(config.EvidenceOut, record); evidenceErr != nil {
		if committed {
			return fmt.Errorf("%w: %v", ErrMigrationCommittedEvidencePending, evidenceErr)
		}
		return evidenceErr
	}
	return err
}

func endpointHash(endpoint, salt string) string {
	digest := sha256.Sum256([]byte(salt + "\x00" + endpoint))
	return hex.EncodeToString(digest[:])
}

func migrate(ctx context.Context, config MigrationConfig, maximumVersion *int64) (prior *int64, final *int64, committed bool, connectionBoundaryPassed bool, resultErr error) {
	if err := config.validateCore(); err != nil {
		return nil, nil, false, false, err
	}
	database, err := openSingleConnectionDatabase(strings.TrimSpace(config.DatabaseURL))
	if err != nil {
		return nil, nil, false, false, err
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	if err := database.PingContext(ctx); err != nil {
		return nil, nil, false, false, fmt.Errorf("%w: target login: %w", errConnectionBoundaryContract, err)
	}
	if err := attestConnectionBoundary(ctx, database, config.DatabaseURL); err != nil {
		return nil, nil, false, false, fmt.Errorf("%w: %w", errConnectionBoundaryContract, err)
	}
	connectionBoundaryPassed = true
	if _, err := database.ExecContext(ctx, "SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED"); err != nil {
		return nil, nil, false, true, err
	}
	if _, err := database.ExecContext(ctx, "SET search_path TO pg_catalog, public, pg_temp"); err != nil {
		return nil, nil, false, true, err
	}
	if _, err := database.ExecContext(ctx, "SET row_security = on"); err != nil {
		return nil, nil, false, true, err
	}
	snapshot, err := loadMigrationSnapshot(ctx, database)
	if err != nil {
		return nil, nil, false, true, err
	}
	if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err != nil {
		return nil, nil, false, true, err
	}
	authenticatedBackendPID := snapshot.BackendPID
	if _, err := database.ExecContext(ctx, "SELECT pg_catalog.pg_advisory_lock($1)", advisoryLockID); err != nil {
		return nil, nil, false, true, fmt.Errorf("%w: acquire migration lock: %w", errDatabaseOperation, err)
	}
	defer func() {
		unlockContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = database.ExecContext(unlockContext, "SELECT pg_catalog.pg_advisory_unlock($1)", advisoryLockID)
	}()
	if _, err := database.ExecContext(ctx, "SET ROLE "+ownerRole); err != nil {
		return prior, nil, false, true, fmt.Errorf("%w: switch migration owner: %w", errDatabaseOperation, err)
	}
	ownerSnapshot, err := loadMigrationSnapshot(ctx, database)
	if err != nil {
		return prior, nil, false, true, fmt.Errorf("%w: inspect owner session: %w", errDatabaseOperation, err)
	}
	if err := validateMigrationSnapshot(ownerSnapshot, migrationPhaseOwner); err != nil {
		return prior, nil, false, true, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if ownerSnapshot.BackendPID != authenticatedBackendPID {
		return prior, nil, false, true, fmt.Errorf("%w: migration physical connection changed before Goose", errDatabaseOperation)
	}
	prior, err = gooseVersion(ctx, database)
	if err != nil {
		return nil, nil, false, true, fmt.Errorf("%w: read prior migration version: %w", errDatabaseOperation, err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		return prior, nil, false, true, fmt.Errorf("%w: configure migration dialect: %w", errDatabaseOperation, err)
	}
	if maximumVersion == nil {
		err = goose.UpContext(ctx, database, filepath.Clean(config.MigrationDirectory))
	} else {
		err = goose.UpToContext(ctx, database, filepath.Clean(config.MigrationDirectory), *maximumVersion)
	}
	if err != nil {
		observed, versionErr := gooseVersion(ctx, database)
		if versionErr == nil {
			final = observed
		}
		committed = migrationFailureMayHaveCommitted(observed, versionErr, prior)
		return prior, final, committed, true, fmt.Errorf("%w: apply migrations: %w", errDatabaseOperation, err)
	}
	committed = true
	final, err = gooseVersion(ctx, database)
	if err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: read final migration version: %w", errPostflightContract, err)
	}
	if _, err := database.ExecContext(ctx, "RESET ROLE"); err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: reset migration owner: %w", errPostflightContract, err)
	}
	postflight, err := loadMigrationSnapshot(ctx, database)
	if err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: inspect migration postflight: %w", errPostflightContract, err)
	}
	if err := validateMigrationSnapshot(postflight, migrationPhaseAuthenticated); err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateRelationOwnershipTransition(ownerSnapshot.RelationOwners, postflight.RelationOwners); err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateSchemaTransition(ownerSnapshot.Schemas, postflight.Schemas); err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateDefaultACLTransition(ownerSnapshot.DefaultACL, postflight.DefaultACL, false); err != nil {
		return prior, nil, true, true, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if postflight.BackendPID != authenticatedBackendPID {
		return prior, nil, true, true, fmt.Errorf("%w: migration physical connection changed during Goose", errPostflightContract)
	}
	return prior, final, true, true, nil
}

func migrationFailureMayHaveCommitted(observed *int64, recoveryErr error, prior *int64) bool {
	return recoveryErr != nil || !equalOptionalVersion(prior, observed)
}

func equalOptionalVersion(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func attestConnectionBoundary(ctx context.Context, target *sql.DB, targetURL string) error {
	rows, err := target.QueryContext(ctx, `
		SELECT datname
		FROM pg_catalog.pg_database
		WHERE datallowconn AND datname <> pg_catalog.current_database()
		ORDER BY datname
	`)
	if err != nil {
		return fmt.Errorf("connection boundary discovery failed: %w", err)
	}
	var siblings []string
	for rows.Next() {
		var sibling string
		if err := rows.Scan(&sibling); err != nil {
			_ = rows.Close()
			return fmt.Errorf("connection boundary discovery failed: %w", err)
		}
		siblings = append(siblings, sibling)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("connection boundary discovery failed: %w", err)
	}
	if len(siblings) == 0 {
		return errors.New("connection boundary has no denied database probe")
	}
	for _, sibling := range siblings {
		raw, err := siblingDatabaseURL(targetURL, sibling)
		if err != nil {
			return err
		}
		probe, err := sql.Open("pgx", raw)
		if err != nil {
			return errors.New("connection boundary probe failed")
		}
		probe.SetMaxOpenConns(1)
		probe.SetMaxIdleConns(0)
		probeContext, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = probe.PingContext(probeContext)
		cancel()
		_ = probe.Close()
		if err == nil || !isAuthenticationDenied(err) {
			return errors.New("connection boundary admitted a sibling or failed outside authentication")
		}
	}
	return nil
}

func siblingDatabaseURL(raw, database string) (string, error) {
	if validateDatabaseURL(raw) != nil || strings.TrimSpace(database) == "" {
		return "", ErrConfiguration
	}
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", ErrConfiguration
	}
	parsed.Path = "/" + url.PathEscape(database)
	parsed.RawPath = ""
	query := parsed.Query()
	query.Set("connect_timeout", "2")
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func isAuthenticationDenied(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && (postgresError.Code == "28000" || postgresError.Code == "28P01")
}

func gooseVersion(ctx context.Context, database *sql.DB) (*int64, error) {
	return gooseVersionQuery(ctx, database)
}

func gooseVersionQuery(ctx context.Context, database catalogQuerier) (*int64, error) {
	var version sql.NullInt64
	if err := database.QueryRowContext(ctx, `SELECT pg_catalog.max(version_id) FILTER (WHERE is_applied) FROM public.goose_db_version`).Scan(&version); err != nil {
		return nil, err
	}
	if !version.Valid {
		return nil, nil
	}
	value := version.Int64
	return &value, nil
}
