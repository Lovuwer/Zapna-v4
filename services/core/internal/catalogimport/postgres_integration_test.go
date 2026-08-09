//go:build integration

package catalogimport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/authstepup"
	corecatalog "github.com/zapna/core/internal/catalog"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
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

// The named identity-binding integration entry points below intentionally
// share the exercised workflow helper.  Plan 08's focused selectors must run
// assertions against the real migrated fixture; they must not pass because a
// selector matched zero tests.
func TestPostgresIntegration(t *testing.T) {
	runPostgresWorkflowIntegration(t)
}

func TestTrustedProfileValidationTransportPostgresIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "trusted-profile-validation-transport")
	profileID := "25100000-0000-4000-8000-000000000051"
	seedTrustedProfileValidationTransport(t, ctx, pool, profileID)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "trusted-profile-validation-transport")
	runID := "25100000-0000-4000-8000-000000000052"
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		MappingProfile:    &MappingProfileBinding{ProfileID: profileID, Version: 1},
		StockMutationMode: StockMutationModeApply, IdempotencyKey: "trusted-profile-create-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	command := ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "trusted-profile-validate-1",
		PreviewSource:  ValidationPreviewSourceTrustedMappingProfile,
		Input: PreviewInput{
			TenantID: integrationTenant, StoreID: integrationStore, OutletID: integrationOutlet,
			ParseRunID: integrationParse, ParseRunVersion: 4,
			MappingProfile:    &MappingProfileBinding{ProfileID: profileID, Version: 1},
			StockMutationMode: StockMutationModeApply,
			Rows:              []PreviewRow{},
		},
	}
	validated, err := service.Validate(ctx, scope, command)
	if err != nil {
		t.Fatal(err)
	}
	if validated.State != ImportRunPreviewReady || validated.Version != created.Version+2 ||
		!validSHA256Digest(validated.PreviewHash) || !validSHA256Digest(validated.ApprovedDecisionSetHash) {
		t.Fatalf("trusted validation result=%#v", validated)
	}
	replayed, err := service.Validate(ctx, scope, command)
	if err != nil || replayed != validated {
		t.Fatalf("trusted validation replay=%#v err=%v, want %#v", replayed, err, validated)
	}
	assertTrustedValidationStoredPrivacy(t, ctx, pool, scope, command, validated)
	page, err := service.Preview(ctx, scope, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0].Candidate.Fields[CandidateFieldProductName] != "Trusted Chai" ||
		page.Rows[0].Candidate.Fields[CandidateFieldSellingPricePaise] != "1250" {
		t.Fatalf("trusted preview rows=%#v", page.Rows)
	}
	coordinateDrift := command
	coordinateDrift.Input.MappingProfile = &MappingProfileBinding{ProfileID: profileID, Version: 2}
	_, err = service.Validate(ctx, scope, coordinateDrift)
	assertIdempotencyKeyReuse(t, "trusted profile coordinate drift", err)

	runTrustedProfileValidationNegativeMatrix(t, ctx, pool, service, scope, runID, validated.Version, profileID)
}

func runTrustedProfileValidationNegativeMatrix(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	service Service,
	scope Scope,
	happyRunID string,
	happyRunVersion uint64,
	profileID string,
) {
	t.Helper()
	supersedeTrustedValidationFixtureRun(t, ctx, service, scope, happyRunID, happyRunVersion, "trusted-negative-retire-happy")

	baseRunID := "25100000-0000-4000-8000-000000000053"
	base := createTrustedValidationRun(t, ctx, service, scope, baseRunID, profileID, 1, "trusted-negative-create-base")
	command := trustedValidationCommand(baseRunID, base.Version, profileID, 1, "trusted-negative-stale-run")

	t.Run("stale_run_version", func(t *testing.T) {
		stale := command
		stale.ExpectedRunVersion++
		_, err := service.Validate(ctx, scope, stale)
		assertTrustedValidationProblem(t, "stale run version", err, ProblemPreviewStale)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, stale, baseRunID, base.Version)
	})

	t.Run("stale_parse_coordinate", func(t *testing.T) {
		stale := command
		stale.IdempotencyKey = "trusted-negative-stale-parse"
		stale.Input.ParseRunID = "25100000-0000-4000-8000-000000000054"
		_, err := service.Validate(ctx, scope, stale)
		assertTrustedValidationProblem(t, "stale parse coordinate", err, ProblemPreviewStale)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, stale, baseRunID, base.Version)
	})

	t.Run("stale_parse_version", func(t *testing.T) {
		stale := command
		stale.IdempotencyKey = "trusted-negative-stale-parse-version"
		stale.Input.ParseRunVersion++
		_, err := service.Validate(ctx, scope, stale)
		assertTrustedValidationProblem(t, "stale parse version", err, ProblemPreviewStale)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, stale, baseRunID, base.Version)
	})

	t.Run("stock_mode_coordinate_drift", func(t *testing.T) {
		stale := command
		stale.IdempotencyKey = "trusted-negative-stock-mode"
		stale.Input.StockMutationMode = StockMutationModeCatalogOnly
		_, err := service.Validate(ctx, scope, stale)
		assertTrustedValidationProblem(t, "stock mode coordinate drift", err, ProblemPreviewStale)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, stale, baseRunID, base.Version)
	})

	t.Run("stale_profile_coordinate", func(t *testing.T) {
		stale := command
		stale.IdempotencyKey = "trusted-negative-stale-profile"
		stale.Input.MappingProfile = &MappingProfileBinding{ProfileID: profileID, Version: 2}
		_, err := service.Validate(ctx, scope, stale)
		assertTrustedValidationProblem(t, "stale profile coordinate", err, ProblemPreviewStale)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, stale, baseRunID, base.Version)
	})

	t.Run("cross_tenant_concealment", func(t *testing.T) {
		otherScope := scope
		otherScope.TenantID = "25100000-0000-4000-8000-000000000099"
		otherScope.RequestID = uuid.NewString()
		crossTenant := command
		crossTenant.IdempotencyKey = "trusted-negative-cross-tenant"
		crossTenant.Input.TenantID = otherScope.TenantID
		_, err := service.Validate(ctx, otherScope, crossTenant)
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-tenant trusted validation error=%v, want concealed no rows", err)
		}
		assertNoTrustedSourceCellMarkers(t, "cross-tenant error", err.Error())
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, otherScope, crossTenant, baseRunID, base.Version)
	})

	revokeTrustedValidationProfile(t, ctx, pool, profileID)
	t.Run("revoked_active_profile", func(t *testing.T) {
		revoked := command
		revoked.IdempotencyKey = "trusted-negative-revoked-profile"
		_, err := service.Validate(ctx, scope, revoked)
		assertTrustedValidationProblem(t, "revoked active profile", err, ProblemMappingProfileRequired)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, revoked, baseRunID, base.Version)
	})

	supersedeTrustedValidationFixtureRun(t, ctx, service, scope, baseRunID, base.Version, "trusted-negative-retire-base")

	missingProfileID := "25100000-0000-4000-8000-000000000055"
	seedTrustedValidationProfile(t, ctx, pool, trustedValidationProfileSeed{
		ProfileID: missingProfileID, MappingRunID: "25100000-0000-4000-8000-000000000050",
		ProfileVersion: 2, ImportKind: "stock_sheet", State: "active",
		FieldMapJSON: `{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:4"}`,
	})
	missingRunID := "25100000-0000-4000-8000-000000000056"
	missing := createTrustedValidationRun(t, ctx, service, scope, missingRunID, missingProfileID, 2, "trusted-negative-create-missing")
	t.Run("partial_missing_requested_source_value", func(t *testing.T) {
		missingSource := trustedValidationCommand(missingRunID, missing.Version, missingProfileID, 2, "trusted-negative-missing-source")
		_, err := service.Validate(ctx, scope, missingSource)
		assertTrustedValidationProblem(t, "partial missing requested source value", err, ProblemMappingProfileRequired)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, missingSource, missingRunID, missing.Version)
	})

	supersedeTrustedValidationFixtureRun(t, ctx, service, scope, missingRunID, missing.Version, "trusted-negative-retire-missing")

	wrongKindProfileID := "25100000-0000-4000-8000-000000000058"
	seedTrustedValidationProfile(t, ctx, pool, trustedValidationProfileSeed{
		ProfileID: wrongKindProfileID, MappingRunID: "25100000-0000-4000-8000-000000000057",
		ProfileVersion: 1, ImportKind: "fresh_produce_sheet", State: "active",
		FieldMapJSON: `{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:3","pack_size":"column:1","unit":"column:1"}`,
	})
	wrongKindRunID := "25100000-0000-4000-8000-000000000059"
	wrongKind := createTrustedValidationRun(t, ctx, service, scope, wrongKindRunID, wrongKindProfileID, 1, "trusted-negative-create-wrong-kind")
	t.Run("wrong_import_kind_profile", func(t *testing.T) {
		wrongProfile := trustedValidationCommand(wrongKindRunID, wrongKind.Version, wrongKindProfileID, 1, "trusted-negative-wrong-kind")
		_, err := service.Validate(ctx, scope, wrongProfile)
		assertTrustedValidationProblem(t, "wrong import-kind profile", err, ProblemMappingProfileRequired)
		assertTrustedValidationFailureInvariant(t, ctx, pool, scope, scope, wrongProfile, wrongKindRunID, wrongKind.Version)
	})
}

func createTrustedValidationRun(
	t *testing.T,
	ctx context.Context,
	service Service,
	scope Scope,
	runID string,
	profileID string,
	profileVersion uint64,
	idempotencyKey string,
) ImportRun {
	t.Helper()
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		MappingProfile:    &MappingProfileBinding{ProfileID: profileID, Version: profileVersion},
		StockMutationMode: StockMutationModeApply, IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.State != ImportRunCreated || created.Version != 1 {
		t.Fatalf("trusted negative fixture run=%#v, want created version 1", created)
	}
	return created
}

func trustedValidationCommand(
	runID string,
	expectedRunVersion uint64,
	profileID string,
	profileVersion uint64,
	idempotencyKey string,
) ValidateCommand {
	return ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: expectedRunVersion, IdempotencyKey: idempotencyKey,
		PreviewSource: ValidationPreviewSourceTrustedMappingProfile,
		Input: PreviewInput{
			TenantID: integrationTenant, StoreID: integrationStore, OutletID: integrationOutlet,
			ParseRunID: integrationParse, ParseRunVersion: 4,
			MappingProfile:    &MappingProfileBinding{ProfileID: profileID, Version: profileVersion},
			StockMutationMode: StockMutationModeApply,
			Rows:              []PreviewRow{},
		},
	}
}

