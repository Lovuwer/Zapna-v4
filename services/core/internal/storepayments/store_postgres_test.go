//go:build integration

package storepayments

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const v2012FixtureVersion = int64(39)

var v2012MigrationManifest = [...]string{
	"202606280001_v2_004_base_tables.sql",
	"202606280050_v2_050_api_versioning.sql",
	"202606290050_v2_050_observation_hll_window_fix.sql",
	"202606290051_v2_050_raw_compatibility_telemetry.sql",
	"202606290052_v2_050_raw_compatibility_telemetry_hash.sql",
	"202606290053_v2_026_auth_step_up_hardening.sql",
	"202606290054_v2_026_phone_risk_data.sql",
	"202606290055_v2_026_phone_digest_constraints.sql",
	"202606290056_v2_026_auth_step_up_production_guards.sql",
	"202606290057_v2_026_auth_security_event_audit.sql",
	"202606290058_v2_026_auth_security_event_safe_payload_repair.sql",
	"202606290059_v2_026_rate_limit_counters.sql",
	"202606300001_webhook_receipt_empty_event_raw_hash_unique.sql",
	"202606300002_v2_026_support_recovery_case_projection.sql",
	"202607020001_v2_026_route_registry_seed.sql",
	"202607021001_v2_004_audit_rls_invariant_repair.sql",
	"202607021002_v2_004_webhook_receipt_invariant_repair.sql",
	"202607021003_v2_004_idempotency_key_shape_repair.sql",
	"202607021004_v2_004_idempotency_cleanup_rls_repair.sql",
	"202607021005_v2_004_webhook_replay_rls_repair.sql",
	"202607021006_v2_004_platform_audit_denial_repair.sql",
	"202607021007_v2_004_compatibility_cursor_identity.sql",
	"202607050032_v2_032_source_truth_guardrail_event.sql",
	"202607090024_v2_024_catalog_core.sql",
	"202607100029_v2_029_uploads.sql",
	"202607100030_v2_029_api_namespaces.sql",
	"202607100031_v2_029_public_route_registry.sql",
	"202607100032_v2_029_internal_route_registry.sql",
	"202607110033_v2_033_import_parser.sql",
	"202607110034_v2_033_parse_route_seed.sql",
	"202607120029_v2_029_idempotency_response_bytes.sql",
	"202607130001_v2_029_variant_storage_reference.sql",
	"202607140029_v2_029_internal_route_registry.sql",
	"202607160033_v2_033_parse_worker.sql",
	"202607180029_v2_029_internal_route_registry.sql",
	"202607180030_v2_029_upload_maintenance.sql",
	"202607180031_v2_033_route_registry_seed.sql",
	"202607190050_v2_050_phase1_product_namespaces.sql",
	"202607200012_v2_012_store_payments.sql",
}

var v2012CoordinatorGroups = [...]string{
	"zapna_core_runtime",
	"zapna_import_parser_raw_executor",
	"zapna_import_parser_maintenance",
}

type v2012ExactHeadFixture struct {
	runtime      *pgxpool.Pool
	migrator     *sql.DB
	migrationDir string
	databaseName string
	ownerRole    string
	runtimeRole  string
}

type v2012FixtureHarness struct {
	beforeValidation func(context.Context, *pgx.Conn, string, string) error
	captureError     *error
	injected         *bool
}

var v2012TestHarness v2012FixtureHarness

