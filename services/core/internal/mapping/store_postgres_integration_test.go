package mapping

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2035MappingPostgresRunIdempotencyAuditAndWorkerRecovery(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2035-mapping-store",
	)
	if err != nil {
		t.Fatalf("allocate V2-035 mapping database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-035 mapping database: %v", err)
		}
	})

	tracked := &mappingTrackedBeginner{pool: pool}
	enqueuer := &mappingRecordingEnqueuer{}
	store := NewPostgresMappingStore(tracked, enqueuer)

	t.Run("create replay conflict and audit", func(t *testing.T) {
		fixture := seedV2035MappingFixture(t, ctx, pool)
		service := NewRunService(RunServiceConfig{
			Persistence: store,
			NewID:       uuid.NewString,
			Now:         fixedMappingNow,
		})
		command := fixture.createCommand("mapping-postgres-create", RunModeDeterministicOnly)
		first, err := service.Create(ctx, command)
		if err != nil {
			t.Fatalf("create deterministic mapping run: %v", err)
		}
		replayCommand := command
		replayCommand.Context.RequestID = uuid.NewString()
		replayed, err := service.Create(ctx, replayCommand)
		if err != nil {
			t.Fatalf("replay deterministic mapping run: %v", err)
		}
		if !replayed.Replayed || replayed.Run.MappingRunID != first.Run.MappingRunID {
			t.Fatalf("mapping replay = %#v, want original run", replayed)
		}
		conflict := replayCommand
		conflict.Mode = RunModeProviderIfAvailable
		if _, err := service.Create(ctx, conflict); !errors.Is(err, ErrMappingIdempotencyConflict) {
			t.Fatalf("conflicting mapping replay error = %v", err)
		}
		assertV2035CreatedRun(t, ctx, pool, fixture, first.Run, command.IdempotencyKey, false)
		assertV2035RunIsolation(t, ctx, pool, fixture, first.Run.MappingRunID)
	})

	t.Run("backend actor reference persists as provenance", func(t *testing.T) {
		fixture := seedV2035MappingFixture(t, ctx, pool)
		service := NewRunService(RunServiceConfig{
			Persistence: store,
			NewID:       uuid.NewString,
			Now:         fixedMappingNow,
		})
		command := fixture.createCommand(
			"mapping-postgres-backend-actor",
			RunModeDeterministicOnly,
		)
		command.Context.ActorID = MappingWorkerActor
		created, err := service.Create(ctx, command)
		if err != nil {
			t.Fatalf("create mapping run with backend actor reference: %v", err)
		}
		if created.Run.CreatedByActorID != MappingWorkerActor {
			t.Fatalf(
				"created run actor = %q, want %q",
				created.Run.CreatedByActorID,
				MappingWorkerActor,
			)
		}

		err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
			TenantID:  fixture.scope.TenantID,
			ActorID:   fixture.actorID,
			RequestID: uuid.NewString(),
		}, func(ctx context.Context, tx coredb.Tx) error {
			var storedActor, idempotencyActorType string
			var serviceAudits int
			if err := tx.QueryRow(ctx, `
				SELECT created_by_actor_id
				FROM public.mapping_run
				WHERE tenant_id=$1::uuid
				  AND store_id=$2::uuid
				  AND outlet_id=$3::uuid
				  AND mapping_run_id=$4::uuid
			`,
				fixture.scope.TenantID,
				fixture.scope.StoreID,
				fixture.scope.OutletID,
				created.Run.MappingRunID,
			).Scan(&storedActor); err != nil {
				return err
			}
			if storedActor != MappingWorkerActor {
				return fmt.Errorf(
					"stored created actor = %q, want %q",
					storedActor,
					MappingWorkerActor,
				)
			}
			if err := tx.QueryRow(ctx, `
				SELECT actor_type
				FROM public.idempotency_record
				WHERE tenant_id=$1::uuid
				  AND scope=$2
				  AND key=$3
			`,
				fixture.scope.TenantID,
				MappingCreateIdempotencyScope,
				command.IdempotencyKey,
			).Scan(&idempotencyActorType); err != nil {
				return err
			}
			if idempotencyActorType != "service" {
				return fmt.Errorf(
					"backend idempotency actor type = %q, want service",
					idempotencyActorType,
				)
			}
			if err := tx.QueryRow(ctx, `
				SELECT count(*)
				FROM public.api_audit_log
				WHERE actor_id=$1
				  AND actor_type='service'
				  AND action IN (
				    'mapping.run.created',
				    'mapping.run.create.sample'
				  )
			`, MappingWorkerActor).Scan(&serviceAudits); err != nil {
				return err
			}
			if serviceAudits != 2 {
				return fmt.Errorf(
					"backend service audit count = %d, want 2",
					serviceAudits,
				)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("inspect backend actor provenance: %v", err)
		}
	})

	t.Run("provider outside transaction and duplicate delivery", func(t *testing.T) {
		fixture := seedV2035MappingFixture(t, ctx, pool)
		service := NewRunService(RunServiceConfig{
			Persistence: store,
			ProviderKey: ProviderFake,
			ModelID:     "fake-v1",
			NewID:       uuid.NewString,
			Now:         fixedMappingNow,
		})
		command := fixture.createCommand("mapping-postgres-provider", RunModeProviderIfAvailable)
		created, err := service.Create(ctx, command)
		if err != nil {
			t.Fatalf("create provider mapping run: %v", err)
		}
		jobs := enqueuer.snapshot()
		if len(jobs) == 0 || jobs[len(jobs)-1].MappingRunID != created.Run.MappingRunID {
			t.Fatalf("provider jobs = %#v", jobs)
		}
		job := jobs[len(jobs)-1]
		provider := &recordingProvider{
			key:     ProviderFake,
			counter: &providerCallCounter{},
			suggest: func(input ProviderInput) ([]Suggestion, error) {
				if active := tracked.activeTransactions(); active != 0 {
					return nil, fmt.Errorf("provider called with %d active persistence transactions", active)
				}
				return DecodeStructuredOutput([]byte(validStructuredOutput()), input)
			},
		}
		worker := NewMappingWorker(MappingWorkerConfig{
			Persistence: store,
			Provider:    provider,
			Now:         fixedMappingNow,
			Lease:       time.Minute,
		})
		if err := worker.Execute(ctx, job); err != nil {
			t.Fatalf("execute provider worker: %v", err)
		}
		if err := worker.Execute(ctx, job); err != nil {
			t.Fatalf("execute duplicate provider worker: %v", err)
		}
		if provider.calls() != 1 {
			t.Fatalf("provider calls=%d, want 1", provider.calls())
		}
		assertV2035ProviderCompleted(t, ctx, pool, fixture, created.Run.MappingRunID, job.IdempotencyRef, 1)
		assertV2035AuditTrail(t, ctx, pool, fixture, created.Run.MappingRunID)
	})

	t.Run("provider cancellation durably records timeout", func(t *testing.T) {
		fixture := seedV2035MappingFixture(t, ctx, pool)
		service := NewRunService(RunServiceConfig{
			Persistence: store,
			ProviderKey: ProviderFake,
			ModelID:     "fake-v1",
			NewID:       uuid.NewString,
			Now:         fixedMappingNow,
		})
		created, err := service.Create(
			ctx,
			fixture.createCommand(
				"mapping-postgres-provider-cancelled",
				RunModeProviderIfAvailable,
			),
		)
		if err != nil {
			t.Fatalf("create cancellable provider mapping run: %v", err)
		}
		jobs := enqueuer.snapshot()
		job := jobs[len(jobs)-1]
		workerCtx, cancel := context.WithCancel(ctx)
		worker := NewMappingWorker(MappingWorkerConfig{
			Persistence: store,
			Provider: cancelingFakeProvider{
				cancel: cancel,
				FakeProvider: FakeProvider{
					Mode: FakeProviderTimeout,
				},
			},
			Now:   fixedMappingNow,
			Lease: time.Minute,
		})
		execution, err := worker.ExecuteResult(workerCtx, job)
		if err != nil {
			t.Fatalf("execute cancelled provider worker: %v", err)
		}
		if execution.ProviderOutcome != ProviderOutcomeTimedOut {
			t.Fatalf("cancelled provider execution = %#v", execution)
		}
		var outcome, state, attempt, idempotencyState string
		err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
			TenantID:  fixture.scope.TenantID,
			ActorID:   fixture.actorID,
			RequestID: uuid.NewString(),
		}, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT run.provider_outcome, run.state,
				  COALESCE(run.provider_attempt_id::text, ''),
				  record.state
				FROM public.mapping_run AS run
				JOIN public.idempotency_record AS record
				  ON record.tenant_id=run.tenant_id
				 AND record.scope=$5
				 AND record.key=$6
				WHERE run.tenant_id=$1::uuid
				  AND run.store_id=$2::uuid
				  AND run.outlet_id=$3::uuid
				  AND run.mapping_run_id=$4::uuid
			`,
				fixture.scope.TenantID,
				fixture.scope.StoreID,
				fixture.scope.OutletID,
				created.Run.MappingRunID,
				MappingProviderIdempotencyScope,
				job.IdempotencyRef,
			).Scan(&outcome, &state, &attempt, &idempotencyState)
		})
		if err != nil {
			t.Fatalf("inspect cancelled provider durability: %v", err)
		}
		if outcome != string(ProviderOutcomeTimedOut) ||
			state != string(RunStateReviewReady) ||
			attempt != "" ||
			idempotencyState != idempotency.StateCompleted {
			t.Fatalf(
				"cancelled provider outcome/state/attempt/idempotency=%s/%s/%q/%s",
				outcome,
				state,
				attempt,
				idempotencyState,
			)
		}
	})

	t.Run("expired lease restarts V2-004 attempt", func(t *testing.T) {
		fixture := seedV2035MappingFixture(t, ctx, pool)
		now := fixedMappingNow()
		service := NewRunService(RunServiceConfig{
			Persistence: store,
			ProviderKey: ProviderFake,
			ModelID:     "fake-v1",
			NewID:       uuid.NewString,
			Now:         func() time.Time { return now },
		})
		command := fixture.createCommand("mapping-postgres-recovery", RunModeProviderIfAvailable)
		created, err := service.Create(ctx, command)
		if err != nil {
			t.Fatalf("create recoverable mapping run: %v", err)
		}
		jobs := enqueuer.snapshot()
		job := jobs[len(jobs)-1]
		claim, err := store.ClaimProvider(ctx, ProviderClaimRequest{
			MappingRunID:        job.MappingRunID,
			RequestRef:          job.RequestRef,
			IdempotencyRef:      job.IdempotencyRef,
			ExpectedProviderKey: ProviderFake,
			Now:                 now,
			Lease:               time.Minute,
		})
		if err != nil {
			t.Fatalf("claim mapping provider before crash: %v", err)
		}
		firstAttempt := claim.IdempotencyAttemptID
		provider := &recordingProvider{
			key:     ProviderFake,
			counter: &providerCallCounter{},
			suggest: func(input ProviderInput) ([]Suggestion, error) {
				if tracked.activeTransactions() != 0 {
					return nil, errors.New("provider called inside persistence transaction")
				}
				return DecodeStructuredOutput([]byte(validStructuredOutput()), input)
			},
		}
		worker := NewMappingWorker(MappingWorkerConfig{
			Persistence: store,
			Provider:    provider,
			Now:         func() time.Time { return now.Add(2 * time.Minute) },
			Lease:       time.Minute,
		})
		if err := worker.Execute(ctx, job); err != nil {
			t.Fatalf("recover expired provider lease: %v", err)
		}
		var state, currentAttempt string
		err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
			TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
		}, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT state, request_id::text
				FROM public.idempotency_record
				WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3
			`, fixture.scope.TenantID, MappingProviderIdempotencyScope, job.IdempotencyRef).Scan(&state, &currentAttempt)
		})
		if err != nil {
			t.Fatalf("inspect recovered provider idempotency: %v", err)
		}
		if state != idempotency.StateCompleted || currentAttempt == firstAttempt || provider.calls() != 1 {
			t.Fatalf(
				"recovered state/attempt/provider=%s/%t/%d",
				state,
				currentAttempt != firstAttempt,
				provider.calls(),
			)
		}
		assertV2035ProviderCompleted(t, ctx, pool, fixture, created.Run.MappingRunID, job.IdempotencyRef, 1)
	})
}

