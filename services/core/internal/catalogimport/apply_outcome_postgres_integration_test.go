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
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  seed.scope.TenantID,
		RequestID: seed.scope.RequestID,
		ActorID:   seed.scope.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_approval_evidence (
				tenant_id, store_id, outlet_id, source_import_run_id,
				approved_evidence_ref, approved_evidence_hash, approved_rows_hash,
				approved_by_actor_id, approved_at, approved_row_count, state
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid,
				'approval:legacy_outcome_read', $5, $6, $7, statement_timestamp(), 1, 'approved'
			)
		`, seed.scope.TenantID, seed.scope.StoreID, seed.scope.OutletID,
			seed.command.ImportRunID, seed.command.ApprovalEvidenceHash,
			seed.command.CatalogPublishRowsHash, seed.scope.ActorID)
		return err
	}); err != nil {
		t.Fatalf("seed legacy approval evidence: %v", err)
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

	for name, mutate := range map[string]func(*Scope){
		"tenant": func(scope *Scope) { scope.TenantID = "25100000-0000-4000-8000-000000000098" },
		"store":  func(scope *Scope) { scope.StoreID = "25100000-0000-4000-8000-000000000097" },
		"outlet": func(scope *Scope) { scope.OutletID = "25100000-0000-4000-8000-000000000099" },
	} {
		wrongScope := seed.scope
		mutate(&wrongScope)
		if _, err := store.ReadApplyOutcome(ctx, wrongScope, ApplyOutcomeReadQuery{
			ImportRunID: seed.command.ImportRunID,
		}); !errors.Is(err, ErrImportRunNotFound) {
			t.Fatalf("wrong-%s error=%v want concealed not found", name, err)
		}
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.ReadApplyOutcome(cancelled, seed.scope, ApplyOutcomeReadQuery{
		ImportRunID: seed.command.ImportRunID,
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled read error=%v want context canceled", err)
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
