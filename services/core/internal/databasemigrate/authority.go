package databasemigrate

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	ownerRole       = "zapna_core_owner"
	migratorRole    = "zapna_core_migrator"
	runtimeRole     = "zapna_core_runtime"
	rawRole         = "zapna_import_parser_raw_executor"
	maintenanceRole = "zapna_import_parser_maintenance"

	acceptedFunctionInventorySHA256 = "dfe2375df8a61a12a39ab7e9de32a3f4e8358239f7a55f04cbb933e6989e7a63"
)

var (
	hex40Pattern                  = regexp.MustCompile(`^[a-f0-9]{40}$`)
	hex64Pattern                  = regexp.MustCompile(`^[a-f0-9]{64}$`)
	releaseIDPattern              = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	roleNamePattern               = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)
	errConnectionBoundaryContract = errors.New("connection boundary contract failed")
	errDatabaseOperation          = errors.New("database operation failed")
	errPostflightContract         = errors.New("postflight contract failed")
)

const cutoverVersion int64 = 202607190050

type AuthorityConfig struct {
	AdminDatabaseURL string
	MigratorPassword string
	ApplicationRole  string
	CandidateSHA     string
	ReleaseID        string
	EvidenceHashSalt string
	EvidenceOut      string
	afterMutation    func(string) error
}

func (config AuthorityConfig) validate() error {
	if validateDatabaseURL(config.AdminDatabaseURL) != nil || len(config.MigratorPassword) < 32 || len(config.MigratorPassword) > 128 ||
		!roleNamePattern.MatchString(config.ApplicationRole) || !hex40Pattern.MatchString(config.CandidateSHA) ||
		!releaseIDPattern.MatchString(config.ReleaseID) || len(config.EvidenceHashSalt) < 32 || !filepath.IsAbs(config.EvidenceOut) {
		return ErrConfiguration
	}
	return nil
}

// Cutover establishes the focused V2-004 owner/migrator/runtime contract in
// one admin transaction and emits only secret-safe evidence.
func Cutover(ctx context.Context, config AuthorityConfig) error {
	if err := config.validate(); err != nil {
		return err
	}
	started := time.Now().UTC()
	prior, final, committed, err := cutover(ctx, config)
	ended := time.Now().UTC()
	status, exitCode := "passed", 0
	var errorClass *string
	if err != nil {
		status, exitCode = "failed", 1
		class := classifyFailure(err, committed, false)
		errorClass = &class
	}
	record := evidenceRecord{
		SchemaVersion: "v2-004.migration-authority.v1", CandidateSHA: config.CandidateSHA, ReleaseID: config.ReleaseID,
		CommandKind: "authority_cutover", StartedAt: started.Format(time.RFC3339Nano), EndedAt: ended.Format(time.RFC3339Nano),
		DurationMS: ended.Sub(started).Milliseconds(), PriorGooseVersion: prior, FinalGooseVersion: final,
		EndpointSHA256: endpointHash(config.AdminDatabaseURL, config.EvidenceHashSalt), RoleContract: status,
		// The authority command is forbidden from receiving or constructing the
		// migrator URL, so it cannot honestly attest a live login boundary. The
		// following migration job owns both required login probes.
		ConnectionBoundaryContract: "failed", OwnerACLContract: status, SecurityDefinerContract: status,
		ExitCode: exitCode, ErrorClass: errorClass,
	}
	if evidenceErr := writeEvidence(config.EvidenceOut, record); evidenceErr != nil {
		if committed {
			return fmt.Errorf("committed_evidence_pending: %w", evidenceErr)
		}
		return evidenceErr
	}
	return err
}