type cancelingFakeProvider struct {
	cancel context.CancelFunc
	FakeProvider
}

func (provider cancelingFakeProvider) Suggest(
	ctx context.Context,
	input ProviderInput,
) ([]Suggestion, error) {
	provider.cancel()
	return provider.FakeProvider.Suggest(ctx, input)
}

type v2035MappingFixture struct {
	scope       Scope
	actorID     string
	parseRunID  string
	stagedRowID string
}

func (fixture v2035MappingFixture) createCommand(key string, mode RunMode) CreateRunCommand {
	return CreateRunCommand{
		Context: RequestContext{
			Scope: fixture.scope, ActorID: fixture.actorID, RequestID: uuid.NewString(),
		},
		ParseRunID: fixture.parseRunID, IdempotencyKey: key, Mode: mode,
	}
}

func seedV2035MappingFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool) v2035MappingFixture {
	t.Helper()
	fixture := v2035MappingFixture{
		scope: Scope{
			TenantID: uuid.NewString(),
			StoreID:  uuid.NewString(),
			OutletID: uuid.NewString(),
		},
		actorID: uuid.NewString(), parseRunID: uuid.NewString(),
		stagedRowID: uuid.NewString(),
	}
	uploadID := uuid.NewString()
	checksum := sha256.Sum256([]byte("v2-035-mapping-upload:" + uploadID))
	uploadSHA256 := fmt.Sprintf("%x", checksum[:])
	rowDigest := sha256.Sum256([]byte("v2-035-mapping-row:" + fixture.stagedRowID))
	rowHash := "sha256:" + fmt.Sprintf("%x", rowDigest[:])
	actorDigest := sha256.Sum256([]byte("v2-035-mapping-actor:" + fixture.actorID))
	if _, err := pool.Exec(ctx, `
		INSERT INTO public.auth_actor_identity (
		  actor_id,kratos_identity_id_hash,actor_type,status,created_at,updated_at
		) VALUES ($1::uuid,$2::bytea,'tenant_member','active',now(),now())
	`, fixture.actorID, actorDigest[:]); err != nil {
		t.Fatalf("seed V2-035 mapping actor: %v", err)
	}

	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id,store_id,name,status)
			VALUES ($1::uuid,$2::uuid,'mapping integration store','active')
		`, fixture.scope.TenantID, fixture.scope.StoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id,store_id,outlet_id,name,status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'mapping integration outlet','active')
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE public.upload_guard_policy
			SET enabled = guard_key='uploads.stock_sheet.enabled',
			    updated_by_actor_id=$4::uuid, updated_at=now()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, fixture.actorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE public.import_parser_guard_policy
			SET enabled = guard_key='import.parser.enabled',
			    updated_by_actor_id=$4, version=version+1, updated_at=now()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, fixture.actorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.mapping_guard_policy (
			  tenant_id,store_id,outlet_id,guard_key,enabled,updated_by_actor_id
			)
			SELECT
			  $1::uuid,$2::uuid,$3::uuid,configured.guard_key,configured.enabled,$4
			FROM (VALUES
			  ('mapping.suggestions.enabled',true),
			  ('mapping.gemini.enabled',true),
			  ('mapping.profile.activation.enabled',false),
			  ('mapping.emergency_stop',false)
			) AS configured(guard_key,enabled)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, fixture.actorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.upload_object (
			  tenant_id,store_id,outlet_id,upload_id,kind,state,
			  original_filename,declared_content_type,detected_content_type,
			  final_size_bytes,content_sha256,storage_reference_envelope,
			  scan_state,processing_state,uploaded_by_actor_id,finalized_at,ready_at
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'stock_sheet','ready',
			  'mapping.csv','text/csv','text/csv',128,decode($5,'hex'),$6::bytea,
			  'clean','complete',$7::uuid,now(),now()
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
			uploadID, uploadSHA256, []byte("sealed:v2-035-test-only"), fixture.actorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.stock_import_parse_run (
			  tenant_id,store_id,outlet_id,parse_run_id,upload_id,upload_sha256,
			  parser_version,state,source_format,started_by_actor_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,
			  'v2-035-integration.1','created','csv',$7
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
			fixture.parseRunID, uploadID, "sha256:"+uploadSHA256, fixture.actorID); err != nil {
			return err
		}
		var version int64
		if err := tx.QueryRow(ctx, `
			SELECT version FROM public.transition_import_parse_run_v2(
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'created','upload_verified',1
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
			fixture.parseRunID).Scan(&version); err != nil {
			return err
		}
		if version != 2 {
			return fmt.Errorf("upload verification version=%d, want 2", version)
		}
		if err := tx.QueryRow(ctx, `
			SELECT version FROM public.transition_import_parse_run_v2(
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'upload_verified','parsing',2
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
			fixture.parseRunID).Scan(&version); err != nil {
			return err
		}
		if version != 3 {
			return fmt.Errorf("parsing version=%d, want 3", version)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.stock_import_staged_row (
			  tenant_id,store_id,outlet_id,parse_run_id,staged_row_id,
			  source_sheet_name,source_row_number,source_columns_json,
			  raw_values_json,normalized_values_json,parser_errors_json,
			  row_hash,row_state
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'csv',2,'["Item Name","Selling Price","Closing Stock"]'::jsonb,
			  '{"Item Name":"Rice","Selling Price":"100.00","Closing Stock":"5"}'::jsonb,
			  '{"display_name":"Rice","selling_price_paise":"10000","stock_quantity":"5"}'::jsonb,
			  '[]'::jsonb,$6,'staged'
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
			fixture.parseRunID, fixture.stagedRowID, rowHash); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT version FROM public.finalize_import_parse_run_v2(
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,3,1
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
			fixture.parseRunID).Scan(&version); err != nil {
			return err
		}
		if version != 4 {
			return fmt.Errorf("staged version=%d, want 4", version)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed V2-035 mapping fixture: %v", err)
	}
	return fixture
}

func assertV2035CreatedRun(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2035MappingFixture,
	run MappingRun,
	idempotencyKey string,
	provider bool,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		var runs, suggestions, createAudits, sampleAudits int
		var state, resourceType, resourceID string
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_run WHERE mapping_run_id=$1::uuid
		`, run.MappingRunID).Scan(&runs); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_suggestion
			WHERE mapping_run_id=$1::uuid AND provider_key='none'
		`, run.MappingRunID).Scan(&suggestions); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.api_audit_log
			WHERE action='mapping.run.created' AND target_id=$1
		`, run.MappingRunID).Scan(&createAudits); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.api_audit_log
			WHERE action='mapping.run.create.sample' AND target_id=$1
		`, fixture.parseRunID).Scan(&sampleAudits); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT state,resource_type,resource_id
			FROM public.idempotency_record
			WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3
		`, fixture.scope.TenantID, MappingCreateIdempotencyScope, idempotencyKey).Scan(
			&state,
			&resourceType,
			&resourceID,
		); err != nil {
			return err
		}
		if runs != 1 || suggestions == 0 || createAudits != 1 || sampleAudits != 1 ||
			state != idempotency.StateCompleted || resourceType != mappingRunResourceType ||
			resourceID != run.MappingRunID {
			return fmt.Errorf(
				"run/suggestions/audits/sample/idempotency/resource=%d/%d/%d/%d/%s/%s/%s",
				runs, suggestions, createAudits, sampleAudits, state, resourceType, resourceID,
			)
		}
		if !provider && run.State != RunStateReviewReady {
			return fmt.Errorf("deterministic run state=%s", run.State)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert V2-035 created run: %v", err)
	}
}

