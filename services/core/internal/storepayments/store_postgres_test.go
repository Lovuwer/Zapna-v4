//go:build integration

package storepayments

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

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
	pool := storePaymentsTestPool(t)
	tenantID := uuid.NewString()
	storeID := uuid.NewString()
	configID := uuid.NewString()
	seedStoreAndConfig(t, pool, tenantID, storeID, configID, time.Now().UTC())

	var gooseTable string
	if err := pool.QueryRow(context.Background(), `
		SELECT tablename
		FROM pg_tables
		WHERE schemaname = current_schema() AND tablename LIKE 'goose_v_%'
		LIMIT 1
	`).Scan(&gooseTable); err != nil {
		t.Fatal(err)
	}
	sqlDB := stdlib.OpenDB(*pool.Config().ConnConfig.Copy())
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	goose.SetTableName(gooseTable)
	t.Cleanup(func() { goose.SetTableName("goose_db_version") })
	err := goose.Down(sqlDB, filepath.Join("..", "..", "migrations"))
	if err == nil || !strings.Contains(err.Error(), "refusing destructive down migration") {
		t.Fatalf("durable payment evidence must block Down, got %v", err)
	}

	var forced bool
	if err := pool.QueryRow(context.Background(), `
		SELECT relforcerowsecurity
		FROM pg_class
		WHERE oid = 'store_payment_provider_config'::regclass
	`).Scan(&forced); err != nil {
		t.Fatal(err)
	}
	if !forced {
		t.Fatal("failed Down must roll forced RLS back into place")
	}
}

func storePaymentsTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
			t.Fatal("ZAPNA_TEST_DATABASE_URL is required")
		}
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigrated(
		ctx, dsn, filepath.Join("..", "..", "migrations"), "v2012_storepayments",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := cleanup(cleanupCtx); err != nil {
			t.Errorf("cleanup integration database: %v", err)
		}
	})
	return pool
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
