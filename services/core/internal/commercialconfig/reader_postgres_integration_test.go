//go:build integration

package commercialconfig

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestCurrentReaderIntegration(t *testing.T) {
	ctx, pool := openCommercialIntegrationFixture(t, "v2039-reader")
	assertCommercialTargetRuntimeAuthority(t, ctx, pool)
	scopeA := newCommercialIntegrationScope()
	scopeB := newCommercialIntegrationScope()
	seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(scopeA))
	seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(scopeB))

	insertCommercialIntegrationFacts(t, ctx, pool, Facts{
		Scope:                              scopeA,
		Version:                            1,
		MinimumOrderSubtotalPaise:          10_000,
		DeliveryFeePaise:                   500,
		FreeDeliverySubtotalThresholdPaise: 20_000,
	})
	want := Facts{
		Scope:                              scopeA,
		Version:                            3,
		MinimumOrderSubtotalPaise:          15_000,
		DeliveryFeePaise:                   750,
		FreeDeliverySubtotalThresholdPaise: 25_000,
	}
	insertCommercialIntegrationFacts(t, ctx, pool, want)
	insertCommercialIntegrationFacts(t, ctx, pool, Facts{
		Scope:                              scopeB,
		Version:                            9,
		MinimumOrderSubtotalPaise:          99_000,
		DeliveryFeePaise:                   990,
		FreeDeliverySubtotalThresholdPaise: 100_000,
	})

	t.Run("standalone_returns_latest_exact_scope", func(t *testing.T) {
		got, err := NewPostgresReader(pool).ReadCurrent(ctx, integrationReadQuery(scopeA))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("ReadCurrent() = %#v, want %#v", got, want)
		}
	})

	t.Run("transaction_reader_keeps_caller_transaction_usable", func(t *testing.T) {
		err := withCommercialTenant(ctx, pool, scopeA.TenantID, func(ctx context.Context, tx db.Tx) error {
			got, err := NewTransactionReader(tx).ReadCurrent(ctx, integrationReadQuery(scopeA))
			if err != nil {
				return err
			}
			if got != want {
				t.Fatalf("ReadCurrent() = %#v, want %#v", got, want)
			}
			var stillUsable int
			return tx.QueryRow(ctx, `SELECT 1`).Scan(&stillUsable)
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("missing_scope_fails_closed", func(t *testing.T) {
		missing := scopeA
		missing.OutletID = uuid.NewString()
		_, err := NewPostgresReader(pool).ReadCurrent(ctx, integrationReadQuery(missing))
		if !errors.Is(err, ErrCurrentNotFound) {
			t.Fatalf("ReadCurrent() error = %v, want %v", err, ErrCurrentNotFound)
		}
	})

	t.Run("transaction_cannot_read_another_tenant", func(t *testing.T) {
		err := withCommercialTenant(ctx, pool, scopeA.TenantID, func(ctx context.Context, tx db.Tx) error {
			_, err := NewTransactionReader(tx).ReadCurrent(ctx, integrationReadQuery(scopeB))
			if !errors.Is(err, ErrCurrentNotFound) {
				t.Fatalf("ReadCurrent() error = %v, want %v", err, ErrCurrentNotFound)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func openCommercialIntegrationFixture(t *testing.T, prefix string) (context.Context, *pgxpool.Pool) {
	t.Helper()
	if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") != "1" {
		t.Fatal("ZAPNA_REQUIRE_INTEGRATION_DB=1 is required")
	}
	if strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")) == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDirectory, prefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean up current reader fixture: %v", err)
		}
	})
	return ctx, pool
}

func newCommercialIntegrationScope() tenantscope.Scope {
	return tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
}

func integrationRevisionScope(scope tenantscope.Scope) commercialRevisionScope {
	return commercialRevisionScope{
		tenantID: scope.TenantID,
		storeID:  scope.StoreID,
		outletID: scope.OutletID,
	}
}

func insertCommercialIntegrationFacts(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	facts Facts,
) {
	t.Helper()
	err := insertCommercialRevision(
		ctx,
		pool,
		integrationRevisionScope(facts.Scope),
		facts.Version,
		int64(facts.MinimumOrderSubtotalPaise),
		int64(facts.DeliveryFeePaise),
		int64(facts.FreeDeliverySubtotalThresholdPaise),
		"v2-039-reader-test",
	)
	if err != nil {
		t.Fatalf("insert commercial integration facts: %v", err)
	}
}

func integrationReadQuery(scope tenantscope.Scope) ReadCurrentQuery {
	return ReadCurrentQuery{
		Scope:     scope,
		RequestID: uuid.NewString(),
		ActorID:   "v2-039-reader-test",
	}
}
