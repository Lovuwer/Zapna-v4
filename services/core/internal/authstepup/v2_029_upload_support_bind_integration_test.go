package authstepup

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

func TestUploadSupportAccessProductionResolverPostgres(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	fixture := seedV2029UploadSupportFixture(t, ctx, pool, now.UnixNano(), 50, now)
	store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))
	if binding, decision, err := store.Bind(ctx, fixture.bindRequest()); err != nil || !decision.Allowed || binding.Status != "active" {
		t.Fatalf("bind exact support authority: binding=%#v decision=%#v err=%v", binding, decision, err)
	}

	resolver := uploads.NewExactUploadSupportResolver(pool)
	resolveContext := uploads.WithSupportResolutionRequestID(ctx, fixture.resolveRequestID)
	scope, err := resolver.ResolveExactUploadSupportAuthority(resolveContext, fixture.actorID, fixture.caseID, fixture.uploadID)
	if err != nil {
		t.Fatalf("resolve exact upload support authority: %v", err)
	}
	if scope.TenantID != fixture.tenantID || scope.StoreID != fixture.storeID || scope.OutletID != fixture.outletID {
		t.Fatalf("resolved production scope = %#v", scope)
	}
	assertUploadSupportResolverAudit(t, ctx, pool, fixture.actorID, fixture.resolveRequestID, "allow", 1)

	for index, test := range []struct {
		name     string
		actorID  string
		caseID   string
		uploadID string
	}{
		{name: "actor mismatch", actorID: fixture.approverID, caseID: fixture.caseID, uploadID: fixture.uploadID},
		{name: "case mismatch", actorID: fixture.actorID, caseID: integrationUUID(now.UnixNano(), 251), uploadID: fixture.uploadID},
		{name: "object mismatch", actorID: fixture.actorID, caseID: fixture.caseID, uploadID: integrationUUID(now.UnixNano(), 252)},
	} {
		t.Run(test.name, func(t *testing.T) {
			requestID := integrationUUID(now.UnixNano(), int64(260+index))
			deniedContext := uploads.WithSupportResolutionRequestID(ctx, requestID)
			if scope, err := resolver.ResolveExactUploadSupportAuthority(deniedContext, test.actorID, test.caseID, test.uploadID); !errors.Is(err, authz.ErrExactUploadSupportAuthorityDenied) || scope.Complete() {
				t.Fatalf("denied resolution scope=%#v err=%v", scope, err)
			}
			assertUploadSupportResolverAudit(t, ctx, pool, test.actorID, requestID, "deny", 1)
		})
	}

	if scope, err := resolver.ResolveExactUploadSupportAuthority(ctx, fixture.actorID, fixture.caseID, fixture.uploadID); !errors.Is(err, authz.ErrExactUploadSupportAuthorityDenied) || scope.Complete() {
		t.Fatalf("missing server request context scope=%#v err=%v", scope, err)
	}

	updateV2029SupportCapabilityStatus(t, ctx, pool, fixture, "revoked")
	revokedRequestID := integrationUUID(now.UnixNano(), 270)
	revokedContext := uploads.WithSupportResolutionRequestID(ctx, revokedRequestID)
	if scope, err := resolver.ResolveExactUploadSupportAuthority(revokedContext, fixture.actorID, fixture.caseID, fixture.uploadID); !errors.Is(err, authz.ErrExactUploadSupportAuthorityDenied) || scope.Complete() {
		t.Fatalf("revoked capability scope=%#v err=%v", scope, err)
	}
	assertUploadSupportResolverAudit(t, ctx, pool, fixture.actorID, revokedRequestID, "deny", 1)
	assertV2029SupportNoContextIsolation(t, ctx, pool, fixture)
}

func TestV2029UploadSupportBindIntegrationLifecycleAndExactRetry(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	fixture := seedV2029UploadSupportFixture(t, ctx, pool, now.UnixNano(), 100, now)
	store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))
	assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, fixture, 1, 1, 2)

	binding, decision, err := store.Bind(ctx, fixture.bindRequest())
	if err != nil || !decision.Allowed {
		t.Fatalf("Bind decision=%#v err=%v", decision, err)
	}
	assertV2029SupportBindingMatchesFixture(t, binding, fixture)
	if binding.Retried {
		t.Fatal("first bind reported retry")
	}

	retry, decision, err := store.Bind(ctx, fixture.bindRequest())
	if err != nil || !decision.Allowed || !retry.Retried {
		t.Fatalf("exact retry binding=%#v decision=%#v err=%v", retry, decision, err)
	}
	assertV2029SupportBindingMatchesFixture(t, retry, fixture)

	metadata, decision, err := store.Resolve(ctx, V2029UploadSupportResolveRequest{
		ActorID:          fixture.actorID,
		CaseID:           fixture.caseID,
		UploadID:         fixture.uploadID,
		RequestContextID: fixture.resolveRequestID,
	})
	if err != nil || !decision.Allowed {
		t.Fatalf("Resolve decision=%#v err=%v", decision, err)
	}
	if metadata.UploadID != fixture.uploadID || metadata.TenantID != fixture.tenantID || metadata.StoreID != fixture.storeID || metadata.OutletID != fixture.outletID {
		t.Fatalf("resolved metadata = %#v", metadata)
	}
	for name, spoofed := range map[string]V2029UploadSupportResolveRequest{
		"actor": {
			ActorID: fixture.approverID, CaseID: fixture.caseID, UploadID: fixture.uploadID, RequestContextID: fixture.resolveRequestID,
		},
		"case": {
			ActorID: fixture.actorID, CaseID: integrationUUID(now.UnixNano(), 191), UploadID: fixture.uploadID, RequestContextID: fixture.resolveRequestID,
		},
		"upload": {
			ActorID: fixture.actorID, CaseID: fixture.caseID, UploadID: integrationUUID(now.UnixNano(), 192), RequestContextID: fixture.resolveRequestID,
		},
	} {
		t.Run("resolve spoofed "+name, func(t *testing.T) {
			if _, decision, err := store.Resolve(ctx, spoofed); err != nil || decision.Allowed {
				t.Fatalf("spoofed Resolve decision=%#v err=%v", decision, err)
			}
		})
	}

	assertV2029SupportEventCounts(t, ctx, pool, fixture, 1, 1)
	assertV2029SupportDomainAuditCount(t, ctx, pool, fixture, V2029UploadSupportResolveAuditAction, fixture.resolveRequestID, 1)
	assertV2029SupportTenantCannotMutateBinding(t, ctx, pool, fixture)
	assertV2029SupportResolveContextCannotReadUpload(t, ctx, pool, fixture)
	assertV2029SupportNoContextIsolation(t, ctx, pool, fixture)

	revoked, decision, err := store.Revoke(ctx, V2029UploadSupportRevokeRequest{
		ActorID:                fixture.actorID,
		CaseID:                 fixture.caseID,
		UploadID:               fixture.uploadID,
		ExpectedBindingVersion: binding.BindingVersion,
		RequestContextID:       fixture.revokeRequestID,
	})
	if err != nil || !decision.Allowed || revoked.Status != "revoked" || revoked.BindingVersion != binding.BindingVersion+1 {
		t.Fatalf("Revoke binding=%#v decision=%#v err=%v", revoked, decision, err)
	}
	assertV2029SupportDomainAuditCount(t, ctx, pool, fixture, V2029UploadSupportRevokeAuditAction, fixture.revokeRequestID, 1)

	if _, decision, err := store.Resolve(ctx, V2029UploadSupportResolveRequest{
		ActorID: fixture.actorID, CaseID: fixture.caseID, UploadID: fixture.uploadID, RequestContextID: fixture.resolveRequestID,
	}); err != nil || decision.Allowed {
		t.Fatalf("resolve after revoke decision=%#v err=%v", decision, err)
	}
	if _, decision, err := store.Bind(ctx, fixture.bindRequest()); err != nil || decision.Allowed {
		t.Fatalf("rebind with executed approval decision=%#v err=%v", decision, err)
	}
}