func supersedeTrustedValidationFixtureRun(
	t *testing.T,
	ctx context.Context,
	service Service,
	scope Scope,
	runID string,
	expectedVersion uint64,
	idempotencyKey string,
) {
	t.Helper()
	superseded, err := service.Supersede(ctx, scope, SupersedeCommand{
		ImportRunID: runID, ExpectedRunVersion: expectedVersion,
		IdempotencyKey: idempotencyKey, Reason: "advance trusted validation fixture",
	})
	if err != nil {
		t.Fatal(err)
	}
	if superseded.State != ImportRunSuperseded || superseded.Version != expectedVersion+1 {
		t.Fatalf("trusted validation fixture supersede=%#v, want superseded version %d", superseded, expectedVersion+1)
	}
}

func assertTrustedValidationProblem(t *testing.T, operation string, err error, want ProblemCode) {
	t.Helper()
	assertNoTrustedSourceCellMarkers(t, operation+" error", err.Error())
	var problem Problem
	if !errors.As(err, &problem) || problem.Code() != want {
		t.Fatalf("%s error=%v, want %s", operation, err, want)
	}
}

func assertTrustedValidationStoredPrivacy(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope Scope,
	command ValidateCommand,
	validated ImportRun,
) {
	t.Helper()
	requestHash, err := trustedValidationRequestHash(scope, command)
	if err != nil {
		t.Fatal(err)
	}
	expectedResponse, err := json.Marshal(validated)
	if err != nil {
		t.Fatal(err)
	}
	assertNoTrustedSourceCellMarkers(t, "trusted request hash", requestHash)
	assertNoTrustedSourceCellMarkers(t, "trusted expected stored response", string(expectedResponse))
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var storedRequestHash, state string
		var responseStatus int32
		var responseBody []byte
		if err := tx.QueryRow(ctx, `
			SELECT request_hash, state, response_status, response_body_bytes
			FROM idempotency_record
			WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3
		`, scope.TenantID, validateIdempotencyScope, command.IdempotencyKey).Scan(
			&storedRequestHash,
			&state,
			&responseStatus,
			&responseBody,
		); err != nil {
			return err
		}
		if state != idempotency.StateCompleted || responseStatus != 200 ||
			storedRequestHash != requestHash || string(responseBody) != string(expectedResponse) {
			return errors.New("trusted validation durable replay record does not match its sealed response contract")
		}
		if err := trustedSourceCellMarkerError("trusted idempotency request hash", storedRequestHash); err != nil {
			return err
		}
		if err := trustedSourceCellMarkerError("trusted idempotency stored response", string(responseBody)); err != nil {
			return err
		}

		var auditCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE tenant_id=$1::uuid AND target_id=$2 AND action='catalog_import.validated'
		`, scope.TenantID, command.ImportRunID).Scan(&auditCount); err != nil {
			return err
		}
		if auditCount != 1 {
			return fmt.Errorf("trusted validation audit count=%d, want 1", auditCount)
		}
		var reason, safeOld, safeNew, safeDiff string
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(reason,''), COALESCE(safe_old::text,''),
			       COALESCE(safe_new::text,''), COALESCE(safe_diff::text,'')
			FROM api_audit_log
			WHERE tenant_id=$1::uuid AND target_id=$2 AND action='catalog_import.validated'
		`, scope.TenantID, command.ImportRunID).Scan(
			&reason,
			&safeOld,
			&safeNew,
			&safeDiff,
		); err != nil {
			return err
		}
		for location, payload := range map[string]string{
			"trusted validation audit reason":    reason,
			"trusted validation audit safe_old":  safeOld,
			"trusted validation audit safe_new":  safeNew,
			"trusted validation audit safe_diff": safeDiff,
		} {
			if err := trustedSourceCellMarkerError(location, payload); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertNoTrustedSourceCellMarkers(t *testing.T, location string, payload string) {
	t.Helper()
	if err := trustedSourceCellMarkerError(location, payload); err != nil {
		t.Fatal(err)
	}
}

func trustedSourceCellMarkerError(location string, payload string) error {
	for _, marker := range []string{"column:", "Trusted Chai", "12.50", `"stock_quantity":"10"`} {
		if strings.Contains(payload, marker) {
			return fmt.Errorf("%s exposed a trusted source-cell marker", location)
		}
	}
	return nil
}

func assertTrustedValidationFailureInvariant(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	ownerScope Scope,
	callerScope Scope,
	command ValidateCommand,
	runID string,
	wantVersion uint64,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: ownerScope.TenantID, RequestID: uuid.NewString(), ActorID: ownerScope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var state string
		var version int64
		var decisionCount, validationAuditCount int
		if err := tx.QueryRow(ctx, `
			SELECT state, version
			FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, ownerScope.TenantID, ownerScope.StoreID, ownerScope.OutletID, runID).Scan(&state, &version); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_import_row_decision
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, ownerScope.TenantID, ownerScope.StoreID, ownerScope.OutletID, runID).Scan(&decisionCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE tenant_id=$1::uuid AND target_id=$2 AND action='catalog_import.validated'
		`, ownerScope.TenantID, runID).Scan(&validationAuditCount); err != nil {
			return err
		}
		if state != string(ImportRunCreated) || version != int64(wantVersion) || decisionCount != 0 || validationAuditCount != 0 {
			return fmt.Errorf(
				"trusted validation failure durable effects state=%s version=%d decisions=%d validation_audits=%d",
				state,
				version,
				decisionCount,
				validationAuditCount,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: callerScope.TenantID, RequestID: uuid.NewString(), ActorID: callerScope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var idempotencyCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM idempotency_record
			WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3
		`, callerScope.TenantID, validateIdempotencyScope, command.IdempotencyKey).Scan(&idempotencyCount); err != nil {
			return err
		}
		if idempotencyCount != 0 {
			return fmt.Errorf("trusted validation failure left durable idempotency count=%d", idempotencyCount)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCatalogIdentityBindingReplayIntegration(t *testing.T) {
	runPostgresWorkflowIntegration(t)
}

func TestApproveIdentityBindingIntegration(t *testing.T) {
	runPostgresWorkflowIntegration(t)
}

func TestApproveIdentityBindingReplayIntegration(t *testing.T) {
	runPostgresWorkflowIntegration(t)
}

func TestApproveIdentityBindingRollbackIntegration(t *testing.T) {
	runPostgresWorkflowIntegration(t)
}

func TestRepeatableDecisionAndIdentityBindingIdempotencyIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "repeatable-decision-binding")
	secondRow := PreviewRow{
		Coordinate: RowCoordinate{
			SourceSheetName: "Sheet1", SourceRowNumber: 3,
			StagedRowID: "25100000-0000-4000-8000-000000000042",
			RowSHA256:   "sha256:" + strings.Repeat("c", 64),
		},
		Candidate: NormalizedCandidate{Fields: map[CandidateField]string{CandidateFieldProductName: "Coffee"}},
		Decision:  DecisionHold, DecisionVersion: 1,
	}
	seedCatalogImportParseWithRows(t, ctx, pool, []PreviewRow{secondRow})
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "repeatable-decision-binding")
	runID := "25100000-0000-4000-8000-000000000041"
	secondRowID := secondRow.Coordinate.StagedRowID
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "repeatable-create-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	input := integrationPreviewInput()
	input.Rows = append(input.Rows, secondRow)
	validated, err := service.Validate(ctx, scope, ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "repeatable-validate-1", Input: input,
	})
	if err != nil {
		t.Fatal(err)
	}
	runVersion := validated.Version
	for index, rowID := range []string{integrationRow, secondRowID} {
		decision, err := service.Decide(ctx, scope, DecisionCommand{
			ImportRunID: runID, StagedRowID: rowID,
			ExpectedRunVersion: runVersion, ExpectedRowVersion: 1,
			Decision: DecisionAccept, IdempotencyKey: fmt.Sprintf("repeatable-decision-%d", index+1),
		})
		if err != nil {
			t.Fatalf("decision %d: %v", index+1, err)
		}
		runVersion = decision.RunVersion
	}
	page, err := service.Preview(ctx, scope, PreviewQuery{ImportRunID: runID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	decisions := make(map[string]PreviewRow, len(page.Rows))
	for _, row := range page.Rows {
		decisions[row.Coordinate.StagedRowID] = row
	}
	for index, rowID := range []string{integrationRow, secondRowID} {
		row, ok := decisions[rowID]
		if !ok || row.DecisionID == "" {
			t.Fatalf("missing decision coordinate for row %s", rowID)
		}
		selections := integrationIdentitySelections()
		selections.BindingRowID = rowID
		binding, err := service.BindCatalogIdentity(ctx, scope, BindCatalogIdentityCommand{
			ImportRunID: runID, DecisionID: row.DecisionID,
			ExpectedRunVersion: runVersion, ExpectedRowVersion: row.DecisionVersion,
			IdempotencyKey: fmt.Sprintf("repeatable-binding-%d", index+1), Selections: selections,
		})
		if err != nil {
			t.Fatalf("binding %d: %v", index+1, err)
		}
		runVersion = binding.RunVersion
	}
	var decisionCount, bindingCount int
	var coordinatesAbsent bool
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
			  count(*) FILTER (WHERE scope='catalog_import.decision'),
			  count(*) FILTER (WHERE scope='catalog_import.identity_binding'),
			  coalesce(bool_and(resource_type IS NULL AND resource_id IS NULL), false)
			FROM idempotency_record
			WHERE tenant_id=$1::uuid
			  AND scope IN ('catalog_import.decision', 'catalog_import.identity_binding')
		`, integrationTenant).Scan(&decisionCount, &bindingCount, &coordinatesAbsent)
	}); err != nil {
		t.Fatal(err)
	}
	if decisionCount != 2 || bindingCount != 2 || !coordinatesAbsent {
		t.Fatalf("repeatable idempotency records decisions=%d bindings=%d coordinates_absent=%t", decisionCount, bindingCount, coordinatesAbsent)
	}
}

