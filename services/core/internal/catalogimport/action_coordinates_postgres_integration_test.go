//go:build integration

package catalogimport

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	coredb "github.com/zapna/core/internal/db"
)

func TestCatalogImportActionCoordinatesReadIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "run-action-coordinates")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{CreateEnabled: true, ValidateEnabled: true}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "run-action-coordinates")
	runID := "25100000-0000-4000-8000-000000000071"
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "run-coordinate-create",
	})
	if err != nil {
		t.Fatal(err)
	}
	detail, err := service.ReadRun(ctx, scope, ReadRunQuery{ImportRunID: runID})
	if err != nil {
		t.Fatal(err)
	}
	if detail.ImportRunID != runID || detail.State != ImportRunCreated || detail.Version != created.Version || detail.ActionCoordinates != nil {
		t.Fatalf("created run detail = %#v, want no action coordinates", detail)
	}
}

// TestCatalogImportActionCoordinatesApprovedFenceIntegration proves that the
// approved public body is intentionally fence-free and that copying that body
// into the real apply mutation succeeds without a caller-supplied fence.
func TestCatalogImportActionCoordinatesApprovedFenceIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "run-action-coordinate-approved-fence")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	store := NewPostgresStore(pool)
	service := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "run-action-coordinate-approved-fence")

	approved, err := service.ReadRun(ctx, scope, ReadRunQuery{ImportRunID: seed.command.ImportRunID})
	if err != nil {
		t.Fatalf("read approved coordinate: %v", err)
	}
	if approved.ActionCoordinates == nil || approved.ActionCoordinates.Apply == nil || approved.ActionCoordinates.Apply.ExpectedAttemptFenceDigest != "" {
		t.Fatalf("approved action coordinates = %#v, want fence-free apply body", approved.ActionCoordinates)
	}
	durable := readApplyRecoveryContext(t, ctx, pool, seed.command.ImportRunID, seed.command.ApplyLedgerID)
	if durable.AttemptFenceDigest == "" || !validSHA256Digest(durable.AttemptFenceDigest) {
		t.Fatalf("durable approved fence=%q, want canonical nonempty digest", durable.AttemptFenceDigest)
	}
	request := approved.ActionCoordinates.Apply
	command := seed.command
	command.ExpectedRunVersion = approved.Version
	command.ExpectedApplyVersion = request.ExpectedApplyVersion
	command.ExpectedAttemptFenceDigest = ""
	command.PreviewHash = request.PreviewHash
	command.ApprovedRowsHash = request.ApprovedRowsHash
	command.ApprovedDecisionSetHash = request.ApprovedDecisionSetHash
	command.CatalogPublishRowsHash = request.CatalogPublishRowsHash
	command.ApprovalEvidenceHash = request.ApprovalEvidenceHash
	command.ProvenanceHash = request.ProvenanceHash
	command.IdentityBindingSetHash = request.IdentityBindingSetHash
	command.IdempotencyKey = "run-action-coordinate-approved-fence-apply"
	result, err := store.ApplyApprovedImport(ctx, scope, command)
	if err != nil {
		t.Fatalf("submit approved coordinate: %v", err)
	}
	if result.StatusCode() != 200 || len(result.BodyBytes()) == 0 {
		t.Fatalf("approved coordinate result status=%d body=%q", result.StatusCode(), result.BodyBytes())
	}
}