func TestV2012MigrationQualifiesPublicRelations(t *testing.T) {
	migration, err := os.ReadFile(filepath.Join(
		"..",
		"..",
		"migrations",
		"202607200012_v2_012_store_payments.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(migration)
	for _, relation := range []string{
		"store",
		"store_payment_provider_config",
		"razorpay_payment_attempt",
		"store_payment_fact_outbox",
	} {
		unqualified := regexp.MustCompile(
			`\b(?:TABLE|ON|REFERENCES|FROM)\s+` + relation + `\b`,
		)
		if unqualified.MatchString(sql) {
			t.Errorf("migration contains unqualified relation reference %q", relation)
		}
	}
}

func TestArchitectureHasNoRefundableBalanceAuthority(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		if strings.Contains(text, "payment_refundable_balance") {
			t.Fatalf("%s must not own V2-068 refundable-balance SQL", file)
		}
		if strings.Contains(text, "internal/orderroot") {
			t.Fatalf("%s must not import V2-068 persistence internals", file)
		}
	}
}

func TestPostgresRLSAndConcurrentLogicalAttempt(t *testing.T) {
	pool := storePaymentsTestPool(t)
	store := NewPostgresStore()
	ctx := context.Background()
	tenantA := uuid.NewString()
	tenantB := uuid.NewString()
	storeID := uuid.NewString()
	orderID := uuid.NewString()
	configID := uuid.NewString()
	now := time.Now().UTC()

	seedStoreAndConfig(t, pool, tenantA, storeID, configID, now)
	assertForcedRLS(t, pool)

	attempt := testAttempt(tenantA, storeID, orderID, configID, now)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			candidate := attempt
			candidate.AttemptID = uuid.NewString()
			candidate.Receipt = []string{
				"zpn_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				"zpn_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			}[i]
			results <- withTenant(ctx, pool, tenantA, func(ctx context.Context, tx coredb.Tx) error {
				_, err := store.InsertSubmittedAttemptTx(ctx, tx, candidate)
				return err
			})
		}(i)
	}
	wg.Wait()
	close(results)
	successes := 0
	conflicts := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrDuplicateAttempt):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent insert error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("expected one logical attempt: successes=%d conflicts=%d", successes, conflicts)
	}

	err := withTenant(ctx, pool, tenantB, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.AttemptByOrderTx(ctx, tx, tenantA, storeID, orderID)
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant read must be denied/not found, got %v", err)
	}

	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM razorpay_payment_attempt`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("missing tenant context exposed %d payment attempts", count)
	}
}

func TestPostgresConfigRotationStoreScopeAndAttemptCAS(t *testing.T) {
	pool := storePaymentsTestPool(t)
	store := NewPostgresStore()
	ctx := context.Background()
	tenantID := uuid.NewString()
	storeID := uuid.NewString()
	otherStoreID := uuid.NewString()
	now := time.Now().UTC()
	seedStore(t, pool, tenantID, storeID)
	seedStore(t, pool, tenantID, otherStoreID)

	first := testConfig(tenantID, storeID, uuid.NewString(), "acct_test_first")
	var firstActive ProviderConfig
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		created, err := store.CreateProviderConfigTx(ctx, tx, first)
		if err != nil {
			return err
		}
		firstActive, err = store.ActivateProviderConfigTx(ctx, tx, tenantID, storeID, created.ConfigID, created.Version, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if firstActive.State != ProviderConfigActive || !webhookBindingPattern.MatchString(firstActive.WebhookBinding) {
		t.Fatalf("invalid active configuration: %+v", firstActive)
	}

	second := testConfig(tenantID, storeID, uuid.NewString(), "acct_test_second")
	var secondCreated ProviderConfig
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		var err error
		secondCreated, err = store.CreateProviderConfigTx(ctx, tx, second)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.ActivateProviderConfigTx(ctx, tx, tenantID, otherStoreID, secondCreated.ConfigID, secondCreated.Version, now)
		return err
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong-store configuration must not resolve, got %v", err)
	}
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.ActivateProviderConfigTx(ctx, tx, tenantID, storeID, secondCreated.ConfigID, secondCreated.Version, now.Add(time.Second))
		return err
	}); err != nil {
		t.Fatal(err)
	}

	orderID := uuid.NewString()
	firstAttempt := testAttempt(tenantID, storeID, orderID, firstActive.ConfigID, now)
	firstAttempt.ProviderAccountRef = first.ProviderAccountRef
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.InsertSubmittedAttemptTx(ctx, tx, firstAttempt)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	secondAttempt := testAttempt(tenantID, storeID, orderID, secondCreated.ConfigID, now)
	secondAttempt.ProviderAccountRef = second.ProviderAccountRef
	secondAttempt.Receipt = "zpn_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.InsertSubmittedAttemptTx(ctx, tx, secondAttempt)
		return err
	}); !errors.Is(err, ErrDuplicateAttempt) {
		t.Fatalf("rotation created a second logical attempt: %v", err)
	}

	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.TransitionAttemptTx(
			ctx, tx, tenantID, storeID, firstAttempt.AttemptID, 1,
			PaymentProviderOrderUnknown, 0, "", "", "",
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.TransitionAttemptTx(
			ctx, tx, tenantID, storeID, firstAttempt.AttemptID, 1,
			PaymentProviderOrderCreated, 0, "order_safe", "", "",
		)
		return err
	}); !errors.Is(err, ErrStaleVersion) {
		t.Fatalf("stale transition must fail, got %v", err)
	}
}

func TestPostgresReconciliationLeaseRecovery(t *testing.T) {
	pool := storePaymentsTestPool(t)
	store := NewPostgresStore()
	ctx := context.Background()
	tenantID := uuid.NewString()
	storeID := uuid.NewString()
	configID := uuid.NewString()
	now := time.Now().UTC()
	seedStoreAndConfig(t, pool, tenantID, storeID, configID, now)
	attempt := testAttempt(tenantID, storeID, uuid.NewString(), configID, now)
	tenantRun := func(fn func(context.Context, coredb.Tx) error) error {
		return withTenant(ctx, pool, tenantID, fn)
	}
	if err := tenantRun(func(ctx context.Context, tx coredb.Tx) error {
		inserted, err := store.InsertSubmittedAttemptTx(ctx, tx, attempt)
		if err != nil {
			return err
		}
		unknown, err := store.TransitionAttemptTx(
			ctx, tx, tenantID, storeID, inserted.AttemptID, inserted.Version,
			PaymentProviderOrderUnknown, 0, "", "", "",
		)
		if err != nil {
			return err
		}
		_, err = store.ScheduleReconciliationTx(
			ctx, tx, tenantID, storeID, unknown.AttemptID, unknown.Version,
			now.Add(-time.Second), ProblemProviderOutcomeUnknown,
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var first ReconciliationClaim
	if err := tenantRun(func(ctx context.Context, tx coredb.Tx) error {
		var err error
		first, err = store.ClaimReconciliationTx(ctx, tx, tenantID, storeID, "worker-a", now, now.Add(time.Second))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := tenantRun(func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.ClaimReconciliationTx(ctx, tx, tenantID, storeID, "worker-b", now, now.Add(time.Second))
		return err
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("active lease must block second worker, got %v", err)
	}
	var recovered ReconciliationClaim
	if err := tenantRun(func(ctx context.Context, tx coredb.Tx) error {
		var err error
		recovered, err = store.ClaimReconciliationTx(
			ctx, tx, tenantID, storeID, "worker-b", now.Add(2*time.Second), now.Add(3*time.Second),
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if recovered.LeaseOwner != "worker-b" || recovered.Version <= first.Version {
		t.Fatalf("expired lease not recovered with a new fence: first=%+v recovered=%+v", first, recovered)
	}
	if err := tenantRun(func(ctx context.Context, tx coredb.Tx) error {
		return store.FinalizeReconciliationTx(ctx, tx, first, now.Add(500*time.Millisecond))
	}); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("stale lease finalized reconciliation: %v", err)
	}
}

func TestPostgresFactOutcomeIdentityAndLeaseFencing(t *testing.T) {
	pool := storePaymentsTestPool(t)
	store := NewPostgresStore()
	ctx := context.Background()
	tenantID := uuid.NewString()
	storeID := uuid.NewString()
	configID := uuid.NewString()
	now := time.Now().UTC()
	seedStoreAndConfig(t, pool, tenantID, storeID, configID, now)
	attempt := testAttempt(tenantID, storeID, uuid.NewString(), configID, now)
	fact := PaymentFact{
		FactID:             uuid.NewString(),
		TenantID:           tenantID,
		StoreID:            storeID,
		OrderID:            attempt.OrderID,
		PaymentAttemptID:   attempt.AttemptID,
		ProviderAccountRef: attempt.ProviderAccountRef,
		ProviderObjectRef:  "pay_safe",
		FactType:           "payment_verified",
		OutcomeIdentity:    "sha256:" + strings.Repeat("a", 64),
		AmountPaise:        attempt.AmountPaise,
		Currency:           CurrencyINR,
		AggregateVersion:   1,
		IdempotencyKey:     "sha256:" + strings.Repeat("b", 64),
		AvailableAt:        now.Add(-time.Second),
	}
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := store.InsertSubmittedAttemptTx(ctx, tx, attempt); err != nil {
			return err
		}
		_, err := store.InsertFactTx(ctx, tx, fact)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	duplicate := fact
	duplicate.FactID = uuid.NewString()
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := store.InsertFactTx(ctx, tx, duplicate)
		return err
	}); !errors.Is(err, ErrDuplicateFact) {
		t.Fatalf("duplicate outcome identity accepted: %v", err)
	}

	var claim FactClaim
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		claims, err := store.ClaimFactsTx(ctx, tx, tenantID, storeID, "facts-a", now, now.Add(time.Second), 10)
		if err == nil && len(claims) != 1 {
			t.Fatalf("expected one fact claim, got %d", len(claims))
		}
		if err == nil {
			claim = claims[0]
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	stale := claim
	stale.Fact.LeaseExpiresAt = stale.Fact.LeaseExpiresAt.Add(time.Second)
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		return store.AcknowledgeFactTx(ctx, tx, stale, now.Add(500*time.Millisecond))
	}); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("mismatched lease fence acknowledged fact: %v", err)
	}
	if err := withTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		return store.ReleaseFactTx(ctx, tx, claim, now.Add(2*time.Second), SafeErrorFactDispatchRetry)
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresDownRefusesDurableEvidence(t *testing.T) {
	fixture := openV2012ExactHeadFixture(t)
	ctx := context.Background()
	seedStoreAndConfig(
		t,
		fixture.runtime,
		uuid.NewString(),
		uuid.NewString(),
		uuid.NewString(),
		time.Now().UTC(),
	)

	err := integrationdb.DownOneAtExactHeadForFixture(
		ctx,
		fixture.migrator,
		fixture.migrationDir,
		39,
	)
	if err == nil || !strings.Contains(err.Error(), "refusing destructive down migration") {
		t.Fatalf("durable payment evidence must block Down, got %v", err)
	}

	version, err := goose.GetDBVersionContext(ctx, fixture.migrator)
	if err != nil {
		t.Fatalf("read Goose version after refused Down: %v", err)
	}
	if version != 39 {
		t.Fatalf("refused Down changed Goose version to %d, want 39", version)
	}
	assertForcedRLS(t, fixture.runtime)
}

func TestV2012ExactHeadFixtureRejectsRuntimeSetRoleReachability(t *testing.T) {
	var captured error
	injected := false
	previousHarness := v2012TestHarness
	v2012TestHarness = v2012FixtureHarness{
		beforeValidation: func(
			ctx context.Context,
			authority *pgx.Conn,
			ownerRole,
			runtimeRole string,
		) error {
			_, err := authority.Exec(
				ctx,
				"GRANT "+pgx.Identifier{ownerRole}.Sanitize()+
					" TO "+pgx.Identifier{runtimeRole}.Sanitize()+" WITH SET TRUE",
			)
			if err == nil {
				injected = true
			}
			return err
		},
		captureError: &captured,
		injected:     &injected,
	}
	t.Cleanup(func() {
		v2012TestHarness = previousHarness
	})

	fixture := openV2012ExactHeadFixture(t)
	if !injected {
		t.Fatal("hostile runtime SET ROLE membership was not injected")
	}
	if captured == nil {
		t.Fatal("fixture accepted runtime SET ROLE reachability")
	}
	if fixture.runtime != nil {
		t.Fatal("fixture returned a runtime pool after isolation validation failed")
	}
	if !strings.Contains(captured.Error(), "runtime role isolation") {
		t.Fatalf("unexpected isolation failure: %v", captured)
	}
}

func stageV2012MigrationFixture(t *testing.T) string {
	t.Helper()
	if err := validateV2012MigrationManifest(); err != nil {
		t.Fatal(err)
	}
	sourceDir := filepath.Join("..", "..", "migrations")
	destinationDir := t.TempDir()
	for index, sourceName := range v2012MigrationManifest {
		parts := strings.SplitN(sourceName, "_", 2)
		if len(parts) != 2 {
			t.Fatalf("invalid migration manifest entry %s", sourceName)
		}
		contents, err := os.ReadFile(filepath.Join(sourceDir, sourceName))
		if err != nil {
			t.Fatalf("read migration %s: %v", sourceName, err)
		}
		destinationName := fmt.Sprintf("%05d_%s", index+1, parts[1])
		if err := os.WriteFile(filepath.Join(destinationDir, destinationName), contents, 0o600); err != nil {
			t.Fatalf("stage migration %s: %v", sourceName, err)
		}
	}
	return destinationDir
}

func validateV2012MigrationManifest() error {
	if len(v2012MigrationManifest) != int(v2012FixtureVersion) {
		return fmt.Errorf(
			"V2-012 manifest contains %d migrations, want %d",
			len(v2012MigrationManifest),
			v2012FixtureVersion,
		)
	}
	if v2012MigrationManifest[len(v2012MigrationManifest)-1] !=
		"202607200012_v2_012_store_payments.sql" {
		return errors.New("V2-012 manifest does not end at the exact V2-012 head")
	}
	for _, name := range v2012MigrationManifest {
		if strings.Contains(name, "v2_068") || strings.Contains(name, "v2_071") {
			return fmt.Errorf("forbidden migration in V2-012 fixture manifest: %s", name)
		}
	}
	return nil
}

func openV2012ExactHeadFixture(t *testing.T) v2012ExactHeadFixture {
	t.Helper()
	harness := v2012TestHarness
	v2012TestHarness = v2012FixtureHarness{}
	var fixture v2012ExactHeadFixture
	setupErr := func() error {
		migrationDir := stageV2012MigrationFixture(t)
		authorityURL := strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
		if authorityURL == "" {
			t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
		}

		ctx := context.Background()
		authorityConfig, err := pgx.ParseConfig(authorityURL)
		if err != nil {
			return fmt.Errorf("parse authority cluster URL: %w", err)
		}
		authority, err := pgx.ConnectConfig(ctx, authorityConfig)
		if err != nil {
			return fmt.Errorf("connect authority cluster: %w", err)
		}
		if err := requireV2012CoordinatorGroups(ctx, authority); err != nil {
			_ = authority.Close(ctx)
			return err
		}

		suffix, err := v2012RandomHex(12)
		if err != nil {
			_ = authority.Close(ctx)
			return fmt.Errorf("generate fixture identity: %w", err)
		}
		ownerPassword, err := v2012RandomHex(32)
		if err != nil {
			_ = authority.Close(ctx)
			return fmt.Errorf("generate fixture owner credential: %w", err)
		}
		runtimePassword, err := v2012RandomHex(32)
		if err != nil {
			_ = authority.Close(ctx)
			return fmt.Errorf("generate fixture runtime credential: %w", err)
		}

		fixture = v2012ExactHeadFixture{
			migrationDir: migrationDir,
			databaseName: "v2012_db_" + suffix,
			ownerRole:    "v2012_owner_" + suffix,
			runtimeRole:  "v2012_runtime_" + suffix,
		}
		var cleanupOnce sync.Once
		cleanup := func() {
			cleanupOnce.Do(func() {
				cleanupV2012ExactHeadFixture(t, authority, &fixture)
			})
		}
		t.Cleanup(cleanup)
		fail := func(setupErr error) error {
			cleanup()
			return setupErr
		}

		if err := createV2012Login(ctx, authority, fixture.ownerRole, ownerPassword); err != nil {
			return fail(fmt.Errorf("create fixture owner: %w", err))
		}
		if err := createV2012Login(ctx, authority, fixture.runtimeRole, runtimePassword); err != nil {
			return fail(fmt.Errorf("create fixture runtime: %w", err))
		}
		if err := validateV2012LoginRole(ctx, authority, fixture.ownerRole); err != nil {
			return fail(fmt.Errorf("fixture owner role isolation: %w", err))
		}
		if err := validateV2012LoginRole(ctx, authority, fixture.runtimeRole); err != nil {
			return fail(fmt.Errorf("runtime role isolation: %w", err))
		}

		if _, err := authority.Exec(
			ctx,
			"CREATE DATABASE "+pgx.Identifier{fixture.databaseName}.Sanitize()+
				" OWNER "+pgx.Identifier{fixture.ownerRole}.Sanitize()+" TEMPLATE template0",
		); err != nil {
			return fail(fmt.Errorf("create fixture database: %w", err))
		}

		migratorConfig := authorityConfig.Copy()
		migratorConfig.Database = fixture.databaseName
		migratorConfig.User = fixture.ownerRole
		migratorConfig.Password = ownerPassword
		delete(migratorConfig.RuntimeParams, "options")
		delete(migratorConfig.RuntimeParams, "search_path")
		migratorDB := stdlib.OpenDB(*migratorConfig)
		migratorDB.SetMaxOpenConns(1)
		migratorDB.SetMaxIdleConns(1)
		fixture.migrator = migratorDB
		if err := migratorDB.PingContext(ctx); err != nil {
			return fail(fmt.Errorf("connect fixture migrator: %w", err))
		}
		if err := goose.SetDialect("postgres"); err != nil {
			return fail(fmt.Errorf("set Goose dialect: %w", err))
		}
		goose.SetTableName("goose_db_version")
		if err := goose.UpTo(migratorDB, migrationDir, 39); err != nil {
			return fail(fmt.Errorf("migrate V2-012 fixture: %w", err))
		}

		runtimeIdentifier := pgx.Identifier{fixture.runtimeRole}.Sanitize()
		grants := []string{
			"GRANT USAGE ON SCHEMA public TO " + runtimeIdentifier,
			"GRANT INSERT ON TABLE public.store TO " + runtimeIdentifier,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.store_payment_provider_config TO " + runtimeIdentifier,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.razorpay_payment_attempt TO " + runtimeIdentifier,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.store_payment_fact_outbox TO " + runtimeIdentifier,
		}
		for _, statement := range grants {
			if _, err := migratorDB.ExecContext(ctx, statement); err != nil {
				return fail(fmt.Errorf("grant V2-012 runtime privileges: %w", err))
			}
		}

		runtimeConfig, err := pgxpool.ParseConfig(authorityURL)
		if err != nil {
			return fail(fmt.Errorf("parse runtime cluster URL: %w", err))
		}
		runtimeConfig.ConnConfig.Database = fixture.databaseName
		runtimeConfig.ConnConfig.User = fixture.runtimeRole
		runtimeConfig.ConnConfig.Password = runtimePassword
		delete(runtimeConfig.ConnConfig.RuntimeParams, "options")
		delete(runtimeConfig.ConnConfig.RuntimeParams, "search_path")
		runtimeConfig.MaxConns = 4
		runtimePool, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
		if err != nil {
			return fail(fmt.Errorf("open fixture runtime pool: %w", err))
		}
		fixture.runtime = runtimePool
		if err := runtimePool.Ping(ctx); err != nil {
			return fail(fmt.Errorf("connect fixture runtime: %w", err))
		}

		if harness.beforeValidation != nil {
			if err := harness.beforeValidation(
				ctx,
				authority,
				fixture.ownerRole,
				fixture.runtimeRole,
			); err != nil {
				return fail(fmt.Errorf("prepare fixture isolation validation: %w", err))
			}
		}
		if err := validateV2012ExactHeadFixture(ctx, fixture, authority); err != nil {
			return fail(err)
		}
		return nil
	}()
	if setupErr != nil {
		if harness.captureError != nil && harness.injected != nil && *harness.injected {
			*harness.captureError = setupErr
			return fixture
		}
		t.Fatal(setupErr)
	}
	return fixture
}

func v2012RandomHex(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

func createV2012Login(
	ctx context.Context,
	authority *pgx.Conn,
	role string,
	password string,
) error {
	var passwordLiteral string
	if err := authority.QueryRow(
		ctx,
		`SELECT pg_catalog.quote_literal($1::text)`,
		password,
	).Scan(&passwordLiteral); err != nil {
		return err
	}
	_, err := authority.Exec(
		ctx,
		"CREATE ROLE "+pgx.Identifier{role}.Sanitize()+
			" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE"+
			" NOREPLICATION NOINHERIT PASSWORD "+passwordLiteral,
	)
	return err
}

func requireV2012CoordinatorGroups(ctx context.Context, authority *pgx.Conn) error {
	for _, role := range v2012CoordinatorGroups {
		var noLogin, noSuperuser, noBypassRLS, noCreateDB, noCreateRole bool
		var noReplication, noInherit, noMemberships bool
		err := authority.QueryRow(ctx, `
			SELECT NOT r.rolcanlogin,
			       NOT r.rolsuper,
			       NOT r.rolbypassrls,
			       NOT r.rolcreatedb,
			       NOT r.rolcreaterole,
			       NOT r.rolreplication,
			       NOT r.rolinherit,
			       NOT EXISTS (
			           SELECT 1
			             FROM pg_catalog.pg_auth_members m
			            WHERE m.roleid = r.oid OR m.member = r.oid
			       )
			  FROM pg_catalog.pg_roles r
			 WHERE r.rolname = $1
		`, role).Scan(
			&noLogin,
			&noSuperuser,
			&noBypassRLS,
			&noCreateDB,
			&noCreateRole,
			&noReplication,
			&noInherit,
			&noMemberships,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("required coordinator group %s is absent", role)
		}
		if err != nil {
			return fmt.Errorf("inspect coordinator group %s: %w", role, err)
		}
		if !noLogin || !noSuperuser || !noBypassRLS || !noCreateDB ||
			!noCreateRole || !noReplication || !noInherit || !noMemberships {
			return fmt.Errorf("coordinator group %s violates the fixture contract", role)
		}
	}
	return nil
}

func validateV2012LoginRole(ctx context.Context, authority *pgx.Conn, role string) error {
	var login, noSuperuser, noBypassRLS, noCreateDB, noCreateRole bool
	var noReplication, noInherit bool
	err := authority.QueryRow(ctx, `
		SELECT r.rolcanlogin,
		       NOT r.rolsuper,
		       NOT r.rolbypassrls,
		       NOT r.rolcreatedb,
		       NOT r.rolcreaterole,
		       NOT r.rolreplication,
		       NOT r.rolinherit
		  FROM pg_catalog.pg_roles r
		 WHERE r.rolname = $1
	`, role).Scan(
		&login,
		&noSuperuser,
		&noBypassRLS,
		&noCreateDB,
		&noCreateRole,
		&noReplication,
		&noInherit,
	)
	if err != nil {
		return err
	}
	if !login || !noSuperuser || !noBypassRLS || !noCreateDB ||
		!noCreateRole || !noReplication || !noInherit {
		return errors.New("login role attributes are privileged")
	}

	var parentCount, directMemberCount int
	if err := authority.QueryRow(ctx, `
		WITH RECURSIVE target AS (
		    SELECT oid FROM pg_catalog.pg_roles WHERE rolname = $1
		),
		parent_roles(roleid) AS (
		    SELECT m.roleid
		      FROM pg_catalog.pg_auth_members m
		      JOIN target t ON t.oid = m.member
		    UNION
		    SELECT m.roleid
		      FROM pg_catalog.pg_auth_members m
		      JOIN parent_roles p ON p.roleid = m.member
		)
		SELECT (SELECT pg_catalog.count(*) FROM parent_roles),
		       (
		           SELECT pg_catalog.count(*)
		             FROM pg_catalog.pg_auth_members m
		             JOIN target t ON t.oid = m.roleid
		       )
	`, role).Scan(&parentCount, &directMemberCount); err != nil {
		return err
	}
	if parentCount != 0 || directMemberCount != 0 {
		return errors.New("role has direct or transitive membership")
	}
	return nil
}

func validateV2012ExactHeadFixture(
	ctx context.Context,
	fixture v2012ExactHeadFixture,
	authority *pgx.Conn,
) error {
	if err := validateV2012MigrationManifest(); err != nil {
		return err
	}
	if fixture.runtime == nil || fixture.migrator == nil {
		return errors.New("V2-012 fixture connections are incomplete")
	}

	var migratorSession, migratorCurrent, runtimeSession, runtimeCurrent string
	if err := fixture.migrator.QueryRowContext(
		ctx,
		`SELECT session_user::text, current_user::text`,
	).Scan(&migratorSession, &migratorCurrent); err != nil {
		return fmt.Errorf("inspect migration identity: %w", err)
	}
	if err := fixture.runtime.QueryRow(
		ctx,
		`SELECT session_user::text, current_user::text`,
	).Scan(&runtimeSession, &runtimeCurrent); err != nil {
		return fmt.Errorf("inspect runtime identity: %w", err)
	}
	if migratorSession != fixture.ownerRole || migratorCurrent != fixture.ownerRole ||
		runtimeSession != fixture.runtimeRole || runtimeCurrent != fixture.runtimeRole ||
		migratorSession == runtimeSession {
		return errors.New("migration and runtime session identities are not isolated")
	}

	if err := validateV2012LoginRole(ctx, authority, fixture.runtimeRole); err != nil {
		return fmt.Errorf("runtime role isolation: %w", err)
	}
	if err := validateV2012LoginRole(ctx, authority, fixture.ownerRole); err != nil {
		return fmt.Errorf("fixture owner role isolation: %w", err)
	}

	var ownerOwnsDatabase, runtimeOwnsDatabase, runtimeOwnsPublic bool
	if err := fixture.migrator.QueryRowContext(ctx, `
		SELECT d.datdba = owner_role.oid,
		       d.datdba = runtime_role.oid,
		       n.nspowner = runtime_role.oid
		  FROM pg_catalog.pg_database d
		  JOIN pg_catalog.pg_roles owner_role ON owner_role.rolname = $2
		  JOIN pg_catalog.pg_roles runtime_role ON runtime_role.rolname = $3
		  JOIN pg_catalog.pg_namespace n ON n.nspname = 'public'
		 WHERE d.datname = $1
	`, fixture.databaseName, fixture.ownerRole, fixture.runtimeRole).Scan(
		&ownerOwnsDatabase,
		&runtimeOwnsDatabase,
		&runtimeOwnsPublic,
	); err != nil {
		return fmt.Errorf("inspect fixture ownership: %w", err)
	}
	if !ownerOwnsDatabase || runtimeOwnsDatabase || runtimeOwnsPublic {
		return errors.New("fixture database or public schema ownership is unsafe")
	}

	var v2012TableCount, ownerTableCount, runtimeTableCount int
	if err := fixture.migrator.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*),
		       pg_catalog.count(*) FILTER (WHERE owner_role.rolname = $1),
		       pg_catalog.count(*) FILTER (WHERE owner_role.rolname = $2)
		  FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		  JOIN pg_catalog.pg_roles owner_role ON owner_role.oid = c.relowner
		 WHERE n.nspname = 'public'
		   AND c.relname IN (
		       'store_payment_provider_config',
		       'razorpay_payment_attempt',
		       'store_payment_fact_outbox'
		   )
	`, fixture.ownerRole, fixture.runtimeRole).Scan(
		&v2012TableCount,
		&ownerTableCount,
		&runtimeTableCount,
	); err != nil {
		return fmt.Errorf("inspect V2-012 table ownership: %w", err)
	}
	if v2012TableCount != 3 || ownerTableCount != 3 || runtimeTableCount != 0 {
		return errors.New("V2-012 table ownership is unsafe")
	}

	var ownerSet, namedPrivilegedSet, elevatedSet bool
	if err := authority.QueryRow(ctx, `
		WITH identities AS (
		    SELECT runtime_role.oid AS runtime_oid, owner_role.oid AS owner_oid
		      FROM pg_catalog.pg_roles runtime_role
		      JOIN pg_catalog.pg_roles owner_role ON owner_role.rolname = $2
		     WHERE runtime_role.rolname = $1
		)
		SELECT pg_catalog.pg_has_role(i.runtime_oid, i.owner_oid, 'SET'),
		       COALESCE((
		           SELECT pg_catalog.bool_or(
		               pg_catalog.pg_has_role(i.runtime_oid, r.oid, 'SET')
		           )
		             FROM pg_catalog.pg_roles r
		            WHERE r.rolname IN ('zapna_core_owner', 'zapna_core_migrator')
		       ), false),
		       COALESCE((
		           SELECT pg_catalog.bool_or(
		               pg_catalog.pg_has_role(i.runtime_oid, r.oid, 'SET')
		           )
		             FROM pg_catalog.pg_roles r
		            WHERE r.rolsuper OR r.rolbypassrls
		       ), false)
		  FROM identities i
	`, fixture.runtimeRole, fixture.ownerRole).Scan(
		&ownerSet,
		&namedPrivilegedSet,
		&elevatedSet,
	); err != nil {
		return fmt.Errorf("inspect runtime SET ROLE reachability: %w", err)
	}
	if ownerSet || namedPrivilegedSet || elevatedSet {
		return errors.New("runtime role isolation permits SET ROLE to privileged authority")
	}

	var schemaUsage, schemaCreate bool
	if err := fixture.runtime.QueryRow(ctx, `
		SELECT pg_catalog.has_schema_privilege('public', 'USAGE'),
		       pg_catalog.has_schema_privilege('public', 'CREATE')
	`).Scan(&schemaUsage, &schemaCreate); err != nil {
		return fmt.Errorf("inspect runtime schema privileges: %w", err)
	}
	if !schemaUsage || schemaCreate {
		return errors.New("runtime public schema privileges are unsafe")
	}
	var directUsage, directSchemaPrivileges int
	if err := fixture.migrator.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*) FILTER (
		           WHERE acl.privilege_type = 'USAGE' AND NOT acl.is_grantable
		       ),
		       pg_catalog.count(*)
		  FROM pg_catalog.pg_namespace n
		  CROSS JOIN LATERAL pg_catalog.aclexplode(n.nspacl) acl
		  JOIN pg_catalog.pg_roles r ON r.oid = acl.grantee
		 WHERE n.nspname = 'public' AND r.rolname = $1
	`, fixture.runtimeRole).Scan(&directUsage, &directSchemaPrivileges); err != nil {
		return fmt.Errorf("inspect direct runtime schema privileges: %w", err)
	}
	if directUsage != 1 || directSchemaPrivileges != 1 {
		return errors.New("runtime does not have exactly direct public USAGE")
	}

	if err := validateV2012RuntimeRelationPrivileges(ctx, fixture.runtime); err != nil {
		return err
	}

	var runtimeDefaultPrivileges int
	if err := fixture.migrator.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*)
		  FROM pg_catalog.pg_default_acl d
		  JOIN pg_catalog.pg_roles r ON r.rolname = $1
		  LEFT JOIN LATERAL pg_catalog.aclexplode(d.defaclacl) acl ON true
		 WHERE d.defaclrole = r.oid OR acl.grantee = r.oid
	`, fixture.runtimeRole).Scan(&runtimeDefaultPrivileges); err != nil {
		return fmt.Errorf("inspect runtime default privileges: %w", err)
	}
	if runtimeDefaultPrivileges != 0 {
		return errors.New("runtime has default privileges")
	}

	var gooseVersion sql.NullInt64
	if err := fixture.migrator.QueryRowContext(ctx, `
		SELECT pg_catalog.max(version_id) FILTER (WHERE is_applied)
		  FROM public.goose_db_version
	`).Scan(&gooseVersion); err != nil {
		return fmt.Errorf("inspect fixture Goose version: %w", err)
	}
	if !gooseVersion.Valid || gooseVersion.Int64 != v2012FixtureVersion {
		return fmt.Errorf(
			"fixture Goose version is %v, want %d",
			gooseVersion,
			v2012FixtureVersion,
		)
	}

	var tableCount, rlsEnabledCount, rlsForcedCount int
	if err := fixture.migrator.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*),
		       pg_catalog.count(*) FILTER (WHERE c.relrowsecurity),
		       pg_catalog.count(*) FILTER (WHERE c.relforcerowsecurity)
		  FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		 WHERE n.nspname = 'public'
		   AND c.relname IN (
		       'store_payment_provider_config',
		       'razorpay_payment_attempt',
		       'store_payment_fact_outbox'
		   )
	`).Scan(&tableCount, &rlsEnabledCount, &rlsForcedCount); err != nil {
		return fmt.Errorf("inspect V2-012 RLS: %w", err)
	}
	if tableCount != 3 || rlsEnabledCount != 3 || rlsForcedCount != 3 {
		return errors.New("V2-012 tables do not all have enabled and forced RLS")
	}
	return nil
}

func validateV2012RuntimeRelationPrivileges(
	ctx context.Context,
	runtime *pgxpool.Pool,
) error {
	expected := map[string]map[string]bool{
		"store": {
			"INSERT": true,
		},
		"store_payment_provider_config": {
			"SELECT": true,
			"INSERT": true,
			"UPDATE": true,
		},
		"razorpay_payment_attempt": {
			"SELECT": true,
			"INSERT": true,
			"UPDATE": true,
		},
		"store_payment_fact_outbox": {
			"SELECT": true,
			"INSERT": true,
			"UPDATE": true,
		},
	}
	rows, err := runtime.Query(ctx, `
		SELECT c.relname,
		       privilege.name,
		       pg_catalog.has_table_privilege(c.oid, privilege.name)
		  FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		  CROSS JOIN (
		      VALUES
		          ('SELECT'),
		          ('INSERT'),
		          ('UPDATE'),
		          ('DELETE'),
		          ('TRUNCATE'),
		          ('REFERENCES'),
		          ('TRIGGER')
		  ) AS privilege(name)
		 WHERE n.nspname = 'public'
		   AND c.relname IN (
		       'store',
		       'store_payment_provider_config',
		       'razorpay_payment_attempt',
		       'store_payment_fact_outbox'
		   )
		 ORDER BY c.relname, privilege.name
	`)
	if err != nil {
		return fmt.Errorf("inspect runtime table privileges: %w", err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var relation, privilege string
		var actual bool
		if err := rows.Scan(&relation, &privilege, &actual); err != nil {
			return fmt.Errorf("scan runtime table privilege: %w", err)
		}
		want := expected[relation][privilege]
		if actual != want {
			return fmt.Errorf(
				"runtime privilege %s on public.%s is %t, want %t",
				privilege,
				relation,
				actual,
				want,
			)
		}
		seen++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate runtime table privileges: %w", err)
	}
	if seen != len(expected)*7 {
		return fmt.Errorf("inspected %d runtime table privileges, want %d", seen, len(expected)*7)
	}

	var unexpectedTablePrivileges int
	if err := runtime.QueryRow(ctx, `
		SELECT pg_catalog.count(*)
		  FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		  CROSS JOIN (
		      VALUES
		          ('SELECT'),
		          ('INSERT'),
		          ('UPDATE'),
		          ('DELETE'),
		          ('TRUNCATE'),
		          ('REFERENCES'),
		          ('TRIGGER')
		  ) AS privilege(name)
		 WHERE n.nspname = 'public'
		   AND c.relkind IN ('r', 'p', 'v', 'm', 'f')
		   AND c.relname NOT IN (
		       'store',
		       'store_payment_provider_config',
		       'razorpay_payment_attempt',
		       'store_payment_fact_outbox'
		   )
		   AND pg_catalog.has_table_privilege(c.oid, privilege.name)
	`).Scan(&unexpectedTablePrivileges); err != nil {
		return fmt.Errorf("inspect unexpected runtime table privileges: %w", err)
	}
	if unexpectedTablePrivileges != 0 {
		return errors.New("runtime has privileges on relations outside the exact fixture grants")
	}

	var sequencePrivileges int
	if err := runtime.QueryRow(ctx, `
		SELECT pg_catalog.count(*)
		  FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		  CROSS JOIN (VALUES ('SELECT'), ('USAGE'), ('UPDATE')) AS privilege(name)
		 WHERE n.nspname = 'public'
		   AND c.relkind = 'S'
		   AND pg_catalog.has_sequence_privilege(c.oid, privilege.name)
	`).Scan(&sequencePrivileges); err != nil {
		return fmt.Errorf("inspect runtime sequence privileges: %w", err)
	}
	if sequencePrivileges != 0 {
		return errors.New("runtime has unexpected sequence privileges")
	}

	var runtimeRole string
	if err := runtime.QueryRow(ctx, `SELECT current_user::text`).Scan(&runtimeRole); err != nil {
		return fmt.Errorf("inspect runtime role for explicit ACLs: %w", err)
	}
	aclRows, err := runtime.Query(ctx, `
		SELECT c.relname,
		       owner_role.rolname,
		       CASE
		           WHEN acl.grantee = 0 THEN 'PUBLIC'
		           ELSE COALESCE(grantee_role.rolname, '<unknown>')
		       END,
		       acl.privilege_type,
		       acl.is_grantable,
		       acl.grantor = c.relowner
		  FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		  JOIN pg_catalog.pg_roles owner_role ON owner_role.oid = c.relowner
		  CROSS JOIN LATERAL pg_catalog.aclexplode(c.relacl) acl
		  LEFT JOIN pg_catalog.pg_roles grantee_role ON grantee_role.oid = acl.grantee
		 WHERE n.nspname = 'public'
		   AND c.relname IN (
		       'store',
		       'store_payment_provider_config',
		       'razorpay_payment_attempt',
		       'store_payment_fact_outbox'
		   )
		 ORDER BY c.relname, acl.grantee, acl.privilege_type
	`)
	if err != nil {
		return fmt.Errorf("inspect explicit runtime table ACLs: %w", err)
	}
	defer aclRows.Close()
	explicit := make(map[string]map[string]bool, len(expected))
	for aclRows.Next() {
		var relation, owner, grantee, privilege string
		var grantable, ownerGranted bool
		if err := aclRows.Scan(
			&relation,
			&owner,
			&grantee,
			&privilege,
			&grantable,
			&ownerGranted,
		); err != nil {
			return fmt.Errorf("scan explicit runtime table ACL: %w", err)
		}
		if grantee == owner {
			continue
		}
		if grantee != runtimeRole {
			return fmt.Errorf("unexpected grantee %s on public.%s", grantee, relation)
		}
		if !expected[relation][privilege] || grantable || !ownerGranted {
			return fmt.Errorf("unsafe explicit runtime ACL %s on public.%s", privilege, relation)
		}
		if explicit[relation] == nil {
			explicit[relation] = make(map[string]bool)
		}
		if explicit[relation][privilege] {
			return fmt.Errorf("duplicate explicit runtime ACL %s on public.%s", privilege, relation)
		}
		explicit[relation][privilege] = true
	}
	if err := aclRows.Err(); err != nil {
		return fmt.Errorf("iterate explicit runtime table ACLs: %w", err)
	}
	for relation, privileges := range expected {
		for privilege := range privileges {
			if !explicit[relation][privilege] {
				return fmt.Errorf("missing explicit runtime ACL %s on public.%s", privilege, relation)
			}
		}
	}
	return nil
}

func cleanupV2012ExactHeadFixture(
	t *testing.T,
	authority *pgx.Conn,
	fixture *v2012ExactHeadFixture,
) {
	t.Helper()
	if fixture.runtime != nil {
		fixture.runtime.Close()
		fixture.runtime = nil
	}
	if fixture.migrator != nil {
		if err := fixture.migrator.Close(); err != nil {
			t.Errorf("close V2-012 migrator: %v", err)
		}
		fixture.migrator = nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := authority.Exec(
		ctx,
		"DROP DATABASE IF EXISTS "+pgx.Identifier{fixture.databaseName}.Sanitize()+
			" WITH (FORCE)",
	); err != nil {
		t.Errorf("drop V2-012 fixture database: %v", err)
	}
	for _, role := range []string{fixture.runtimeRole, fixture.ownerRole} {
		if _, err := authority.Exec(
			ctx,
			"DROP ROLE IF EXISTS "+pgx.Identifier{role}.Sanitize(),
		); err != nil {
			t.Errorf("drop V2-012 fixture role: %v", err)
		}
	}

	var databaseCount, roleCount int
	if err := authority.QueryRow(
		ctx,
		`SELECT pg_catalog.count(*) FROM pg_catalog.pg_database WHERE datname = $1`,
		fixture.databaseName,
	).Scan(&databaseCount); err != nil {
		t.Errorf("prove V2-012 fixture database cleanup: %v", err)
	} else if databaseCount != 0 {
		t.Errorf("V2-012 fixture database remains after cleanup")
	}
	if err := authority.QueryRow(ctx, `
		SELECT pg_catalog.count(*)
		  FROM pg_catalog.pg_roles
		 WHERE rolname = $1 OR rolname = $2
	`, fixture.ownerRole, fixture.runtimeRole).Scan(&roleCount); err != nil {
		t.Errorf("prove V2-012 fixture role cleanup: %v", err)
	} else if roleCount != 0 {
		t.Errorf("V2-012 fixture roles remain after cleanup")
	}

	closeCtx, closeCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer closeCancel()
	if err := authority.Close(closeCtx); err != nil {
		t.Errorf("close V2-012 authority connection: %v", err)
	}
}

func storePaymentsTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return openV2012ExactHeadFixture(t).runtime
}

func assertForcedRLS(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	rows, err := pool.Query(context.Background(), `
		SELECT relname, relrowsecurity, relforcerowsecurity
		FROM pg_class
		WHERE relname IN (
			'store_payment_provider_config',
			'razorpay_payment_attempt',
			'store_payment_fact_outbox'
		)
		ORDER BY relname
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var name string
		var enabled, forced bool
		if err := rows.Scan(&name, &enabled, &forced); err != nil {
			t.Fatal(err)
		}
		if !enabled || !forced {
			t.Fatalf("%s must have enabled and forced RLS", name)
		}
		seen++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if seen != 3 {
		t.Fatalf("expected three V2-012 RLS tables, got %d", seen)
	}
}