func TestV2029UploadSupportApprovalLifecycleRejectsSpoofedAuthorityAndPlatformDML(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	runID := now.UnixNano()

	t.Run("expected action and current actor are row bound", func(t *testing.T) {
		fixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 2_100, now)
		store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
		store.Now = func() time.Time { return now }

		wrongAction := fixture.approvalApproveRequest(t, ctx, now)
		wrongAction.ExpectedActionKey = StepUpActionPayoutConfigChange
		if _, decision, err := store.ApproveTwoPersonApproval(ctx, wrongAction); err != nil || decision.Allowed {
			t.Fatalf("wrong expected action decision=%#v err=%v", decision, err)
		}

		assertV2029SupportLifecycleReadDenied(t, ctx, pool, fixture, twoPersonApprovalLifecycleContext{
			Operation: twoPersonLifecycleOperationRequest, ApprovalActionKey: StepUpActionPayoutConfigChange,
			RequestID: fixture.approvalID, TargetHash: fixture.targetHash, TenantID: fixture.tenantID,
			CaseID: fixture.caseID, RequiredCapability: V2029UploadSupportBindCapability,
		}, fixture.actorID)
		assertV2029SupportLifecycleReadDenied(t, ctx, pool, fixture, twoPersonApprovalLifecycleContext{
			Operation: twoPersonLifecycleOperationRequest, ApprovalActionKey: V2029UploadSupportBindAction,
			RequestID: fixture.approvalID, TargetHash: fixture.targetHash, TenantID: fixture.tenantID,
			CaseID: fixture.caseID, RequiredCapability: V2029UploadSupportBindCapability,
		}, fixture.approverID)
		assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, fixture, 1, 1, 2)
	})

	t.Run("revoked requester and approver capabilities fail closed", func(t *testing.T) {
		requesterFixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 3_100, now)
		updateV2029SupportCapabilityStatus(t, ctx, pool, requesterFixture, "revoked")
		store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
		store.Now = func() time.Time { return now }
		if _, decision, _ := store.RequestTwoPersonApproval(ctx, requesterFixture.approvalCreateRequest(now)); decision.Allowed {
			t.Fatalf("request retry with revoked capability decision=%#v", decision)
		}

		approverFixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 4_100, now)
		updateV2029SupportActorCapabilityStatus(t, ctx, pool, approverFixture, approverFixture.approverID, CapabilityGovernanceApprovalApprove, "revoked")
		if _, decision, err := store.ApproveTwoPersonApproval(ctx, approverFixture.approvalApproveRequest(t, ctx, now)); err != nil || decision.Allowed {
			t.Fatalf("approve retry with revoked capability decision=%#v err=%v", decision, err)
		}
		assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, approverFixture, 1, 1, 2)
	})

	t.Run("active but expired requester and approver capabilities fail closed", func(t *testing.T) {
		requesterFixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 7_000, now)
		expireV2029SupportActorCapability(t, ctx, pool, requesterFixture, requesterFixture.actorID, V2029UploadSupportBindCapability)
		store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
		store.Now = func() time.Time { return now }
		if _, decision, _ := store.RequestTwoPersonApproval(ctx, requesterFixture.approvalCreateRequest(now)); decision.Allowed {
			t.Fatalf("request retry with expired active capability decision=%#v", decision)
		}

		approverFixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 9_000, now)
		expireV2029SupportActorCapability(t, ctx, pool, approverFixture, approverFixture.approverID, CapabilityGovernanceApprovalApprove)
		if _, decision, err := store.ApproveTwoPersonApproval(ctx, approverFixture.approvalApproveRequest(t, ctx, now)); err != nil || decision.Allowed {
			t.Fatalf("approve retry with expired active capability decision=%#v err=%v", decision, err)
		}
	})

	t.Run("platform context cannot create approval or mutate proof use", func(t *testing.T) {
		fixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 5_100, now)
		assertV2029SupportPlatformApprovalDMLDenied(t, ctx, pool, fixture)
		assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, fixture, 1, 1, 2)
	})
}

func TestV2029UploadSupportBindingRejectsWrongApprovalTenantAndLineage(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	runID := now.UnixNano()
	fixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 9_100, now)

	tests := []struct {
		name       string
		tenantID   string
		storeID    string
		outletID   string
		wantNoRows bool
	}{
		{name: "approval tenant", tenantID: integrationUUID(runID, 9_201), storeID: fixture.storeID, outletID: fixture.outletID, wantNoRows: true},
		{name: "store lineage", tenantID: fixture.tenantID, storeID: integrationUUID(runID, 9_202), outletID: fixture.outletID},
		{name: "outlet lineage", tenantID: fixture.tenantID, storeID: fixture.storeID, outletID: integrationUUID(runID, 9_203)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := withV2029SupportPlatformContext(ctx, pool, fixture, func(ctx context.Context, tx db.Tx) error {
				_, err := db.NewV2029Queries(tx).BindV2029UploadSupportCase(ctx, db.BindV2029UploadSupportCaseParams{
					CaseID: fixture.caseID, TenantID: test.tenantID, StoreID: test.storeID,
					OutletID: test.outletID, UploadID: fixture.uploadID, ActorID: fixture.actorID,
					RequiredCapability: V2029UploadSupportBindCapability, TwoPersonRequestID: fixture.approvalID,
					ConsumedTargetHash: fixture.targetHash, ExpiresAt: now.Add(2 * time.Minute), NowAt: now,
				})
				return err
			})
			if test.wantNoRows {
				if !errors.Is(err, pgx.ErrNoRows) {
					t.Fatalf("wrong approval tenant error = %v, want no rows", err)
				}
			} else {
				var pgErr *pgconn.PgError
				if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
					t.Fatalf("wrong lineage error = %v, want foreign-key violation 23503", err)
				}
			}
			if count := countV2029ActiveSupportBindings(t, ctx, pool, fixture); count != 0 {
				t.Fatalf("bindings after rejected direct lineage insert = %d", count)
			}
		})
	}
}

func TestV2029CurrentUUIDSettingAcceptsCanonicalV7AndFailsClosedForMalformedInput(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	canonicalV7 := "018f0c7e-7b2a-7cc4-8f5c-8d7e6a5b4c3d"
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: "02600000-0000-4000-8000-000000000029", RequestID: canonicalV7,
		ActorID: "02600000-0000-4000-8000-000000000030",
	}, func(ctx context.Context, tx db.Tx) error {
		var parsed string
		if err := tx.QueryRow(ctx, `
			SELECT set_config('app.support_case_id', $1, true),
			       COALESCE(v2029_current_uuid_setting('app.support_case_id')::text, '')
		`, canonicalV7).Scan(new(string), &parsed); err != nil {
			return err
		}
		if parsed != canonicalV7 {
			return fmt.Errorf("canonical UUIDv7 parsed as %q", parsed)
		}
		if err := tx.QueryRow(ctx, `
			SELECT set_config('app.support_case_id', 'not-a-uuid', true),
			       COALESCE(v2029_current_uuid_setting('app.support_case_id')::text, '')
		`).Scan(new(string), &parsed); err != nil {
			return err
		}
		if parsed != "" {
			return fmt.Errorf("malformed setting parsed as %q", parsed)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("UUID setting verification: %v", err)
	}
}

