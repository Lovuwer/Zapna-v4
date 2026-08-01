//go:build integration

package catalogimport

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
)

// TestApprovedImportApplyIntegration is the Plan 04 PostgreSQL checkpoint for
// the single-transaction catalog/stock apply seam. The fixture is intentionally
// kept in this package so it can reuse the migrated workflow helpers and assert
// the durable replay/recovery coordinates without introducing an HTTP client.
func TestApprovedImportApplyIntegration(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "apply")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	store := NewPostgresStore(pool)

	result, err := store.ApplyApprovedImport(ctx, seed.scope, seed.command)
	if err != nil {
		t.Fatalf("apply approved import: %v", err)
	}
	if result.StatusCode() != 200 || len(result.BodyBytes()) == 0 {
		t.Fatalf("apply result status=%d body=%q", result.StatusCode(), result.BodyBytes())
	}
	var response ApplyImportResponse
	if err := json.Unmarshal(result.BodyBytes(), &response); err != nil {
		t.Fatalf("decode apply response: %v", err)
	}
	if response.State != ImportRunApplied || response.Classification != "applied" ||
		response.IdentityBindingSetHash != seed.command.IdentityBindingSetHash ||
		response.Catalog.IdentityBindingSetHash != seed.command.IdentityBindingSetHash ||
		response.CatalogPublishInputHash == "" {
		t.Fatalf("apply response=%#v", response)
	}
	var listingCount int64
	var listingsNonOrderable bool
	var listingsPendingImage bool
	var listingsHidden bool
	var stockCount int64
	var stockQuantityCorrect bool
	var applyState string
	var applyVersion, applyApprovedRows, applyCreatedProducts, applyUpdatedListings, applyUpdatedStock int64
	var applyPublishLedgerID, applyPublishInputHash, applyBeforeHash, applyAfterHash string
	var receiptPublishLedgerID, receiptSourceRunID, receiptActorID, receiptApproverID, receiptClassification string
	var receiptApprovedRows int64
	var receiptBeforeHash, receiptAfterHash, receiptIdentityHash, receiptApplyLedgerID, receiptInputHash string
	var auditCount int64
	var auditFactsMatch bool
	var storedResponseStatus int
	var storedResponse []byte
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: seed.scope.TenantID, RequestID: seed.scope.RequestID, ActorID: seed.scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*),
			       coalesce(bool_and(NOT is_orderable), false),
			       coalesce(bool_and(primary_image_state = 'pending'), false),
			       coalesce(bool_and(status = 'hidden'), false)
			FROM public.listing
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
			  AND source_import_run_id = $4::uuid
		`, seed.scope.TenantID, seed.scope.StoreID, seed.scope.OutletID, seed.command.ImportRunID).
			Scan(&listingCount, &listingsNonOrderable, &listingsPendingImage, &listingsHidden); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*), coalesce(bool_and(quantity_available = '4.000'), false)
			FROM public.stock_snapshot
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
			  AND source_import_run_id = $4::uuid
		`, seed.scope.TenantID, seed.scope.StoreID, seed.scope.OutletID, seed.command.ImportRunID).
			Scan(&stockCount, &stockQuantityCorrect); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT apply_state, version, approved_row_count,
			       coalesce(created_product_count, 0), coalesce(updated_listing_count, 0),
			       coalesce(updated_stock_count, 0), coalesce(catalog_publish_ledger_id::text, ''),
			       coalesce(catalog_publish_input_hash, ''), coalesce(before_hash, ''), coalesce(after_hash, '')
			FROM public.catalog_apply_ledger
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
			  AND apply_ledger_id = $4::uuid AND import_run_id = $5::uuid
		`, seed.scope.TenantID, seed.scope.StoreID, seed.scope.OutletID, seed.command.ApplyLedgerID, seed.command.ImportRunID).
			Scan(&applyState, &applyVersion, &applyApprovedRows, &applyCreatedProducts, &applyUpdatedListings, &applyUpdatedStock, &applyPublishLedgerID, &applyPublishInputHash, &applyBeforeHash, &applyAfterHash); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT publish_ledger_id::text, source_import_run_id::text, actor_id, approved_by_actor_id,
			       classification, approved_row_count, before_hash, after_hash,
			       coalesce(identity_binding_set_hash, ''), coalesce(apply_ledger_id::text, ''),
			       coalesce(catalog_publish_input_hash, '')
			FROM public.catalog_publish_ledger
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
			  AND apply_ledger_id = $4::uuid AND classification = 'applied'
		`, seed.scope.TenantID, seed.scope.StoreID, seed.scope.OutletID, seed.command.ApplyLedgerID).
			Scan(&receiptPublishLedgerID, &receiptSourceRunID, &receiptActorID, &receiptApproverID, &receiptClassification, &receiptApprovedRows, &receiptBeforeHash, &receiptAfterHash, &receiptIdentityHash, &receiptApplyLedgerID, &receiptInputHash); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*), coalesce(bool_and(
				actor_id = $1 AND capability = 'catalog.import.apply' AND decision = 'allow'
				AND safe_new->>'identity_binding_set_hash' = $2
			), false)
			FROM public.api_audit_log
			WHERE tenant_id = $3::uuid AND target_type = 'catalog_import_run'
			  AND target_id = $4 AND action = 'catalog_import.applied'
		`, seed.scope.ActorID, seed.command.IdentityBindingSetHash, seed.scope.TenantID, seed.command.ImportRunID).
			Scan(&auditCount, &auditFactsMatch); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT response_status, response_body_bytes
			FROM public.idempotency_record
			WHERE tenant_id = $1::uuid AND scope = 'catalog_import.apply' AND key = $2
		`, seed.scope.TenantID, seed.command.IdempotencyKey).Scan(&storedResponseStatus, &storedResponse)
	}); err != nil {
		t.Fatalf("read applied catalog and stock projections: %v", err)
	}
	if listingCount != 1 || !listingsNonOrderable || !listingsPendingImage || !listingsHidden {
		t.Fatalf("applied listing count=%d non_orderable=%t pending_image=%t hidden=%t; want one hidden non-orderable pending-image listing", listingCount, listingsNonOrderable, listingsPendingImage, listingsHidden)
	}
	if stockCount != 1 || !stockQuantityCorrect {
		t.Fatalf("applied stock count=%d quantity_correct=%t; want one quantity 4.000 snapshot", stockCount, stockQuantityCorrect)
	}
	if applyState != "applied" || applyVersion < 2 || applyApprovedRows != 1 || applyPublishLedgerID != response.PublishLedgerID ||
		applyPublishInputHash != response.CatalogPublishInputHash || applyBeforeHash != response.Catalog.BeforeHash || applyAfterHash != response.Catalog.AfterHash {
		t.Fatalf("apply ledger state=%s version=%d rows=%d publish=%s input=%s before=%s after=%s; response=%#v", applyState, applyVersion, applyApprovedRows, applyPublishLedgerID, applyPublishInputHash, applyBeforeHash, applyAfterHash, response)
	}
	if receiptPublishLedgerID != response.PublishLedgerID || receiptSourceRunID != seed.command.ImportRunID ||
		receiptActorID != catalogApplyServiceActorID || receiptApproverID != integrationApprover || receiptClassification != "applied" ||
		receiptApprovedRows != 1 || receiptBeforeHash != response.Catalog.BeforeHash || receiptAfterHash != response.Catalog.AfterHash ||
		receiptIdentityHash != seed.command.IdentityBindingSetHash || receiptApplyLedgerID != seed.command.ApplyLedgerID ||
		receiptInputHash != response.CatalogPublishInputHash {
		t.Fatalf("publish receipt ledger=%s source=%s actor=%s approver=%s class=%s rows=%d before=%s after=%s identity=%s apply=%s input=%s; response=%#v", receiptPublishLedgerID, receiptSourceRunID, receiptActorID, receiptApproverID, receiptClassification, receiptApprovedRows, receiptBeforeHash, receiptAfterHash, receiptIdentityHash, receiptApplyLedgerID, receiptInputHash, response)
	}
	if auditCount != 1 || !auditFactsMatch {
		t.Fatalf("apply audit count=%d facts_match=%t", auditCount, auditFactsMatch)
	}
	if storedResponseStatus != result.StatusCode() || string(storedResponse) != string(result.BodyBytes()) {
		t.Fatalf("stored idempotency status=%d body=%s; result status=%d body=%s", storedResponseStatus, storedResponse, result.StatusCode(), result.BodyBytes())
	}

	replayed, err := store.ApplyApprovedImport(ctx, seed.scope, seed.command)
	if err != nil {
		t.Fatalf("replay applied import: %v", err)
	}
	if string(replayed.BodyBytes()) != string(result.BodyBytes()) {
		t.Fatalf("replay body=%s want=%s", replayed.BodyBytes(), result.BodyBytes())
	}
	assertCatalogApplyReceiptTamperDenied(t, ctx, pool, seed)
}