func cutover(ctx context.Context, config AuthorityConfig) (prior *int64, final *int64, committed bool, resultErr error) {
	database, err := sql.Open("pgx", strings.TrimSpace(config.AdminDatabaseURL))
	if err != nil {
		return nil, nil, false, err
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	if err := database.PingContext(ctx); err != nil {
		return nil, nil, false, err
	}
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, nil, false, err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, "SET LOCAL search_path TO pg_catalog, public"); err != nil {
		return nil, nil, false, err
	}
	if _, err := transaction.ExecContext(ctx, "SET LOCAL row_security = on"); err != nil {
		return nil, nil, false, err
	}
	if _, err := transaction.ExecContext(ctx, "SET LOCAL standard_conforming_strings = on"); err != nil {
		return nil, nil, false, err
	}
	var standardConformingStrings string
	if err := transaction.QueryRowContext(ctx, "SELECT pg_catalog.current_setting('standard_conforming_strings')").Scan(&standardConformingStrings); err != nil || standardConformingStrings != "on" {
		return nil, nil, false, errors.New("authority cutover requires standard-conforming strings")
	}
	if _, err := transaction.ExecContext(ctx, "SELECT pg_catalog.pg_advisory_xact_lock($1)", advisoryLockID); err != nil {
		return nil, nil, false, err
	}
	var adminSuperuser bool
	if err := transaction.QueryRowContext(ctx, `SELECT rolsuper FROM pg_catalog.pg_roles WHERE rolname = current_user`).Scan(&adminSuperuser); err != nil || !adminSuperuser {
		return nil, nil, false, errors.New("authority cutover requires the deployment admin")
	}
	version, err := gooseVersionQuery(ctx, transaction)
	if err != nil || version == nil || *version != cutoverVersion {
		return version, nil, false, errors.New("authority cutover requires the accepted goose boundary")
	}
	prior = version
	var activeSessions int
	if err := transaction.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*) FROM pg_catalog.pg_stat_activity
		WHERE datname = pg_catalog.current_database() AND pid <> pg_catalog.pg_backend_pid() AND backend_type = 'client backend'
	`).Scan(&activeSessions); err != nil || activeSessions != 0 {
		return prior, nil, false, errors.New("authority cutover requires quiesced application and migration sessions")
	}
	legacy, err := loadCutoverPreflight(ctx, transaction, config.ApplicationRole)
	if err != nil {
		return prior, nil, false, err
	}
	if legacy.FunctionInventorySHA256 != acceptedFunctionInventorySHA256 {
		return prior, nil, false, fmt.Errorf("accepted function inventory drifted: got %s", legacy.FunctionInventorySHA256)
	}
	if err := validateCutoverOwners(legacy.Owners, config.ApplicationRole); err != nil {
		return prior, nil, false, err
	}
	if legacy.Owners["database"] == config.ApplicationRole {
		if err := validateLegacyCutoverACL(ctx, transaction); err != nil {
			return prior, nil, false, err
		}
	}
	for _, function := range legacy.SecurityDefiners {
		if function.OwnerBypassRLS {
			return prior, nil, false, errors.New("security definer has bypass owner")
		}
	}
	if err := reconcileRoles(ctx, transaction, config); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if err := applyFocusedOwnershipAndACL(ctx, transaction, config); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	unchangedRelations, err := loadUnrelatedRelationInventory(ctx, transaction)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if !maps.Equal(unchangedRelations, legacy.UnrelatedRelations) {
		for identity, before := range legacy.UnrelatedRelations {
			if unchangedRelations[identity] != before {
				return prior, nil, false, fmt.Errorf("%w: unrelated relation owner or ACL drifted: %s", errPostflightContract, identity)
			}
		}
		return prior, nil, false, fmt.Errorf("%w: unrelated relation inventory drifted", errPostflightContract)
	}
	postflight, err := loadMigrationSnapshot(ctx, transaction)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateCatalogSnapshot(postflight); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := transaction.Commit(); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	committed = true
	finalValue := cutoverVersion
	return prior, &finalValue, true, nil
}

func classifyFailure(err error, committed bool, migration bool) string {
	if committed {
		if migration {
			return "migration_committed_evidence_pending"
		}
		return "committed_evidence_pending"
	}
	switch {
	case errors.Is(err, errConnectionBoundaryContract):
		return "connection_boundary_failed"
	case errors.Is(err, errPostflightContract):
		return "postflight_failed"
	case errors.Is(err, errDatabaseOperation):
		return "database_failed"
	default:
		return "preflight_failed"
	}
}

type cutoverPreflight struct {
	FunctionInventorySHA256 string
	UnrelatedRelations      map[string]string
	SecurityDefiners        []functionState
	Owners                  map[string]string
}

func loadCutoverPreflight(ctx context.Context, transaction *sql.Tx, applicationRole string) (cutoverPreflight, error) {
	result := cutoverPreflight{Owners: make(map[string]string)}
	var application roleState
	if err := transaction.QueryRowContext(ctx, `
		SELECT rolname, rolcanlogin, rolsuper, rolbypassrls, rolcreatedb, rolcreaterole, rolreplication, rolinherit
		FROM pg_catalog.pg_roles WHERE rolname = $1
	`, applicationRole).Scan(&application.Name, &application.CanLogin, &application.Superuser, &application.BypassRLS, &application.CreateDB, &application.CreateRole, &application.Replication, &application.Inherit); err != nil {
		return result, errors.New("application role is missing")
	}
	if err := validateRole(application, roleState{Name: applicationRole, CanLogin: true, Inherit: true}); err != nil {
		return result, fmt.Errorf("application role: %w", err)
	}
	for _, object := range []struct{ key, query string }{
		{"database", `SELECT pg_catalog.pg_get_userbyid(datdba) FROM pg_catalog.pg_database WHERE datname = pg_catalog.current_database()`},
		{"schema:public", `SELECT pg_catalog.pg_get_userbyid(nspowner) FROM pg_catalog.pg_namespace WHERE nspname = 'public'`},
		{"table:goose_db_version", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.goose_db_version'::pg_catalog.regclass`},
		{"sequence:goose_db_version_id_seq", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.goose_db_version_id_seq'::pg_catalog.regclass`},
		{"table:stock_snapshot", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.stock_snapshot'::pg_catalog.regclass`},
	} {
		var owner string
		if err := transaction.QueryRowContext(ctx, object.query).Scan(&owner); err != nil {
			return result, errors.New("cutover object owner drifted")
		}
		result.Owners[object.key] = owner
	}
	var rowSecurity, forceRowSecurity bool
	if err := transaction.QueryRowContext(ctx, `
		SELECT relrowsecurity, relforcerowsecurity
		FROM pg_catalog.pg_class
		WHERE oid = 'public.stock_snapshot'::pg_catalog.regclass
	`).Scan(&rowSecurity, &forceRowSecurity); err != nil || !rowSecurity || !forceRowSecurity {
		return result, errors.New("stock snapshot forced RLS contract failed")
	}
	var err error
	result.SecurityDefiners, result.FunctionInventorySHA256, err = loadFunctionInventory(ctx, transaction, applicationRole)
	if err != nil {
		return result, err
	}
	result.UnrelatedRelations, err = loadUnrelatedRelationInventory(ctx, transaction)
	return result, err
}

func validateCutoverOwners(owners map[string]string, applicationRole string) error {
	wantLegacy, wantCutover := true, true
	for _, key := range []string{"database", "schema:public", "table:goose_db_version", "sequence:goose_db_version_id_seq", "table:stock_snapshot"} {
		wantLegacy = wantLegacy && owners[key] == applicationRole
		wantCutover = wantCutover && owners[key] == ownerRole
	}
	if !wantLegacy && !wantCutover {
		return errors.New("cutover object owners must be uniformly legacy or cut over")
	}
	return nil
}