func assertV2035RunIsolation(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2035MappingFixture,
	runID string,
) {
	t.Helper()
	var noContextRuns, noContextSuggestions int
	if err := pool.QueryRow(ctx, `
		SELECT
		  (SELECT count(*) FROM public.mapping_run WHERE mapping_run_id=$1::uuid),
		  (SELECT count(*) FROM public.mapping_suggestion WHERE mapping_run_id=$1::uuid)
	`, runID).Scan(&noContextRuns, &noContextSuggestions); err != nil {
		t.Fatalf("read mapping rows without context: %v", err)
	}
	if noContextRuns != 0 || noContextSuggestions != 0 {
		t.Fatalf(
			"mapping rows without context=%d/%d, want 0/0",
			noContextRuns,
			noContextSuggestions,
		)
	}

	otherTenantID := uuid.NewString()
	var crossTenantRuns, crossTenantSuggestions int
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: otherTenantID, ActorID: uuid.NewString(), RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM public.mapping_run WHERE mapping_run_id=$1::uuid),
			  (SELECT count(*) FROM public.mapping_suggestion WHERE mapping_run_id=$1::uuid)
		`, runID).Scan(&crossTenantRuns, &crossTenantSuggestions)
	})
	if err != nil {
		t.Fatalf("read mapping rows under cross-tenant context: %v", err)
	}
	if crossTenantRuns != 0 || crossTenantSuggestions != 0 {
		t.Fatalf(
			"cross-tenant mapping rows=%d/%d, want 0/0",
			crossTenantRuns,
			crossTenantSuggestions,
		)
	}

	var ownRuns int
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_run WHERE mapping_run_id=$1::uuid
		`, runID).Scan(&ownRuns)
	})
	if err != nil {
		t.Fatalf("read own mapping run after isolation checks: %v", err)
	}
	if ownRuns != 1 {
		t.Fatalf("own mapping run rows=%d, want 1", ownRuns)
	}
}