func assertCatalogApplyReceiptTamperDenied(t *testing.T, ctx context.Context, pool *pgxpool.Pool, seed approvedApplyFixture) {
	t.Helper()
	for name, statement := range map[string]string{
		"apply_pointer": `UPDATE public.catalog_apply_ledger
			SET catalog_publish_ledger_id='25100000-0000-4000-8000-000000000099'::uuid
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND apply_ledger_id=$4::uuid`,
		"apply_input_hash": `UPDATE public.catalog_apply_ledger
			SET catalog_publish_input_hash='sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND apply_ledger_id=$4::uuid`,
		"receipt_input_hash": `UPDATE public.catalog_publish_ledger
			SET catalog_publish_input_hash='sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND apply_ledger_id=$4::uuid`,
	} {
		t.Run("tamper_"+name, func(t *testing.T) {
			err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
				TenantID: seed.scope.TenantID, RequestID: seed.scope.RequestID, ActorID: seed.scope.ActorID,
			}, func(ctx context.Context, tx coredb.Tx) error {
				_, err := tx.Exec(ctx, statement, seed.scope.TenantID, seed.scope.StoreID, seed.scope.OutletID, seed.command.ApplyLedgerID)
				return err
			})
			if err == nil {
				t.Fatal("durable apply/receipt identity tamper unexpectedly succeeded")
			}
		})
	}
}

