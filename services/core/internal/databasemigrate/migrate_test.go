package databasemigrate

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

type migrationTestConnector struct{ connects int }

func (connector *migrationTestConnector) Connect(context.Context) (driver.Conn, error) {
	connector.connects++
	return migrationTestDriverConn{}, nil
}

func (*migrationTestConnector) Driver() driver.Driver { return nil }

type migrationTestDriverConn struct{}

func (migrationTestDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (migrationTestDriverConn) Close() error              { return nil }
func (migrationTestDriverConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }
func (migrationTestDriverConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return nil, driver.ErrBadConn
}

func TestSingleConnectionConnectorFailsClosedOnReplacement(t *testing.T) {
	underlying := &migrationTestConnector{}
	database := sql.OpenDB(newSingleConnectionConnector(underlying))
	database.SetMaxOpenConns(1)
	defer database.Close()
	_, err := database.ExecContext(context.Background(), "SELECT 1")
	if !errors.Is(err, errMigrationPhysicalConnectionReplacement) || underlying.connects != 1 {
		t.Fatalf("database/sql replacement was not rejected before the driver: attempts=%d err=%v", underlying.connects, err)
	}
}

func TestMigrationConfigRequiresDedicatedValidatedInputs(t *testing.T) {
	evidencePath, _ := testEvidencePath(t, "migration.json")
	valid := MigrationConfig{
		DatabaseURL:        "postgres://zapna_core_migrator:secret@db.example/zapna?sslmode=require",
		MigrationDirectory: t.TempDir(), CandidateSHA: strings.Repeat("a", 40), ReleaseID: "release-1",
		EvidenceHashSalt: "0123456789abcdef0123456789abcdef", EvidenceOut: evidencePath,
	}
	if err := valid.validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	for _, mutate := range []func(*MigrationConfig){
		func(c *MigrationConfig) { c.DatabaseURL = "" },
		func(c *MigrationConfig) { c.MigrationDirectory = "." },
		func(c *MigrationConfig) { c.CandidateSHA = "candidate" },
		func(c *MigrationConfig) { c.ReleaseID = "release id" },
		func(c *MigrationConfig) { c.EvidenceHashSalt = "short" },
		func(c *MigrationConfig) { c.EvidenceOut = "relative.json" },
		func(c *MigrationConfig) { c.DatabaseURL += "&options=-crole%3Dzapna_core_owner" },
	} {
		config := valid
		mutate(&config)
		if err := config.validate(); err == nil {
			t.Fatalf("invalid config accepted: %#v", config)
		}
	}
}

func TestMigrationRunRejectsAuthorityPrerequisiteBeforeDatabase(t *testing.T) {
	for _, test := range []struct {
		name  string
		setup func(*testing.T, string)
	}{
		{name: "missing", setup: func(*testing.T, string) {}},
		{name: "manual directory", setup: func(t *testing.T, path string) {
			if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "malformed authority", setup: func(t *testing.T, path string) {
			if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(filepath.Dir(path), "authority.json"), []byte("{}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, _ := testEvidencePath(t, "migration.json")
			test.setup(t, path)
			config := MigrationConfig{
				DatabaseURL: "postgres://zapna_core_migrator:secret@127.0.0.1:1/zapna?sslmode=disable", MigrationDirectory: t.TempDir(),
				CandidateSHA: strings.Repeat("a", 40), ReleaseID: "release-1", EvidenceHashSalt: strings.Repeat("s", 32), EvidenceOut: path,
			}
			if err := Run(context.Background(), config); err == nil {
				t.Fatal("migration ran without a successful authority artifact")
			}
		})
	}
}

func TestFixtureMigrationCannotReachConsumerVersions(t *testing.T) {
	err := UpToForFixture(context.Background(), "postgres://zapna_core_migrator:opaque@db.example/zapna", t.TempDir(), cutoverVersion+1)
	if !errors.Is(err, ErrConfiguration) {
		t.Fatalf("consumer version fixture error = %v, want ErrConfiguration", err)
	}
}

func TestStagedFixtureMigrationRequiresPostCutoverVersion(t *testing.T) {
	err := UpToForStagedFixture(
		context.Background(),
		"postgres://zapna_core_migrator:opaque@db.example/zapna",
		t.TempDir(),
		cutoverVersion,
	)
	if !errors.Is(err, ErrConfiguration) {
		t.Fatalf("staged fixture boundary error = %v, want ErrConfiguration", err)
	}
}

func TestMigrationPreflightUsesOneCatalogQuery(t *testing.T) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "authority.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var function *ast.FuncDecl
	var queryObject *ast.Object
	for _, declaration := range parsed.Decls {
		candidate, ok := declaration.(*ast.FuncDecl)
		if ok && candidate.Recv == nil && candidate.Name.Name == "loadMigrationSnapshot" {
			if function != nil {
				t.Fatal("multiple top-level loadMigrationSnapshot declarations")
			}
			function = candidate
			continue
		}
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.CONST {
			continue
		}
		for _, specification := range general.Specs {
			value, ok := specification.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range value.Names {
				if name.Name == "migrationSnapshotQuery" {
					queryObject = name.Obj
				}
			}
		}
	}
	if function == nil || queryObject == nil {
		t.Fatal("exact snapshot function/query declarations are missing from authority.go")
	}
	if function.Type.TypeParams != nil || len(function.Type.Params.List) != 2 || function.Type.Results == nil || len(function.Type.Results.List) != 2 {
		t.Fatal("loadMigrationSnapshot must retain its exact two-parameter, two-result signature")
	}
	snapshotResult, snapshotResultOK := function.Type.Results.List[0].Type.(*ast.Ident)
	errorResult, errorResultOK := function.Type.Results.List[1].Type.(*ast.Ident)
	if len(function.Type.Results.List[0].Names) != 0 || len(function.Type.Results.List[1].Names) != 0 ||
		!snapshotResultOK || snapshotResult.Name != "migrationSnapshot" || !errorResultOK || errorResult.Name != "error" {
		t.Fatal("loadMigrationSnapshot must return (migrationSnapshot, error)")
	}
	var contextObject, databaseObject *ast.Object
	for _, field := range function.Type.Params.List {
		if len(field.Names) != 1 {
			continue
		}
		name := field.Names[0]
		switch parameterType := field.Type.(type) {
		case *ast.Ident:
			if name.Name == "database" && parameterType.Name == "catalogQuerier" {
				databaseObject = name.Obj
			}
		case *ast.SelectorExpr:
			packageName, ok := parameterType.X.(*ast.Ident)
			if name.Name == "ctx" && ok && packageName.Name == "context" && parameterType.Sel.Name == "Context" {
				contextObject = name.Obj
			}
		}
	}
	if contextObject == nil || databaseObject == nil {
		t.Fatal("loadMigrationSnapshot must declare ctx context.Context and database catalogQuerier")
	}
	allowedDatabaseUses := make(map[token.Pos]bool)
	queryCalls := 0
	var queryCallPosition token.Pos
	var allowedQuerySelector *ast.SelectorExpr
	ast.Inspect(function.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		receiver, ok := selector.X.(*ast.Ident)
		if !ok || receiver.Obj != databaseObject {
			return true
		}
		allowedDatabaseUses[receiver.Pos()] = true
		queryCalls++
		queryCallPosition = call.Pos()
		allowedQuerySelector = selector
		if selector.Sel.Name != "QueryRowContext" || len(call.Args) != 2 {
			t.Fatalf("loadMigrationSnapshot database receiver used by %s", selector.Sel.Name)
		}
		contextArgument, contextOK := call.Args[0].(*ast.Ident)
		queryArgument, queryOK := call.Args[1].(*ast.Ident)
		if !contextOK || contextArgument.Obj != contextObject || !queryOK || queryArgument.Obj != queryObject {
			t.Fatal("loadMigrationSnapshot must execute QueryRowContext(ctx, migrationSnapshotQuery)")
		}
		return true
	})
	ast.Inspect(function.Body, func(node ast.Node) bool {
		identifier, ok := node.(*ast.Ident)
		if ok && identifier.Obj == databaseObject && !allowedDatabaseUses[identifier.Pos()] {
			t.Fatalf("loadMigrationSnapshot database parameter escapes at offset %d", identifier.Pos())
		}
		return true
	})
	if queryCalls != 1 {
		t.Fatalf("loadMigrationSnapshot catalog round trips = %d, want exactly one", queryCalls)
	}
	ast.Inspect(function.Body, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && (selector.Sel.Name == "QueryContext" || selector.Sel.Name == "QueryRowContext") && selector != allowedQuerySelector {
			t.Fatalf("loadMigrationSnapshot contains an additional %s selector", selector.Sel.Name)
		}
		return true
	})
	var queryStatement ast.Stmt
	for _, statement := range function.Body.List {
		if statement.Pos() <= queryCallPosition && queryCallPosition < statement.End() {
			queryStatement = statement
			break
		}
	}
	if queryStatement == nil {
		t.Fatal("loadMigrationSnapshot query is not in the function body")
	}
	if _, ok := queryStatement.(*ast.AssignStmt); !ok {
		t.Fatalf("loadMigrationSnapshot query must execute in an unconditional top-level assignment, got %T", queryStatement)
	}
	containsClosure := false
	ast.Inspect(queryStatement, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			containsClosure = true
		}
		return true
	})
	if containsClosure {
		t.Fatal("loadMigrationSnapshot query must not be enclosed in a closure")
	}
	if strings.Count(migrationSnapshotQuery, "pg_catalog.") < 40 {
		t.Fatal("single snapshot query does not keep catalog references explicitly qualified")
	}
}