func TestCatalogIdentityBindingDecisionLifecycleAndAllocationCollisionIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "identity-decision-lifecycle")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	creator := integrationScope(integrationCreator, "identity-lifecycle")
	runID := "25100000-0000-4000-8000-000000000043"
	created, err := service.Create(ctx, creator, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "identity-lifecycle-create",
	})
	if err != nil {
		t.Fatal(err)
	}
	validated, err := service.Validate(ctx, creator, ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "identity-lifecycle-validate", Input: integrationPreviewInput(),
	})
	if err != nil {
		t.Fatal(err)
	}
	decided, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
		Decision: DecisionAccept, IdempotencyKey: "identity-lifecycle-accept",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("preview=%#v err=%v", page, err)
	}
	clearApprovedRowHashAsLegacyFixture(t, ctx, pool, runID, page.Rows[0].DecisionID)
	bound, err := service.BindCatalogIdentity(ctx, creator, BindCatalogIdentityCommand{
		ImportRunID: runID, DecisionID: page.Rows[0].DecisionID,
		ExpectedRunVersion: decided.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		IdempotencyKey: "identity-lifecycle-bind", Selections: integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertLegacyApprovedRowHashSeal(t, ctx, pool, creator, bound.Binding, integrationParse)
	assertCatalogIdentitySQLGoHashParity(t, ctx, pool, creator, bound.Binding)
	assertCatalogIdentityTypedBindMisuseDenied(t, ctx, pool, creator, bound.Binding, integrationParse)
	assertAcceptedCatalogIdentityDormancyDenied(t, ctx, pool, creator, bound.Binding)
	assertCatalogIdentityRuntimeFunctionACLs(t, ctx, pool)
	privateMutationErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx,
			`SELECT * FROM public.mutate_catalog_identity_binding_v1($1::uuid,'{}'::jsonb)`,
			uuid.NewString(),
		)
		return err
	})
	var privateMutationPostgresErr *pgconn.PgError
	if !errors.As(privateMutationErr, &privateMutationPostgresErr) ||
		privateMutationPostgresErr.Code != "42501" {
		t.Fatalf("private JSON identity mutation error=%v, want SQLSTATE 42501", privateMutationErr)
	}
	freezeMisuseErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			SELECT public.freeze_catalog_identity_set_v1(
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid
			)
		`, integrationTenant, integrationStore, integrationOutlet, runID)
		return err
	})
	var freezeMisusePostgresErr *pgconn.PgError
	if !errors.As(freezeMisuseErr, &freezeMisusePostgresErr) ||
		freezeMisusePostgresErr.Code != "42501" {
		t.Fatalf("pre-approval identity freeze error=%v, want SQLSTATE 42501", freezeMisuseErr)
	}
	forgedAttemptID := uuid.NewString()
	probeErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO idempotency_record (
			  tenant_id,scope,key,request_hash,state,actor_type,actor_id,
			  request_id,expires_at,created_at,updated_at
			) VALUES (
			  $1::uuid,'catalog_import.identity_binding','forged-binding-attempt',
			  $2,'in_progress','tenant_member',$3,$4::uuid,
			  statement_timestamp()+interval '1 hour',statement_timestamp(),statement_timestamp()
			)
		`, integrationTenant, "sha256:"+strings.Repeat("f", 64), integrationCreator, forgedAttemptID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`SELECT set_config('app.v2_025_command_attempt',$1,true)`,
			forgedAttemptID,
		); err != nil {
			return err
		}
		_, updateErr := tx.Exec(ctx, `
			UPDATE catalog_import_identity_binding
			SET updated_at=statement_timestamp()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND binding_id=$5::uuid
			  AND binding_state='active'
		`, integrationTenant, integrationStore, integrationOutlet, runID, bound.Binding.BindingID)
		return updateErr
	})
	var probePostgresErr *pgconn.PgError
	if !errors.As(probeErr, &probePostgresErr) || probePostgresErr.Code != "42501" {
		t.Fatalf("direct runtime identity binding update error=%v, want SQLSTATE 42501", probeErr)
	}
	// One allocation coordinate has exactly one winner even when two entity
	// kinds race. Neither conflict may reparent or reset the winner.
	allocationID := bound.Binding.Category.EntityID
	outcomes := make(chan error, 2)
	for _, kind := range []string{"category", "product"} {
		kind := kind
		go func() {
			outcomes <- coredb.WithTenant(ctx, pool, coredb.TenantContext{
				TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
			}, func(ctx context.Context, tx coredb.Tx) error {
				forgedAllocationAttemptID := uuid.NewString()
				if _, err := tx.Exec(ctx, `
					INSERT INTO idempotency_record (
					  tenant_id,scope,key,request_hash,state,actor_type,actor_id,
					  request_id,expires_at,created_at,updated_at
					) VALUES (
					  $1::uuid,'catalog_import.identity_binding',$2,$3,
					  'in_progress','tenant_member',$4,$5::uuid,
					  statement_timestamp()+interval '1 hour',statement_timestamp(),statement_timestamp()
					)
				`, integrationTenant, "forged-allocation-"+kind,
					"sha256:"+strings.Repeat("e", 64), integrationCreator, forgedAllocationAttemptID); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx,
					`SELECT set_config('app.v2_025_command_attempt',$1,true)`,
					forgedAllocationAttemptID,
				); err != nil {
					return err
				}
				_, insertErr := tx.Exec(ctx, `
					INSERT INTO catalog_identity_allocation_registry (
					  tenant_id,store_id,outlet_id,allocation_id,entity_kind,
					  import_run_id,decision_id,binding_id,binding_hash,binding_version,lifecycle
					) VALUES (
					  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,
					  $6::uuid,$7::uuid,$8::uuid,$9,$10,'reserved'
					)
				`, integrationTenant, integrationStore, integrationOutlet, allocationID, kind,
					runID, page.Rows[0].DecisionID, bound.Binding.BindingID,
					bound.Binding.BindingHash, bound.Binding.BindingVersion)
				return insertErr
			})
		}()
	}
	successes, losers := 0, 0
	for range 2 {
		collisionErr := <-outcomes
		switch {
		case collisionErr == nil:
			successes++
		case errors.Is(collisionErr, pgx.ErrNoRows):
			losers++
		case func() bool {
			var postgresErr *pgconn.PgError
			return errors.As(collisionErr, &postgresErr) && postgresErr.Code == "42501"
		}():
			losers++
		default:
			t.Fatalf("allocation collision outcome: %v", collisionErr)
		}
	}
	if successes != 0 || losers != 2 {
		t.Fatalf("allocation collision successes=%d losers=%d", successes, losers)
	}
	rejected, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: bound.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		Decision: DecisionReject, IdempotencyKey: "identity-lifecycle-reject",
	})
	if err != nil {
		t.Fatal(err)
	}
	var inactive, dormant, active, reserved int
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
			  count(*) FILTER (WHERE b.binding_state='inactive'),
			  count(*) FILTER (WHERE a.lifecycle='dormant'),
			  count(*) FILTER (WHERE b.binding_state='active'),
			  count(*) FILTER (WHERE a.lifecycle='reserved')
			FROM catalog_import_identity_binding b
			LEFT JOIN catalog_identity_allocation_registry a
			  ON a.tenant_id=b.tenant_id AND a.store_id=b.store_id
			 AND a.outlet_id=b.outlet_id AND a.binding_id=b.binding_id
			WHERE b.tenant_id=$1::uuid AND b.store_id=$2::uuid
			  AND b.outlet_id=$3::uuid AND b.import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, runID).Scan(&inactive, &dormant, &active, &reserved)
	}); err != nil {
		t.Fatal(err)
	}
	if inactive == 0 || dormant != 4 || active != 0 || reserved != 0 {
		t.Fatalf("post-reject binding/allocation inactive=%d dormant=%d active=%d reserved=%d", inactive, dormant, active, reserved)
	}
	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatal(err)
	}
	reaccepted, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: rejected.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		Decision: DecisionAccept, IdempotencyKey: "identity-lifecycle-reaccept",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("reaccepted preview=%#v err=%v", page, err)
	}
	rebound, err := service.BindCatalogIdentity(ctx, creator, BindCatalogIdentityCommand{
		ImportRunID: runID, DecisionID: page.Rows[0].DecisionID,
		ExpectedRunVersion: reaccepted.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		IdempotencyKey: "identity-lifecycle-rebind-after-reject", Selections: integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertSameCatalogIdentityEntityIDs(t, bound.Binding, rebound.Binding, "reject/reaccept")

	held, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: rebound.RunVersion, ExpectedRowVersion: rebound.Binding.DecisionVersion,
		Decision: DecisionHold, IdempotencyKey: "identity-lifecycle-hold",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("held preview=%#v err=%v", page, err)
	}
	reacceptedAfterHold, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: held.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		Decision: DecisionAccept, IdempotencyKey: "identity-lifecycle-reaccept-after-hold",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("reaccepted-after-hold preview=%#v err=%v", page, err)
	}
	reboundAfterHold, err := service.BindCatalogIdentity(ctx, creator, BindCatalogIdentityCommand{
		ImportRunID: runID, DecisionID: page.Rows[0].DecisionID,
		ExpectedRunVersion: reacceptedAfterHold.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		IdempotencyKey: "identity-lifecycle-rebind-after-hold", Selections: integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertSameCatalogIdentityEntityIDs(t, bound.Binding, reboundAfterHold.Binding, "hold/reaccept")

	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("pre-edit preview=%#v err=%v", page, err)
	}
	edited, err := service.Decide(ctx, creator, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: reboundAfterHold.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		Decision: DecisionEditAccept, ApprovedCandidate: &NormalizedCandidate{
			Fields: map[CandidateField]string{CandidateFieldProductName: "Corrected Chai"},
		},
		IdempotencyKey: "identity-lifecycle-edit-accept",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("edited preview=%#v err=%v", page, err)
	}
	reboundAfterEdit, err := service.BindCatalogIdentity(ctx, creator, BindCatalogIdentityCommand{
		ImportRunID: runID, DecisionID: page.Rows[0].DecisionID,
		ExpectedRunVersion: edited.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		IdempotencyKey: "identity-lifecycle-rebind-after-edit", Selections: integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertSameCatalogIdentityEntityIDs(t, bound.Binding, reboundAfterEdit.Binding, "edit correction")
	page, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: runID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	approver := integrationScope(integrationApprover, "identity-lifecycle-approve")
	if _, err := service.Approve(ctx, approver, ApprovalCommand{
		ImportRunID: runID, ExpectedRunVersion: reboundAfterEdit.RunVersion,
		ExpectedPreviewHash: page.PreviewHash, IdempotencyKey: "identity-lifecycle-approve",
		ApprovalEvidenceRef: "approval:identity-lifecycle",
		Authorization:       issueCatalogImportApprovalAuthorization(t, approver, runID, reboundAfterEdit.RunVersion),
	}); err != nil {
		t.Fatalf("approve current rebound decision set: %v", err)
	}
}

func assertSameCatalogIdentityEntityIDs(
	t *testing.T,
	want CatalogIdentityBinding,
	got CatalogIdentityBinding,
	phase string,
) {
	t.Helper()
	if got.Category.EntityID != want.Category.EntityID ||
		got.Product.EntityID != want.Product.EntityID ||
		got.Listing.EntityID != want.Listing.EntityID ||
		got.Stock.EntityID != want.Stock.EntityID {
		t.Fatalf("%s regenerated create_new identities: want=%#v got=%#v", phase,
			[]string{want.Category.EntityID, want.Product.EntityID, want.Listing.EntityID, want.Stock.EntityID},
			[]string{got.Category.EntityID, got.Product.EntityID, got.Listing.EntityID, got.Stock.EntityID})
	}
}

func TestCatalogIdentityBindingRevokedApprovalReopenCreateNewIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "identity-reopen-create-new")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	approver := integrationScope(integrationApprover, "identity-reopen-revoke")
	revoked, err := service.Revoke(ctx, approver, RevokeCommand{
		ImportRunID: seed.command.ImportRunID, ExpectedRunVersion: seed.command.ExpectedRunVersion,
		IdempotencyKey: "identity-reopen-revoke", Reason: "correct identity",
	})
	if err != nil {
		t.Fatal(err)
	}
	forgedRequestID := uuid.NewString()
	forgedMarker := catalogIdentityRebindMarker(
		integrationTenant,
		integrationStore,
		integrationOutlet,
		seed.command.ImportRunID,
		revoked.Version,
		forgedRequestID,
	)
	forgedReopenErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: forgedRequestID, ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx,
			`SELECT set_config('app.v2_025_rebind_context',$1,true)`,
			forgedMarker,
		); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE catalog_import_run
			SET state='review_in_progress',identity_binding_set_hash=NULL,
			    version=version+1,updated_at=statement_timestamp()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND state='approval_revoked'
			  AND version=$5::bigint
		`, integrationTenant, integrationStore, integrationOutlet,
			seed.command.ImportRunID, revoked.Version)
		return err
	})
	var forgedReopenPostgresErr *pgconn.PgError
	if !errors.As(forgedReopenErr, &forgedReopenPostgresErr) ||
		forgedReopenPostgresErr.Code != "42501" {
		t.Fatalf("forged revoked-approval reopen error=%v, want SQLSTATE 42501", forgedReopenErr)
	}
	historicalAllocationID, historicalBindingHash, historicalBindingVersion :=
		insertDormantUnreferencedAllocationHistory(t, ctx, pool, seed.command.ImportRunID)
	page, err := service.Preview(ctx, seed.scope, PreviewQuery{ImportRunID: seed.command.ImportRunID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("revoked preview=%#v err=%v", page, err)
	}
	observation := applyDecisionObservation()
	decided, err := service.Decide(ctx, seed.scope, DecisionCommand{
		ImportRunID: seed.command.ImportRunID, StagedRowID: integrationRow,
		ExpectedRunVersion: revoked.Version, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		Decision: DecisionAccept, Observation: &observation, ReopenRevokedApproval: true,
		IdempotencyKey: "identity-reopen-decision",
	})
	if err != nil {
		t.Fatalf("reopen revoked create-new bindings: %v", err)
	}
	page, err = service.Preview(ctx, seed.scope, PreviewQuery{ImportRunID: seed.command.ImportRunID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	rebound, err := service.BindCatalogIdentity(ctx, seed.scope, BindCatalogIdentityCommand{
		ImportRunID: seed.command.ImportRunID, DecisionID: page.Rows[0].DecisionID,
		ExpectedRunVersion: decided.RunVersion, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		IdempotencyKey: "identity-reopen-rebind", Selections: integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatalf("rebind reopened create-new identities: %v", err)
	}
	page, err = service.Preview(ctx, seed.scope, PreviewQuery{ImportRunID: seed.command.ImportRunID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	approver = integrationScope(integrationApprover, "identity-reopen-approve")
	if _, err := service.Approve(ctx, approver, ApprovalCommand{
		ImportRunID: seed.command.ImportRunID, ExpectedRunVersion: rebound.RunVersion,
		ExpectedPreviewHash: page.PreviewHash, IdempotencyKey: "identity-reopen-approve",
		ApprovalEvidenceRef: "approval:identity-reopened",
		Authorization:       issueCatalogImportApprovalAuthorization(t, approver, seed.command.ImportRunID, rebound.RunVersion),
	}); err != nil {
		t.Fatalf("approve reopened current binding set: %v", err)
	}
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var lifecycle, bindingHash string
		var bindingVersion int64
		if err := tx.QueryRow(ctx, `
			SELECT lifecycle,binding_hash,binding_version
			FROM catalog_identity_allocation_registry
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND allocation_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, historicalAllocationID).
			Scan(&lifecycle, &bindingHash, &bindingVersion); err != nil {
			return err
		}
		if lifecycle != "dormant" || bindingHash != historicalBindingHash ||
			bindingVersion != historicalBindingVersion {
			return fmt.Errorf("unreferenced history mutated lifecycle=%s hash=%s version=%d",
				lifecycle, bindingHash, bindingVersion)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func clearApprovedRowHashAsLegacyFixture(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	importRunID string,
	decisionID string,
) {
	t.Helper()
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatal(err)
	}
	adminConfig.Database = pool.Config().ConnConfig.Database
	admin, err := pgx.ConnectConfig(ctx, adminConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	tx, err := admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck -- committed fixture rollback is harmless.
	if _, err = tx.Exec(ctx,
		`ALTER TABLE catalog_import_row_decision DISABLE TRIGGER catalog_import_row_decision_write_guard`,
	); err == nil {
		_, err = tx.Exec(ctx, `
			UPDATE catalog_import_row_decision
			SET approved_row_hash=NULL
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND decision_id=$5::uuid
		`, integrationTenant, integrationStore, integrationOutlet, importRunID, decisionID)
	}
	if err == nil {
		_, err = tx.Exec(ctx,
			`ALTER TABLE catalog_import_row_decision ENABLE TRIGGER catalog_import_row_decision_write_guard`,
		)
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func assertLegacyApprovedRowHashSeal(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope Scope,
	binding CatalogIdentityBinding,
	parseRunID string,
) {
	t.Helper()
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var sealed string
		if err := tx.QueryRow(ctx, `
			SELECT approved_row_hash
			FROM catalog_import_row_decision
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND decision_id=$5::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID,
			binding.ImportRunID, binding.DecisionID).Scan(&sealed); err != nil {
			return err
		}
		if sealed != binding.ApprovedRowHash {
			return fmt.Errorf("legacy approved row hash sealed=%s want=%s", sealed, binding.ApprovedRowHash)
		}
		_, err := tx.Exec(ctx, `
			UPDATE catalog_import_row_decision
			SET approved_row_hash=approved_row_hash
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND decision_id=$5::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID,
			binding.ImportRunID, binding.DecisionID)
		return err
	}); err == nil {
		t.Fatal("sealed approved row hash replay unexpectedly succeeded")
	}
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE catalog_import_row_decision
			SET approved_row_hash=$6
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND decision_id=$5::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID,
			binding.ImportRunID, binding.DecisionID, "sha256:"+strings.Repeat("7", 64))
		return err
	}); err == nil {
		t.Fatal("sealed approved row hash overwrite unexpectedly succeeded")
	}

	altered := binding
	altered.ApprovedRowHash = "sha256:" + strings.Repeat("8", 64)
	altered.BindingHash = ""
	altered, err := NormalizeCatalogIdentityBinding(scope, altered)
	if err != nil {
		t.Fatal(err)
	}
	tenantID, _ := postgresUUID(scope.TenantID)
	storeID, _ := postgresUUID(scope.StoreID)
	outletID, _ := postgresUUID(scope.OutletID)
	parseID, _ := postgresUUID(parseRunID)
	attemptID, _ := postgresUUID(uuid.NewString())
	params := identityBindingInsertParams(postgresScope{
		tenantID: tenantID, storeID: storeID, outletID: outletID,
	}, altered)
	params.ParseRunID = parseID
	params.AttemptID = attemptID
	mismatchErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := coredb.New(nil).InsertCatalogIdentityBinding(ctx, tx, params)
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(mismatchErr, &postgresErr) || postgresErr.Code != "42501" {
		t.Fatalf("sealed approved row hash mismatch error=%v, want SQLSTATE 42501", mismatchErr)
	}
}