// TestApprovedImportApplyRollbackResumeIntegration proves that a run left in
// applying with no durable catalog/stock receipt can be classified as an
// ambiguous failure, explicitly rolled back to a new fence, and then resumed
// only with that exact fence. The resumed apply must create the same single
// catalog/stock generation and receipt as a clean apply.
func TestApprovedImportApplyRollbackResumeIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "apply-rollback-resume")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)

	applyingVersion := forceApplyRunApplying(t, ctx, pool, seed.command.ImportRunID)
	repairStore := NewPostgresStore(pool)
	repairScope := integrationScope(integrationApprover, "apply-resume-repair")
	ambiguousCommand := RepairApplyCommand{
		ImportRunID: seed.command.ImportRunID, ApplyLedgerID: seed.command.ApplyLedgerID,
		ExpectedRunVersion: uint64(applyingVersion), ExpectedApplyVersion: 1,
		RecoveryEvidenceID: "25100000-0000-4000-8000-000000000027",
		Classification:     recoveryClassificationAmbiguous, IdempotencyKey: "resume-ambiguous-1",
		Agreement:              ApplyLedgerIdentityAgreement{ApplyLedgerID: seed.command.ApplyLedgerID, IdentityBindingSetHash: seed.command.IdentityBindingSetHash},
		CatalogPublishRowsHash: seed.command.CatalogPublishRowsHash,
	}
	sealRepairFact(t, &ambiguousCommand)
	ambiguous, err := repairStore.RepairApply(ctx, repairScope, ambiguousCommand)
	if err != nil {
		t.Fatalf("classify interrupted apply ambiguous: %v", err)
	}
	var ambiguousResponse RepairApplyResponse
	if err := json.Unmarshal(ambiguous.BodyBytes(), &ambiguousResponse); err != nil {
		t.Fatalf("decode ambiguous recovery response: %v", err)
	}
	if ambiguousResponse.State != ImportRunRepairRequired || ambiguousResponse.RunVersion != uint64(applyingVersion+1) || ambiguousResponse.ApplyVersion != 2 {
		t.Fatalf("ambiguous recovery response=%#v", ambiguousResponse)
	}

	rollbackCommand := RepairApplyCommand{
		ImportRunID: seed.command.ImportRunID, ApplyLedgerID: seed.command.ApplyLedgerID,
		ExpectedRunVersion: ambiguousResponse.RunVersion, ExpectedApplyVersion: ambiguousResponse.ApplyVersion,
		RecoveryEvidenceID: "25100000-0000-4000-8000-000000000028",
		Classification:     recoveryClassificationRollback, IdempotencyKey: "resume-rollback-1",
		Agreement:              ApplyLedgerIdentityAgreement{ApplyLedgerID: seed.command.ApplyLedgerID, IdentityBindingSetHash: seed.command.IdentityBindingSetHash},
		CatalogPublishRowsHash: seed.command.CatalogPublishRowsHash,
	}
	sealRepairFact(t, &rollbackCommand)
	rolledBack, err := repairStore.RepairApply(ctx, repairScope, rollbackCommand)
	if err != nil {
		t.Fatalf("rollback interrupted apply: %v", err)
	}
	var rollbackResponse RepairApplyResponse
	if err := json.Unmarshal(rolledBack.BodyBytes(), &rollbackResponse); err != nil {
		t.Fatalf("decode rollback recovery response: %v", err)
	}
	if rollbackResponse.State != ImportRunApplying || rollbackResponse.RunVersion != ambiguousResponse.RunVersion+1 || rollbackResponse.ApplyVersion != ambiguousResponse.ApplyVersion+1 {
		t.Fatalf("rollback recovery response=%#v", rollbackResponse)
	}

	resumeContext := readApplyRecoveryContext(t, ctx, pool, seed.command.ImportRunID, seed.command.ApplyLedgerID)
	if resumeContext.ImportRunState != string(ImportRunApplying) || resumeContext.ApplyState != "pending" || resumeContext.ImportRunVersion != int64(rollbackResponse.RunVersion) || resumeContext.Version != int64(rollbackResponse.ApplyVersion) || resumeContext.AttemptFenceDigest == "" {
		t.Fatalf("resume context=%#v", resumeContext)
	}
	wrongFence := seed.command
	wrongFence.ExpectedRunVersion = uint64(resumeContext.ImportRunVersion)
	wrongFence.ExpectedApplyVersion = uint64(resumeContext.Version)
	wrongFence.ExpectedAttemptFenceDigest = "sha256:" + strings.Repeat("e", 64)
	wrongFence.IdempotencyKey = "resume-wrong-fence-1"
	if _, err := repairStore.ApplyApprovedImport(ctx, integrationScope(integrationCreator, "apply-resume-wrong"), wrongFence); err == nil {
		t.Fatal("apply accepted a stale rollback fence")
	}

	resumed := seed.command
	resumed.ExpectedRunVersion = uint64(resumeContext.ImportRunVersion)
	resumed.ExpectedApplyVersion = uint64(resumeContext.Version)
	resumed.ExpectedAttemptFenceDigest = resumeContext.AttemptFenceDigest
	resumed.IdempotencyKey = "apply-resume-success-1"
	result, err := repairStore.ApplyApprovedImport(ctx, integrationScope(integrationCreator, "apply-resume-success"), resumed)
	if err != nil {
		t.Fatalf("resume apply with exact rollback fence: %v", err)
	}
	if result.StatusCode() != 200 || len(result.BodyBytes()) == 0 {
		t.Fatalf("resumed apply status=%d body=%q", result.StatusCode(), result.BodyBytes())
	}
	var response ApplyImportResponse
	if err := json.Unmarshal(result.BodyBytes(), &response); err != nil {
		t.Fatalf("decode resumed apply response: %v", err)
	}
	if response.State != ImportRunApplied || response.IdentityBindingSetHash != resumed.IdentityBindingSetHash {
		t.Fatalf("resumed apply response=%#v", response)
	}
	var runState, applyState string
	var receiptCount, listingCount, stockCount int64
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: "apply-resume-check", ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT state FROM public.catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, resumed.ImportRunID).Scan(&runState); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT apply_state FROM public.catalog_apply_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND apply_ledger_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, resumed.ApplyLedgerID).Scan(&applyState); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.catalog_publish_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND apply_ledger_id=$4::uuid AND classification='applied'
		`, integrationTenant, integrationStore, integrationOutlet, resumed.ApplyLedgerID).Scan(&receiptCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.listing
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND source_import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, resumed.ImportRunID).Scan(&listingCount); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM public.stock_snapshot
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND source_import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, resumed.ImportRunID).Scan(&stockCount)
	}); err != nil {
		t.Fatalf("read resumed apply facts: %v", err)
	}
	if runState != string(ImportRunApplied) || applyState != "applied" || receiptCount != 1 || listingCount != 1 || stockCount != 1 {
		t.Fatalf("resumed durable facts run=%s apply=%s receipts=%d listings=%d stock=%d", runState, applyState, receiptCount, listingCount, stockCount)
	}
}

func forceApplyRunApplying(t *testing.T, ctx context.Context, pool *pgxpool.Pool, importRunID string) int64 {
	t.Helper()
	var version int64
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: integrationTenant, RequestID: "force-applying", ActorID: integrationCreator}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		tenantID, _ := postgresUUID(integrationTenant)
		storeID, _ := postgresUUID(integrationStore)
		outletID, _ := postgresUUID(integrationOutlet)
		runID, err := postgresUUID(importRunID)
		if err != nil {
			return err
		}
		run, err := queries.GetCatalogImportRun(ctx, tx, coredb.GetCatalogImportRunParams{TenantID: tenantID, StoreID: storeID, OutletID: outletID, ImportRunID: runID})
		if err != nil {
			return err
		}
		if run.State != string(ImportRunApproved) {
			return fmt.Errorf("run state=%s, want approved", run.State)
		}
		transitioned, err := queries.TransitionCatalogImportRun(ctx, tx, coredb.TransitionCatalogImportRunParams{
			NewState: string(ImportRunApplying), PreviewHash: run.PreviewHash, ApprovedDecisionSetHash: run.ApprovedDecisionSetHash,
			ProvenanceHash: run.ProvenanceHash, PreviewSummaryJson: run.PreviewSummaryJson,
			AcceptedRowCount: run.AcceptedRowCount, NeedsReviewRowCount: run.NeedsReviewRowCount, RejectedRowCount: run.RejectedRowCount,
			DuplicateCandidateCount: run.DuplicateCandidateCount, MissingPriceCount: run.MissingPriceCount, MissingStockCount: run.MissingStockCount,
			SuspiciousUnitCount: run.SuspiciousUnitCount, PriceAboveMrpCount: run.PriceAboveMrpCount, UnsafeImageCount: run.UnsafeImageCount,
			InactiveRowCount: run.InactiveRowCount, ApprovedByActorID: run.ApprovedByActorID, ApprovedAt: run.ApprovedAt,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, ImportRunID: runID, ExpectedVersion: run.Version,
		})
		if err != nil {
			return err
		}
		version = transitioned.Version
		return nil
	}); err != nil {
		t.Fatalf("force apply run applying: %v", err)
	}
	return version
}

func readApplyRecoveryContext(t *testing.T, ctx context.Context, pool *pgxpool.Pool, importRunID, applyLedgerID string) coredb.LockCatalogApplyRecoveryContextRow {
	t.Helper()
	var result coredb.LockCatalogApplyRecoveryContextRow
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: integrationTenant, RequestID: "25100000-0000-4000-8000-000000000029", ActorID: integrationCreator}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		tenantID, _ := postgresUUID(integrationTenant)
		storeID, _ := postgresUUID(integrationStore)
		outletID, _ := postgresUUID(integrationOutlet)
		runID, err := postgresUUID(importRunID)
		if err != nil {
			return err
		}
		ledgerID, err := postgresUUID(applyLedgerID)
		if err != nil {
			return err
		}
		result, err = queries.LockCatalogApplyRecoveryContext(ctx, tx, coredb.LockCatalogApplyRecoveryContextParams{TenantID: tenantID, StoreID: storeID, OutletID: outletID, ApplyLedgerID: ledgerID, ImportRunID: runID})
		return err
	}); err != nil {
		t.Fatalf("read apply recovery context: %v", err)
	}
	return result
}

type approvedApplyFixture struct {
	scope   Scope
	command ApprovedImportCommand
}

func seedApprovedImportForApply(t *testing.T, ctx context.Context, pool *pgxpool.Pool) approvedApplyFixture {
	t.Helper()
	store := NewPostgresStore(pool)
	service := NewService(store, StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "apply-seed")
	importRunID := "25100000-0000-4000-8000-000000000021"
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: importRunID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeApply, IdempotencyKey: "apply-seed-create",
	})
	if err != nil {
		t.Fatalf("create apply fixture run: %v", err)
	}
	validated, err := service.Validate(ctx, scope, ValidateCommand{
		ImportRunID: importRunID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "apply-seed-validate", Input: applyPreviewInput(),
	})
	if err != nil {
		t.Fatalf("validate apply fixture run: %v", err)
	}
	decided, err := service.Decide(ctx, scope, DecisionCommand{
		ImportRunID: importRunID, StagedRowID: integrationRow,
		ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
		Decision: DecisionAccept, IdempotencyKey: "apply-seed-decision",
		Observation: func() *DecisionObservation { value := applyDecisionObservation(); return &value }(),
	})
	if err != nil {
		t.Fatalf("decide apply fixture row: %v", err)
	}
	page, err := service.Preview(ctx, scope, PreviewQuery{ImportRunID: importRunID, Limit: 10})
	if err != nil {
		t.Fatalf("preview apply fixture after decision: %v", err)
	}
	if len(page.Rows) != 1 || page.Rows[0].DecisionID == "" {
		t.Fatalf("apply fixture decision page=%#v", page)
	}
	binding, err := service.BindCatalogIdentity(ctx, scope, BindCatalogIdentityCommand{
		ImportRunID: importRunID, DecisionID: page.Rows[0].DecisionID,
		ExpectedRunVersion: decided.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		IdempotencyKey: "apply-seed-binding", Selections: integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatalf("bind apply fixture identity: %v", err)
	}
	page, err = service.Preview(ctx, scope, PreviewQuery{ImportRunID: importRunID, Limit: 10})
	if err != nil {
		t.Fatalf("preview apply fixture after binding: %v", err)
	}
	approver := integrationScope(integrationApprover, "apply-seed-approval")
	approved, err := service.Approve(ctx, approver, ApprovalCommand{
		ImportRunID: importRunID, ExpectedRunVersion: binding.RunVersion,
		ExpectedPreviewHash: page.PreviewHash, IdempotencyKey: "apply-seed-approve",
		ApprovalEvidenceRef: "approval:v2025-apply-integration",
		Authorization:       issueCatalogImportApprovalAuthorization(t, approver, importRunID, binding.RunVersion),
	})
	if err != nil {
		t.Fatalf("approve apply fixture run: %v", err)
	}
	var command ApprovedImportCommand
	err = store.withTenant(ctx, integrationScope(integrationCreator, "apply-command"), func(ctx context.Context, tx coredb.Tx, queries *coredb.Queries, ids postgresScope) error {
		importID, err := postgresUUID(importRunID)
		if err != nil {
			return err
		}
		locked, err := queries.LockCatalogImportApprovalAndPendingApply(ctx, tx, coredb.LockCatalogImportApprovalAndPendingApplyParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importID,
		})
		if err != nil {
			return err
		}
		command = ApprovedImportCommand{
			ImportRunID: importRunID, ApplyLedgerID: approved.ApplyLedgerID,
			ExpectedRunVersion: approved.RunVersion, ExpectedApplyVersion: uint64(locked.ApplyVersion),
			PreviewHash: locked.PreviewHash.String, ApprovedRowsHash: locked.ApprovedDecisionSetHash.String,
			ApprovedDecisionSetHash: locked.ApprovedDecisionSetHash.String, CatalogPublishRowsHash: locked.ApprovedRowsHash,
			ApprovalEvidenceHash: locked.ApprovedEvidenceHash, ProvenanceHash: locked.ProvenanceHash.String,
			IdentityBindingSetHash: locked.IdentityBindingSetHash.String, IdempotencyKey: "apply-integration-1",
		}
		return nil
	})
	if err != nil {
		t.Fatalf("load apply fixture command: %v", err)
	}
	return approvedApplyFixture{scope: integrationScope(integrationCreator, "apply"), command: command}
}

func applyPreviewInput() PreviewInput {
	return PreviewInput{
		TenantID: integrationTenant, StoreID: integrationStore, OutletID: integrationOutlet,
		ParseRunID: integrationParse, ParseRunVersion: 4, StockMutationMode: StockMutationModeApply,
		Rows: []PreviewRow{{
			Coordinate: RowCoordinate{SourceSheetName: "Sheet1", SourceRowNumber: 2, StagedRowID: integrationRow, RowSHA256: "sha256:" + strings.Repeat("b", 64)},
			Candidate: NormalizedCandidate{Fields: map[CandidateField]string{
				CandidateFieldProductName: "Masala Chai", CandidateFieldItemCode: "TEA-APPLY",
				CandidateFieldCategoryHint: "Beverages", CandidateFieldCatalogKind: "packaged",
				CandidateFieldPackSize: "1", CandidateFieldUnitOfMeasure: "pack",
				CandidateFieldSellingPricePaise: "12000", CandidateFieldMRPPaise: "15000",
				CandidateFieldStockQuantity: "4.000", CandidateFieldActive: "false",
			}}, Decision: DecisionHold, DecisionVersion: 1,
		}},
	}
}

func applyDecisionObservation() DecisionObservation {
	return DecisionObservation{
		Kind: ObservationKindSourceField, SourceReference: "column:stock_observed_at",
		OriginalValue: "2026-07-30T09:15:00+05:30", Timezone: "Asia/Kolkata",
		Precision:    ObservationPrecisionSecond,
		EvidenceHash: "sha256:" + strings.Repeat("a", 64),
	}
}

func seedApplyCatalogImportParse(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (actor_id,kratos_identity_id_hash,actor_type,status)
		VALUES ($1::uuid,decode(repeat('7',64),'hex'),'tenant_member','active'),
		       ($2::uuid,decode(repeat('8',64),'hex'),'tenant_member','active')
	`, integrationCreator, integrationApprover); err != nil {
		t.Fatal(err)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: integrationTenant, RequestID: "seed-apply", ActorID: integrationCreator}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id,store_id,name,status) VALUES ($1::uuid,$2::uuid,'Catalog Apply Store','active')`, integrationTenant, integrationStore); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status) VALUES ($1::uuid,$2::uuid,$3::uuid,'Catalog Apply Outlet','active')`, integrationTenant, integrationStore, integrationOutlet); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO upload_object (tenant_id,store_id,outlet_id,upload_id,kind,state,original_filename,declared_content_type,detected_content_type,final_size_bytes,content_sha256,storage_reference_envelope,uploaded_by_actor_id,finalized_at) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,'stock_sheet','finalize_pending','stock.csv','text/csv','text/csv',128,decode(repeat('a',64),'hex'),decode('01','hex'),$5::uuid,statement_timestamp())`, integrationTenant, integrationStore, integrationOutlet, integrationUpload, integrationCreator); err != nil {
			return err
		}
		queries := coredb.New(nil)
		tenantID, _ := postgresUUID(integrationTenant)
		storeID, _ := postgresUUID(integrationStore)
		outletID, _ := postgresUUID(integrationOutlet)
		parseID, _ := postgresUUID(integrationParse)
		uploadID, _ := postgresUUID(integrationUpload)
		rowID, _ := postgresUUID(integrationRow)
		if _, err := queries.CreateImportParseRunV2(ctx, tx, coredb.CreateImportParseRunV2Params{TenantID: tenantID, StoreID: storeID, OutletID: outletID, ParseRunID: parseID, UploadID: uploadID, UploadSha256: "sha256:" + strings.Repeat("a", 64), ParserVersion: "v2.025-apply-integration", SourceFormat: "csv", ImportKind: "stock_sheet", StartedByActorID: integrationCreator}); err != nil {
			return err
		}
		for index, edge := range [][2]string{{"created", "upload_verified"}, {"upload_verified", "parsing"}} {
			if _, err := queries.TransitionImportParseRunV2(ctx, tx, coredb.TransitionImportParseRunV2Params{TenantID: tenantID, StoreID: storeID, OutletID: outletID, ParseRunID: parseID, FromState: edge[0], ToState: edge[1], ExpectedVersion: int64(index + 1)}); err != nil {
				return err
			}
		}
		if _, err := queries.InsertImportStagedRow(ctx, tx, coredb.InsertImportStagedRowParams{TenantID: tenantID, StoreID: storeID, OutletID: outletID, ParseRunID: parseID, StagedRowID: rowID, SourceSheetName: "Sheet1", SourceRowNumber: 2, SourceColumnsJson: []byte(`["product_name","item_code","category_hint","catalog_kind","pack_size","unit_of_measure","selling_price_paise","mrp_paise","stock_quantity","active","primary_image_state"]`), RawValuesJson: []byte(`{"product_name":"Masala Chai","item_code":"TEA-APPLY","category_hint":"Beverages","catalog_kind":"packaged","pack_size":"1","unit_of_measure":"pack","selling_price_paise":"12000","mrp_paise":"15000","stock_quantity":"4.000","active":"false","primary_image_state":"pending"}`), NormalizedValuesJson: []byte(`{"product_name":"Masala Chai","item_code":"TEA-APPLY","category_hint":"Beverages","catalog_kind":"packaged","pack_size":"1","unit_of_measure":"pack","selling_price_paise":"12000","mrp_paise":"15000","stock_quantity":"4.000","active":"false","primary_image_state":"pending"}`), ParserErrorsJson: []byte(`[]`), RowHash: "sha256:" + strings.Repeat("b", 64), RowState: "staged"}); err != nil {
			return err
		}
		_, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, coredb.FinalizeImportParseRunCountsV2Params{TenantID: tenantID, StoreID: storeID, OutletID: outletID, ParseRunID: parseID, ExpectedVersion: 3, RowCountTotal: 1})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