func TestV2029UploadSupportApprovalLifecycleExpiresExactPriorRequestBeforeReplacement(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	runID := now.UnixNano()
	fixture := seedV2029UploadSupportFixtureWithApprovalTTL(t, ctx, pool, runID, 6_100, now, 2*time.Second)
	time.Sleep(2200 * time.Millisecond)
	now = time.Now().UTC().Truncate(time.Microsecond)

	replacement := fixture
	replacement.now = now
	replacement.approvalID = integrationUUID(runID, 6_199)
	replacementProofHash := testDigest("v2029-requester-proof:" + replacement.approvalID)
	requester := replacement.requesterAuthContext(now)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 6_200, replacementProofHash, requester,
		V2029UploadSupportBindAction, V2029UploadSupportBindCapability, replacement.targetHash, replacement.caseID,
		GeneratedStepUpActions[V2029UploadSupportBindAction].RegistryVersion, now, replacement.approvalID,
		v2029UploadSupportTargetType, replacement.uploadID)

	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.Now = func() time.Time { return now }
	store.NewEventID = func() string { return integrationUUID(runID, 6_201) }
	replacementRequest := replacement.approvalCreateRequest(now)
	replacementRequest.CreatedAt = now
	replacementRequest.ExpiresAt = now.Add(10 * time.Minute)
	rollbackProbe := errors.New("rollback stale approval probe")
	probeErr := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: replacement.tenantID, RequestID: replacement.approvalID, ActorID: replacement.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := setTwoPersonApprovalLifecycleContext(ctx, tx, twoPersonApprovalLifecycleContext{
			Operation: twoPersonLifecycleOperationRequest, ApprovalActionKey: V2029UploadSupportBindAction,
			RequestID: replacement.approvalID, TargetHash: replacement.targetHash, TenantID: replacement.tenantID,
			CaseID: replacement.caseID, RequiredCapability: V2029UploadSupportBindCapability,
		}); err != nil {
			return err
		}
		var visible bool
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(bool_or(v2029_upload_two_person_lifecycle_visible(
			  request_id, action_key, target_hash, tenant_id, case_id, requester_actor_id
			)), false)
			FROM auth_two_person_approval
			WHERE action_key = $1 AND target_hash = $2 AND requester_actor_id = $3::uuid
		`, V2029UploadSupportBindAction, replacement.targetHash, replacement.actorID).Scan(&visible); err != nil {
			return err
		}
		if !visible {
			return errors.New("stale approval lifecycle helper returned false")
		}
		tag, err := tx.Exec(ctx, `
			UPDATE auth_two_person_approval
			SET status = 'expired', reason_code = 'two_person_required'
			WHERE action_key = $1 AND target_hash = $2 AND requester_actor_id = $3::uuid
			  AND status IN ('requested', 'pending_approval', 'approved') AND expires_at <= $4
		`, V2029UploadSupportBindAction, replacement.targetHash, replacement.actorID, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("stale approval probe affected %d rows", tag.RowsAffected())
		}
		return rollbackProbe
	})
	if !errors.Is(probeErr, rollbackProbe) {
		t.Fatalf("stale approval probe: %v", probeErr)
	}
	approval, decision, err := store.RequestTwoPersonApproval(ctx, replacementRequest)
	if err != nil || !decision.Allowed || approval.RequestID != replacement.approvalID || approval.Status != TwoPersonApprovalStatusPendingApproval {
		t.Fatalf("replacement request approval=%#v decision=%#v err=%v", approval, decision, err)
	}
	if status := readV2029SupportApprovalStatus(t, ctx, pool, fixture); status != TwoPersonApprovalStatusExpired {
		t.Fatalf("prior approval status = %s, want expired", status)
	}
	assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, replacement, 1, 0, 1)
}

func TestV2029UploadSupportApprovalLifecycleReturnsExistingActiveDuplicate(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	runID := now.UnixNano()
	fixture := seedV2029UploadSupportPendingApprovalFixture(t, ctx, pool, runID, 6_500, now)

	duplicate := fixture.approvalCreateRequest(now)
	duplicate.RequestID = integrationUUID(runID, 6_599)
	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.Now = func() time.Time { return now }

	approval, decision, err := store.RequestTwoPersonApproval(ctx, duplicate)
	if err != nil || !decision.Allowed {
		t.Fatalf("active duplicate approval=%#v decision=%#v err=%v", approval, decision, err)
	}
	if approval.RequestID != fixture.approvalID || approval.Status != TwoPersonApprovalStatusPendingApproval {
		t.Fatalf("active duplicate returned approval=%#v, want existing request %s", approval, fixture.approvalID)
	}
	assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, fixture, 1, 0, 1)
}

func TestV2029UploadSupportApprovalLifecycleConcurrentDuplicateCommitsOnce(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	runID := now.UnixNano()
	fixture := seedV2029UploadSupportUnrequestedFixture(t, ctx, pool, runID, 6_700, now)
	request := fixture.approvalCreateRequest(now)
	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.Now = func() time.Time { return now }
	installV2029ConcurrentApprovalInsertDelay(t, ctx, pool)

	type result struct {
		approval TwoPersonApproval
		decision AuthorizationDecision
		err      error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			approval, decision, err := store.RequestTwoPersonApproval(ctx, request)
			results <- result{approval: approval, decision: decision, err: err}
		}()
	}
	close(start)
	wait.Wait()
	close(results)

	for got := range results {
		if got.err != nil || !got.decision.Allowed {
			t.Fatalf("concurrent duplicate approval=%#v decision=%#v err=%v", got.approval, got.decision, got.err)
		}
		if got.approval.RequestID != fixture.approvalID || got.approval.Status != TwoPersonApprovalStatusPendingApproval {
			t.Fatalf("concurrent duplicate returned approval=%#v, want request %s", got.approval, fixture.approvalID)
		}
	}
	assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, fixture, 1, 0, 1)
}

func installV2029ConcurrentApprovalInsertDelay(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(ctx, `
		CREATE OR REPLACE FUNCTION v2029_test_delay_two_person_insert()
		RETURNS TRIGGER
		LANGUAGE plpgsql
		AS $$
		BEGIN
		  IF NEW.action_key = 'v2_029_upload_support_case_bind' THEN
		    PERFORM pg_sleep(0.2);
		  END IF;
		  RETURN NEW;
		END;
		$$;

		CREATE TRIGGER auth_two_person_approval_v2029_test_insert_delay
		BEFORE INSERT ON auth_two_person_approval
		FOR EACH ROW
		EXECUTE FUNCTION v2029_test_delay_two_person_insert();
	`)
	if err != nil {
		t.Fatalf("install V2-029 concurrent approval insert delay: %v", err)
	}
}

func TestV2029UploadSupportApprovalLifecycleRejectsDirectSQLAuthorityRewrites(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	runID := now.UnixNano()

	t.Run("approve cannot replace requester authority", func(t *testing.T) {
		fixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 7_100, now)
		spoofedRequesterID := integrationUUID(runID, 7_199)
		insertAuthActorIdentity(t, ctx, pool, spoofedRequesterID, testDigest("v2029-spoofed-requester:"+spoofedRequesterID), ActorTypePlatformMember, ActorStatusActive)
		err := db.WithTenant(ctx, pool, db.TenantContext{
			TenantID: fixture.tenantID, RequestID: fixture.approvalID, ActorID: fixture.approverID,
		}, func(ctx context.Context, tx db.Tx) error {
			if err := setTwoPersonApprovalLifecycleContext(ctx, tx, twoPersonApprovalLifecycleContext{
				Operation: twoPersonLifecycleOperationApprove, ApprovalActionKey: V2029UploadSupportBindAction,
				RequestID: fixture.approvalID, TargetHash: fixture.targetHash, TenantID: fixture.tenantID,
				CaseID: fixture.caseID, RequiredCapability: CapabilityGovernanceApprovalApprove,
			}); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE auth_two_person_approval SET requester_actor_id = $1::uuid WHERE request_id = $2::uuid`, spoofedRequesterID, fixture.approvalID)
			return err
		})
		assertV2029CheckViolation(t, err, "requester authority rewrite")
		assertV2029SupportApprovalLifecycleCounts(t, ctx, pool, fixture, 1, 1, 2)
	})

	t.Run("consume cannot extend approval expiry", func(t *testing.T) {
		fixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, 8_100, now)
		err := withV2029SupportPlatformContext(ctx, pool, fixture, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `
				UPDATE auth_two_person_approval
				SET status = 'executed', executed_at = $2, expires_at = expires_at + interval '1 minute'
				WHERE request_id = $1::uuid
			`, fixture.approvalID, now)
			return err
		})
		assertV2029CheckViolation(t, err, "consume expiry rewrite")
		if status := readV2029SupportApprovalStatus(t, ctx, pool, fixture); status != TwoPersonApprovalStatusApproved {
			t.Fatalf("approval status after rejected direct consume = %s", status)
		}
	})

	t.Run("request cannot expire active approval early", func(t *testing.T) {
		fixture := seedV2029UploadSupportPendingApprovalFixture(t, ctx, pool, runID, 8_500, now)
		err := db.WithTenant(ctx, pool, db.TenantContext{
			TenantID: fixture.tenantID, RequestID: fixture.approvalID, ActorID: fixture.actorID,
		}, func(ctx context.Context, tx db.Tx) error {
			if err := setTwoPersonApprovalLifecycleContext(ctx, tx, twoPersonApprovalLifecycleContext{
				Operation: twoPersonLifecycleOperationRequest, ApprovalActionKey: V2029UploadSupportBindAction,
				RequestID: fixture.approvalID, TargetHash: fixture.targetHash, TenantID: fixture.tenantID,
				CaseID: fixture.caseID, RequiredCapability: V2029UploadSupportBindCapability,
			}); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				UPDATE auth_two_person_approval
				SET status = 'expired', reason_code = 'two_person_required'
				WHERE request_id = $1::uuid
			`, fixture.approvalID)
			return err
		})
		assertV2029CheckViolation(t, err, "premature request expiry")
		if status := readV2029SupportApprovalStatus(t, ctx, pool, fixture); status != TwoPersonApprovalStatusPendingApproval {
			t.Fatalf("approval status after premature expiry attempt = %s", status)
		}
	})
}

func TestV2029UploadSupportBindIntegrationConcurrentConsumeCommitsOnce(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	fixture := seedV2029UploadSupportFixture(t, ctx, pool, now.UnixNano(), 300, now)
	store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))

	type result struct {
		binding  V2029UploadSupportCaseBinding
		decision AuthorizationDecision
		err      error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			binding, decision, err := store.Bind(ctx, fixture.bindRequest())
			results <- result{binding: binding, decision: decision, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	retries := 0
	for got := range results {
		if got.err != nil || !got.decision.Allowed {
			t.Fatalf("concurrent Bind binding=%#v decision=%#v err=%v", got.binding, got.decision, got.err)
		}
		if got.binding.Retried {
			retries++
		}
	}
	if retries != 1 {
		t.Fatalf("concurrent retries = %d, want 1", retries)
	}
	assertV2029SupportEventCounts(t, ctx, pool, fixture, 1, 1)
}

func TestV2029UploadSupportBindIntegrationAuditFailureRollsBackApprovalAndBinding(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	fixture := seedV2029UploadSupportFixture(t, ctx, pool, now.UnixNano(), 500, now)
	writer := &v2029FailingDomainAuditWriter{delegate: audit.NewPostgresWriter(pool)}
	store := newV2029UploadSupportTestStore(pool, now, writer)

	if _, decision, err := store.Bind(ctx, fixture.bindRequest()); err == nil || decision.Allowed {
		t.Fatalf("Bind with audit failure decision=%#v err=%v", decision, err)
	}
	if status := readV2029SupportApprovalStatus(t, ctx, pool, fixture); status != TwoPersonApprovalStatusApproved {
		t.Fatalf("approval status after audit rollback = %s", status)
	}
	if count := countV2029ActiveSupportBindings(t, ctx, pool, fixture); count != 0 {
		t.Fatalf("bindings after audit rollback = %d", count)
	}
	assertV2029SupportEventCounts(t, ctx, pool, fixture, 0, 0)
}

func TestV2029UploadSupportBindIntegrationRevalidatesCommittedAuthority(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	tests := []struct {
		name   string
		offset int64
		mutate func(*testing.T, context.Context, *pgxpool.Pool, v2029UploadSupportFixture)
	}{
		{
			name: "revoked capability", offset: 10_000,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCapabilityStatus(t, ctx, pool, fixture, "revoked")
			},
		},
		{
			name: "rolled back case", offset: 20_000,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCaseState(t, ctx, pool, fixture, "rolled_back", fixture.now.Add(time.Hour))
			},
		},
		{
			name: "expired case", offset: 30_000,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCaseState(t, ctx, pool, fixture, "approved", fixture.now.Add(-time.Second))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runID := now.UnixNano() + test.offset*100_000
			fixture := seedV2029UploadSupportFixture(t, ctx, pool, runID, test.offset, now)
			store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))
			if _, decision, err := store.Bind(ctx, fixture.bindRequest()); err != nil || !decision.Allowed {
				t.Fatalf("initial Bind decision=%#v err=%v", decision, err)
			}
			if test.mutate != nil {
				test.mutate(t, ctx, pool, fixture)
			}
			if _, decision, err := store.Bind(ctx, fixture.bindRequest()); err != nil || decision.Allowed {
				t.Fatalf("exact retry after authority drift decision=%#v err=%v", decision, err)
			}
			if _, decision, err := store.Resolve(ctx, V2029UploadSupportResolveRequest{
				ActorID: fixture.actorID, CaseID: fixture.caseID, UploadID: fixture.uploadID,
				RequestContextID: fixture.resolveRequestID,
			}); err != nil || decision.Allowed {
				t.Fatalf("Resolve after authority drift decision=%#v err=%v", decision, err)
			}
		})
	}
}

func TestV2029UploadSupportBindingExpiresByDatabaseClock(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	fixture := seedV2029UploadSupportFixture(t, ctx, pool, now.UnixNano(), 50_000, now)
	expiresAt := time.Now().UTC().Add(3 * time.Second).Truncate(time.Microsecond)
	setV2029SupportActorCapabilityWindow(
		t, ctx, pool, fixture, fixture.actorID, V2029UploadSupportBindCapability,
		now.Add(-2*time.Minute), expiresAt,
	)

	// Freeze application time at the original request instant. The database
	// must still expire the binding using statement_timestamp().
	store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))
	binding, decision, err := store.Bind(ctx, fixture.bindRequest())
	if err != nil || !decision.Allowed {
		t.Fatalf("initial Bind binding=%#v decision=%#v err=%v", binding, decision, err)
	}
	if !binding.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("binding expiry = %s, want capability-bound %s", binding.ExpiresAt, expiresAt)
	}

	if wait := time.Until(expiresAt) + 150*time.Millisecond; wait > 0 {
		time.Sleep(wait)
	}
	if _, decision, err := store.Bind(ctx, fixture.bindRequest()); err != nil || decision.Allowed {
		t.Fatalf("exact retry after database expiry decision=%#v err=%v", decision, err)
	}
	if _, decision, err := store.Resolve(ctx, V2029UploadSupportResolveRequest{
		ActorID: fixture.actorID, CaseID: fixture.caseID, UploadID: fixture.uploadID,
		RequestContextID: fixture.resolveRequestID,
	}); err != nil || decision.Allowed {
		t.Fatalf("Resolve after database expiry decision=%#v err=%v", decision, err)
	}
}

func TestV2029UploadSupportBindIntegrationRejectsDisabledAndUnknownRegistryAction(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	request := V2029UploadSupportBindRequest{
		ActorID: integrationUUID(now.UnixNano(), 601), CaseID: integrationUUID(now.UnixNano(), 602),
		UploadID: integrationUUID(now.UnixNano(), 603), TwoPersonRequestID: integrationUUID(now.UnixNano(), 604),
		RequestContextID: integrationUUID(now.UnixNano(), 605),
	}
	store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))
	if _, decision, err := store.Bind(ctx, request); err != nil || decision.Allowed || decision.Code != CodeStepUpActionDisabled {
		t.Fatalf("disabled action decision=%#v err=%v", decision, err)
	}

	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: "auth.two_person.registry_fixture",
		RequestID: request.RequestContextID, ActorID: request.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM auth_step_up_action WHERE action_key = $1`, V2029UploadSupportBindAction)
		return err
	})
	if err != nil {
		t.Fatalf("delete V2-029 action fixture: %v", err)
	}
	if _, decision, err := store.Bind(ctx, request); err != nil || decision.Allowed || decision.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("unknown action decision=%#v err=%v", decision, err)
	}
}