func TestSiblingDatabaseURLPreservesCredentialsAndRejectsStartupAuthority(t *testing.T) {
	raw := "postgres://zapna_core_migrator:opaque@db.example:5432/target?sslmode=require&application_name=core-migrate"
	got, err := siblingDatabaseURL(raw, "sibling-db")
	if err != nil {
		t.Fatal(err)
	}
	if got != "postgres://zapna_core_migrator:opaque@db.example:5432/sibling-db?application_name=core-migrate&connect_timeout=2&sslmode=require" {
		t.Fatalf("sibling URL = %q", got)
	}
	if _, err := siblingDatabaseURL(raw+"&role=zapna_core_owner", "sibling"); err == nil {
		t.Fatal("startup role was accepted")
	}
	if _, err := siblingDatabaseURL(raw, ""); err == nil {
		t.Fatal("empty sibling was accepted")
	}
}

func TestAuthenticationDenialClassificationRejectsDatabaseACLAndNetworkFailures(t *testing.T) {
	if !isAuthenticationDenied(&pgconn.PgError{Code: "28000"}) || !isAuthenticationDenied(&pgconn.PgError{Code: "28P01"}) {
		t.Fatal("authentication denial was not recognized")
	}
	if isAuthenticationDenied(&pgconn.PgError{Code: "42501"}) {
		t.Fatal("database ACL denial masqueraded as authentication isolation")
	}
	if isAuthenticationDenied(errors.New("connection refused")) {
		t.Fatal("network failure masqueraded as authentication isolation")
	}
}

