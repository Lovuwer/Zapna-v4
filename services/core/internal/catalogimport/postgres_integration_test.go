//go:build integration

package catalogimport

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	integrationTenant   = "25100000-0000-4000-8000-000000000001"
	integrationStore    = "25100000-0000-4000-8000-000000000002"
	integrationOutlet   = "25100000-0000-4000-8000-000000000003"
	integrationParse    = "25100000-0000-4000-8000-000000000004"
	integrationUpload   = "25100000-0000-4000-8000-000000000005"
	integrationRow      = "25100000-0000-4000-8000-000000000006"
	integrationCreator  = "25100000-0000-4000-8000-000000000007"
	integrationApprover = "25100000-0000-4000-8000-000000000008"
)

func TestPostgresIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "workflow")
	seedCatalogImportParse(t, ctx, pool)
	store := NewPostgresStore(pool)
	service := NewService(store, StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	})
	creator := integrationScope(integrationCreator, "create")
	importRunID := "25100000-0000-4000-8000-000000000011"
	createCommand := CreateCommand{
		ImportRunID: importRunID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "create-workflow-1",
	}
	created, err := service.Create(ctx, creator, createCommand)
	if err != nil {
		t.Fatal(err)
	}
	if created.State != ImportRunCreated || created.Version != 1 {
		t.Fatalf("created run=%#v", created)
	}
	replayedCreate, err := service.Create(ctx, creator, createCommand)
	if err != nil || replayedCreate != created {
		t.Fatalf("create replay=%#v err=%v", replayedCreate, err)
	}
	input := integrationPreviewInput()
	validated, err := service.Validate(ctx, creator, ValidateCommand{
		ImportRunID: importRunID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "validate-workflow-1", Input: input,
	})
	if err != nil {
		t.Fatal(err)
	}
	if validated.State != ImportRunPreviewReady || validated.Version != 3 {
		t.Fatalf("validated run=%#v", validated)
	}
	page, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.PreviewHash != validated.PreviewHash {
		t.Fatalf("preview page=%#v", page)
	}
	decided, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: importRunID, StagedRowID: integrationRow,
		ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
		Decision: DecisionEditAccept, ApprovedCandidate: &NormalizedCandidate{
			Fields: map[CandidateField]string{CandidateFieldProductName: "Masala Chai"},
		},
		IdempotencyKey: "decision-workflow-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if decided.RunVersion != 4 || decided.RowVersion != 2 {
		t.Fatalf("decision result=%#v", decided)
	}
	decisionPage, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	approver := integrationScope(integrationApprover, "approve")
	approval := ApprovalCommand{
		ImportRunID: importRunID, ExpectedRunVersion: decided.RunVersion,
		ExpectedPreviewHash: decisionPage.PreviewHash,
		IdempotencyKey:      "approve-workflow-1",
		ApprovalEvidenceRef: "approval:v2025integration",
	}
	sameActor := creator
	sameActor.Capabilities = []Capability{CapabilityApprove}
	sameActorApproval := approval
	sameActorApproval.IdempotencyKey = "approve-same-actor"
	if _, err := service.Approve(ctx, sameActor, sameActorApproval); err == nil {
		t.Fatal("creator unexpectedly approved own import")
	}
	badApprover := approver
	badApprover.RequestID = "invalid-audit-request-id"
	if _, err := service.Approve(ctx, badApprover, approval); err == nil {
		t.Fatal("approval with injected audit failure unexpectedly committed")
	}
	afterRollback, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if afterRollback.RunVersion != decided.RunVersion {
		t.Fatalf("failed approval changed run version: %#v", afterRollback)
	}
	approved, err := service.Approve(ctx, approver, approval)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := service.Approve(ctx, approver, approval)
	if err != nil {
		t.Fatal(err)
	}
	if approved != replayed || approved.State != ImportRunApproved || approved.ApplyLedgerID == "" {
		t.Fatalf("approval=%#v replay=%#v", approved, replayed)
	}
	reused := approval
	reused.ApprovalEvidenceRef = "approval:v2025different"
	if _, err := service.Approve(ctx, approver, reused); err == nil {
		t.Fatal("idempotency key reuse with changed approval request unexpectedly succeeded")
	}
	revoked, err := service.Revoke(ctx, approver, RevokeCommand{
		ImportRunID: importRunID, ExpectedRunVersion: approved.RunVersion,
		IdempotencyKey: "revoke-workflow-1", Reason: "operator correction",
	})
	if err != nil {
		t.Fatal(err)
	}
	if revoked.State != ImportRunApprovalRevoked {
		t.Fatalf("revoked run=%#v", revoked)
	}
}

func TestRLSIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "rls")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{CreateEnabled: true})
	importRunID := "25100000-0000-4000-8000-000000000012"
	if _, err := service.Create(ctx, integrationScope(integrationCreator, "rls-create"), CreateCommand{
		ImportRunID: importRunID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "create-rls-1",
	}); err != nil {
		t.Fatal(err)
	}
	other := Scope{
		TenantID: "25100000-0000-4000-8000-000000000099",
		StoreID:  integrationStore, OutletID: integrationOutlet,
		RequestID: "rls-other", ActorID: integrationApprover,
	}
	_, err := NewPostgresStore(pool).Preview(ctx, other, PreviewQuery{ImportRunID: importRunID, Limit: 10})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("cross-tenant preview error=%v, want no rows", err)
	}
}

func TestConcurrentIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "concurrent")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{CreateEnabled: true})
	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for index, importRunID := range []string{
		"25100000-0000-4000-8000-000000000013",
		"25100000-0000-4000-8000-000000000014",
	} {
		go func(index int, importRunID string) {
			ready.Done()
			<-start
			_, err := service.Create(ctx, integrationScope(
				integrationCreator,
				"concurrent-"+string(rune('a'+index)),
			), CreateCommand{
				ImportRunID: importRunID, ParseRunID: integrationParse, ParseRunVersion: 4,
				StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "create-" + importRunID,
			})
			results <- err
		}(index, importRunID)
	}
	ready.Wait()
	close(start)
	var success, conflict int
	for range 2 {
		err := <-results
		if err == nil {
			success++
			continue
		}
		var problem Problem
		if errors.As(err, &problem) && problem.Code() == ProblemPreviewStale {
			conflict++
			continue
		}
		t.Fatalf("unexpected concurrent create error: %v", err)
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("concurrent creates success=%d conflict=%d", success, conflict)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var runCount, decisionCount, ledgerCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND parse_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, integrationParse).Scan(&runCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_import_row_decision
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		`, integrationTenant, integrationStore, integrationOutlet).Scan(&decisionCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_apply_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		`, integrationTenant, integrationStore, integrationOutlet).Scan(&ledgerCount); err != nil {
			return err
		}
		if runCount != 1 || decisionCount != 0 || ledgerCount != 0 {
			return errors.New("concurrent create produced duplicate durable effects")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func catalogImportIntegrationFixture(t *testing.T, suffix string) *pgxpool.Pool {
	t.Helper()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		context.Background(),
		migrationDir,
		"catalog-import-"+suffix,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("cleanup catalog import integration fixture: %v", err)
		}
	})
	return pool
}