// TestCatalogImportActionCoordinatesApplyingFenceIntegration proves that a
// resume coordinate echoes the same durable attempt fence and that the exact
// fence is accepted by the applying mutation.
func TestCatalogImportActionCoordinatesApplyingFenceIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "run-action-coordinate-applying-fence")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	store := NewPostgresStore(pool)
	service := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "run-action-coordinate-applying-fence")
	durable := readApplyRecoveryContext(t, ctx, pool, seed.command.ImportRunID, seed.command.ApplyLedgerID)
	if durable.AttemptFenceDigest == "" || !validSHA256Digest(durable.AttemptFenceDigest) {
		t.Fatalf("durable applying fence=%q, want canonical nonempty digest", durable.AttemptFenceDigest)
	}
	applyingVersion := forceApplyRunApplying(t, ctx, pool, seed.command.ImportRunID)
	detail, err := service.ReadRun(ctx, scope, ReadRunQuery{ImportRunID: seed.command.ImportRunID})
	if err != nil {
		t.Fatalf("read applying coordinate: %v", err)
	}
	if detail.Version != uint64(applyingVersion) || detail.ActionCoordinates == nil || detail.ActionCoordinates.Apply == nil || detail.ActionCoordinates.Apply.ExpectedAttemptFenceDigest != durable.AttemptFenceDigest {
		t.Fatalf("applying action coordinates = %#v, version=%d; durable fence=%q", detail.ActionCoordinates, detail.Version, durable.AttemptFenceDigest)
	}
	request := detail.ActionCoordinates.Apply
	command := seed.command
	command.ExpectedRunVersion = detail.Version
	command.ExpectedApplyVersion = request.ExpectedApplyVersion
	command.ExpectedAttemptFenceDigest = request.ExpectedAttemptFenceDigest
	command.PreviewHash = request.PreviewHash
	command.ApprovedRowsHash = request.ApprovedRowsHash
	command.ApprovedDecisionSetHash = request.ApprovedDecisionSetHash
	command.CatalogPublishRowsHash = request.CatalogPublishRowsHash
	command.ApprovalEvidenceHash = request.ApprovalEvidenceHash
	command.ProvenanceHash = request.ProvenanceHash
	command.IdentityBindingSetHash = request.IdentityBindingSetHash
	command.IdempotencyKey = "run-action-coordinate-applying-fence-apply"
	result, err := store.ApplyApprovedImport(ctx, scope, command)
	if err != nil {
		t.Fatalf("submit applying coordinate: %v", err)
	}
	if result.StatusCode() != 200 || len(result.BodyBytes()) == 0 {
		t.Fatalf("applying coordinate result status=%d body=%q", result.StatusCode(), result.BodyBytes())
	}
}