func seedStoreAndConfig(t *testing.T, pool *pgxpool.Pool, tenantID, storeID, configID string, now time.Time) {
	t.Helper()
	seedStore(t, pool, tenantID, storeID)
	err := withTenant(context.Background(), pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO store_payment_provider_config (
				tenant_id, store_id, config_id, provider, environment, provider_account_ref,
				key_id, key_secret_ref, webhook_secret_ref, webhook_binding, state, version,
				activated_at, created_at, updated_at
			)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'razorpay', 'test', 'acct_test_a',
				'rzp_test_publickey', 'env://V2_012_KEY_SECRET', 'env://V2_012_WEBHOOK_SECRET',
				$4, 'active', 1, $5, $5, $5)
		`, tenantID, storeID, configID, "wh_"+strings.ReplaceAll(uuid.NewString(), "-", ""), now)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedStore(t *testing.T, pool *pgxpool.Pool, tenantID, storeID string) {
	t.Helper()
	err := withTenant(context.Background(), pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'V2-012 test store', 'active')
		`, tenantID, storeID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func testConfig(tenantID, storeID, configID, accountRef string) ProviderConfig {
	return ProviderConfig{
		TenantID:           tenantID,
		StoreID:            storeID,
		ConfigID:           configID,
		Provider:           ProviderRazorpay,
		Environment:        "test",
		ProviderAccountRef: accountRef,
		KeyID:              "rzp_test_publickey",
		KeySecretRef:       "env://V2_012_KEY_SECRET",
		WebhookSecretRef:   "env://V2_012_WEBHOOK_SECRET",
		State:              ProviderConfigDraft,
		Version:            1,
	}
}

func testAttempt(tenantID, storeID, orderID, configID string, now time.Time) PaymentAttempt {
	return PaymentAttempt{
		AttemptID:          uuid.NewString(),
		TenantID:           tenantID,
		StoreID:            storeID,
		OrderID:            orderID,
		ConfigID:           configID,
		Provider:           ProviderRazorpay,
		ProviderAccountRef: "acct_test_a",
		AmountPaise:        10100,
		Currency:           CurrencyINR,
		Receipt:            "zpn_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		State:              PaymentProviderOrderSubmitted,
		ExpiresAt:          now.Add(10 * time.Minute),
		Version:            1,
	}
}

func withTenant(
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	fn func(context.Context, coredb.Tx) error,
) error {
	return coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "service:v2-012-test",
	}, fn)
}