func TestV2029UploadSupportBindIntegrationFailsClosedForAuthorityDrift(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)

	tests := []struct {
		name            string
		offset          int64
		pendingApproval bool
		mutate          func(*testing.T, context.Context, *pgxpool.Pool, v2029UploadSupportFixture)
		change          func(v2029UploadSupportFixture) V2029UploadSupportBindRequest
	}{
		{
			name: "inactive capability", offset: 700,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCapabilityStatus(t, ctx, pool, fixture, "revoked")
			},
		},
		{
			name: "missing capability", offset: 750,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				deleteV2029SupportCapability(t, ctx, pool, fixture)
			},
		},
		{
			name: "unapproved request", offset: 800, pendingApproval: true,
		},
		{
			name: "denied case", offset: 1100,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCaseState(t, ctx, pool, fixture, "denied", now.Add(time.Hour))
			},
		},
		{
			name: "unapproved case", offset: 1125,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCaseState(t, ctx, pool, fixture, "awaiting_evidence", now.Add(time.Hour))
			},
		},
		{
			name: "expired case", offset: 1150,
			mutate: func(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
				updateV2029SupportCaseState(t, ctx, pool, fixture, "approved", now.Add(-time.Second))
			},
		},
		{
			name: "actor spoof", offset: 1200,
			change: func(fixture v2029UploadSupportFixture) V2029UploadSupportBindRequest {
				request := fixture.bindRequest()
				request.ActorID = fixture.approverID
				return request
			},
		},
		{
			name: "wrong case", offset: 1300,
			change: func(fixture v2029UploadSupportFixture) V2029UploadSupportBindRequest {
				request := fixture.bindRequest()
				request.CaseID = integrationUUID(now.UnixNano(), 1399)
				return request
			},
		},
		{
			name: "wrong upload", offset: 1400,
			change: func(fixture v2029UploadSupportFixture) V2029UploadSupportBindRequest {
				request := fixture.bindRequest()
				request.UploadID = integrationUUID(now.UnixNano(), 1499)
				return request
			},
		},
		{
			name: "missing approval request", offset: 1500,
			change: func(fixture v2029UploadSupportFixture) V2029UploadSupportBindRequest {
				request := fixture.bindRequest()
				request.TwoPersonRequestID = integrationUUID(now.UnixNano(), 1599)
				return request
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runID := now.UnixNano() + test.offset*100_000
			var fixture v2029UploadSupportFixture
			if test.pendingApproval {
				fixture = seedV2029UploadSupportPendingApprovalFixture(t, ctx, pool, runID, test.offset, now)
			} else {
				fixture = seedV2029UploadSupportFixture(t, ctx, pool, runID, test.offset, now)
			}
			if test.mutate != nil {
				test.mutate(t, ctx, pool, fixture)
			}
			request := fixture.bindRequest()
			if test.change != nil {
				request = test.change(fixture)
			}
			store := newV2029UploadSupportTestStore(pool, now, audit.NewPostgresWriter(pool))
			if _, decision, err := store.Bind(ctx, request); err != nil || decision.Allowed {
				t.Fatalf("Bind decision=%#v err=%v", decision, err)
			}
			if count := countV2029ActiveSupportBindings(t, ctx, pool, fixture); count != 0 {
				t.Fatalf("bindings after denied bind = %d", count)
			}
		})
	}
}