func assertV2035ProviderCompleted(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2035MappingFixture,
	runID, providerKey string,
	wantSuggestions int,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		var state, outcome, resultHash string
		var suggestions int
		var idempotencyState string
		if err := tx.QueryRow(ctx, `
			SELECT state,provider_outcome,provider_result_hash
			FROM public.mapping_run WHERE mapping_run_id=$1::uuid
		`, runID).Scan(&state, &outcome, &resultHash); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_suggestion
			WHERE mapping_run_id=$1::uuid AND provider_key='fake'
		`, runID).Scan(&suggestions); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT state FROM public.idempotency_record
			WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3
		`, fixture.scope.TenantID, MappingProviderIdempotencyScope, providerKey).Scan(&idempotencyState); err != nil {
			return err
		}
		if state != string(RunStateReviewReady) ||
			outcome != string(ProviderOutcomeSuggested) ||
			!strings.HasPrefix(resultHash, "sha256:") ||
			suggestions != wantSuggestions ||
			idempotencyState != idempotency.StateCompleted {
			return fmt.Errorf(
				"provider state/outcome/hash/suggestions/idempotency=%s/%s/%s/%d/%s",
				state,
				outcome,
				resultHash,
				suggestions,
				idempotencyState,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert V2-035 provider completion: %v", err)
	}
}