// TestCatalogImportActionCoordinatesRejectsLinkedReceiptOnPendingIntegration
// records the production deferred-guard negative proof. Linked failed or
// rolled-back receipts are legacy/preexisting compatibility facts for the
// decoder; the current receipt writer cannot attach one to a pending ledger.
func TestCatalogImportActionCoordinatesRejectsLinkedReceiptOnPendingIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "run-action-coordinate-receipt-guard")
	seedCatalogImportParse(t, ctx, pool)
	runID := "25100000-0000-4000-8000-000000000079"
	ledgerID := "25100000-0000-4000-8000-000000000080"
	publishID := "25100000-0000-4000-8000-000000000081"
	hash := "sha256:" + strings.Repeat("a", 64)
	seedRecoveryApplyFixture(t, ctx, pool, runID, ledgerID, hash, string(ImportRunApplying), "pending")
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: integrationTenant, RequestID: "run-action-coordinate-receipt-guard", ActorID: integrationCreator}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
			  tenant_id, store_id, outlet_id, publish_ledger_id, source_import_run_id,
			  actor_id, approved_by_actor_id, approved_at, classification, before_hash, after_hash,
			  category_row_count, product_row_count, listing_row_count, stock_row_count,
			  category_created_count, category_updated_count, product_created_count, product_updated_count,
			  listing_created_count, listing_updated_count, listing_fanout_updated_count,
			  stock_created_count, stock_updated_count, approved_row_count, idempotency_key_hash,
			  identity_binding_set_hash, apply_ledger_id, catalog_publish_input_hash
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
			  $6, $7::uuid, $8::timestamptz, 'failed', $9, $9,
			  0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, $9,
			  $9, $10::uuid, $9
			)
		`, integrationTenant, integrationStore, integrationOutlet, publishID, runID, catalogApplyServiceActorID, integrationApprover, integrationFixtureTime, hash, ledgerID)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "catalog_publish_receipt_requires_final_apply_state") {
		t.Fatalf("linked receipt guard error=%v, want deferred final-state rejection", err)
	}
}

// TestCatalogImportActionCoordinatesRepairSubmissionIntegration proves that
// a server-issued repair coordinate is a complete, submit-ready handoff. The
// test first classifies an interrupted apply, reads the resulting
// repair_required run, copies the public coordinate without adding server
// facts, and submits that exact coordinate through RepairApply.
func TestCatalogImportActionCoordinatesRepairSubmissionIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "run-action-coordinate-repair-submit")
	seedCatalogImportParse(t, ctx, pool)
	runID := "25100000-0000-4000-8000-000000000072"
	ledgerID := "25100000-0000-4000-8000-000000000073"
	firstEvidenceID := "25100000-0000-4000-8000-000000000074"
	hash := "sha256:" + strings.Repeat("a", 64)
	seedRecoveryApplyFixture(t, ctx, pool, runID, ledgerID, hash, string(ImportRunApplying), "pending")

	store := NewPostgresStore(pool)
	readService := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})
	readScope := integrationScope(integrationCreator, "run-action-coordinate-repair-read")
	detail, err := readService.ReadRun(ctx, readScope, ReadRunQuery{ImportRunID: runID})
	if err != nil {
		t.Fatalf("read applying coordinate: %v", err)
	}
	if detail.ActionCoordinates == nil || detail.ActionCoordinates.Apply == nil || detail.ActionCoordinates.Repair != nil {
		t.Fatalf("applying action coordinates = %#v", detail.ActionCoordinates)
	}
	apply := detail.ActionCoordinates.Apply
	if apply.ExpectedAttemptFenceDigest == "" {
		t.Fatal("applying coordinate omitted its durable attempt fence")
	}
	ambiguous := RepairApplyCommand{
		ImportRunID: runID, ApplyLedgerID: ledgerID,
		ExpectedRunVersion: detail.Version, ExpectedApplyVersion: apply.ExpectedApplyVersion,
		RecoveryEvidenceID: firstEvidenceID, Classification: recoveryClassificationAmbiguous,
		Agreement:              ApplyLedgerIdentityAgreement{ApplyLedgerID: ledgerID, IdentityBindingSetHash: apply.IdentityBindingSetHash},
		CatalogPublishRowsHash: apply.CatalogPublishRowsHash, IdempotencyKey: "run-action-coordinate-repair-classify",
	}
	sealRepairFact(t, &ambiguous)
	if _, err := store.RepairApply(ctx, integrationScope(integrationApprover, "run-action-coordinate-repair-classify"), ambiguous); err != nil {
		t.Fatalf("classify applying coordinate: %v", err)
	}

	detail, err = readService.ReadRun(ctx, readScope, ReadRunQuery{ImportRunID: runID})
	if err != nil {
		t.Fatalf("read repair coordinate: %v", err)
	}
	if detail.State != ImportRunRepairRequired || detail.ActionCoordinates == nil || detail.ActionCoordinates.Repair == nil || detail.ActionCoordinates.Apply != nil {
		t.Fatalf("repair action coordinates = %#v state=%s", detail.ActionCoordinates, detail.State)
	}
	repair := detail.ActionCoordinates.Repair
	if repair.Classification != actionCoordinateClassificationRollback {
		t.Fatalf("repair classification=%s, want %s", repair.Classification, actionCoordinateClassificationRollback)
	}
	command := RepairApplyCommand{
		ImportRunID: runID, ApplyLedgerID: repair.ApplyLedgerID,
		ExpectedRunVersion: repair.ExpectedRunVersion, ExpectedApplyVersion: repair.ExpectedApplyVersion,
		RecoveryEvidenceID: repair.RecoveryEvidenceID, RecoveryFactDigest: repair.RecoveryFactDigest,
		Classification: repair.Classification, Agreement: repair.Agreement,
		CatalogPublishRowsHash: repair.CatalogPublishRowsHash, BeforeHash: repair.BeforeHash, AfterHash: repair.AfterHash,
		IdempotencyKey: "run-action-coordinate-repair-submit",
	}
	result, err := store.RepairApply(ctx, integrationScope(integrationApprover, "run-action-coordinate-repair-submit"), command)
	if err != nil {
		t.Fatalf("submit server-issued repair coordinate: %v", err)
	}
	var response RepairApplyResponse
	if err := json.Unmarshal(result.BodyBytes(), &response); err != nil {
		t.Fatalf("decode repair response: %v", err)
	}
	if response.Classification != recoveryClassificationRollback || response.State != ImportRunApplying || response.RunVersion != detail.Version+1 || response.ApplyVersion != repair.ExpectedApplyVersion+1 {
		t.Fatalf("repair response=%#v", response)
	}
}