func assertCatalogIdentitySQLGoHashParity(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope Scope,
	binding CatalogIdentityBinding,
) {
	t.Helper()
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatal(err)
	}
	adminConfig.Database = pool.Config().ConnConfig.Database
	admin, err := pgx.ConnectConfig(ctx, adminConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	vectors := [][]string{
		append([]string{catalogIdentityBindingHashDomain}, identityBindingHashFields(scope, binding)...),
		{"zapna.catalog-import.identity-binding.v1", "ascii", "हिंदी", "emoji-🥬", ""},
	}
	for index, fields := range vectors {
		want := hashLengthPrefixed(fields[0], fields[1:]...)
		var got string
		if err := admin.QueryRow(ctx,
			`SELECT public.catalog_identity_binding_hash_v1($1::text[])`,
			fields,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("SQL/Go identity hash parity vector %d: got=%s want=%s", index, got, want)
		}
	}
}

func assertCatalogIdentityTypedBindMisuseDenied(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope Scope,
	binding CatalogIdentityBinding,
	parseRunID string,
) {
	t.Helper()
	tenantID, err := postgresUUID(scope.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	storeID, err := postgresUUID(scope.StoreID)
	if err != nil {
		t.Fatal(err)
	}
	outletID, err := postgresUUID(scope.OutletID)
	if err != nil {
		t.Fatal(err)
	}
	parseID, err := postgresUUID(parseRunID)
	if err != nil {
		t.Fatal(err)
	}
	malformed := binding
	malformed.StagedRowID = uuid.NewString()
	malformed.BindingHash = "sha256:" + strings.Repeat("9", 64)
	params := identityBindingInsertParams(postgresScope{
		tenantID: tenantID,
		storeID:  storeID,
		outletID: outletID,
	}, malformed)
	params.AttemptID, err = postgresUUID(uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	params.ParseRunID = parseID
	misuseErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := coredb.New(nil).InsertCatalogIdentityBinding(ctx, tx, params)
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(misuseErr, &postgresErr) ||
		(postgresErr.Code != "42501" && postgresErr.Code != "23514") {
		t.Fatalf("typed identity bind misuse error=%v, want SQLSTATE 42501/23514", misuseErr)
	}
}

func assertAcceptedCatalogIdentityDormancyDenied(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope Scope,
	binding CatalogIdentityBinding,
) {
	t.Helper()
	tenantID, _ := postgresUUID(scope.TenantID)
	storeID, _ := postgresUUID(scope.StoreID)
	outletID, _ := postgresUUID(scope.OutletID)
	allocationID, _ := postgresUUID(binding.Category.EntityID)
	importRunID, _ := postgresUUID(binding.ImportRunID)
	decisionID, _ := postgresUUID(binding.DecisionID)
	bindingID, _ := postgresUUID(binding.BindingID)
	attemptID, _ := postgresUUID(uuid.NewString())
	dormancyErr := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := coredb.New(nil).DormantCatalogIdentityAllocation(
			ctx,
			tx,
			coredb.DormantCatalogIdentityAllocationParams{
				AttemptID: attemptID,
				TenantID:  tenantID, StoreID: storeID, OutletID: outletID,
				AllocationID: allocationID, EntityKind: "category",
				ImportRunID: importRunID, DecisionID: decisionID, BindingID: bindingID,
				BindingHash: binding.BindingHash, BindingVersion: int64(binding.BindingVersion),
			},
		)
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(dormancyErr, &postgresErr) || postgresErr.Code != "42501" {
		t.Fatalf("accepted-current allocation dormancy error=%v, want SQLSTATE 42501", dormancyErr)
	}
}

func assertCatalogIdentityRuntimeFunctionACLs(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	expected := map[string]bool{
		"bind_catalog_identity_v1(uuid, uuid, uuid, uuid, uuid, uuid, uuid, uuid, uuid, bigint, text, text, text, text, text, uuid, uuid, uuid, uuid, text, text, text, text, bigint, bigint, bigint, bigint, text, text, text, text, uuid, uuid, uuid, text, text, bigint, text, timestamp with time zone)": true,
		"freeze_catalog_identity_set_v1(uuid, uuid, uuid, uuid)":                                                                true,
		"lock_catalog_identity_binding_for_decision_v1(uuid, uuid, uuid, uuid, uuid)":                                           true,
		"lock_catalog_identity_allocations_v1(uuid, uuid, uuid, uuid)":                                                          true,
		"lock_catalog_identity_binding_set_v1(uuid, uuid, uuid, uuid, text[])":                                                  true,
		"lock_catalog_identity_binding_set_for_approval_v1(uuid, uuid, uuid, uuid)":                                             true,
		"reserve_catalog_identity_allocation_v1(uuid, uuid, uuid, uuid, uuid, text, uuid, uuid, uuid, text, bigint)":            true,
		"dormant_catalog_identity_allocation_v1(uuid, uuid, uuid, uuid, uuid, text, uuid, uuid, uuid, text, bigint)":            true,
		"reactivate_catalog_identity_allocation_v1(uuid, uuid, uuid, uuid, uuid, text, uuid, uuid, uuid, text, bigint, bigint)": true,
		"deactivate_catalog_identity_binding_v1(uuid, uuid, uuid, uuid, uuid, uuid, bigint)":                                    true,
		"refresh_catalog_identity_allocations_v1(uuid, uuid, uuid, uuid, uuid, text, bigint)":                                   true,
		"reopen_revoked_catalog_identity_bindings_for_review_v1(uuid, uuid, uuid, uuid, bigint, uuid, bigint, text, uuid)":      true,
		"mutate_catalog_identity_binding_v1(uuid, jsonb)":                                                                       false,
		"catalog_identity_attempt_authorized_v1(text, uuid, uuid)":                                                              false,
		"catalog_import_run_identity_binding_state_guard()":                                                                     false,
		"catalog_identity_rebind_marker_v1(uuid, uuid, uuid, uuid, bigint, uuid)":                                               false,
		"catalog_identity_binding_hash_v1(text[])":                                                                              false,
		"catalog_identity_approved_hash_seal_marker_v1(uuid, uuid, uuid, uuid, uuid, bigint, text)":                             false,
	}
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT p.proname || '(' || oidvectortypes(p.proargtypes) || ')',
			       has_function_privilege(current_user,p.oid,'EXECUTE')
			FROM pg_proc p
			JOIN pg_namespace n ON n.oid=p.pronamespace
			WHERE n.nspname='public' AND p.proname = ANY($1::text[])
		`, []string{
			"bind_catalog_identity_v1",
			"freeze_catalog_identity_set_v1",
			"lock_catalog_identity_binding_for_decision_v1",
			"lock_catalog_identity_allocations_v1",
			"lock_catalog_identity_binding_set_v1",
			"lock_catalog_identity_binding_set_for_approval_v1",
			"reserve_catalog_identity_allocation_v1",
			"dormant_catalog_identity_allocation_v1",
			"reactivate_catalog_identity_allocation_v1",
			"deactivate_catalog_identity_binding_v1",
			"refresh_catalog_identity_allocations_v1",
			"reopen_revoked_catalog_identity_bindings_for_review_v1",
			"mutate_catalog_identity_binding_v1",
			"catalog_identity_attempt_authorized_v1",
			"catalog_import_run_identity_binding_state_guard",
			"catalog_identity_rebind_marker_v1",
			"catalog_identity_binding_hash_v1",
			"catalog_identity_approved_hash_seal_marker_v1",
		})
		if err != nil {
			return err
		}
		defer rows.Close()
		observed := make(map[string]bool, len(expected))
		for rows.Next() {
			var signature string
			var executable bool
			if err := rows.Scan(&signature, &executable); err != nil {
				return err
			}
			observed[signature] = executable
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for signature, executable := range expected {
			if got, found := observed[signature]; !found || got != executable {
				return fmt.Errorf("runtime function ACL %s: found=%t executable=%t want=%t",
					signature, found, got, executable)
			}
		}
		if len(observed) != len(expected) {
			return fmt.Errorf("runtime identity function signature set=%v, want=%v", observed, expected)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func catalogIdentityRebindMarker(parts ...any) string {
	var builder strings.Builder
	for _, part := range parts {
		value := fmt.Sprint(part)
		fmt.Fprintf(&builder, "%d:%s", len(value), value)
	}
	return builder.String()
}

func insertDormantUnreferencedAllocationHistory(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	importRunID string,
) (string, string, int64) {
	t.Helper()
	var bindingID, decisionID, bindingHash string
	var bindingVersion int64
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT binding_id::text,decision_id::text,binding_hash,binding_version
			FROM catalog_import_identity_binding
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid AND binding_state='frozen'
			ORDER BY binding_id
			LIMIT 1
		`, integrationTenant, integrationStore, integrationOutlet, importRunID).
			Scan(&bindingID, &decisionID, &bindingHash, &bindingVersion)
	}); err != nil {
		t.Fatal(err)
	}
	allocationID := uuid.NewString()
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatal(err)
	}
	adminConfig.Database = pool.Config().ConnConfig.Database
	admin, err := pgx.ConnectConfig(ctx, adminConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	tx, err := admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck -- test cleanup after commit is harmless.
	if _, err = tx.Exec(ctx, `SET LOCAL session_replication_role='replica'`); err == nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO catalog_identity_allocation_registry
			  (tenant_id,store_id,outlet_id,allocation_id,entity_kind,import_run_id,
			   decision_id,binding_id,binding_hash,binding_version,lifecycle)
			VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,'category',$5::uuid,
			        $6::uuid,$7::uuid,$8,$9,'dormant')
		`, integrationTenant, integrationStore, integrationOutlet, allocationID,
			importRunID, decisionID, bindingID, bindingHash, bindingVersion)
	}
	if err == nil {
		_, err = tx.Exec(ctx, `SET LOCAL session_replication_role='origin'`)
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	return allocationID, bindingHash, bindingVersion
}

func TestCatalogIdentityBindingReopenRejectsPartialFrozenSetIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "identity-reopen-partial")
	seedApplyCatalogImportParse(t, ctx, pool)
	seed := seedApprovedImportForApply(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	approver := integrationScope(integrationApprover, "identity-partial-revoke")
	revoked, err := service.Revoke(ctx, approver, RevokeCommand{
		ImportRunID: seed.command.ImportRunID, ExpectedRunVersion: seed.command.ExpectedRunVersion,
		IdempotencyKey: "identity-partial-revoke", Reason: "test partial frozen set",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.Preview(ctx, seed.scope, PreviewQuery{ImportRunID: seed.command.ImportRunID, Limit: 10})
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("revoked preview=%#v err=%v", page, err)
	}
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatal(err)
	}
	adminConfig.Database = pool.Config().ConnConfig.Database
	admin, err := pgx.ConnectConfig(ctx, adminConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	tx, err := admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `ALTER TABLE catalog_identity_allocation_registry DISABLE TRIGGER catalog_identity_allocation_registry_write_guard`); err == nil {
		_, err = tx.Exec(ctx, `
			DELETE FROM catalog_identity_allocation_registry
			WHERE ctid IN (
			  SELECT ctid FROM catalog_identity_allocation_registry
			  WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			    AND import_run_id=$4::uuid AND lifecycle='frozen'
			  LIMIT 1
			)
		`, integrationTenant, integrationStore, integrationOutlet, seed.command.ImportRunID)
	}
	if err == nil {
		_, err = tx.Exec(ctx, `ALTER TABLE catalog_identity_allocation_registry ENABLE TRIGGER catalog_identity_allocation_registry_write_guard`)
	}
	if err == nil {
		err = tx.Commit(ctx)
	} else {
		_ = tx.Rollback(ctx)
	}
	if err != nil {
		t.Fatalf("stage disposable partial frozen set: %v", err)
	}
	observation := applyDecisionObservation()
	_, err = service.Decide(ctx, seed.scope, DecisionCommand{
		ImportRunID: seed.command.ImportRunID, StagedRowID: integrationRow,
		ExpectedRunVersion: revoked.Version, ExpectedRowVersion: page.Rows[0].DecisionVersion,
		Decision: DecisionAccept, Observation: &observation, ReopenRevokedApproval: true,
		IdempotencyKey: "identity-partial-reopen",
	})
	if err == nil {
		t.Fatal("partial frozen identity set unexpectedly reopened")
	}
	var state string
	var version int64
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT state, version FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, seed.command.ImportRunID).Scan(&state, &version)
	}); err != nil {
		t.Fatal(err)
	}
	if state != string(ImportRunApprovalRevoked) || version != int64(revoked.Version) {
		t.Fatalf("failed reopen changed run state/version=%s/%d", state, version)
	}
}

func runPostgresWorkflowIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "workflow")
	seedCatalogImportParse(t, ctx, pool)
	store := NewPostgresStore(pool)
	service := NewService(store, StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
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
	reusedCreate := createCommand
	reusedCreate.StockMutationMode = StockMutationModeApply
	_, err = service.Create(ctx, creator, reusedCreate)
	assertIdempotencyKeyReuse(t, "create", err)
	input := integrationPreviewInput()
	validateCommand := ValidateCommand{
		ImportRunID: importRunID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "validate-workflow-1", Input: input,
	}
	validated, err := service.Validate(ctx, creator, validateCommand)
	if err != nil {
		t.Fatal(err)
	}
	if validated.State != ImportRunPreviewReady || validated.Version != 3 {
		t.Fatalf("validated run=%#v", validated)
	}
	replayedValidation, err := service.Validate(ctx, creator, validateCommand)
	if err != nil || replayedValidation != validated {
		t.Fatalf("validate replay=%#v err=%v", replayedValidation, err)
	}
	reusedValidation := validateCommand
	reusedValidation.Input.Rows[0].Candidate.Fields[CandidateFieldProductName] = "Forged Tea"
	_, err = service.Validate(ctx, creator, reusedValidation)
	assertIdempotencyKeyReuse(t, "validate", err)
	page, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.PreviewHash != validated.PreviewHash {
		t.Fatalf("preview page=%#v", page)
	}
	decisionCommand := DecisionCommand{
		ImportRunID: importRunID, StagedRowID: integrationRow,
		ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
		Decision: DecisionEditAccept, ApprovedCandidate: &NormalizedCandidate{
			Fields: map[CandidateField]string{CandidateFieldProductName: "Masala Chai"},
		},
		IdempotencyKey: "decision-workflow-1",
	}
	decided, err := service.Decide(ctx, creator, decisionCommand)
	if err != nil {
		t.Fatal(err)
	}
	if decided.RunVersion != 4 || decided.RowVersion != 2 {
		t.Fatalf("decision result=%#v", decided)
	}
	replayedDecision, err := service.Decide(ctx, creator, decisionCommand)
	if err != nil || replayedDecision != decided {
		t.Fatalf("decision replay=%#v err=%v", replayedDecision, err)
	}
	reusedDecision := decisionCommand
	reusedDecision.ApprovedCandidate = &NormalizedCandidate{
		Fields: map[CandidateField]string{CandidateFieldProductName: "Forged Masala Chai"},
	}
	_, err = service.Decide(ctx, creator, reusedDecision)
	assertIdempotencyKeyReuse(t, "decision", err)
	decisionPage, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(decisionPage.Rows) != 1 || decisionPage.Rows[0].DecisionID == "" {
		t.Fatalf("decision page missing identity binding coordinate: %#v", decisionPage)
	}
	expectedPreviewInput := integrationPreviewInput()
	expectedPreviewInput.Rows[0].Decision = DecisionEditAccept
	expectedPreviewInput.Rows[0].DecisionVersion = decisionPage.Rows[0].DecisionVersion
	expectedPreviewInput.Rows[0].Candidate = NormalizedCandidate{
		Fields: map[CandidateField]string{CandidateFieldProductName: "Masala Chai"},
	}
	expectedPreview, err := BuildPreview(expectedPreviewInput)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := service.BindCatalogIdentity(ctx, creator, BindCatalogIdentityCommand{
		ImportRunID:        importRunID,
		DecisionID:         decisionPage.Rows[0].DecisionID,
		ExpectedRunVersion: decided.RunVersion,
		ExpectedRowVersion: decisionPage.Rows[0].DecisionVersion,
		IdempotencyKey:     "binding-workflow-1",
		Selections:         integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if binding.RunVersion != decided.RunVersion+1 || binding.IdentityBindingSetHash == "" {
		t.Fatalf("identity binding result=%#v", binding)
	}
	if binding.Binding.ApprovedRowHash != expectedPreview.Rows[0].ApprovedRowHash {
		t.Fatalf("identity binding approved row hash=%q want=%q", binding.Binding.ApprovedRowHash, expectedPreview.Rows[0].ApprovedRowHash)
	}
	decisionPage, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	approver := integrationScope(integrationApprover, "approve")
	approval := ApprovalCommand{
		ImportRunID: importRunID, ExpectedRunVersion: binding.RunVersion,
		ExpectedPreviewHash: decisionPage.PreviewHash,
		IdempotencyKey:      "approve-workflow-1",
		ApprovalEvidenceRef: "approval:v2025integration",
		Authorization: issueCatalogImportApprovalAuthorization(
			t,
			approver,
			importRunID,
			binding.RunVersion,
		),
	}
	sameActor := creator
	sameActorApproval := approval
	sameActorApproval.IdempotencyKey = "approve-same-actor"
	sameActorApproval.Authorization = issueCatalogImportApprovalAuthorization(
		t,
		sameActor,
		importRunID,
		binding.RunVersion,
	)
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
	if afterRollback.RunVersion != binding.RunVersion {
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
	_, err = service.Approve(ctx, approver, reused)
	assertIdempotencyKeyReuse(t, "approve", err)
	revokeCommand := RevokeCommand{
		ImportRunID: importRunID, ExpectedRunVersion: approved.RunVersion,
		IdempotencyKey: "revoke-workflow-1", Reason: "operator correction",
	}
	revoked, err := service.Revoke(ctx, approver, revokeCommand)
	if err != nil {
		t.Fatal(err)
	}
	if revoked.State != ImportRunApprovalRevoked {
		t.Fatalf("revoked run=%#v", revoked)
	}
	replayedRevoke, err := service.Revoke(ctx, approver, revokeCommand)
	if err != nil || replayedRevoke != revoked {
		t.Fatalf("revoke replay=%#v err=%v", replayedRevoke, err)
	}
	reusedRevoke := revokeCommand
	reusedRevoke.Reason = "changed revoke reason"
	_, err = service.Revoke(ctx, approver, reusedRevoke)
	assertIdempotencyKeyReuse(t, "revoke", err)
	supersedeCommand := SupersedeCommand{
		ImportRunID: importRunID, ExpectedRunVersion: revoked.Version,
		IdempotencyKey: "supersede-workflow-1", Reason: "replace revoked import",
	}
	superseded, err := service.Supersede(ctx, approver, supersedeCommand)
	if err != nil {
		t.Fatal(err)
	}
	if superseded.State != ImportRunSuperseded {
		t.Fatalf("superseded run=%#v", superseded)
	}
	replayedSupersede, err := service.Supersede(ctx, approver, supersedeCommand)
	if err != nil || replayedSupersede != superseded {
		t.Fatalf("supersede replay=%#v err=%v", replayedSupersede, err)
	}
	reusedSupersede := supersedeCommand
	reusedSupersede.Reason = "changed supersede reason"
	_, err = service.Supersede(ctx, approver, reusedSupersede)
	assertIdempotencyKeyReuse(t, "supersede", err)
	var safeOldState string
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationApprover,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT safe_old->>'state'
			FROM api_audit_log
			WHERE tenant_id=$1::uuid
			  AND action='catalog_import.superseded'
			  AND target_id=$2
			ORDER BY created_at DESC
			LIMIT 1
		`, integrationTenant, importRunID).Scan(&safeOldState)
	})
	if err != nil {
		t.Fatal(err)
	}
	if safeOldState != string(ImportRunApprovalRevoked) {
		t.Fatalf("supersede audit safe_old.state=%q, want %q", safeOldState, ImportRunApprovalRevoked)
	}
}

func TestRLSIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "rls")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{CreateEnabled: true}, allowingRouteAuthorizer{})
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
	service := NewService(NewPostgresStore(pool), StaticGuards{CreateEnabled: true}, allowingRouteAuthorizer{})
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

func TestConcurrentMutationMatrixIntegration(t *testing.T) {
	runConcurrentMutationMatrixIntegration(t)
}

func TestCatalogIdentityBindingConcurrentIntegration(t *testing.T) {
	runConcurrentMutationMatrixIntegration(t)
}

func runConcurrentMutationMatrixIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "concurrent-mutation-matrix")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true, ApproveEnabled: true,
	}, allowingRouteAuthorizer{})
	createScopes := []Scope{
		integrationScope(integrationCreator, "matrix-create-0"),
		integrationScope(integrationCreator, "matrix-create-1"),
	}
	createCommands := []CreateCommand{
		{
			ImportRunID: "25100000-0000-4000-8000-000000000015",
			ParseRunID:  integrationParse, ParseRunVersion: 4,
			StockMutationMode: StockMutationModeCatalogOnly,
			IdempotencyKey:    "matrix-create-0",
		},
		{
			ImportRunID: "25100000-0000-4000-8000-000000000016",
			ParseRunID:  integrationParse, ParseRunVersion: 4,
			StockMutationMode: StockMutationModeCatalogOnly,
			IdempotencyKey:    "matrix-create-1",
		},
	}
	created := assertConcurrentOneWinner(t, runConcurrentMutation(func(index int) (ImportRun, error) {
		return service.Create(ctx, createScopes[index], createCommands[index])
	}))
	winnerIndex := 0
	if created.ImportRunID == createCommands[1].ImportRunID {
		winnerIndex = 1
	} else if created.ImportRunID != createCommands[0].ImportRunID {
		t.Fatalf("concurrent create returned unknown run=%#v", created)
	}
	creator := createScopes[winnerIndex]
	createCommand := createCommands[winnerIndex]
	importRunID := createCommand.ImportRunID
	replayedCreate, err := service.Create(ctx, creator, createCommand)
	if err != nil || replayedCreate != created {
		t.Fatalf("concurrent matrix create replay=%#v err=%v", replayedCreate, err)
	}
	reusedCreate := createCommand
	reusedCreate.StockMutationMode = StockMutationModeApply
	_, err = service.Create(ctx, creator, reusedCreate)
	assertIdempotencyKeyReuse(t, "concurrent matrix create", err)
	loserIndex := 1 - winnerIndex
	assertCreateIdempotencyMatrixLedger(
		t,
		ctx,
		pool,
		creator,
		createCommand,
		created,
		createScopes[loserIndex],
		createCommands[loserIndex],
	)

	validated := assertConcurrentOneWinner(t, runConcurrentMutation(func(index int) (ImportRun, error) {
		return service.Validate(ctx, integrationScope(integrationCreator, "matrix-validate"), ValidateCommand{
			ImportRunID: importRunID, ExpectedRunVersion: created.Version,
			IdempotencyKey: fmt.Sprintf("matrix-validate-%d", index),
			Input:          integrationPreviewInput(),
		})
	}))
	if validated.Version != 3 || validated.State != ImportRunPreviewReady {
		t.Fatalf("concurrent validate winner=%#v", validated)
	}

	decided := assertConcurrentOneWinner(t, runConcurrentMutation(func(index int) (DecisionResult, error) {
		return service.Decide(ctx, integrationScope(integrationCreator, "matrix-decision"), DecisionCommand{
			ImportRunID: importRunID, StagedRowID: integrationRow,
			ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
			Decision:       DecisionAccept,
			IdempotencyKey: fmt.Sprintf("matrix-decision-%d", index),
		})
	}))
	if decided.RunVersion != 4 || decided.RowVersion != 2 {
		t.Fatalf("concurrent decision winner=%#v", decided)
	}

	decisionPage, err := service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(decisionPage.Rows) != 1 || decisionPage.Rows[0].DecisionID == "" {
		t.Fatalf("matrix decision page missing identity binding coordinate: %#v", decisionPage)
	}
	binding, err := service.BindCatalogIdentity(ctx, creator, BindCatalogIdentityCommand{
		ImportRunID:        importRunID,
		DecisionID:         decisionPage.Rows[0].DecisionID,
		ExpectedRunVersion: decided.RunVersion,
		ExpectedRowVersion: decisionPage.Rows[0].DecisionVersion,
		IdempotencyKey:     "binding-concurrent-matrix",
		Selections:         integrationIdentitySelections(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if binding.RunVersion != decided.RunVersion+1 || binding.IdentityBindingSetHash == "" {
		t.Fatalf("matrix identity binding result=%#v", binding)
	}
	expectedMatrixPreviewInput := integrationPreviewInput()
	expectedMatrixPreviewInput.Rows[0].Decision = DecisionAccept
	expectedMatrixPreviewInput.Rows[0].DecisionVersion = decisionPage.Rows[0].DecisionVersion
	expectedMatrixPreview, err := BuildPreview(expectedMatrixPreviewInput)
	if err != nil {
		t.Fatal(err)
	}
	if binding.Binding.ApprovedRowHash != expectedMatrixPreview.Rows[0].ApprovedRowHash {
		t.Fatalf("matrix identity binding approved row hash=%q want=%q", binding.Binding.ApprovedRowHash, expectedMatrixPreview.Rows[0].ApprovedRowHash)
	}
	decisionPage, err = service.Preview(ctx, creator, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	approverScopes := []Scope{
		integrationScope(integrationApprover, "matrix-approve-0"),
		integrationScope(integrationApprover, "matrix-approve-1"),
	}
	approvals := []authstepup.ProtectedResourceRouteAuthorization{
		issueCatalogImportApprovalAuthorization(t, approverScopes[0], importRunID, binding.RunVersion),
		issueCatalogImportApprovalAuthorization(t, approverScopes[1], importRunID, binding.RunVersion),
	}
	approved := assertConcurrentOneWinner(t, runConcurrentMutation(func(index int) (ApprovalResult, error) {
		return service.Approve(ctx, approverScopes[index], ApprovalCommand{
			ImportRunID: importRunID, ExpectedRunVersion: binding.RunVersion,
			ExpectedPreviewHash: decisionPage.PreviewHash,
			IdempotencyKey:      fmt.Sprintf("matrix-approve-%d", index),
			ApprovalEvidenceRef: "approval:concurrent-matrix",
			Authorization:       approvals[index],
		})
	}))
	if approved.RunVersion != 6 || approved.State != ImportRunApproved {
		t.Fatalf("concurrent approve winner=%#v", approved)
	}

	revoked := assertConcurrentOneWinner(t, runConcurrentMutation(func(index int) (ImportRun, error) {
		return service.Revoke(
			ctx,
			integrationScope(integrationApprover, "matrix-revoke"),
			RevokeCommand{
				ImportRunID: importRunID, ExpectedRunVersion: approved.RunVersion,
				IdempotencyKey: fmt.Sprintf("matrix-revoke-%d", index),
				Reason:         "concurrent revoke",
			},
		)
	}))
	if revoked.Version != 7 || revoked.State != ImportRunApprovalRevoked {
		t.Fatalf("concurrent revoke winner=%#v", revoked)
	}

	superseded := assertConcurrentOneWinner(t, runConcurrentMutation(func(index int) (ImportRun, error) {
		return service.Supersede(
			ctx,
			integrationScope(integrationApprover, "matrix-supersede"),
			SupersedeCommand{
				ImportRunID: importRunID, ExpectedRunVersion: revoked.Version,
				IdempotencyKey: fmt.Sprintf("matrix-supersede-%d", index),
				Reason:         "concurrent supersede",
			},
		)
	}))
	if superseded.Version != 8 || superseded.State != ImportRunSuperseded {
		t.Fatalf("concurrent supersede winner=%#v", superseded)
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationApprover,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var runCount, runVersion, decisionCount, ledgerCount, mutationAuditCount int
		var runState string
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND parse_run_id=$4::uuid AND parse_run_version=4
		`, integrationTenant, integrationStore, integrationOutlet, integrationParse).Scan(&runCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT state, version
			FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, importRunID).Scan(
			&runState,
			&runVersion,
		); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_import_row_decision
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, importRunID).Scan(&decisionCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM catalog_apply_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, integrationTenant, integrationStore, integrationOutlet, importRunID).Scan(&ledgerCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE tenant_id=$1::uuid
			  AND target_id=$2
			  AND action IN (
			    'catalog_import.created',
			    'catalog_import.validated',
			    'catalog_import.decision_recorded',
			    'catalog_import.approved',
			    'catalog_import.approval_revoked',
			    'catalog_import.superseded'
			  )
		`, integrationTenant, importRunID).Scan(&mutationAuditCount); err != nil {
			return err
		}
		if runCount != 1 || runState != string(ImportRunSuperseded) || runVersion != 8 ||
			decisionCount != 1 || ledgerCount != 1 || mutationAuditCount != 6 {
			return fmt.Errorf(
				"concurrent matrix durable effects runs=%d state=%s version=%d decisions=%d ledgers=%d audits=%d",
				runCount,
				runState,
				runVersion,
				decisionCount,
				ledgerCount,
				mutationAuditCount,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

type concurrentMutationResult[T any] struct {
	value T
	err   error
}

func runConcurrentMutation[T any](mutation func(int) (T, error)) []concurrentMutationResult[T] {
	start := make(chan struct{})
	results := make(chan concurrentMutationResult[T], 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for index := range 2 {
		go func(index int) {
			ready.Done()
			<-start
			value, err := mutation(index)
			results <- concurrentMutationResult[T]{value: value, err: err}
		}(index)
	}
	ready.Wait()
	close(start)
	return []concurrentMutationResult[T]{<-results, <-results}
}

func assertConcurrentOneWinner[T any](
	t *testing.T,
	results []concurrentMutationResult[T],
) T {
	t.Helper()
	var winner T
	var successes, conflicts int
	for _, result := range results {
		if result.err == nil {
			successes++
			winner = result.value
			continue
		}
		var problem Problem
		if errors.As(result.err, &problem) && problem.Code() == ProblemPreviewStale {
			conflicts++
			continue
		}
		t.Fatalf("unexpected concurrent mutation error: %v", result.err)
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf(
			"concurrent mutation successes=%d conflicts=%d errors=[%v, %v]",
			successes,
			conflicts,
			results[0].err,
			results[1].err,
		)
	}
	return winner
}

func assertIdempotencyKeyReuse(t *testing.T, operation string, err error) {
	t.Helper()
	if !errors.Is(err, idempotency.ErrWrongRequestHash) {
		t.Fatalf("%s idempotency key reuse error=%v, want wrong request hash", operation, err)
	}
}

func assertCreateIdempotencyMatrixLedger(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	winnerScope Scope,
	winnerCommand CreateCommand,
	created ImportRun,
	loserScope Scope,
	loserCommand CreateCommand,
) {
	t.Helper()
	requestHash := func(scope Scope, command CreateCommand) (string, error) {
		fields := [][]byte{
			[]byte(command.ImportRunID),
			[]byte(command.ParseRunID),
			uint64Bytes(command.ParseRunVersion),
			[]byte(command.StockMutationMode),
		}
		fields = append(fields, canonicalMappingFields(command.MappingProfile)...)
		return workflowRequestHash("zapna.catalog-import.create-request.v1", scope, fields...)
	}
	winnerRequestHash, err := requestHash(winnerScope, winnerCommand)
	if err != nil {
		t.Fatal(err)
	}
	loserRequestHash, err := requestHash(loserScope, loserCommand)
	if err != nil {
		t.Fatal(err)
	}
	expectedResponse, err := json.Marshal(created)
	if err != nil {
		t.Fatal(err)
	}
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: winnerScope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		record, err := queries.LookupIdempotencyReplay(ctx, coredb.LookupIdempotencyReplayParams{
			TenantID: integrationTenant, Scope: createIdempotencyScope,
			Key: winnerCommand.IdempotencyKey, RequestHash: winnerRequestHash,
		})
		if err != nil {
			return fmt.Errorf("load winning create idempotency record: %w", err)
		}
		if record.TenantID != integrationTenant ||
			record.Scope != createIdempotencyScope ||
			record.Key != winnerCommand.IdempotencyKey ||
			record.RequestHash != winnerRequestHash ||
			record.State != idempotency.StateCompleted ||
			!record.ResponseStatus.Valid ||
			record.ResponseStatus.Int32 != 201 ||
			!record.ResponseBody.Valid ||
			record.ResponseBody.String != string(expectedResponse) ||
			record.ResourceType.Valid ||
			record.ResourceID.Valid ||
			record.ActorType != "tenant_member" ||
			record.ActorID != winnerScope.ActorID {
			return errors.New("winning create idempotency record does not match the sealed response contract")
		}
		_, err = queries.LookupIdempotencyReplay(ctx, coredb.LookupIdempotencyReplayParams{
			TenantID: integrationTenant, Scope: createIdempotencyScope,
			Key: loserCommand.IdempotencyKey, RequestHash: loserRequestHash,
		})
		if !errors.Is(err, pgx.ErrNoRows) {
			if err == nil {
				return errors.New("losing create request left an exact durable idempotency record")
			}
			return fmt.Errorf("check losing create exact idempotency record: %w", err)
		}
		_, err = queries.LookupIdempotencyMismatch(ctx, coredb.LookupIdempotencyMismatchParams{
			TenantID: integrationTenant, Scope: createIdempotencyScope,
			Key: loserCommand.IdempotencyKey, RequestHash: loserRequestHash,
		})
		if !errors.Is(err, pgx.ErrNoRows) {
			if err == nil {
				return errors.New("losing create request left a mismatched durable idempotency record")
			}
			return fmt.Errorf("check losing create mismatched idempotency record: %w", err)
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
	seedCatalogImportParseWithRows(t, ctx, pool, nil)
}

func seedTrustedProfileValidationTransport(t *testing.T, ctx context.Context, pool *pgxpool.Pool, profileID string) {
	t.Helper()
	seedCatalogImportParseWithPrimaryRow(t, ctx, pool, nil,
		[]byte(`["display_name","selling_price_paise","stock_quantity"]`),
		[]byte(`{"display_name":"Trusted Chai","selling_price_paise":"12.50","stock_quantity":"10"}`),
		[]byte(`{"product_name":"Trusted Chai"}`),
	)
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO auth_actor_capability (actor_id,tenant_id,capability,source,status,granted_at)
			VALUES ($1::uuid,$2::uuid,'catalog.import.validate','tenant_membership','active',statement_timestamp())
		`, integrationCreator, integrationTenant); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO mapping_run (
			  tenant_id,store_id,outlet_id,mapping_run_id,parse_run_id,import_kind,
			  sample_hash,input_snapshot_hash,deterministic_rules_version,provider_key,
			  response_schema_version,provider_outcome,state,state_version,created_by_actor_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,'stock_sheet',
			  'sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc',
			  'sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd',
			  'v2-035-deterministic-v1','none','v2-035-mapping-output-v1','not_requested','created',1,$6::text
			)
		`, integrationTenant, integrationStore, integrationOutlet,
			"25100000-0000-4000-8000-000000000050", integrationParse, integrationCreator); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO mapping_profile (
			  tenant_id,store_id,outlet_id,mapping_profile_id,parse_run_id,import_kind,
			  profile_version,field_map_json,created_from_run_id,approved_by_actor_id,state,state_version
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,'stock_sheet',1,
			  '{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:3"}'::jsonb,
			  $6::uuid,$7::text,'active',2
			)
		`, integrationTenant, integrationStore, integrationOutlet, profileID, integrationParse,
			"25100000-0000-4000-8000-000000000050", integrationCreator)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

type trustedValidationProfileSeed struct {
	ProfileID      string
	MappingRunID   string
	ProfileVersion int64
	ImportKind     string
	State          string
	FieldMapJSON   string
}

func seedTrustedValidationProfile(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	seed trustedValidationProfileSeed,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if seed.MappingRunID != "25100000-0000-4000-8000-000000000050" {
			if _, err := tx.Exec(ctx, `
				INSERT INTO mapping_run (
				  tenant_id,store_id,outlet_id,mapping_run_id,parse_run_id,import_kind,
				  sample_hash,input_snapshot_hash,deterministic_rules_version,provider_key,
				  response_schema_version,provider_outcome,state,state_version,created_by_actor_id
				) VALUES (
				  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::text,
				  'sha256:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee',
				  'sha256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff',
				  'v2-035-deterministic-v1','none','v2-035-mapping-output-v1','not_requested','created',1,$7::text
				)
			`, integrationTenant, integrationStore, integrationOutlet, seed.MappingRunID,
				integrationParse, seed.ImportKind, integrationCreator); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO mapping_profile (
			  tenant_id,store_id,outlet_id,mapping_profile_id,parse_run_id,import_kind,
			  profile_version,field_map_json,created_from_run_id,approved_by_actor_id,state,state_version
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::text,$7::bigint,
			  $8::jsonb,$9::uuid,$10::text,$11::text,2
			)
		`, integrationTenant, integrationStore, integrationOutlet, seed.ProfileID, integrationParse,
			seed.ImportKind, seed.ProfileVersion, seed.FieldMapJSON, seed.MappingRunID,
			integrationCreator, seed.State)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func revokeTrustedValidationProfile(t *testing.T, ctx context.Context, pool *pgxpool.Pool, profileID string) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: integrationTenant, RequestID: uuid.NewString(), ActorID: integrationCreator,
	}, func(ctx context.Context, tx coredb.Tx) error {
		result, err := tx.Exec(ctx, `
			UPDATE mapping_profile
			SET state='revoked', state_version=state_version+1, updated_at=statement_timestamp()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND mapping_profile_id=$4::uuid AND profile_version=1 AND state='active'
		`, integrationTenant, integrationStore, integrationOutlet, profileID)
		if err != nil {
			return err
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("revoke trusted validation profile affected=%d", result.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedCatalogImportParseWithRows(t *testing.T, ctx context.Context, pool *pgxpool.Pool, extraRows []PreviewRow) {
	seedCatalogImportParseWithPrimaryRow(t, ctx, pool, extraRows,
		[]byte(`["product_name"]`),
		[]byte(`{"product_name":"Chai"}`),
		[]byte(`{"product_name":"Chai"}`),
	)
}

func seedCatalogImportParseWithPrimaryRow(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	extraRows []PreviewRow,
	primarySourceColumns []byte,
	primaryRawValues []byte,
	primaryNormalizedValues []byte,
) {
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
		for index := 1; index <= int(stagedEvidencePageSize); index++ {
			blankID, err := postgresUUID(fmt.Sprintf(
				"25100000-0000-4000-8001-%012d",
				index,
			))
			if err != nil {
				return err
			}
			if _, err := queries.InsertImportStagedRow(ctx, tx, coredb.InsertImportStagedRowParams{
				TenantID: tenantID, StoreID: storeID, OutletID: outletID,
				ParseRunID: parseRunID, StagedRowID: blankID,
				SourceSheetName: "Sheet0", SourceRowNumber: int32(index),
				SourceColumnsJson:    []byte(`[]`),
				RawValuesJson:        []byte(`{}`),
				NormalizedValuesJson: []byte(`{}`),
				ParserErrorsJson:     []byte(`[]`),
				RowHash:              "sha256:" + fmt.Sprintf("%064x", index),
				RowState:             "ignored_blank",
			}); err != nil {
				return err
			}
		}
		if _, err := queries.InsertImportStagedRow(ctx, tx, coredb.InsertImportStagedRowParams{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID,
			ParseRunID: parseRunID, StagedRowID: stagedRowID,
			SourceSheetName: "Sheet1", SourceRowNumber: 2,
			SourceColumnsJson:    primarySourceColumns,
			RawValuesJson:        primaryRawValues,
			NormalizedValuesJson: primaryNormalizedValues,
			ParserErrorsJson:     []byte(`[]`),
			RowHash:              "sha256:" + strings.Repeat("b", 64), RowState: "staged",
		}); err != nil {
			return err
		}
		for _, row := range extraRows {
			stagedRowID, err := postgresUUID(row.Coordinate.StagedRowID)
			if err != nil {
				return err
			}
			values, err := json.Marshal(row.Candidate.Fields)
			if err != nil {
				return err
			}
			if _, err := queries.InsertImportStagedRow(ctx, tx, coredb.InsertImportStagedRowParams{
				TenantID: tenantID, StoreID: storeID, OutletID: outletID,
				ParseRunID: parseRunID, StagedRowID: stagedRowID,
				SourceSheetName:   row.Coordinate.SourceSheetName,
				SourceRowNumber:   int32(row.Coordinate.SourceRowNumber),
				SourceColumnsJson: []byte(`["product_name"]`),
				RawValuesJson:     values, NormalizedValuesJson: values,
				ParserErrorsJson: []byte(`[]`), RowHash: row.Coordinate.RowSHA256,
				RowState: "staged",
			}); err != nil {
				return err
			}
		}
		_, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, coredb.FinalizeImportParseRunCountsV2Params{
			TenantID: tenantID, StoreID: storeID, OutletID: outletID,
			ParseRunID: parseRunID, ExpectedVersion: 3,
			RowCountTotal: stagedEvidencePageSize + 1 + int32(len(extraRows)),
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func integrationScope(actorID, _ string) Scope {
	return Scope{
		TenantID: integrationTenant, StoreID: integrationStore, OutletID: integrationOutlet,
		RequestID: uuid.NewString(), ActorID: actorID,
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
			Decision: DecisionHold, DecisionVersion: 1,
		}},
	}
}

func integrationIdentitySelections() corecatalog.CatalogRowIdentityRequest {
	return corecatalog.CatalogRowIdentityRequest{
		BindingRowID: integrationRow,
		Category: corecatalog.CatalogEntityIdentityRequest{
			Disposition:  corecatalog.CatalogIdentityCreateNew,
			RenameIntent: corecatalog.CatalogRenameNotApplicable,
		},
		Product: corecatalog.CatalogEntityIdentityRequest{
			Disposition:  corecatalog.CatalogIdentityCreateNew,
			RenameIntent: corecatalog.CatalogRenameNotApplicable,
		},
		Listing: corecatalog.CatalogEntityIdentityRequest{
			Disposition:  corecatalog.CatalogIdentityCreateNew,
			RenameIntent: corecatalog.CatalogRenameNotApplicable,
		},
		Stock: corecatalog.CatalogEntityIdentityRequest{
			Disposition:  corecatalog.CatalogIdentityCreateNew,
			RenameIntent: corecatalog.CatalogRenameNotApplicable,
		},
	}
}