func assertV2035AuditTrail(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2035MappingFixture,
	runID string,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		var created, claimed, finished, unsafe int
		if err := tx.QueryRow(ctx, `
			SELECT
			  count(*) FILTER (WHERE action='mapping.run.created'),
			  count(*) FILTER (WHERE action='mapping.provider.claimed'),
			  count(*) FILTER (WHERE action='mapping.provider.finished'),
			  count(*) FILTER (
			    WHERE coalesce(safe_old::text,'') || coalesce(safe_new::text,'') ||
			          coalesce(safe_diff::text,'') ILIKE '%Rice%'
			  )
			FROM public.api_audit_log
			WHERE target_id=$1
		`, runID).Scan(&created, &claimed, &finished, &unsafe); err != nil {
			return err
		}
		if created != 1 || claimed != 1 || finished != 1 || unsafe != 0 {
			return fmt.Errorf(
				"mapping audits created/claimed/finished/unsafe=%d/%d/%d/%d",
				created,
				claimed,
				finished,
				unsafe,
			)
		}
		var sampleReads int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.api_audit_log
			WHERE target_id=$1 AND action IN (
			  'mapping.run.create.sample',
			  'mapping.provider.claim.sample',
			  'mapping.provider.finish.sample'
			)
		`, fixture.parseRunID).Scan(&sampleReads); err != nil {
			return err
		}
		if sampleReads != 3 {
			return fmt.Errorf("mapping sample audit reads=%d, want 3", sampleReads)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert V2-035 audit trail: %v", err)
	}
}

type mappingRecordingEnqueuer struct {
	mu   sync.Mutex
	jobs []MappingProviderJob
}

func (enqueuer *mappingRecordingEnqueuer) EnqueueMappingProviderTx(
	ctx context.Context,
	tx coredb.Tx,
	job MappingProviderJob,
) error {
	if tx == nil || !job.valid() {
		return ErrMappingConfiguration
	}
	var tenantID string
	if err := tx.QueryRow(ctx, `SELECT current_setting('app.tenant_id', true)`).Scan(&tenantID); err != nil {
		return err
	}
	if tenantID == "" {
		return errors.New("mapping enqueue missing tenant transaction")
	}
	enqueuer.mu.Lock()
	defer enqueuer.mu.Unlock()
	enqueuer.jobs = append(enqueuer.jobs, job)
	return nil
}

func (enqueuer *mappingRecordingEnqueuer) snapshot() []MappingProviderJob {
	enqueuer.mu.Lock()
	defer enqueuer.mu.Unlock()
	return append([]MappingProviderJob(nil), enqueuer.jobs...)
}

type mappingTrackedBeginner struct {
	pool *pgxpool.Pool
	mu   sync.Mutex
	open int
}

func (beginner *mappingTrackedBeginner) Begin(ctx context.Context) (coredb.Tx, error) {
	tx, err := beginner.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	beginner.mu.Lock()
	beginner.open++
	beginner.mu.Unlock()
	return &mappingTrackedTx{Tx: tx, beginner: beginner}, nil
}

func (beginner *mappingTrackedBeginner) activeTransactions() int {
	beginner.mu.Lock()
	defer beginner.mu.Unlock()
	return beginner.open
}

type mappingTrackedTx struct {
	pgx.Tx
	beginner *mappingTrackedBeginner
	once     sync.Once
}

func (tx *mappingTrackedTx) Commit(ctx context.Context) error {
	err := tx.Tx.Commit(ctx)
	tx.close()
	return err
}

func (tx *mappingTrackedTx) Rollback(ctx context.Context) error {
	err := tx.Tx.Rollback(ctx)
	tx.close()
	return err
}

func (tx *mappingTrackedTx) close() {
	tx.once.Do(func() {
		tx.beginner.mu.Lock()
		tx.beginner.open--
		tx.beginner.mu.Unlock()
	})
}

var _ MappingProviderEnqueuer = (*mappingRecordingEnqueuer)(nil)