func TestEndpointHashIsSaltedAndNeverReturnsEndpointText(t *testing.T) {
	first := endpointHash("postgres://user:secret@db.example/zapna", "salt-one-0123456789abcdef")
	second := endpointHash("postgres://user:secret@db.example/zapna", "salt-two-0123456789abcdef")
	if first == second || !hex64Pattern.MatchString(first) || strings.Contains(first, "db.example") {
		t.Fatalf("endpoint hashes first=%q second=%q", first, second)
	}
}

func TestEvidenceFailureClassificationIsExact(t *testing.T) {
	for _, test := range []struct {
		name      string
		err       error
		committed bool
		migration bool
		want      string
	}{
		{name: "preflight", err: errors.New("preflight"), want: "preflight_failed"},
		{name: "connection boundary", err: errConnectionBoundaryContract, want: "connection_boundary_failed"},
		{name: "database", err: errDatabaseOperation, want: "database_failed"},
		{name: "postflight", err: errPostflightContract, want: "postflight_failed"},
		{name: "authority committed", err: errPostflightContract, committed: true, want: "committed_evidence_pending"},
		{name: "migration committed", err: errPostflightContract, committed: true, migration: true, want: "migration_committed_evidence_pending"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := classifyFailure(test.err, test.committed, test.migration); got != test.want {
				t.Fatalf("classifyFailure = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAuthorityCommitErrorIsCommittedEvidencePending(t *testing.T) {
	for _, err := range []error{errors.New("commit transport failure"), context.Canceled, context.DeadlineExceeded} {
		if got := classifyFailure(errDatabaseOperation, authorityCommitMayHaveSucceeded(err), false); got != "committed_evidence_pending" {
			t.Fatalf("authority commit error %v classification = %q, want committed_evidence_pending", err, got)
		}
	}
	if got := classifyFailure(errDatabaseOperation, authorityCommitMayHaveSucceeded(sql.ErrTxDone), false); got != "database_failed" {
		t.Fatalf("proven pre-commit transaction completion classification = %q, want database_failed", got)
	}
}

func TestMigrationGooseErrorWithUnknownVersionIsCommittedEvidencePending(t *testing.T) {
	if got := classifyFailure(errDatabaseOperation, migrationFailureMayHaveCommitted(nil, errors.New("version recovery unavailable"), nil), true); got != "migration_committed_evidence_pending" {
		t.Fatalf("unknown post-error migration version classification = %q, want migration_committed_evidence_pending", got)
	}
	prior := int64ptr(cutoverVersion)
	if got := classifyFailure(errDatabaseOperation, migrationFailureMayHaveCommitted(int64ptr(cutoverVersion), nil, prior), true); got != "database_failed" {
		t.Fatalf("recovered unchanged migration version classification = %q, want database_failed", got)
	}
	if got := classifyFailure(errDatabaseOperation, migrationFailureMayHaveCommitted(int64ptr(cutoverVersion+1), nil, prior), true); got != "migration_committed_evidence_pending" {
		t.Fatalf("recovered changed migration version classification = %q, want migration_committed_evidence_pending", got)
	}
}

func TestGooseEntrypointsUseMigrationAuthority(t *testing.T) {
	coreRoot := filepath.Clean(filepath.Join("..", ".."))
	var violations []string
	err := filepath.WalkDir(coreRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		relative, err := filepath.Rel(coreRoot, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		gooseAliases := map[string]bool{}
		integrationDBAliases := map[string]bool{}
		for _, imported := range parsed.Imports {
			importPath := strings.Trim(imported.Path.Value, `"`)
			if importPath != "github.com/pressly/goose/v3" && importPath != "github.com/zapna/core/internal/testsupport/integrationdb" {
				continue
			}
			alias := "goose"
			if importPath != "github.com/pressly/goose/v3" {
				alias = "integrationdb"
			}
			if imported.Name != nil {
				alias = imported.Name.Name
			}
			if alias == "." {
				violations = append(violations, relative+": dot-imported migration entrypoint package")
				continue
			}
			if importPath == "github.com/pressly/goose/v3" {
				gooseAliases[alias] = true
			} else {
				integrationDBAliases[alias] = true
			}
		}
		directCalls := make(map[*ast.SelectorExpr][]ast.Expr)
		enclosingFunctions := make(map[*ast.SelectorExpr]string)
		ast.Inspect(parsed, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			directCalls[selector] = call.Args
			return true
		})
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			ast.Inspect(function.Body, func(node ast.Node) bool {
				selector, ok := node.(*ast.SelectorExpr)
				if ok {
					enclosingFunctions[selector] = function.Name.Name
				}
				return true
			})
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			identifier, ok := selector.X.(*ast.Ident)
			if !ok {
				return true
			}
			args, direct := directCalls[selector]
			functionName := enclosingFunctions[selector]
			if gooseAliases[identifier.Name] && isGooseUpSelector(selector.Sel.Name) {
				if direct && gooseEntrypointAllowed(relative, functionName, selector.Sel.Name, args) {
					return true
				}
				detail := "unauthorized"
				if !direct {
					detail = "indirect or aliased"
				}
				violations = append(violations, fmt.Sprintf("%s: %s goose.%s", relative, detail, selector.Sel.Name))
				return true
			}
			if integrationDBAliases[identifier.Name] &&
				(selector.Sel.Name == "DownOneAtExactHeadForFixture" || selector.Sel.Name == "ReapplyOneAtExactHeadForFixture") {
				if direct && boundedFixtureRollbackAllowed(relative, functionName, args) {
					return true
				}
				detail := "unauthorized"
				if !direct {
					detail = "indirect or aliased"
				}
				violations = append(violations, fmt.Sprintf("%s: %s integrationdb.%s", relative, detail, selector.Sel.Name))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("Goose entrypoint gate failed:\n%s", strings.Join(violations, "\n"))
	}
}

func isGooseUpSelector(selector string) bool {
	switch selector {
	case "Up", "UpContext", "UpTo", "UpToContext", "UpByOne", "UpByOneContext", "Run", "RunContext", "RunWithOptions", "RunWithOptionsContext", "Down", "DownContext", "DownTo", "DownToContext", "Redo", "RedoContext", "Reset", "ResetContext", "NewProvider", "Provider":
		return true
	default:
		return false
	}
}

func TestGooseSelectorGateRejectsProviderConstruction(t *testing.T) {
	for _, selector := range []string{"NewProvider", "Provider"} {
		if !isGooseUpSelector(selector) {
			t.Fatalf("goose.%s can bypass the migration-authority AST gate", selector)
		}
	}
}

func gooseEntrypointAllowed(path, function, selector string, args []ast.Expr) bool {
	type allowance struct {
		path           string
		function       string
		selector       string
		maximumVersion int64
		reason         string
	}
	allowlist := []allowance{
		{"internal/databasemigrate/migrate.go", "migrate", "UpContext", cutoverVersion, "production migration authority"},
		{"internal/databasemigrate/migrate.go", "migrate", "UpToContext", cutoverVersion, "production bounded migration authority"},
		{"internal/databasemigrate/migrate.go", "PrepareLegacyBaselineForFixture", "UpToContext", cutoverVersion, "accepted-boundary fixture authority"},
		{"internal/testsupport/integrationdb/postgres.go", "DownOneAtExactHeadForFixture", "DownContext", cutoverVersion, "audited exact-head fixture rollback seam"},
		{"internal/testsupport/integrationdb/postgres.go", "ReapplyOneAtExactHeadForFixture", "UpByOneContext", cutoverVersion, "audited exact-head fixture reapply seam"},
		{"internal/authstepup/security_event_integration_test.go", "TestSecurityEventIntegrationMigration057RepairsStalePayloadBeforeSafeConstraint", "UpTo", 202606290058, "pre-cutover stale-event fixture"},
		{"internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", "UpTo", 39, "explicit baseline-plus-V2-071 consumer fixture"},
		{"internal/fulfilmentwindows/store_integration_test.go", "openV2071IntegrationDatabase", "UpTo", 39, "explicit baseline-plus-V2-071 consumer fixture setup"},
		{"internal/storepayments/store_postgres_test.go", "openV2012ExactHeadFixture", "UpTo", 39, "private V2-012 exact-head fixture setup"},
	}
	for _, allowed := range allowlist {
		if allowed.path != path || allowed.function != function || allowed.selector != selector || allowed.reason == "" || allowed.maximumVersion <= 0 {
			continue
		}
		switch {
		case path == "internal/databasemigrate/migrate.go" && selector == "UpToContext":
			return boundedGooseVersion(args, "cutoverVersion", "maximumVersion")
		case selector == "UpTo" || selector == "UpToContext":
			return exactGooseVersion(args, allowed.maximumVersion)
		default:
			return true
		}
	}
	return false
}

func boundedFixtureRollbackAllowed(path, function string, args []ast.Expr) bool {
	type allowance struct {
		path           string
		function       string
		maximumVersion int64
		reason         string
	}
	for _, allowed := range []allowance{
		{"internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", 38, "negative exact-head mismatch probe that must not roll back"},
		{"internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", 39, "single-step V2-071 consumer rollback fixture"},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", 39, "private V2-012 exact-head rollback fixture"},
		{"internal/db/v2_029_upload_integration_test.go", "TestV2029FreshProduceDownMigrationCompatibility", 202607260029, "exact V2-029 fresh-kind rollback compatibility fixture"},
		{"internal/db/v2_029_fresh_route_registry_integration_test.go", "TestV2029FreshProduceRouteRegistryMigrationIsExpandOnlyAndRejectsConflicts", 202607260030, "exact V2-029 expand-only route rollback/reapply fixture"},
		{"internal/db/v2_033_import_kind_integration_test.go", "TestV2033ImportKindCompatibility", 202607280033, "exact V2-033 import-kind expand-only rollback fixture"},
	} {
		if allowed.path == path && allowed.function == function && allowed.reason != "" && allowed.maximumVersion > 0 {
			if exactGooseVersion(args, allowed.maximumVersion) {
				return true
			}
		}
	}
	return false
}

func TestBoundedFixtureRollbackGateRequiresExactCallerAndLiteralHead(t *testing.T) {
	literal := func(value string) []ast.Expr { return []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: value}} }
	if !gooseEntrypointAllowed("internal/testsupport/integrationdb/postgres.go", "DownOneAtExactHeadForFixture", "DownContext", nil) {
		t.Fatal("audited rollback seam cannot call goose.DownContext")
	}
	if !gooseEntrypointAllowed("internal/testsupport/integrationdb/postgres.go", "ReapplyOneAtExactHeadForFixture", "UpByOneContext", nil) {
		t.Fatal("audited reapply seam cannot call goose.UpByOneContext")
	}
	if gooseEntrypointAllowed("internal/testsupport/integrationdb/postgres.go", "anotherHelper", "DownContext", nil) {
		t.Fatal("raw goose.DownContext escaped the audited helper")
	}
	if gooseEntrypointAllowed("internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", "DownContext", nil) {
		t.Fatal("product fixture can call raw goose.DownContext")
	}
	if !boundedFixtureRollbackAllowed("internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", literal("39")) {
		t.Fatal("reviewed bounded rollback literal was rejected")
	}
	if !gooseEntrypointAllowed("internal/storepayments/store_postgres_test.go", "openV2012ExactHeadFixture", "UpTo", literal("39")) {
		t.Fatal("private V2-012 exact-head setup was rejected")
	}
	if !boundedFixtureRollbackAllowed("internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", literal("39")) {
		t.Fatal("private V2-012 exact-head rollback was rejected")
	}
	if !boundedFixtureRollbackAllowed("internal/db/v2_029_upload_integration_test.go", "TestV2029FreshProduceDownMigrationCompatibility", literal("202607260029")) {
		t.Fatal("V2-029 fresh-kind exact-head rollback was rejected")
	}
	if !boundedFixtureRollbackAllowed("internal/db/v2_029_fresh_route_registry_integration_test.go", "TestV2029FreshProduceRouteRegistryMigrationIsExpandOnlyAndRejectsConflicts", literal("202607260030")) {
		t.Fatal("V2-029 fresh-route exact-head rollback/reapply was rejected")
	}
	for _, test := range []struct {
		path     string
		function string
		args     []ast.Expr
	}{
		{"internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", literal("37")},
		{"internal/fulfilmentwindows/store_integration_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", []ast.Expr{ast.NewIdent("head")}},
		{"internal/fulfilmentwindows/store_integration_test.go", "anotherTest", literal("39")},
		{"internal/unlisted/store_test.go", "TestV2071MigrationUpDownUpAndTenantIsolation", literal("39")},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", literal("38")},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", literal("40")},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", []ast.Expr{ast.NewIdent("head")}},
		{"internal/storepayments/store_postgres_test.go", "anotherTest", literal("39")},
		{"internal/orderroot/schema_integration_test.go", "prepareOrderRootIntegrationDatabase", literal("39")},
	} {
		if boundedFixtureRollbackAllowed(test.path, test.function, test.args) {
			t.Fatalf("unauthorized bounded rollback accepted for %s", test.path)
		}
	}
	for _, test := range []struct {
		path, function, selector string
		args                     []ast.Expr
	}{
		{"internal/storepayments/store_postgres_test.go", "openV2012ExactHeadFixture", "UpTo", literal("38")},
		{"internal/storepayments/store_postgres_test.go", "openV2012ExactHeadFixture", "UpTo", literal("40")},
		{"internal/storepayments/store_postgres_test.go", "openV2012ExactHeadFixture", "UpTo", []ast.Expr{ast.NewIdent("head")}},
		{"internal/storepayments/store_postgres_test.go", "anotherHelper", "UpTo", literal("39")},
		{"internal/unlisted/store_postgres_test.go", "openV2012ExactHeadFixture", "UpTo", literal("39")},
		{"internal/orderroot/schema_integration_test.go", "prepareOrderRootIntegrationDatabase", "UpTo", literal("39")},
		{"internal/storepayments/store_postgres_test.go", "openV2012ExactHeadFixture", "Up", nil},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", "Down", nil},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", "DownContext", nil},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", "DownTo", literal("39")},
		{"internal/storepayments/store_postgres_test.go", "TestPostgresDownRefusesDurableEvidence", "DownToContext", literal("39")},
	} {
		if gooseEntrypointAllowed(test.path, test.function, test.selector, test.args) {
			t.Fatalf("unauthorized goose.%s accepted for %s", test.selector, test.path)
		}
	}
}

func exactGooseVersion(args []ast.Expr, accepted int64) bool {
	if len(args) == 0 {
		return false
	}
	literal, ok := args[len(args)-1].(*ast.BasicLit)
	if !ok || literal.Kind != token.INT {
		return false
	}
	value, err := strconv.ParseInt(literal.Value, 10, 64)
	return err == nil && value == accepted
}

func boundedGooseVersion(args []ast.Expr, acceptedIdentifiers ...string) bool {
	if len(args) == 0 {
		return false
	}
	version := args[len(args)-1]
	if identifier, ok := version.(*ast.Ident); ok {
		return slices.Contains(acceptedIdentifiers, identifier.Name)
	}
	if pointer, ok := version.(*ast.StarExpr); ok {
		identifier, ok := pointer.X.(*ast.Ident)
		return ok && slices.Contains(acceptedIdentifiers, identifier.Name)
	}
	literal, ok := version.(*ast.BasicLit)
	if !ok || literal.Kind != token.INT {
		return false
	}
	value, err := strconv.ParseInt(literal.Value, 10, 64)
	return err == nil && value <= cutoverVersion
}