func validateLegacyCutoverACL(ctx context.Context, database catalogQuerier) error {
	databaseACL, err := loadDatabaseACL(ctx, database)
	if err != nil {
		return err
	}
	schemaACL, err := loadSchemaACL(ctx, database)
	if err != nil {
		return err
	}
	stockACL, err := loadRelationACL(ctx, database, "stock_snapshot")
	if err != nil {
		return err
	}
	gooseACL, err := loadRelationACL(ctx, database, "goose_db_version")
	if err != nil {
		return err
	}
	if !sameACL(databaseACL, []aclState{{"PUBLIC", "CONNECT"}, {"PUBLIC", "TEMPORARY"}}) ||
		!sameACL(schemaACL, []aclState{{"PUBLIC", "USAGE"}}) || len(stockACL) != 0 || len(gooseACL) != 0 {
		return errors.New("legacy cutover ACL drifted")
	}
	for _, relation := range []string{"store", "outlet", "listing"} {
		ownerACL, err := loadGranteeRelationACL(ctx, database, relation, ownerRole)
		if err != nil {
			return err
		}
		if len(ownerACL) != 0 {
			return fmt.Errorf("legacy owner privilege drifted for %s", relation)
		}
	}
	return nil
}

func loadUnrelatedRelationInventory(ctx context.Context, database catalogQuerier) (map[string]string, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT pg_catalog.format('%I.%I', namespace.nspname, class.relname), class.relkind,
			pg_catalog.pg_get_userbyid(class.relowner),
			COALESCE((
				SELECT pg_catalog.string_agg(
					pg_catalog.format('%s:%s:%s', acl.grantee, acl.privilege_type, acl.is_grantable), ','
					ORDER BY acl.grantee, acl.privilege_type, acl.is_grantable
				)
				FROM pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault(
					CASE WHEN class.relkind = 'S' THEN 's'::"char" ELSE 'r'::"char" END, class.relowner
				))) AS acl
				WHERE acl.grantee <> class.relowner
					AND acl.grantee <> COALESCE((SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner'), 0)
			), '')
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE class.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
			AND NOT (namespace.nspname = 'public' AND class.relname IN ('goose_db_version', 'goose_db_version_id_seq', 'stock_snapshot'))
		ORDER BY 1
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect unrelated relation inventory: %w", err)
	}
	defer rows.Close()
	inventory := make(map[string]string)
	for rows.Next() {
		var identity, kind, owner, acl string
		if err := rows.Scan(&identity, &kind, &owner, &acl); err != nil {
			return nil, err
		}
		inventory[identity] = kind + "\x1f" + owner + "\x1f" + acl
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return inventory, nil
}

func reconcileRoles(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	for _, statement := range []string{
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator') THEN CREATE ROLE zapna_core_migrator; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_runtime') THEN CREATE ROLE zapna_core_runtime; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_raw_executor') THEN CREATE ROLE zapna_import_parser_raw_executor; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_maintenance') THEN CREATE ROLE zapna_import_parser_maintenance; END IF; END $$`,
		`ALTER ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_core_migrator LOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_raw_executor NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_maintenance NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
	} {
		if _, err := transaction.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	passwordStatement := "ALTER ROLE " + migratorRole + " PASSWORD " + quoteLiteral(config.MigratorPassword)
	if _, err := transaction.ExecContext(ctx, passwordStatement); err != nil {
		return errors.New("set migrator credential")
	}
	if err := afterAuthorityMutation(config, "roles"); err != nil {
		return err
	}
	databaseName, err := currentDatabase(ctx, transaction)
	if err != nil {
		return err
	}
	// V2-033 owns any external raw/maintenance login memberships. This cutover
	// removes every edge touching the migration/runtime/application authority
	// graph, including a forbidden raw/maintenance edge to the application,
	// while preserving unrelated V2-033 executor login custody.
	membershipRelevant := []string{ownerRole, migratorRole, runtimeRole, config.ApplicationRole}
	rows, err := transaction.QueryContext(ctx, `
		SELECT role.rolname, member.rolname
		FROM pg_catalog.pg_auth_members AS membership
		JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
		JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
		WHERE role.rolname = ANY($1::text[]) OR member.rolname = ANY($1::text[])
	`, pqTextArray(membershipRelevant))
	if err != nil {
		return err
	}
	var memberships [][2]string
	for rows.Next() {
		var edge [2]string
		if err := rows.Scan(&edge[0], &edge[1]); err != nil {
			rows.Close()
			return err
		}
		memberships = append(memberships, edge)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, edge := range memberships {
		if _, err := transaction.ExecContext(ctx, "REVOKE "+quoteIdentifier(edge[0])+" FROM "+quoteIdentifier(edge[1])); err != nil {
			return err
		}
	}
	for _, role := range []string{ownerRole, migratorRole, runtimeRole, rawRole, maintenanceRole, config.ApplicationRole} {
		if _, err := transaction.ExecContext(ctx, "ALTER ROLE "+quoteIdentifier(role)+" RESET ALL"); err != nil {
			return err
		}
		if _, err := transaction.ExecContext(ctx, "ALTER ROLE "+quoteIdentifier(role)+" IN DATABASE "+quoteIdentifier(databaseName)+" RESET ALL"); err != nil {
			return err
		}
	}
	if _, err := transaction.ExecContext(ctx, "ALTER DATABASE "+quoteIdentifier(databaseName)+" RESET ALL"); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, "GRANT "+ownerRole+" TO "+migratorRole+" WITH ADMIN FALSE, INHERIT FALSE, SET TRUE"); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, "GRANT "+runtimeRole+" TO "+quoteIdentifier(config.ApplicationRole)+" WITH ADMIN FALSE, INHERIT TRUE, SET FALSE"); err != nil {
		return err
	}
	return afterAuthorityMutation(config, "memberships_and_settings")
}