type v2029UploadSupportFixture struct {
	now              time.Time
	tenantID         string
	storeID          string
	outletID         string
	uploadID         string
	actorID          string
	approverID       string
	requesterDevice  string
	approverDevice   string
	caseID           string
	approvalID       string
	targetHash       string
	bindRequestID    string
	resolveRequestID string
	revokeRequestID  string
}

func (fixture v2029UploadSupportFixture) bindRequest() V2029UploadSupportBindRequest {
	return V2029UploadSupportBindRequest{
		ActorID:            fixture.actorID,
		CaseID:             fixture.caseID,
		UploadID:           fixture.uploadID,
		TwoPersonRequestID: fixture.approvalID,
		RequestContextID:   fixture.bindRequestID,
	}
}

func seedV2029UploadSupportFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID int64, offset int64, now time.Time) v2029UploadSupportFixture {
	return seedV2029UploadSupportFixtureWithApprovalTTL(t, ctx, pool, runID, offset, now, 10*time.Minute)
}

func seedV2029UploadSupportFixtureWithApprovalTTL(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID int64, offset int64, now time.Time, approvalTTL time.Duration) v2029UploadSupportFixture {
	return seedV2029UploadSupportLifecycleFixture(t, ctx, pool, runID, offset, now, approvalTTL, v2029UploadSupportApprovalApproved)
}

func seedV2029UploadSupportPendingApprovalFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID int64, offset int64, now time.Time) v2029UploadSupportFixture {
	return seedV2029UploadSupportLifecycleFixture(t, ctx, pool, runID, offset, now, 10*time.Minute, v2029UploadSupportApprovalPending)
}

func seedV2029UploadSupportUnrequestedFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID int64, offset int64, now time.Time) v2029UploadSupportFixture {
	return seedV2029UploadSupportLifecycleFixture(t, ctx, pool, runID, offset, now, 10*time.Minute, v2029UploadSupportApprovalUnrequested)
}

type v2029UploadSupportApprovalFixtureMode string

const (
	v2029UploadSupportApprovalUnrequested v2029UploadSupportApprovalFixtureMode = "unrequested"
	v2029UploadSupportApprovalPending     v2029UploadSupportApprovalFixtureMode = "pending"
	v2029UploadSupportApprovalApproved    v2029UploadSupportApprovalFixtureMode = "approved"
)