func seedCatalogImportParse(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (
		  actor_id,kratos_identity_id_hash,actor_type,status
		) VALUES
		  ($1::uuid,decode(repeat('7',64),'hex'),'tenant_member','active'),
		  ($2::uuid,decode(repeat('8',64),'hex'),'tenant_member','active')
	`, integrationCreator, integrationApprover); err != nil {
		t.Fatal(err)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: "seed-catalog-import", ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id,store_id,name,status)
			VALUES ($1::uuid,$2::uuid,'Catalog Import Store','active')
		`, integrationTenant, integrationStore); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'Catalog Import Outlet','active')
		`, integrationTenant, integrationStore, integrationOutlet); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id,store_id,outlet_id,upload_id,kind,state,
			  original_filename,declared_content_type,detected_content_type,
			  final_size_bytes,content_sha256,storage_reference_envelope,
			  uploaded_by_actor_id,finalized_at
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'stock_sheet','finalize_pending',
			  'stock.csv','text/csv','text/csv',128,decode(repeat('a',64),'hex'),
			  decode('01','hex'),$5::uuid,statement_timestamp()
			)
		`, integrationTenant, integrationStore, integrationOutlet, integrationUpload, integrationCreator); err != nil {
			return err
		}
		queries := coredb.New(nil)
		tenantID, _ := postgresUUID(integrationTenant)
		storeID, _ := postgresUUID(integrationStore)
		outletID, _ := postgresUUID(integrationOutlet)
		parseRunID, _ := postgresUUID(integrationParse)
		uploadID, _ := postgresUUID(integrationUpload)
		stagedRowID, _ := postgresUUID(integrationRow)
		if _, err := queries.CreateImportParseRunV2(ctx, tx, coredb.CreateImportParseRunV2Params{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID,
			ParseRunID: parseRunID, UploadID: uploadID,
			UploadSha256:  "sha256:" + strings.Repeat("a", 64),
			ParserVersion: "v2.025-integration", SourceFormat: "csv",
			ImportKind: "stock_sheet", StartedByActorID: integrationCreator,
		}); err != nil {
			return err
		}
		for index, edge := range [][2]string{{"created", "upload_verified"}, {"upload_verified", "parsing"}} {
			if _, err := queries.TransitionImportParseRunV2(ctx, tx, coredb.TransitionImportParseRunV2Params{
				TenantID: tenantID, StoreID: storeID, OutletID: outletID, ParseRunID: parseRunID,
				FromState: edge[0], ToState: edge[1], ExpectedVersion: int64(index + 1),
			}); err != nil {
				return err
			}
		}
		if _, err := queries.InsertImportStagedRow(ctx, tx, coredb.InsertImportStagedRowParams{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID,
			ParseRunID: parseRunID, StagedRowID: stagedRowID,
			SourceSheetName: "Sheet1", SourceRowNumber: 2,
			SourceColumnsJson:    []byte(`["product_name"]`),
			RawValuesJson:        []byte(`{"product_name":"Chai"}`),
			NormalizedValuesJson: []byte(`{"fields":{"product_name":"Chai"}}`),
			ParserErrorsJson:     []byte(`[]`),
			RowHash:              "sha256:" + strings.Repeat("b", 64), RowState: "staged",
		}); err != nil {
			return err
		}
		_, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, coredb.FinalizeImportParseRunCountsV2Params{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID,
			ParseRunID: parseRunID, ExpectedVersion: 3, RowCountTotal: 1,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func integrationScope(actorID, _ string) Scope {
	capabilities := []Capability{
		CapabilityRunCreate,
		CapabilityRunRead,
		CapabilityValidate,
		CapabilityDecisionWrite,
	}
	if actorID == integrationApprover {
		capabilities = append(capabilities, CapabilityApprove)
	}
	return Scope{
		TenantID: integrationTenant, StoreID: integrationStore, OutletID: integrationOutlet,
		RequestID: uuid.NewString(), ActorID: actorID, Capabilities: capabilities,
	}
}

func integrationPreviewInput() PreviewInput {
	return PreviewInput{
		TenantID: integrationTenant, StoreID: integrationStore, OutletID: integrationOutlet,
		ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly,
		Rows: []PreviewRow{{
			Coordinate: RowCoordinate{
				SourceSheetName: "Sheet1", SourceRowNumber: 2, StagedRowID: integrationRow,
				RowSHA256: "sha256:" + strings.Repeat("b", 64),
			},
			Candidate: NormalizedCandidate{
				Fields: map[CandidateField]string{CandidateFieldProductName: "Chai"},
			},
			Decision: DecisionAccept, DecisionVersion: 1,
		}},
	}
}