func applyFocusedOwnershipAndACL(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	databaseName, err := currentDatabase(ctx, transaction)
	if err != nil {
		return err
	}
	app := quoteIdentifier(config.ApplicationRole)
	classes := []struct {
		name       string
		statements []string
	}{
		{"ownership", []string{
			"ALTER DATABASE " + quoteIdentifier(databaseName) + " OWNER TO " + ownerRole,
			"ALTER SCHEMA public OWNER TO " + ownerRole,
			"ALTER TABLE public.goose_db_version OWNER TO " + ownerRole,
			"ALTER SEQUENCE public.goose_db_version_id_seq OWNER TO " + ownerRole,
			"ALTER TABLE public.stock_snapshot OWNER TO " + ownerRole,
			"GRANT REFERENCES ON public.store, public.outlet, public.listing TO " + ownerRole,
		}},
		{"database_acl", []string{
			"REVOKE CONNECT, TEMPORARY ON DATABASE " + quoteIdentifier(databaseName) + " FROM PUBLIC",
			"REVOKE ALL ON DATABASE " + quoteIdentifier(databaseName) + " FROM " + migratorRole + ", " + runtimeRole + ", " + app,
			"GRANT CONNECT ON DATABASE " + quoteIdentifier(databaseName) + " TO " + migratorRole,
			"GRANT CONNECT, TEMPORARY ON DATABASE " + quoteIdentifier(databaseName) + " TO " + runtimeRole,
		}},
		{"schema_acl", []string{
			"REVOKE ALL ON SCHEMA public FROM PUBLIC, " + runtimeRole + ", " + migratorRole + ", " + app,
			"GRANT USAGE ON SCHEMA public TO " + runtimeRole + ", " + migratorRole,
		}},
		{"relation_acl", []string{
			"REVOKE ALL ON TABLE public.stock_snapshot FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.stock_snapshot TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.goose_db_version FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT ON TABLE public.goose_db_version TO " + runtimeRole,
		}},
	}
	for _, class := range classes {
		for _, statement := range class.statements {
			if _, err := transaction.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		if err := afterAuthorityMutation(config, class.name); err != nil {
			return err
		}
	}
	return nil
}

func afterAuthorityMutation(config AuthorityConfig, class string) error {
	if config.afterMutation == nil {
		return nil
	}
	return config.afterMutation(class)
}

func currentDatabase(ctx context.Context, query catalogQuerier) (string, error) {
	var name string
	if err := query.QueryRowContext(ctx, `SELECT pg_catalog.current_database()`).Scan(&name); err != nil {
		return "", err
	}
	if !roleNamePattern.MatchString(name) {
		return "", errors.New("database identifier is invalid")
	}
	return name, nil
}

func quoteIdentifier(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
func quoteLiteral(value string) string    { return `'` + strings.ReplaceAll(value, `'`, `''`) + `'` }

// pgx accepts a PostgreSQL array literal for a text[] parameter.
func pqTextArray(values []string) string {
	quoted := make([]string, len(values))
	for index, value := range values {
		quoted[index] = `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	}
	return "{" + strings.Join(quoted, ",") + "}"
}

type migrationPhase uint8

const (
	migrationPhaseAuthenticated migrationPhase = iota
	migrationPhaseOwner
)

type roleState struct {
	Name        string
	CanLogin    bool
	Superuser   bool
	BypassRLS   bool
	CreateDB    bool
	CreateRole  bool
	Replication bool
	Inherit     bool
	Settings    []string
}

type membershipState struct {
	Role    string
	Member  string
	Admin   bool
	Inherit bool
	Set     bool
}

type aclState struct {
	Grantee   string
	Privilege string
}

type functionACLState struct {
	Grantee   string
	Privilege string
	Grantable bool
}

type functionState struct {
	Identity       string
	Owner          string
	OwnerBypassRLS bool
}

type functionInventoryState struct {
	Namespace             string
	Identity              string
	Owner                 string
	OwnerBypassRLS        bool
	SecurityDefiner       bool
	Kind                  string
	Definition            string
	Configuration         string
	ConfigurationSettings []string
	ACL                   string
	NonOwnerACL           []functionACLState
}

type migrationSnapshot struct {
	BackendPID              int
	SessionUser             string
	CurrentUser             string
	SearchPath              string
	RowSecurity             string
	TransactionIsolation    string
	Roles                   map[string]roleState
	DatabaseSettings        []string
	ApplicationRole         string
	Memberships             []membershipState
	Owners                  map[string]string
	DatabaseACL             []aclState
	SchemaACL               []aclState
	StockACL                []aclState
	GooseACL                []aclState
	ReferenceACL            map[string][]aclState
	StockRLSEnabled         bool
	StockRLSForced          bool
	SecurityDefiners        []functionState
	Functions               []functionInventoryState
	FunctionInventorySHA256 string
}

type catalogQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (s migrationSnapshot) clone() migrationSnapshot {
	clone := s
	clone.Roles = make(map[string]roleState, len(s.Roles))
	for key, value := range s.Roles {
		value.Settings = slices.Clone(value.Settings)
		clone.Roles[key] = value
	}
	clone.Memberships = slices.Clone(s.Memberships)
	clone.DatabaseSettings = slices.Clone(s.DatabaseSettings)
	clone.Owners = make(map[string]string, len(s.Owners))
	for key, value := range s.Owners {
		clone.Owners[key] = value
	}
	clone.SchemaACL = slices.Clone(s.SchemaACL)
	clone.DatabaseACL = slices.Clone(s.DatabaseACL)
	clone.StockACL = slices.Clone(s.StockACL)
	clone.GooseACL = slices.Clone(s.GooseACL)
	clone.ReferenceACL = make(map[string][]aclState, len(s.ReferenceACL))
	for key, value := range s.ReferenceACL {
		clone.ReferenceACL[key] = slices.Clone(value)
	}
	clone.SecurityDefiners = slices.Clone(s.SecurityDefiners)
	clone.Functions = slices.Clone(s.Functions)
	return clone
}

func validateMigrationSnapshot(snapshot migrationSnapshot, phase migrationPhase) error {
	if snapshot.BackendPID <= 0 {
		return errors.New("migration physical connection contract failed")
	}
	wantCurrent := migratorRole
	if phase == migrationPhaseOwner {
		wantCurrent = ownerRole
	}
	if snapshot.SessionUser != migratorRole || snapshot.CurrentUser != wantCurrent {
		return errors.New("migration identity contract failed")
	}
	if snapshot.SearchPath != "pg_catalog, public" || snapshot.RowSecurity != "on" || snapshot.TransactionIsolation != "read committed" {
		return errors.New("migration session contract failed")
	}
	return validateCatalogSnapshot(snapshot)
}

func validateCatalogSnapshot(snapshot migrationSnapshot) error {
	if len(snapshot.DatabaseSettings) != 0 {
		return errors.New("database settings drifted")
	}
	if err := validateRole(snapshot.Roles[migratorRole], roleState{Name: migratorRole, CanLogin: true, BypassRLS: true}); err != nil {
		return fmt.Errorf("migrator role: %w", err)
	}
	if err := validateRole(snapshot.Roles[ownerRole], roleState{Name: ownerRole}); err != nil {
		return fmt.Errorf("owner role: %w", err)
	}
	if err := validateRole(snapshot.Roles[runtimeRole], roleState{Name: runtimeRole}); err != nil {
		return fmt.Errorf("runtime role: %w", err)
	}
	if err := validateRole(snapshot.Roles[rawRole], roleState{Name: rawRole}); err != nil {
		return fmt.Errorf("raw executor role: %w", err)
	}
	if err := validateRole(snapshot.Roles[maintenanceRole], roleState{Name: maintenanceRole}); err != nil {
		return fmt.Errorf("maintenance role: %w", err)
	}
	if snapshot.ApplicationRole == "" {
		return errors.New("application role contract failed")
	}
	if !snapshot.StockRLSEnabled || !snapshot.StockRLSForced {
		return errors.New("stock snapshot forced RLS contract failed")
	}
	if err := validateRole(snapshot.Roles[snapshot.ApplicationRole], roleState{Name: snapshot.ApplicationRole, CanLogin: true, Inherit: true}); err != nil {
		return fmt.Errorf("application role: %w", err)
	}
	wantMemberships := []membershipState{
		{Role: ownerRole, Member: migratorRole, Set: true},
		{Role: runtimeRole, Member: snapshot.ApplicationRole, Inherit: true},
	}
	if !sameMemberships(snapshot.Memberships, wantMemberships) {
		return errors.New("migration membership contract failed")
	}
	for key, want := range map[string]string{
		"database": ownerRole, "schema:public": ownerRole,
		"table:goose_db_version": ownerRole, "sequence:goose_db_version_id_seq": ownerRole, "table:stock_snapshot": ownerRole,
	} {
		if snapshot.Owners[key] != want {
			return fmt.Errorf("owner contract failed for %s", key)
		}
	}
	if !sameACL(snapshot.DatabaseACL, []aclState{{migratorRole, "CONNECT"}, {runtimeRole, "CONNECT"}, {runtimeRole, "TEMPORARY"}}) ||
		!sameACL(snapshot.SchemaACL, []aclState{{migratorRole, "USAGE"}, {runtimeRole, "USAGE"}}) ||
		!sameACL(snapshot.StockACL, []aclState{{runtimeRole, "INSERT"}, {runtimeRole, "SELECT"}, {runtimeRole, "UPDATE"}}) ||
		!sameACL(snapshot.GooseACL, []aclState{{runtimeRole, "SELECT"}}) {
		return errors.New("migration ACL contract failed")
	}
	for _, relation := range []string{"store", "outlet", "listing"} {
		if !sameACL(snapshot.ReferenceACL[relation], []aclState{{ownerRole, "REFERENCES"}}) {
			return fmt.Errorf("owner reference ACL contract failed for %s", relation)
		}
	}
	for _, function := range snapshot.SecurityDefiners {
		if function.OwnerBypassRLS {
			return fmt.Errorf("security definer %s has bypass owner", function.Identity)
		}
	}
	for _, function := range snapshot.Functions {
		if function.Namespace != "public" || function.Owner != ownerRole || function.OwnerBypassRLS {
			return fmt.Errorf("additive function contract failed for %s", function.Identity)
		}
		if function.ACL == "" {
			return fmt.Errorf("additive function %s retains default privileges", function.Identity)
		}
		for _, acl := range function.NonOwnerACL {
			if acl.Privilege != "EXECUTE" || acl.Grantable || (acl.Grantee != runtimeRole && acl.Grantee != rawRole && acl.Grantee != maintenanceRole) {
				return fmt.Errorf("additive function %s has unsafe ACL", function.Identity)
			}
		}
		if function.SecurityDefiner && !slices.Equal(function.ConfigurationSettings, []string{"search_path=pg_catalog, public"}) {
			return fmt.Errorf("security definer %s has unpinned search path", function.Identity)
		}
	}
	if snapshot.FunctionInventorySHA256 != acceptedFunctionInventorySHA256 {
		return fmt.Errorf("function inventory contract failed: got %s want %s", snapshot.FunctionInventorySHA256, acceptedFunctionInventorySHA256)
	}
	return nil
}

const migrationSnapshotQuery = `
WITH application_roles AS (
	SELECT member.rolname
	FROM pg_catalog.pg_auth_members AS membership
	JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
	JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
	WHERE role.rolname = 'zapna_core_runtime' AND member.rolcanlogin
	ORDER BY member.rolname
), selected_roles AS (
	SELECT role.*
	FROM pg_catalog.pg_roles AS role
	WHERE role.rolname IN (
		'zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime',
		'zapna_import_parser_raw_executor', 'zapna_import_parser_maintenance'
	) OR role.rolname IN (SELECT rolname FROM application_roles)
), public_relations AS (
	SELECT class.*, namespace.nspname
	FROM pg_catalog.pg_class AS class
	JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
	WHERE namespace.nspname = 'public'
), user_functions AS (
	SELECT namespace.nspname AS namespace,
		pg_catalog.format('%I.%I(%s)', namespace.nspname, procedure.proname, pg_catalog.pg_get_function_identity_arguments(procedure.oid)) AS identity,
		owner.rolname AS owner, owner.rolbypassrls AS owner_bypass_rls, procedure.prosecdef AS security_definer,
		procedure.prokind AS kind, pg_catalog.pg_get_functiondef(procedure.oid) AS definition,
		COALESCE(procedure.proconfig::text, '') AS configuration,
		COALESCE(pg_catalog.to_jsonb(procedure.proconfig), '[]'::jsonb) AS configuration_settings,
		COALESCE(procedure.proacl::text, '') AS acl,
		COALESCE((
			SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
				'Grantee', CASE WHEN function_acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(function_acl.grantee) END,
				'Privilege', function_acl.privilege_type, 'Grantable', function_acl.is_grantable
			) ORDER BY 1)
			FROM pg_catalog.aclexplode(COALESCE(procedure.proacl, pg_catalog.acldefault('f', procedure.proowner))) AS function_acl
			WHERE function_acl.grantee <> procedure.proowner
		), '[]'::jsonb) AS non_owner_acl
	FROM pg_catalog.pg_proc AS procedure
	JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = procedure.pronamespace
	JOIN pg_catalog.pg_roles AS owner ON owner.oid = procedure.proowner
	WHERE procedure.prokind IN ('f', 'p')
		AND namespace.nspname <> 'pg_catalog'
		AND namespace.nspname <> 'information_schema'
		AND namespace.nspname !~ '^pg_toast'
		AND namespace.nspname !~ '^pg_temp_'
	ORDER BY identity
), user_security_definers AS (
	SELECT identity, owner, owner_bypass_rls
	FROM user_functions
	WHERE security_definer
	ORDER BY identity
)
SELECT pg_catalog.pg_backend_pid(), session_user, current_user,
	pg_catalog.current_setting('search_path'),
	pg_catalog.current_setting('row_security'),
	pg_catalog.current_setting('transaction_isolation'),
	COALESCE((SELECT pg_catalog.jsonb_agg(rolname ORDER BY rolname) FROM application_roles), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Name', role.rolname, 'CanLogin', role.rolcanlogin, 'Superuser', role.rolsuper,
			'BypassRLS', role.rolbypassrls, 'CreateDB', role.rolcreatedb, 'CreateRole', role.rolcreaterole,
			'Replication', role.rolreplication, 'Inherit', role.rolinherit,
			'Settings', COALESCE((
				SELECT pg_catalog.jsonb_agg(config ORDER BY config)
				FROM pg_catalog.pg_db_role_setting AS setting
				CROSS JOIN LATERAL pg_catalog.unnest(setting.setconfig) AS config
				WHERE setting.setrole = role.oid
			), '[]'::jsonb)
		) ORDER BY role.rolname) FROM selected_roles AS role
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(config ORDER BY config)
		FROM pg_catalog.pg_db_role_setting AS setting
		JOIN pg_catalog.pg_database AS target ON target.oid = setting.setdatabase
		CROSS JOIN LATERAL pg_catalog.unnest(setting.setconfig) AS config
		WHERE setting.setrole = 0 AND target.datname = pg_catalog.current_database()
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Role', role.rolname, 'Member', member.rolname, 'Admin', membership.admin_option,
			'Inherit', membership.inherit_option, 'Set', membership.set_option
		) ORDER BY role.rolname, member.rolname)
		FROM pg_catalog.pg_auth_members AS membership
		JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
		JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
		WHERE role.rolname IN ('zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime')
			OR member.rolname IN ('zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime')
			OR role.rolname IN (SELECT rolname FROM application_roles)
			OR member.rolname IN (SELECT rolname FROM application_roles)
	), '[]'::jsonb)::text,
	(SELECT pg_catalog.pg_get_userbyid(datdba) FROM pg_catalog.pg_database WHERE datname = pg_catalog.current_database()),
	(SELECT pg_catalog.pg_get_userbyid(nspowner) FROM pg_catalog.pg_namespace WHERE nspname = 'public'),
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'goose_db_version' AND relkind IN ('r', 'p')),
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'goose_db_version_id_seq' AND relkind = 'S'),
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'stock_snapshot' AND relkind IN ('r', 'p')),
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type
		) ORDER BY 1)
		FROM pg_catalog.pg_database AS target
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(target.datacl, pg_catalog.acldefault('d', target.datdba))) AS acl
		WHERE target.datname = pg_catalog.current_database() AND acl.grantee <> target.datdba
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type
		) ORDER BY 1)
		FROM pg_catalog.pg_namespace AS namespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(namespace.nspacl, pg_catalog.acldefault('n', namespace.nspowner))) AS acl
		WHERE namespace.nspname = 'public' AND acl.grantee <> namespace.nspowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type
		) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'stock_snapshot' AND relation.relkind IN ('r', 'p') AND acl.grantee <> relation.relowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type
		) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'goose_db_version' AND relation.relkind IN ('r', 'p') AND acl.grantee <> relation.relowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'store' AND relation.relkind IN ('r', 'p') AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner')
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'outlet' AND relation.relkind IN ('r', 'p') AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner')
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'listing' AND relation.relkind IN ('r', 'p') AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner')
	), '[]'::jsonb)::text,
	(SELECT relrowsecurity FROM public_relations WHERE relname = 'stock_snapshot' AND relkind IN ('r', 'p')),
	(SELECT relforcerowsecurity FROM public_relations WHERE relname = 'stock_snapshot' AND relkind IN ('r', 'p')),
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Namespace', namespace, 'Identity', identity, 'Owner', owner, 'OwnerBypassRLS', owner_bypass_rls,
			'SecurityDefiner', security_definer, 'Kind', kind, 'Definition', definition,
			'Configuration', configuration, 'ConfigurationSettings', configuration_settings,
			'ACL', acl, 'NonOwnerACL', non_owner_acl
		) ORDER BY identity) FROM user_functions
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Identity', identity, 'Owner', owner, 'OwnerBypassRLS', owner_bypass_rls
		) ORDER BY identity) FROM user_security_definers
	), '[]'::jsonb)::text
