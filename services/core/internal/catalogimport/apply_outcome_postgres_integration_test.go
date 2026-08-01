//go:build integration

package catalogimport

import (
	"context"
	"errors"
	"testing"

	"github.com/zapna/core/internal/db"
)

func TestReadApplyOutcomeAppliedIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "outcome-applied")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	store := NewPostgresStore(pool)

	if _, err := store.ApplyApprovedImport(ctx, seed.scope, seed.command); err != nil {
		t.Fatalf("apply approved import: %v", err)
	}
	outcome, err := store.ReadApplyOutcome(ctx, seed.scope, ApplyOutcomeReadQuery{
		ImportRunID: seed.command.ImportRunID,
	})
	if err != nil {
		t.Fatalf("read apply outcome: %v", err)
	}
	if outcome.ImportRunState != ImportRunApplied ||
		outcome.ApplyState == nil || *outcome.ApplyState != ApplyStateApplied ||
		outcome.ApplyLedgerID == nil || *outcome.ApplyLedgerID != seed.command.ApplyLedgerID ||
		outcome.CatalogPublishLedgerID == nil ||
		outcome.Counts == nil || outcome.ReceiptCounts == nil ||
		outcome.IdentityBindingSetHash == nil ||
		*outcome.IdentityBindingSetHash != seed.command.IdentityBindingSetHash {
		t.Fatalf("applied outcome=%#v", outcome)
	}

	wrongScope := seed.scope
	wrongScope.OutletID = "25100000-0000-4000-8000-000000000099"
	if _, err := store.ReadApplyOutcome(ctx, wrongScope, ApplyOutcomeReadQuery{
		ImportRunID: seed.command.ImportRunID,
	}); !errors.Is(err, ErrImportRunNotFound) {
		t.Fatalf("wrong-scope error=%v want concealed not found", err)
	}
}

func TestReadApplyOutcomeCallerOwnedSessionIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "outcome-session")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	store := NewPostgresStore(pool)
	if _, err := store.ApplyApprovedImport(ctx, seed.scope, seed.command); err != nil {
		t.Fatalf("apply approved import: %v", err)
	}

	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  seed.scope.TenantID,
		RequestID: seed.scope.RequestID,
		ActorID:   seed.scope.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		session, err := BindApplyOutcomeRead(ctx, tx, seed.scope)
		if err != nil {
			return err
		}
		outcome, err := session.Read(ctx, ApplyOutcomeReadQuery{ImportRunID: seed.command.ImportRunID})
		if err != nil {
			return err
		}
		if outcome.ImportRunState != ImportRunApplied || outcome.ReceiptClassification == nil {
			t.Fatalf("session outcome=%#v", outcome)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("caller-owned session: %v", err)
	}
}
