//go:build integration

package catalogimport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
)

// TestRepairApplyAmbiguousIntegration proves the durable fail-closed path:
// a pending apply is classified as repair_required, the source run follows
// the same transition, recovery evidence is immutable, and an exact retry
// replays the sealed response rather than inserting another evidence row.
func TestRepairApplyAmbiguousIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "repair-ambiguous")
	seedCatalogImportParse(t, ctx, pool)
	runID := "25100000-0000-4000-8000-000000000021"
	ledgerID := "25100000-0000-4000-8000-000000000022"
	evidenceID := "25100000-0000-4000-8000-000000000023"
	hash := "sha256:" + strings.Repeat("a", 64)
	seedRecoveryApplyFixture(t, ctx, pool, runID, ledgerID, hash, "applying", "pending")

	store := NewPostgresStore(pool)
	scope := integrationScope(integrationApprover, "repair-ambiguous")
	command := RepairApplyCommand{
		ImportRunID: runID, ApplyLedgerID: ledgerID,
		ExpectedRunVersion: 7, ExpectedApplyVersion: 1,
		RecoveryEvidenceID:     evidenceID,
		Classification:         recoveryClassificationAmbiguous,
		Agreement:              ApplyLedgerIdentityAgreement{ApplyLedgerID: ledgerID, IdentityBindingSetHash: hash},
		CatalogPublishRowsHash: hash,
		IdempotencyKey:         "repair-ambiguous-1",
	}
	sealRepairFact(t, &command)
	first, err := store.RepairApply(ctx, scope, command)
	if err != nil {
		t.Fatal(err)
	}
	var response RepairApplyResponse
	if err := json.Unmarshal(first.BodyBytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.State != ImportRunRepairRequired || response.Classification != recoveryClassificationAmbiguous || response.ApplyVersion != 2 || response.RunVersion != 8 {
		t.Fatalf("ambiguous response=%#v", response)
	}

	replayed, err := store.RepairApply(ctx, scope, command)
	if err != nil {
		t.Fatal(err)
	}
	if string(replayed.BodyBytes()) != string(first.BodyBytes()) {
		t.Fatalf("replay body=%s want=%s", replayed.BodyBytes(), first.BodyBytes())
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var runState, applyState, evidenceClassification, evidenceTarget string
		var runVersion, applyVersion, evidenceCount int64
		if err := tx.QueryRow(ctx, `
			SELECT state, version FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, runID).Scan(&runState, &runVersion); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT apply_state, version FROM catalog_apply_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND apply_ledger_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, ledgerID).Scan(&applyState, &applyVersion); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT classification, target_apply_state, count(*) OVER ()
			FROM catalog_apply_recovery_evidence
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND recovery_evidence_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, evidenceID).Scan(&evidenceClassification, &evidenceTarget, &evidenceCount); err != nil {
			return err
		}
		if runState != string(ImportRunRepairRequired) || runVersion != 8 || applyState != "repair_required" || applyVersion != 2 || evidenceClassification != recoveryClassificationAmbiguous || evidenceTarget != "repair_required" || evidenceCount != 1 {
			return fmt.Errorf("durable ambiguous recovery run=%s/%d apply=%s/%d evidence=%s/%s/%d", runState, runVersion, applyState, applyVersion, evidenceClassification, evidenceTarget, evidenceCount)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	rollbackEvidenceID := "25100000-0000-4000-8000-000000000024"
	rollback := command
	rollback.RecoveryEvidenceID = rollbackEvidenceID
	rollback.Classification = recoveryClassificationRollback
	rollback.IdempotencyKey = "repair-rollback-1"
	rollback.ExpectedRunVersion = 8
	rollback.ExpectedApplyVersion = 2
	sealRepairFact(t, &rollback)
	rolledBack, err := store.RepairApply(ctx, scope, rollback)
	if err != nil {
		t.Fatal(err)
	}
	var rollbackResponse RepairApplyResponse
	if err := json.Unmarshal(rolledBack.BodyBytes(), &rollbackResponse); err != nil {
		t.Fatal(err)
	}
	if rollbackResponse.State != ImportRunApplying || rollbackResponse.Classification != recoveryClassificationRollback || rollbackResponse.RunVersion != 9 || rollbackResponse.ApplyVersion != 3 {
		t.Fatalf("rollback response=%#v", rollbackResponse)
	}
	replayedRollback, err := store.RepairApply(ctx, scope, rollback)
	if err != nil || string(replayedRollback.BodyBytes()) != string(rolledBack.BodyBytes()) {
		t.Fatalf("rollback replay body=%s err=%v", replayedRollback.BodyBytes(), err)
	}

	committedMismatch := rollback
	committedMismatch.RecoveryEvidenceID = "25100000-0000-4000-8000-000000000025"
	committedMismatch.Classification = recoveryClassificationCommitted
	committedMismatch.IdempotencyKey = "repair-committed-mismatch-1"
	committedMismatch.ExpectedRunVersion = 9
	committedMismatch.ExpectedApplyVersion = 3
	committedMismatch.Agreement.CatalogPublishLedgerID = "25100000-0000-4000-8000-000000000026"
	committedMismatch.Agreement.CatalogPublishInputHash = hash
	committedMismatch.Agreement.StoredResponseHash = hash
	committedMismatch.BeforeHash = hash
	committedMismatch.AfterHash = hash
	sealRepairFact(t, &committedMismatch)
	if _, err := store.RepairApply(ctx, scope, committedMismatch); err == nil || !errors.Is(err, ProblemApplyFailed) {
		t.Fatalf("committed mismatch error=%v, want apply failure", err)
	}
}

func TestRepairApplyCommittedIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "repair-committed")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	store := NewPostgresStore(pool)

	applied, err := store.ApplyApprovedImport(ctx, seed.scope, seed.command)
	if err != nil {
		t.Fatalf("seed committed apply: %v", err)
	}
	var appliedResponse ApplyImportResponse
	if err := json.Unmarshal(applied.BodyBytes(), &appliedResponse); err != nil {
		t.Fatalf("decode committed apply: %v", err)
	}
	storedHash, err := storedApplyResponseHash(applied.BodyBytes())
	if err != nil {
		t.Fatal(err)
	}
	var storedResourceID, storedState, storedActorID string
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: "25100000-0000-4000-8000-000000000030", ActorID: integrationApprover,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT resource_id, state, actor_id
			FROM idempotency_record
			WHERE tenant_id=$1::uuid AND scope='catalog_import.apply' AND key=$2
		`, integrationTenant, seed.command.IdempotencyKey).Scan(&storedResourceID, &storedState, &storedActorID)
	}); err != nil {
		t.Fatalf("read stored apply identity: %v", err)
	}
	if storedResourceID != seed.command.ImportRunID || storedState != "completed" || storedActorID != seed.scope.ActorID {
		t.Fatalf("stored apply identity resource=%s state=%s actor=%s", storedResourceID, storedState, storedActorID)
	}
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatalf("parse authority test cluster URL: %v", err)
	}
	adminConfig.Database = pool.Config().ConnConfig.Database
	admin, err := pgx.ConnectConfig(ctx, adminConfig)
	if err != nil {
		t.Fatalf("connect legacy fixture owner: %v", err)
	}
	defer admin.Close(ctx)
	fixtureTx, err := admin.Begin(ctx)
	if err != nil {
		t.Fatalf("begin legacy committed fixture: %v", err)
	}
	defer fixtureTx.Rollback(ctx)
	if _, err := fixtureTx.Exec(ctx, `ALTER TABLE catalog_apply_ledger DISABLE TRIGGER catalog_apply_ledger_transition_guard`); err != nil {
		t.Fatalf("disable transition trigger for legacy fixture: %v", err)
	}
	if _, err := fixtureTx.Exec(ctx, `
		UPDATE catalog_apply_ledger
		SET apply_state='repair_required', version=version+1
		WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		  AND apply_ledger_id=$4::uuid AND import_run_id=$5::uuid AND apply_state='applied'
	`, integrationTenant, integrationStore, integrationOutlet, seed.command.ApplyLedgerID, seed.command.ImportRunID); err != nil {
		t.Fatalf("stage apply ledger legacy fixture: %v", err)
	}
	if _, err := fixtureTx.Exec(ctx, `ALTER TABLE catalog_apply_ledger ENABLE TRIGGER catalog_apply_ledger_transition_guard`); err != nil {
		t.Fatalf("restore transition trigger for legacy fixture: %v", err)
	}
	if _, err := fixtureTx.Exec(ctx, `ALTER TABLE catalog_import_run DISABLE TRIGGER catalog_import_run_state_guard`); err != nil {
		t.Fatalf("disable run transition trigger for legacy fixture: %v", err)
	}
	if _, err := fixtureTx.Exec(ctx, `
		UPDATE catalog_import_run
		SET state='repair_required', version=version+1, applied_at=NULL
		WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		  AND import_run_id=$4::uuid AND state='applied'
	`, integrationTenant, integrationStore, integrationOutlet, seed.command.ImportRunID); err != nil {
		t.Fatalf("stage legacy committed recovery fixture: %v", err)
	}
	if _, err := fixtureTx.Exec(ctx, `ALTER TABLE catalog_import_run ENABLE TRIGGER catalog_import_run_state_guard`); err != nil {
		t.Fatalf("restore run transition trigger for legacy fixture: %v", err)
	}
	if err := fixtureTx.Commit(ctx); err != nil {
		t.Fatalf("commit legacy committed recovery fixture: %v", err)
	}
	locked := readApplyRecoveryContext(t, ctx, pool, seed.command.ImportRunID, seed.command.ApplyLedgerID)
	readService := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})
	detail, err := readService.ReadRun(ctx, integrationScope(integrationApprover, "repair-committed-coordinate"), ReadRunQuery{ImportRunID: seed.command.ImportRunID})
	if err != nil {
		t.Fatalf("read committed repair coordinate: %v", err)
	}
	if detail.ActionCoordinates == nil || detail.ActionCoordinates.Repair == nil || detail.ActionCoordinates.Apply != nil {
		t.Fatalf("committed repair coordinate=%#v", detail.ActionCoordinates)
	}
	coordinate := detail.ActionCoordinates.Repair
	command := RepairApplyCommand{
		ImportRunID: seed.command.ImportRunID, ApplyLedgerID: seed.command.ApplyLedgerID,
		ExpectedRunVersion: coordinate.ExpectedRunVersion, ExpectedApplyVersion: coordinate.ExpectedApplyVersion,
		RecoveryEvidenceID: coordinate.RecoveryEvidenceID, RecoveryFactDigest: coordinate.RecoveryFactDigest,
		Classification: coordinate.Classification, Agreement: coordinate.Agreement,
		CatalogPublishRowsHash: coordinate.CatalogPublishRowsHash,
		BeforeHash:             coordinate.BeforeHash, AfterHash: coordinate.AfterHash,
		IdempotencyKey: "repair-committed-coordinate",
	}
	if command.Agreement.StoredResponseHash != storedHash ||
		command.Agreement.CatalogPublishInputHash != appliedResponse.CatalogPublishInputHash ||
		command.Agreement.CatalogPublishLedgerID != appliedResponse.PublishLedgerID ||
		command.BeforeHash != appliedResponse.Catalog.BeforeHash ||
		command.AfterHash != appliedResponse.Catalog.AfterHash {
		t.Fatalf("committed repair coordinate does not match durable apply")
	}
	if _, err := validateCommittedApplyRecovery(locked, command, uint64(locked.ImportRunVersion-1), uint64(locked.Version-1)); err != nil {
		t.Fatalf("validate exact committed agreement: %v", err)
	}
	for name, mutate := range map[string]func(*RepairApplyCommand){
		"apply_ledger_id": func(value *RepairApplyCommand) {
			value.Agreement.ApplyLedgerID = "25100000-0000-4000-8000-000000000099"
		},
		"identity_binding_set_hash": func(value *RepairApplyCommand) {
			value.Agreement.IdentityBindingSetHash = "sha256:" + strings.Repeat("b", 64)
		},
		"catalog_publish_input_hash": func(value *RepairApplyCommand) {
			value.Agreement.CatalogPublishInputHash = "sha256:" + strings.Repeat("b", 64)
		},
		"catalog_publish_ledger_id": func(value *RepairApplyCommand) {
			value.Agreement.CatalogPublishLedgerID = "25100000-0000-4000-8000-000000000098"
		},
		"stored_response_hash": func(value *RepairApplyCommand) {
			value.Agreement.StoredResponseHash = "sha256:" + strings.Repeat("b", 64)
		},
		"catalog_publish_rows_hash": func(value *RepairApplyCommand) {
			value.CatalogPublishRowsHash = "sha256:" + strings.Repeat("b", 64)
		},
	} {
		t.Run("reject_"+name, func(t *testing.T) {
			mismatch := command
			mutate(&mismatch)
			if _, err := validateCommittedApplyRecovery(locked, mismatch, uint64(locked.ImportRunVersion-1), uint64(locked.Version-1)); err == nil || !errors.Is(err, ProblemApplyFailed) {
				t.Fatalf("agreement mismatch error=%v, want apply failure", err)
			}
		})
	}

	repaired, err := store.RepairApply(ctx, integrationScope(integrationApprover, "repair-committed"), command)
	if err != nil {
		t.Fatalf("repair committed apply: %v", err)
	}
	if repaired.StatusCode() != applied.StatusCode() || !bytes.Equal(repaired.BodyBytes(), applied.BodyBytes()) {
		t.Fatalf("committed repair status/body differ from original apply: repair=%d/%d-bytes apply=%d/%d-bytes", repaired.StatusCode(), len(repaired.BodyBytes()), applied.StatusCode(), len(applied.BodyBytes()))
	}
	replayed, err := store.RepairApply(ctx, integrationScope(integrationApprover, "repair-committed-replay"), command)
	if err != nil {
		t.Fatalf("replay committed repair: %v", err)
	}
	if replayed.StatusCode() != applied.StatusCode() || !bytes.Equal(replayed.BodyBytes(), applied.BodyBytes()) {
		t.Fatalf("committed repair replay status/body differ from original apply: replay=%d/%d-bytes apply=%d/%d-bytes", replayed.StatusCode(), len(replayed.BodyBytes()), applied.StatusCode(), len(applied.BodyBytes()))
	}
}

func seedRecoveryApplyFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID, ledgerID, hash, runState, applyState string) {
	t.Helper()
	if runState != string(ImportRunApplying) || applyState != "pending" {
		t.Fatalf("unsupported recovery fixture state run=%s apply=%s", runState, applyState)
	}
	tenantID, _ := postgresUUID(integrationTenant)
	storeID, _ := postgresUUID(integrationStore)
	outletID, _ := postgresUUID(integrationOutlet)
	parseRunID, _ := postgresUUID(integrationParse)
	importRunID, _ := postgresUUID(runID)
	applyLedgerID, _ := postgresUUID(ledgerID)
	approvedAt := pgtype.Timestamptz{Time: integrationFixtureTime, Valid: true}
	hashText := pgtype.Text{String: hash, Valid: true}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: "seed-recovery-" + runID, ActorID: integrationApprover,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		if _, err := queries.CreateCatalogImportRun(ctx, tx, coredb.CreateCatalogImportRunParams{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, ImportRunID: importRunID,
			ParseRunID: parseRunID, ParseRunVersion: 4, StockMutationMode: string(StockMutationModeCatalogOnly),
			CreatedByActorID: integrationCreator,
		}); err != nil {
			return err
		}
		transition := func(state string, expected int64, approved bool) error {
			approvedBy := pgtype.Text{}
			at := pgtype.Timestamptz{}
			if approved {
				approvedBy = pgtype.Text{String: integrationApprover, Valid: true}
				at = approvedAt
			}
			_, err := queries.TransitionCatalogImportRun(ctx, tx, coredb.TransitionCatalogImportRunParams{
				NewState: state, PreviewHash: hashText, ApprovedDecisionSetHash: hashText,
				ProvenanceHash:     hashText,
				PreviewSummaryJson: []byte(`{"accepted":0,"needs_review":0,"rejected":0,"duplicate_candidates":0,"missing_price":0,"missing_stock":0,"suspicious_unit":0,"price_above_mrp":0,"unsafe_image":0,"inactive_rows":0}`),
				ApprovedByActorID:  approvedBy, ApprovedAt: at,
				TenantID: tenantID, StoreID: storeID, OutletID: outletID,
				ImportRunID: importRunID, ExpectedVersion: expected,
			})
			return err
		}
		if err := transition(string(ImportRunValidating), 1, false); err != nil {
			return err
		}
		if err := transition(string(ImportRunPreviewReady), 2, false); err != nil {
			return err
		}
		if err := transition(string(ImportRunReviewInProgress), 3, false); err != nil {
			return err
		}
		if _, err := queries.UpdateCatalogImportIdentityBindingSetHash(ctx, tx, coredb.UpdateCatalogImportIdentityBindingSetHashParams{
			IdentityBindingSetHash: hash, TenantID: tenantID, StoreID: storeID, OutletID: outletID,
			ImportRunID: importRunID, ExpectedVersion: 4,
		}); err != nil {
			return err
		}
		if _, err := queries.CreateCatalogApplyLedger(ctx, tx, coredb.CreateCatalogApplyLedgerParams{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, ApplyLedgerID: applyLedgerID,
			ImportRunID: importRunID, ImportRunVersion: 6,
			ApprovedPreviewHash: hash, ApprovedDecisionSetHash: hash, ApprovedProvenanceHash: hash,
			ApprovedRowCount: 0, SourceObservedAt: pgtype.Timestamptz{}, SourceObservedAtProvenance: []byte(`{}`),
			SourceObservationDigest: hash, AppliedByActorID: catalogApplyServiceActorID, ApprovedByActorID: integrationApprover,
			AttemptFenceDigest: hash, IdentityContractVersion: 1, IdentityBindingSetHash: hash,
		}); err != nil {
			return err
		}
		if _, err := queries.InsertCatalogImportApprovalEvidence(ctx, tx, coredb.InsertCatalogImportApprovalEvidenceParams{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, ImportRunID: importRunID,
			ApprovedEvidenceRef: "approval:repair-test", ApprovedEvidenceHash: hash, ApprovedRowsHash: hash,
			ApprovedByActorID: integrationApprover, ApprovedAt: approvedAt, ApprovedRowCount: 0,
			ImportRunVersion: 6, PreviewHash: hash, ApprovedDecisionSetHash: hash, ProvenanceHash: hash,
			ApplyLedgerID: applyLedgerID, IdentityContractVersion: 1, IdentityBindingSetHash: hash,
		}); err != nil {
			return err
		}
		if err := transition(string(ImportRunApproved), 5, true); err != nil {
			return err
		}
		if err := transition(string(ImportRunApplying), 6, true); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var integrationFixtureTime = time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