`

func loadMigrationSnapshot(ctx context.Context, database catalogQuerier) (migrationSnapshot, error) {
	var snapshot migrationSnapshot
	var applicationJSON, rolesJSON, settingsJSON, membershipsJSON string
	var databaseACLJSON, schemaACLJSON, stockACLJSON, gooseACLJSON string
	var storeACLJSON, outletACLJSON, listingACLJSON, functionsJSON, securityDefinersJSON string
	var databaseOwner, schemaOwner, gooseOwner, gooseSequenceOwner, stockOwner string
	err := database.QueryRowContext(ctx, migrationSnapshotQuery).Scan(
		&snapshot.BackendPID, &snapshot.SessionUser, &snapshot.CurrentUser, &snapshot.SearchPath, &snapshot.RowSecurity, &snapshot.TransactionIsolation,
		&applicationJSON, &rolesJSON, &settingsJSON, &membershipsJSON,
		&databaseOwner, &schemaOwner, &gooseOwner, &gooseSequenceOwner, &stockOwner,
		&databaseACLJSON, &schemaACLJSON, &stockACLJSON, &gooseACLJSON, &storeACLJSON, &outletACLJSON, &listingACLJSON,
		&snapshot.StockRLSEnabled, &snapshot.StockRLSForced, &functionsJSON, &securityDefinersJSON,
	)
	if err != nil {
		return snapshot, fmt.Errorf("inspect migration catalog: %w", err)
	}
	var applicationRoles []string
	if err := decodeCatalogJSON(applicationJSON, &applicationRoles); err != nil || len(applicationRoles) != 1 {
		return snapshot, errors.New("application runtime login contract failed")
	}
	snapshot.ApplicationRole = applicationRoles[0]
	var roles []roleState
	if err := decodeCatalogJSON(rolesJSON, &roles); err != nil {
		return snapshot, err
	}
	snapshot.Roles = make(map[string]roleState, len(roles))
	for _, role := range roles {
		snapshot.Roles[role.Name] = role
	}
	if err := decodeCatalogJSON(settingsJSON, &snapshot.DatabaseSettings); err != nil {
		return snapshot, err
	}
	if err := decodeCatalogJSON(membershipsJSON, &snapshot.Memberships); err != nil {
		return snapshot, err
	}
	snapshot.Owners = map[string]string{
		"database": databaseOwner, "schema:public": schemaOwner, "table:goose_db_version": gooseOwner,
		"sequence:goose_db_version_id_seq": gooseSequenceOwner, "table:stock_snapshot": stockOwner,
	}
	for raw, destination := range map[string]*[]aclState{
		databaseACLJSON: &snapshot.DatabaseACL, schemaACLJSON: &snapshot.SchemaACL,
		stockACLJSON: &snapshot.StockACL, gooseACLJSON: &snapshot.GooseACL,
	} {
		if err := decodeCatalogJSON(raw, destination); err != nil {
			return snapshot, err
		}
	}
	snapshot.ReferenceACL = make(map[string][]aclState, 3)
	for relation, raw := range map[string]string{"store": storeACLJSON, "outlet": outletACLJSON, "listing": listingACLJSON} {
		var acl []aclState
		if err := decodeCatalogJSON(raw, &acl); err != nil {
			return snapshot, err
		}
		snapshot.ReferenceACL[relation] = acl
	}
	var functions []functionInventoryState
	if err := decodeCatalogJSON(functionsJSON, &functions); err != nil {
		return snapshot, err
	}
	for _, function := range functions {
		if function.Owner == ownerRole {
			snapshot.Functions = append(snapshot.Functions, function)
		}
	}
	var securityDefiners []functionState
	if err := decodeCatalogJSON(securityDefinersJSON, &securityDefiners); err != nil {
		return snapshot, err
	}
	snapshot.SecurityDefiners = securityDefiners
	snapshot.FunctionInventorySHA256 = hashFunctionInventory(functions, snapshot.ApplicationRole)
	return snapshot, nil
}

func decodeCatalogJSON(raw string, destination any) error {
	if err := json.Unmarshal([]byte(raw), destination); err != nil {
		return fmt.Errorf("decode migration catalog: %w", err)
	}
	return nil
}

func hashFunctionInventory(functions []functionInventoryState, applicationRole string) string {
	hash := sha256.New()
	for _, function := range functions {
		if function.Owner == ownerRole {
			continue
		}
		owner, acl := function.Owner, function.ACL
		if owner == applicationRole {
			owner = "$application"
			acl = strings.ReplaceAll(acl, applicationRole, "$application")
		}
		_, _ = fmt.Fprintf(hash, "%s\x1f%s\x1f%t\x1f%s\x1f%s\x1f%s\x1f%s\x1e", function.Identity, owner, function.SecurityDefiner, function.Kind, function.Definition, function.Configuration, acl)
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func loadDatabaseACL(ctx context.Context, database catalogQuerier) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type
		FROM pg_catalog.pg_database AS target
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(target.datacl, pg_catalog.acldefault('d', target.datdba))) AS acl
		WHERE target.datname = pg_catalog.current_database() AND acl.grantee <> target.datdba
		ORDER BY 1, 2
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect database ACL: %w", err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func loadSchemaACL(ctx context.Context, database catalogQuerier) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type
		FROM pg_catalog.pg_namespace AS namespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(namespace.nspacl, pg_catalog.acldefault('n', namespace.nspowner))) AS acl
		WHERE namespace.nspname = 'public' AND acl.grantee <> namespace.nspowner
		ORDER BY 1, 2
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect public schema ACL: %w", err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func loadRelationACL(ctx context.Context, database catalogQuerier, relation string) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault('r', class.relowner))) AS acl
		WHERE namespace.nspname = 'public' AND class.relname = $1 AND class.relkind IN ('r', 'p') AND acl.grantee <> class.relowner
		ORDER BY 1, 2
	`, relation)
	if err != nil {
		return nil, fmt.Errorf("inspect %s ACL: %w", relation, err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func loadGranteeRelationACL(ctx context.Context, database catalogQuerier, relation, grantee string) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(acl.grantee), acl.privilege_type
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault('r', class.relowner))) AS acl
		WHERE namespace.nspname = 'public' AND class.relname = $1 AND class.relkind IN ('r', 'p')
			AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = $2)
		ORDER BY 1, 2
	`, relation, grantee)
	if err != nil {
		return nil, fmt.Errorf("inspect %s grantee ACL: %w", relation, err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func scanACL(rows *sql.Rows) ([]aclState, error) {
	var values []aclState
	for rows.Next() {
		var value aclState
		if err := rows.Scan(&value.Grantee, &value.Privilege); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func loadFunctionInventory(ctx context.Context, database catalogQuerier, applicationRole string) ([]functionState, string, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT namespace.nspname,
			pg_catalog.format('%I.%I(%s)', namespace.nspname, procedure.proname, pg_catalog.pg_get_function_identity_arguments(procedure.oid)),
			owner.rolname, owner.rolbypassrls, procedure.prosecdef, procedure.prokind,
			pg_catalog.pg_get_functiondef(procedure.oid), COALESCE(procedure.proconfig::text, ''), COALESCE(procedure.proacl::text, '')
		FROM pg_catalog.pg_proc AS procedure
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = procedure.pronamespace
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = procedure.proowner
		WHERE procedure.prokind IN ('f', 'p')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
		ORDER BY 2
	`)
	if err != nil {
		return nil, "", fmt.Errorf("inspect function inventory: %w", err)
	}
	defer rows.Close()
	hash := sha256.New()
	var securityDefiners []functionState
	for rows.Next() {
		var namespace, identity, owner, kind, definition, configuration, acl string
		var ownerBypass, securityDefiner bool
		if err := rows.Scan(&namespace, &identity, &owner, &ownerBypass, &securityDefiner, &kind, &definition, &configuration, &acl); err != nil {
			return nil, "", err
		}
		if securityDefiner {
			securityDefiners = append(securityDefiners, functionState{Identity: identity, Owner: owner, OwnerBypassRLS: ownerBypass})
		}
		normalizedOwner := owner
		if owner == applicationRole {
			normalizedOwner = "$application"
			acl = strings.ReplaceAll(acl, applicationRole, "$application")
		}
		_, _ = fmt.Fprintf(hash, "%s\x1f%s\x1f%t\x1f%s\x1f%s\x1f%s\x1f%s\x1e", identity, normalizedOwner, securityDefiner, kind, definition, configuration, acl)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	return securityDefiners, fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func sameMemberships(got, want []membershipState) bool {
	key := func(value membershipState) string {
		return fmt.Sprintf("%s\x00%s\x00%t\x00%t\x00%t", value.Role, value.Member, value.Admin, value.Inherit, value.Set)
	}
	gotKeys := make([]string, len(got))
	wantKeys := make([]string, len(want))
	for index := range got {
		gotKeys[index] = key(got[index])
	}
	for index := range want {
		wantKeys[index] = key(want[index])
	}
	slices.Sort(gotKeys)
	slices.Sort(wantKeys)
	return slices.Equal(gotKeys, wantKeys)
}

func validateRole(got roleState, want roleState) error {
	got.Settings = slices.Clone(got.Settings)
	slices.Sort(got.Settings)
	if got.Name != want.Name || got.CanLogin != want.CanLogin || got.Superuser != want.Superuser || got.BypassRLS != want.BypassRLS ||
		got.CreateDB != want.CreateDB || got.CreateRole != want.CreateRole || got.Replication != want.Replication || got.Inherit != want.Inherit || len(got.Settings) != 0 {
		return errors.New("attributes or settings drifted")
	}
	return nil
}

func sameACL(got, want []aclState) bool {
	key := func(value aclState) string { return value.Grantee + "\x00" + value.Privilege }
	gotKeys := make([]string, len(got))
	wantKeys := make([]string, len(want))
	for index := range got {
		gotKeys[index] = key(got[index])
	}
	for index := range want {
		wantKeys[index] = key(want[index])
	}
	slices.Sort(gotKeys)
	slices.Sort(wantKeys)
	return slices.Equal(gotKeys, wantKeys)
}

func validateDatabaseURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" || parsed.User == nil || parsed.Host == "" || strings.Trim(parsed.Path, "/") == "" {
		return ErrConfiguration
	}
	allowed := map[string]bool{
		"application_name": true, "channel_binding": true, "connect_timeout": true,
		"sslcert": true, "sslcrl": true, "sslcrldir": true, "sslkey": true, "sslmode": true, "sslrootcert": true,
		"target_session_attrs": true,
	}
	for key, values := range parsed.Query() {
		if !allowed[key] || len(values) != 1 {
			return ErrConfiguration
		}
	}
	return nil
}