func seedV2029UploadSupportLifecycleFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID int64, offset int64, now time.Time, approvalTTL time.Duration, mode v2029UploadSupportApprovalFixtureMode) v2029UploadSupportFixture {
	t.Helper()
	fixture := v2029UploadSupportFixture{
		now:              now,
		tenantID:         integrationUUID(runID, offset+1),
		storeID:          integrationUUID(runID, offset+2),
		outletID:         integrationUUID(runID, offset+3),
		uploadID:         integrationUUID(runID, offset+4),
		actorID:          integrationUUID(runID, offset+5),
		approverID:       integrationUUID(runID, offset+6),
		requesterDevice:  integrationUUID(runID, offset+7),
		approverDevice:   integrationUUID(runID, offset+8),
		caseID:           integrationUUID(runID, offset+9),
		approvalID:       integrationUUID(runID, offset+10),
		bindRequestID:    integrationUUID(runID, offset+11),
		resolveRequestID: integrationUUID(runID, offset+12),
		revokeRequestID:  integrationUUID(runID, offset+13),
	}

	insertAuthActorIdentity(t, ctx, pool, fixture.actorID, testDigest("v2029-support-binder:"+fixture.actorID), ActorTypePlatformMember, ActorStatusActive)
	insertAuthActorIdentity(t, ctx, pool, fixture.approverID, testDigest("v2029-support-approver:"+fixture.approverID), ActorTypePlatformMember, ActorStatusActive)
	insertDeviceBinding(t, ctx, pool, fixture.actorID, fixture.requesterDevice, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, fixture.approverID, fixture.approverDevice, DeviceStatusActive, "verified")
	insertPlatformCaseCapability(t, ctx, pool, fixture.actorID, fixture.caseID, V2029UploadSupportBindCapability)
	insertPlatformCaseCapability(t, ctx, pool, fixture.approverID, fixture.caseID, CapabilityGovernanceApprovalApprove)
	enableTwoPersonStepUpAction(t, ctx, pool, V2029UploadSupportBindAction, GeneratedStepUpActions[V2029UploadSupportBindAction].RegistryVersion)
	enableTwoPersonStepUpAction(t, ctx, pool, StepUpActionTwoPersonApprove, GeneratedStepUpActions[StepUpActionTwoPersonApprove].RegistryVersion)

	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction,
		RequestID: fixture.bindRequestID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_support_recovery_case (
			  case_id, phone_hmac, risk_state_before, risk_state_after,
			  requester_actor_id, approver_actor_id, status, evidence_refs,
			  created_at, expires_at, approved_at
			)
			VALUES ($1::uuid, $2, 'support_review', 'manual_monitoring',
			        $3::uuid, $4::uuid, 'approved', ARRAY['case-ref'], $5, $6, $5)
		`, fixture.caseID, testDigest("v2029-support-phone:"+fixture.caseID), fixture.actorID, fixture.approverID, now.Add(-time.Minute), now.Add(time.Hour))
		return err
	})
	if err != nil {
		t.Fatalf("insert V2-029 support case: %v", err)
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: fixture.tenantID, RequestID: fixture.bindRequestID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id, store_id, name, status) VALUES ($1::uuid, $2::uuid, 'V2-029 test store', 'active')`, fixture.tenantID, fixture.storeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status) VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-029 test outlet', 'active')`, fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state,
			  original_filename, declared_content_type, storage_reference_envelope,
			  scan_state, processing_state, uploaded_by_actor_id, created_at, updated_at
			)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'requested',
			        'stock-sheet.csv', 'text/csv', $5, 'not_required', 'not_started', $6::uuid, $7, $7)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.uploadID, []byte("sealed:v1:test"), fixture.actorID, now.Add(-time.Minute))
		return err
	})
	if err != nil {
		t.Fatalf("insert V2-029 upload lineage: %v", err)
	}

	fixture.targetHash = v2029SupportTargetHash(t, ctx, fixture.actorID, fixture.uploadID, fixture.tenantID)
	requesterProofHash := testDigest("v2029-requester-proof:" + fixture.approvalID)
	requester := fixture.requesterAuthContext(now)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, offset+1500, requesterProofHash, requester,
		V2029UploadSupportBindAction, V2029UploadSupportBindCapability, fixture.targetHash, fixture.caseID,
		GeneratedStepUpActions[V2029UploadSupportBindAction].RegistryVersion, now, fixture.approvalID,
		v2029UploadSupportTargetType, fixture.uploadID)
	if mode == v2029UploadSupportApprovalUnrequested {
		return fixture
	}
	approvalStore := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	approvalStore.Now = func() time.Time { return now }
	approvalStore.NewEventID = func() string { return integrationUUID(runID, offset+1900) }
	approval, decision, err := approvalStore.RequestTwoPersonApproval(ctx, fixture.approvalCreateRequestWithTTL(now, approvalTTL))
	if err != nil || !decision.Allowed || approval.Status != TwoPersonApprovalStatusPendingApproval {
		t.Fatalf("request V2-029 support approval: approval=%#v decision=%#v err=%v", approval, decision, err)
	}
	if mode == v2029UploadSupportApprovalPending {
		return fixture
	}
	if mode != v2029UploadSupportApprovalApproved {
		t.Fatalf("unsupported V2-029 support approval fixture mode %q", mode)
	}
	approverProofHash := testDigest("v2029-approver-proof:" + fixture.approvalID)
	approver := fixture.approverAuthContext(now)
	approverTargetHash := twoPersonApprovalTargetHash(t, ctx, fixture.approverID, fixture.approvalID, fixture.tenantID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, offset+1700, approverProofHash, approver,
		StepUpActionTwoPersonApprove, GeneratedStepUpActions[StepUpActionTwoPersonApprove].Capability, approverTargetHash,
		fixture.caseID, GeneratedStepUpActions[StepUpActionTwoPersonApprove].RegistryVersion, now, fixture.approvalID,
		"two_person_approval", fixture.approvalID)
	approvalStore.NewEventID = func() string { return integrationUUID(runID, offset+1901) }
	approval, decision, err = approvalStore.ApproveTwoPersonApproval(ctx, fixture.approvalApproveRequest(t, ctx, now))
	if err != nil || !decision.Allowed || approval.Status != TwoPersonApprovalStatusApproved {
		t.Fatalf("approve V2-029 support approval: approval=%#v decision=%#v err=%v", approval, decision, err)
	}
	return fixture
}

func (fixture v2029UploadSupportFixture) requesterAuthContext(now time.Time) AuthContext {
	return AuthContext{
		ActorID: fixture.actorID, ActorType: ActorTypePlatformMember, TenantID: fixture.tenantID,
		SessionID: "zs_11111111-22222222-33333333-44444444", DeviceBindingID: fixture.requesterDevice,
		AssuranceLevel: AssuranceLevel2, ProofMethods: []ProofMethod{ProofMethodTOTP},
		Capabilities: CapabilitySnapshot{
			ActorID: fixture.actorID, ActorType: ActorTypePlatformMember, TenantID: fixture.tenantID,
			CaseID: fixture.caseID, Capabilities: []string{V2029UploadSupportBindCapability},
			Version: "v2-029-test", LoadedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute),
		},
	}
}

func (fixture v2029UploadSupportFixture) approverAuthContext(now time.Time) AuthContext {
	return AuthContext{
		ActorID: fixture.approverID, ActorType: ActorTypePlatformMember, TenantID: fixture.tenantID,
		SessionID: "zs_55555555-66666666-77777777-88888888", DeviceBindingID: fixture.approverDevice,
		AssuranceLevel: AssuranceLevel2, ProofMethods: []ProofMethod{ProofMethodTOTP},
		Capabilities: CapabilitySnapshot{
			ActorID: fixture.approverID, ActorType: ActorTypePlatformMember, TenantID: fixture.tenantID,
			CaseID: fixture.caseID, Capabilities: []string{CapabilityGovernanceApprovalApprove},
			Version: "v2-029-test", LoadedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute),
		},
	}
}

func (fixture v2029UploadSupportFixture) approvalCreateRequest(now time.Time) TwoPersonApprovalCreateRequest {
	return fixture.approvalCreateRequestWithTTL(now, 10*time.Minute)
}

func (fixture v2029UploadSupportFixture) approvalCreateRequestWithTTL(now time.Time, ttl time.Duration) TwoPersonApprovalCreateRequest {
	action := v2029UploadSupportBindStepUpAction()
	requester := fixture.requesterAuthContext(now)
	proofHash := testDigest("v2029-requester-proof:" + fixture.approvalID)
	return TwoPersonApprovalCreateRequest{
		RequestID: fixture.approvalID, Action: action, TenantID: fixture.tenantID, CaseID: fixture.caseID,
		TargetHash: fixture.targetHash, Requester: requester, RequesterStepUpTokenJTIHash: proofHash,
		RequesterStepUpProof: twoPersonProofBinding(proofHash, action.ActionKey, action.Capability, fixture.targetHash, requester),
		CreatedAt:            now.Add(-time.Minute), ExpiresAt: now.Add(ttl),
	}
}

func (fixture v2029UploadSupportFixture) approvalApproveRequest(t *testing.T, ctx context.Context, now time.Time) TwoPersonApprovalApproveRequest {
	t.Helper()
	approver := fixture.approverAuthContext(now)
	proofHash := testDigest("v2029-approver-proof:" + fixture.approvalID)
	proofTargetHash := twoPersonApprovalTargetHash(t, ctx, fixture.approverID, fixture.approvalID, fixture.tenantID)
	return TwoPersonApprovalApproveRequest{
		RequestID: fixture.approvalID, ExpectedActionKey: V2029UploadSupportBindAction,
		TargetHash: fixture.targetHash, Approver: approver, ApproverStepUpTokenJTIHash: proofHash,
		ApproverStepUpProof: twoPersonProofBinding(proofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, proofTargetHash, approver),
		ApprovedAt:          now,
	}
}