type evidenceRecord struct {
	SchemaVersion              string  `json:"schema_version"`
	CandidateSHA               string  `json:"candidate_sha"`
	ReleaseID                  string  `json:"release_id"`
	CommandKind                string  `json:"command_kind"`
	StartedAt                  string  `json:"started_at"`
	EndedAt                    string  `json:"ended_at"`
	DurationMS                 int64   `json:"duration_ms"`
	PriorGooseVersion          *int64  `json:"prior_goose_version"`
	FinalGooseVersion          *int64  `json:"final_goose_version"`
	EndpointSHA256             string  `json:"endpoint_sha256"`
	RoleContract               string  `json:"role_contract"`
	ConnectionBoundaryContract string  `json:"connection_boundary_contract"`
	OwnerACLContract           string  `json:"owner_acl_contract"`
	SecurityDefinerContract    string  `json:"security_definer_contract"`
	ExitCode                   int     `json:"exit_code"`
	ErrorClass                 *string `json:"error_class"`
}

func writeEvidence(path string, evidence evidenceRecord) error {
	if !filepath.IsAbs(path) || !hex40Pattern.MatchString(evidence.CandidateSHA) || !hex64Pattern.MatchString(evidence.EndpointSHA256) ||
		!releaseIDPattern.MatchString(evidence.ReleaseID) || evidence.DurationMS < 0 {
		return ErrConfiguration
	}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, ".migration-evidence-*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Link(temporaryPath, path)
}