func v2029UploadSupportBindStepUpAction() StepUpAction {
	metadata := GeneratedStepUpActions[V2029UploadSupportBindAction]
	return StepUpAction{
		ActionKey: metadata.ActionKey, OwnerSpecID: metadata.OwnerSpecID, Capability: metadata.Capability,
		AllowedActorTypes: append([]ActorType(nil), metadata.AllowedActorTypes...), ProofPolicy: metadata.ProofPolicy,
		TTLSeconds: metadata.TTLSeconds, TargetBinding: metadata.TargetBinding, TwoPersonPolicy: metadata.TwoPersonPolicy,
		RoutePatterns: append([]string(nil), metadata.RoutePatterns...), AuditEvent: metadata.AuditEvent,
		Enabled: true, EnforcementMode: EnforcementModeEnforce, RegistryVersion: metadata.RegistryVersion,
	}
}

func newV2029UploadSupportTestStore(pool *pgxpool.Pool, now time.Time, writer V2029UploadSupportAuditWriter) *PostgresV2029UploadSupportCaseStore {
	store := NewPostgresV2029UploadSupportCaseStore(pool, targetHashTestPepperProvider(), writer)
	store.Now = func() time.Time { return now }
	return store
}

func v2029SupportTargetHash(t *testing.T, ctx context.Context, actorID string, uploadID string, tenantID string) string {
	t.Helper()
	computed, err := ComputeTargetHash(ctx, targetHashTestPepperProvider(), v2029UploadSupportTarget(actorID, uploadID, tenantID))
	if err != nil {
		t.Fatalf("ComputeTargetHash: %v", err)
	}
	return computed.Value
}

func assertV2029SupportBindingMatchesFixture(t *testing.T, binding V2029UploadSupportCaseBinding, fixture v2029UploadSupportFixture) {
	t.Helper()
	if binding.CaseID != fixture.caseID || binding.TenantID != fixture.tenantID || binding.StoreID != fixture.storeID || binding.OutletID != fixture.outletID || binding.UploadID != fixture.uploadID || binding.BinderActorID != fixture.actorID || binding.ConsumedBindRequestID != fixture.approvalID || binding.ConsumedTargetHash != fixture.targetHash || binding.Status != "active" {
		t.Fatalf("binding = %#v", binding)
	}
}

func assertV2029SupportEventCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, wantSecurity int, wantDomain int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: fixture.bindRequestID, ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		var securityCount, registryConsumedCount, domainCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_security_event WHERE request_id = $1::uuid AND event_name = 'auth.two_person.approved' AND result = 'executed'`, fixture.approvalID).Scan(&securityCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE request_id = $1::uuid AND action = $2`, fixture.bindRequestID, V2029UploadSupportBindAuditAction).Scan(&domainCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_security_event WHERE request_id = $1::uuid AND event_name = 'auth.step_up.consumed'`, fixture.approvalID).Scan(&registryConsumedCount); err != nil {
			return err
		}
		if securityCount != wantSecurity || registryConsumedCount != 0 || domainCount != wantDomain {
			return fmt.Errorf("execution/registry-consumed/domain audit counts = %d/%d/%d, want %d/0/%d", securityCount, registryConsumedCount, domainCount, wantSecurity, wantDomain)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert V2-029 support event counts: %v", err)
	}
}

func assertV2029SupportApprovalLifecycleCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, wantRequested int, wantApproved int, wantProofUse int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: fixture.tenantID, RequestID: fixture.approvalID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := setTwoPersonApprovalLifecycleContext(ctx, tx, twoPersonApprovalLifecycleContext{
			Operation: twoPersonLifecycleOperationRequest, ApprovalActionKey: V2029UploadSupportBindAction,
			RequestID: fixture.approvalID, TargetHash: fixture.targetHash, TenantID: fixture.tenantID,
			CaseID: fixture.caseID, RequiredCapability: V2029UploadSupportBindCapability,
		}); err != nil {
			return err
		}
		var requested, approved, consumed, proofUse int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_security_event WHERE request_id = $1::uuid AND event_name = 'auth.two_person.requested' AND result = 'requested'`, fixture.approvalID).Scan(&requested); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_security_event WHERE request_id = $1::uuid AND event_name = 'auth.two_person.approved' AND result = 'approved'`, fixture.approvalID).Scan(&approved); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_security_event WHERE request_id = $1::uuid AND event_name = 'auth.step_up.consumed'`, fixture.approvalID).Scan(&consumed); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_two_person_approval_proof_use WHERE request_id = $1::uuid`, fixture.approvalID).Scan(&proofUse); err != nil {
			return err
		}
		if requested != wantRequested || approved != wantApproved || consumed != 0 || proofUse != wantProofUse {
			return fmt.Errorf("request/approve/registry-consumed/proof-use counts = %d/%d/%d/%d, want %d/%d/0/%d", requested, approved, consumed, proofUse, wantRequested, wantApproved, wantProofUse)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert V2-029 public approval lifecycle: %v", err)
	}
}

func assertV2029SupportLifecycleReadDenied(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, lifecycle twoPersonApprovalLifecycleContext, actorID string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: fixture.tenantID, RequestID: fixture.approvalID, ActorID: actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := setTwoPersonApprovalLifecycleContext(ctx, tx, lifecycle); err != nil {
			return err
		}
		var approvals, proofs int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_two_person_approval WHERE request_id = $1::uuid`, fixture.approvalID).Scan(&approvals); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_two_person_approval_proof_use WHERE request_id = $1::uuid`, fixture.approvalID).Scan(&proofs); err != nil {
			return err
		}
		if approvals != 0 || proofs != 0 {
			return fmt.Errorf("spoofed lifecycle approval/proof counts = %d/%d", approvals, proofs)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert spoofed V2-029 lifecycle read denied: %v", err)
	}
}

func assertV2029SupportPlatformApprovalDMLDenied(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
	t.Helper()
	directRequestID := integrationUUID(fixture.now.UnixNano(), 9_901)
	err := withV2029SupportPlatformContext(ctx, pool, fixture, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_two_person_approval (
			  request_id, action_key, target_hash, tenant_id, case_id,
			  requester_actor_id, requester_session_id, requester_device_binding_id,
			  requester_step_up_token_jti_hash, status, created_at, expires_at, reason_code
			)
			VALUES ($1::uuid, $2, $3, $4::uuid, $5::uuid, $6::uuid,
			        'zs_11111111-22222222-33333333-44444444', $7::uuid,
			        $8, 'pending_approval', $9, $10, 'none')
		`, directRequestID, V2029UploadSupportBindAction, fixture.targetHash+"x", fixture.tenantID,
			fixture.caseID, fixture.actorID, fixture.requesterDevice,
			testDigest("v2029-direct-platform-proof:"+directRequestID), fixture.now, fixture.now.Add(time.Minute))
		return err
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("direct platform approval insert error = %v, want RLS 42501", err)
	}

	err = withV2029SupportPlatformContext(ctx, pool, fixture, func(ctx context.Context, tx db.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM auth_two_person_approval_proof_use WHERE request_id = $1::uuid`, fixture.approvalID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			return fmt.Errorf("platform proof-use delete affected %d rows", tag.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("direct platform proof-use DML: %v", err)
	}
}

func assertV2029SupportTenantCannotMutateBinding(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: fixture.tenantID, RequestID: fixture.bindRequestID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM upload_support_case_scope WHERE case_id = $1::uuid`, fixture.caseID).Scan(&count); err != nil {
			return err
		}
		updateTag, err := tx.Exec(ctx, `UPDATE upload_support_case_scope SET updated_at = updated_at WHERE case_id = $1::uuid`, fixture.caseID)
		if err != nil {
			return err
		}
		deleteTag, err := tx.Exec(ctx, `DELETE FROM upload_support_case_scope WHERE case_id = $1::uuid`, fixture.caseID)
		if err != nil {
			return err
		}
		if count != 0 || updateTag.RowsAffected() != 0 || deleteTag.RowsAffected() != 0 {
			return fmt.Errorf("ordinary tenant binding select/update/delete = %d/%d/%d", count, updateTag.RowsAffected(), deleteTag.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("ordinary tenant binding isolation: %v", err)
	}
}

func assertV2029SupportResolveContextCannotReadUpload(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: V2029UploadSupportResolveAction,
		RequestID: fixture.resolveRequestID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := setV2029UploadSupportContext(ctx, db.NewV2029Queries(tx), fixture.caseID, fixture.uploadID, ""); err != nil {
			return err
		}
		var rows, envelopeBytes int
		if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(max(octet_length(storage_reference_envelope)), 0) FROM upload_object WHERE upload_id = $1::uuid`, fixture.uploadID).Scan(&rows, &envelopeBytes); err != nil {
			return err
		}
		if rows != 0 || envelopeBytes != 0 {
			return fmt.Errorf("platform resolve direct upload/envelope visibility = %d/%d", rows, envelopeBytes)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("platform resolve upload isolation: %v", err)
	}
}

func assertV2029SupportDomainAuditCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, action string, requestID string, want int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: fixture.tenantID, RequestID: requestID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE request_id = $1::uuid AND action = $2 AND decision = 'allow'`, requestID, action).Scan(&count); err != nil {
			return err
		}
		if count != want {
			return fmt.Errorf("%s allow audit count = %d, want %d", action, count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert V2-029 support audit: %v", err)
	}
}

func assertUploadSupportResolverAudit(t *testing.T, ctx context.Context, pool *pgxpool.Pool, actorID string, requestID string, decision string, want int) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: "v2_029_upload_support_case_resolve",
		RequestID: requestID, ActorID: actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM api_audit_log
			WHERE request_id = $1::uuid
			  AND action = 'authorization.exact_upload_support_case.resolved'
			  AND decision = $2
		`, requestID, decision).Scan(&count); err != nil {
			return err
		}
		if count != want {
			return fmt.Errorf("production support resolver %s audit count = %d, want %d", decision, count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert production support resolver audit: %v", err)
	}
}

func assertV2029SupportNoContextIsolation(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
	t.Helper()
	var bindingCount, uploadCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM upload_support_case_scope WHERE case_id = $1::uuid`, fixture.caseID).Scan(&bindingCount); err != nil {
		t.Fatalf("read support binding without context: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM upload_object WHERE upload_id = $1::uuid`, fixture.uploadID).Scan(&uploadCount); err != nil {
		t.Fatalf("read upload without context: %v", err)
	}
	if bindingCount != 0 || uploadCount != 0 {
		t.Fatalf("pooled no-context binding/upload counts = %d/%d", bindingCount, uploadCount)
	}
}

func readV2029SupportApprovalStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) string {
	t.Helper()
	var status string
	err := withV2029SupportPlatformContext(ctx, pool, fixture, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT status FROM auth_two_person_approval WHERE request_id = $1::uuid`, fixture.approvalID).Scan(&status)
	})
	if err != nil {
		t.Fatalf("read V2-029 support approval status: %v", err)
	}
	return status
}

func countV2029ActiveSupportBindings(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) int {
	t.Helper()
	var count int
	err := withV2029SupportPlatformContext(ctx, pool, fixture, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM upload_support_case_scope WHERE case_id = $1::uuid AND upload_id = $2::uuid`, fixture.caseID, fixture.uploadID).Scan(&count)
	})
	if err != nil {
		t.Fatalf("count V2-029 support bindings: %v", err)
	}
	return count
}

func withV2029SupportPlatformContext(ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, fn func(context.Context, db.Tx) error) error {
	return db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction, RequestID: fixture.bindRequestID, ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		if err := db.NewV2029Queries(tx).SetV2029UploadSupportBindContext(ctx, db.SetV2029UploadSupportBindContextParams{CaseID: fixture.caseID, UploadID: fixture.uploadID, TwoPersonRequestID: fixture.approvalID}); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

func updateV2029SupportCapabilityStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, status string) {
	updateV2029SupportActorCapabilityStatus(t, ctx, pool, fixture, fixture.actorID, V2029UploadSupportBindCapability, status)
}

func updateV2029SupportActorCapabilityStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, actorID string, capability string, status string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction, RequestID: fixture.bindRequestID, ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE auth_actor_capability SET status = $1, revoked_at = CASE WHEN $1 = 'revoked' THEN $2::timestamptz ELSE NULL::timestamptz END WHERE actor_id = $3::uuid AND case_id = $4::uuid AND capability = $5`, status, fixture.now, actorID, fixture.caseID, capability)
		return err
	})
	if err != nil {
		t.Fatalf("update V2-029 support capability: %v", err)
	}
}

func expireV2029SupportActorCapability(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, actorID string, capability string) {
	setV2029SupportActorCapabilityWindow(
		t, ctx, pool, fixture, actorID, capability,
		fixture.now.Add(-2*time.Minute), fixture.now.Add(-time.Minute),
	)
}

func setV2029SupportActorCapabilityWindow(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, actorID string, capability string, grantedAt time.Time, expiresAt time.Time) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction,
		RequestID: fixture.bindRequestID, ActorID: fixture.actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE auth_actor_capability
			SET status = 'active', granted_at = $1, expires_at = $2, revoked_at = NULL
			WHERE actor_id = $3::uuid AND case_id = $4::uuid AND capability = $5
		`, grantedAt, expiresAt, actorID, fixture.caseID, capability)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("expire capability affected %d rows", tag.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("set V2-029 support capability window: %v", err)
	}
}

func deleteV2029SupportCapability(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction, RequestID: fixture.bindRequestID, ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM auth_actor_capability WHERE actor_id = $1::uuid AND case_id = $2::uuid AND capability = $3`, fixture.actorID, fixture.caseID, V2029UploadSupportBindCapability)
		return err
	})
	if err != nil {
		t.Fatalf("delete V2-029 support capability: %v", err)
	}
}

func updateV2029SupportCaseState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2029UploadSupportFixture, status string, expiresAt time.Time) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction, RequestID: fixture.bindRequestID, ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE auth_support_recovery_case
			SET status = $1,
			    expires_at = $2,
			    rolled_back_at = CASE WHEN $1 = 'rolled_back' THEN $4::timestamptz ELSE NULL::timestamptz END,
			    rollback_reason = CASE WHEN $1 = 'rolled_back' THEN 'authority_revoked' ELSE NULL::text END
			WHERE case_id = $3::uuid
		`, status, expiresAt, fixture.caseID, fixture.now)
		return err
	})
	if err != nil {
		t.Fatalf("update V2-029 support case: %v", err)
	}
}

type v2029FailingDomainAuditWriter struct {
	delegate *audit.PostgresWriter
}

func (writer *v2029FailingDomainAuditWriter) WriteSecurityEventTx(ctx context.Context, tx db.Tx, event audit.SecurityEvent) error {
	return writer.delegate.WriteSecurityEventTx(ctx, tx, event)
}

func (writer *v2029FailingDomainAuditWriter) WriteAuditTx(ctx context.Context, tx db.Tx, entry audit.Entry) error {
	if entry.Action == V2029UploadSupportBindAuditAction {
		return errors.New("forced V2-029 domain audit failure")
	}
	return writer.delegate.WriteAuditTx(ctx, tx, entry)
}

func assertV2029NoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func assertV2029CheckViolation(t *testing.T, err error, operation string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("%s error = %v, want check violation 23514", operation, err)
	}
}
