package authstepup

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	testSessionActorID  = "11111111-1111-4111-8111-111111111111"
	testSessionTenantID = "22222222-2222-4222-8222-222222222222"
	testSessionDeviceID = "33333333-3333-4333-8333-333333333333"
	testSessionZapnaID  = "zs_33333333-33334333-83333333-33333333"
	testTargetActorID   = "55555555-5555-4555-8555-555555555555"
	testSupportCaseID   = "66666666-6666-4666-8666-666666666666"
	testTargetTenantID  = "77777777-7777-4777-8777-777777777777"
)

func TestLogoutRevokesKratosAndLocalStateOnceOnExactReplay(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	revoker := service.KratosRevoker.(*fakeKratosSessionRevoker)

	first, err := service.Logout(context.Background(), validLogoutRequest())
	if err != nil {
		t.Fatalf("first Logout error = %v", err)
	}
	if first.Replayed {
		t.Fatalf("first logout unexpectedly replayed")
	}
	if revoker.currentCalls.Load() != 1 || localStore.logoutCalls.Load() != 1 {
		t.Fatalf("revocation calls current=%d local=%d, want one each", revoker.currentCalls.Load(), localStore.logoutCalls.Load())
	}
	if localStore.lastLogout.SessionID == "" || localStore.lastLogout.DeviceBindingID != testSessionDeviceID {
		t.Fatalf("local logout context = %#v", localStore.lastLogout)
	}

	replayReq := validLogoutRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333339"
	replay, err := service.Logout(context.Background(), replayReq)
	if err != nil {
		t.Fatalf("replay Logout error = %v", err)
	}
	if !replay.Replayed {
		t.Fatalf("replay result = %#v, want replayed", replay)
	}
	if revoker.currentCalls.Load() != 1 || localStore.logoutCalls.Load() != 1 {
		t.Fatalf("exact replay duplicated side effects current=%d local=%d", revoker.currentCalls.Load(), localStore.logoutCalls.Load())
	}
}

func TestLogoutKratosFailureDoesNotMutateLocalStateAndReplaysProblem(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	revoker := service.KratosRevoker.(*fakeKratosSessionRevoker)
	revoker.err = errors.New("kratos revoke unavailable")

	_, err := service.Logout(context.Background(), validLogoutRequest())
	if problem := SessionProblemFromError(err); problem.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("first logout failure problem = %#v, err=%v", problem, err)
	}
	if localStore.logoutCalls.Load() != 0 {
		t.Fatalf("local cleanup calls = %d, want 0 when provider revoke fails first", localStore.logoutCalls.Load())
	}

	replayReq := validLogoutRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333343"
	_, err = service.Logout(context.Background(), replayReq)
	if problem := SessionProblemFromError(err); problem.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("replayed logout failure problem = %#v, err=%v", problem, err)
	}
	if localStore.logoutCalls.Load() != 0 {
		t.Fatalf("replayed provider failure mutated local cleanup: %d", localStore.logoutCalls.Load())
	}
}

func TestLogoutIdempotencyConflictTenantSeparationAndConcurrentDuplicates(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	sharedStore := idempotency.NewMemoryStore()
	service, resolver, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	service.IdempotencyStore = sharedStore
	concreteAdapterContextForTest(t, service).IdempotencyStore = sharedStore

	if _, err := service.Logout(context.Background(), validLogoutRequest()); err != nil {
		t.Fatalf("first Logout error = %v", err)
	}

	conflict := validLogoutRequest()
	conflict.Body = []byte(`{"reason":"risk_recheck"}`)
	conflict.Reason = "risk_recheck"
	_, err := service.Logout(context.Background(), conflict)
	if problem := SessionProblemFromError(err); problem.Code != "idempotency.key_reuse" {
		t.Fatalf("conflict problem = %#v, err=%v", problem, err)
	}

	tenantB := validResolvedSessionEvidence(now)
	tenantB.TenantID = "77777777-7777-4777-8777-777777777777"
	tenantB.DeviceBindingID = "88888888-8888-4888-8888-888888888888"
	tenantB.Evidence.RawKratosSessionID = "kratos-session-raw-tenant-b"
	resolver.resolved = tenantB
	tenantReq := validLogoutRequest()
	tenantReq.RawSessionEvidence = "Bearer tenant-b"
	tenantReq.IdempotencyKey = "logout-key-026"
	if _, err := service.Logout(context.Background(), tenantReq); err != nil {
		t.Fatalf("same idempotency key under another tenant should be isolated: %v", err)
	}

	concurrent, _, concurrentLocalStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	var wg sync.WaitGroup
	var acceptable atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := concurrent.Logout(context.Background(), LogoutRequest{
				Method:             "POST",
				Path:               "/v1/auth/logout",
				Body:               []byte(`{"reason":"user_logout"}`),
				Reason:             "user_logout",
				RequestID:          "33333333-3333-4333-8333-333333333340",
				IdempotencyKey:     "logout-concurrent-key-026",
				RawSessionEvidence: "Bearer kratos-session-proof",
			})
			if err == nil || SessionProblemFromError(err).Code == "idempotency.in_progress" {
				acceptable.Add(1)
				return
			}
			t.Errorf("unexpected concurrent logout error = %v", err)
		}()
	}
	wg.Wait()
	if acceptable.Load() != 20 {
		t.Fatalf("acceptable concurrent outcomes = %d, want 20", acceptable.Load())
	}
	if concurrentLocalStore.logoutCalls.Load() != 1 {
		t.Fatalf("concurrent duplicate logout local side effects = %d, want 1", concurrentLocalStore.logoutCalls.Load())
	}
}

func TestLogoutAllExactReplayConflictTenantSeparationAndConcurrentDuplicates(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	sharedStore := idempotency.NewMemoryStore()
	service, resolver, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	service.IdempotencyStore = sharedStore
	concreteAdapterContextForTest(t, service).IdempotencyStore = sharedStore

	first, err := service.LogoutAll(context.Background(), validLogoutAllOwnRequest())
	if err != nil {
		t.Fatalf("first LogoutAll error = %v", err)
	}
	replayReq := validLogoutAllOwnRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333344"
	replay, err := service.LogoutAll(context.Background(), replayReq)
	if err != nil {
		t.Fatalf("replay LogoutAll error = %v", err)
	}
	if !replay.Replayed || len(replay.RevokedSessionIDs) != len(first.RevokedSessionIDs) {
		t.Fatalf("replay response = %#v, first = %#v", replay, first)
	}
	if localStore.logoutAllCalls.Load() != 1 {
		t.Fatalf("exact replay duplicated logout-all side effects: %d", localStore.logoutAllCalls.Load())
	}

	conflict := validLogoutAllOwnRequest()
	conflict.Body = []byte(`{"scope":"own_actor","reason":"risk_recheck"}`)
	conflict.Reason = "risk_recheck"
	_, err = service.LogoutAll(context.Background(), conflict)
	if problem := SessionProblemFromError(err); problem.Code != "idempotency.key_reuse" {
		t.Fatalf("conflict problem = %#v, err=%v", problem, err)
	}

	tenantB := validResolvedSessionEvidence(now)
	tenantB.TenantID = "77777777-7777-4777-8777-777777777777"
	tenantB.DeviceBindingID = "88888888-8888-4888-8888-888888888888"
	tenantB.Evidence.RawKratosSessionID = "kratos-session-raw-tenant-b"
	resolver.resolved = tenantB
	tenantReq := validLogoutAllOwnRequest()
	tenantReq.RawSessionEvidence = "Bearer tenant-b"
	tenantReq.IdempotencyKey = "logout-all-own-key-026"
	if _, err := service.LogoutAll(context.Background(), tenantReq); err != nil {
		t.Fatalf("same logout-all idempotency key under another tenant should be isolated: %v", err)
	}

	concurrent, _, concurrentLocalStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	var wg sync.WaitGroup
	var acceptable atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			request := validLogoutAllOwnRequest()
			request.IdempotencyKey = "logout-all-concurrent-key-026"
			request.RequestID = "33333333-3333-4333-8333-333333333345"
			_, err := concurrent.LogoutAll(context.Background(), request)
			if err == nil || SessionProblemFromError(err).Code == "idempotency.in_progress" {
				acceptable.Add(1)
				return
			}
			t.Errorf("unexpected concurrent logout-all error = %v", err)
		}()
	}
	wg.Wait()
	if acceptable.Load() != 20 {
		t.Fatalf("acceptable concurrent outcomes = %d, want 20", acceptable.Load())
	}
	if concurrentLocalStore.logoutAllCalls.Load() != 1 {
		t.Fatalf("concurrent duplicate logout-all local side effects = %d, want 1", concurrentLocalStore.logoutAllCalls.Load())
	}
}

func TestLogoutFailsClosedWhenAuditUnavailable(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	service.AuditWriter = &audit.MemoryWriter{Err: errors.New("audit sink down")}

	_, err := service.Logout(context.Background(), validLogoutRequest())
	if problem := SessionProblemFromError(err); problem.Code != "auth.audit_unavailable" {
		t.Fatalf("problem = %#v, err=%v", problem, err)
	}
	if service.KratosRevoker.(*fakeKratosSessionRevoker).currentCalls.Load() != 0 {
		t.Fatalf("logout mutated Kratos before required audit was persisted")
	}

	replayReq := validLogoutRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333341"
	_, err = service.Logout(context.Background(), replayReq)
	if problem := SessionProblemFromError(err); problem.Code != "auth.audit_unavailable" {
		t.Fatalf("replayed audit failure problem = %#v, err=%v", problem, err)
	}
	if service.KratosRevoker.(*fakeKratosSessionRevoker).currentCalls.Load() != 0 {
		t.Fatalf("replayed failed logout mutated Kratos")
	}
}

func TestLogoutAllOwnActorRequiresStepUpWhenMultipleActiveDevices(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	localStore.activeDeviceCount = 2
	service.StepUpProofVerifier = fixedStepUpVerifier{allowed: false}

	_, err := service.LogoutAll(context.Background(), validLogoutAllOwnRequest())
	if problem := SessionProblemFromError(err); problem.Code != "auth.step_up_required" {
		t.Fatalf("problem = %#v, err=%v", problem, err)
	}
	if localStore.logoutAllCalls.Load() != 0 {
		t.Fatalf("logout-all ran without required step-up proof")
	}
}

func TestLogoutAllSupportTargetRequiresCaseCapabilityStaffProofAndAudit(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"auth.session.revoke_any"},
		LoadedAt:     now,
	})
	allowSupportTargetCase(service, now)
	localStore.logoutAllResult = LogoutAllResult{
		RevokedSessionIDs:        []string{"zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"},
		AlreadyRevokedSessionIDs: []string{"zs_eeeeeeee-ffffffff-00000000-11111111"},
	}
	service.StepUpProofVerifier = fixedStepUpVerifier{allowed: true}

	missingCase := validLogoutAllSupportRequest()
	missingCase.CaseID = nil
	missingCase.IdempotencyKey = "logout-all-support-missing-case-key-026"
	_, err := service.LogoutAll(context.Background(), missingCase)
	if problem := SessionProblemFromError(err); problem.Code != "auth.case_required" {
		t.Fatalf("missing case problem = %#v, err=%v", problem, err)
	}

	noCapabilityService, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	denySupportTargetCase(noCapabilityService, now)
	noCapabilityService.StepUpProofVerifier = fixedStepUpVerifier{allowed: true}
	_, err = noCapabilityService.LogoutAll(context.Background(), validLogoutAllSupportRequest())
	if problem := SessionProblemFromError(err); problem.Code != "auth.capability_denied" {
		t.Fatalf("capability problem = %#v, err=%v", problem, err)
	}

	response, err := service.LogoutAll(context.Background(), validLogoutAllSupportRequest())
	if err != nil {
		t.Fatalf("support LogoutAll error = %v", err)
	}
	if len(response.RevokedSessionIDs) != 1 || len(response.AlreadyRevokedSessionIDs) != 1 {
		t.Fatalf("logout-all response = %#v", response)
	}
	if localStore.lastLogoutAll.ActionKey != StepUpActionSessionRevokeAny || localStore.lastLogoutAll.CaseID != testSupportCaseID {
		t.Fatalf("support logout-all input = %#v", localStore.lastLogoutAll)
	}
	if localStore.lastLogoutAll.TenantID != testTargetTenantID {
		t.Fatalf("support logout-all target tenant = %q, want case-authorized target tenant %q", localStore.lastLogoutAll.TenantID, testTargetTenantID)
	}
	auditWriter := service.AuditWriter.(*audit.MemoryWriter)
	if len(auditWriter.Entries) == 0 {
		t.Fatalf("support logout-all did not write audit")
	}
	if auditWriter.Entries[len(auditWriter.Entries)-1].TenantID != testTargetTenantID {
		t.Fatalf("support logout-all audit tenant = %q, want case-authorized target tenant %q", auditWriter.Entries[len(auditWriter.Entries)-1].TenantID, testTargetTenantID)
	}
}

func TestLogoutAllStepUpReplayDoesNotReverifyProofOrDuplicateRevocation(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"auth.session.revoke_any"},
		LoadedAt:     now,
	})
	allowSupportTargetCase(service, now)
	proof := &countingStepUpVerifier{allowed: true}
	service.StepUpProofVerifier = proof
	service.ProtectedRouteGuard.TokenConsumer = proof

	if _, err := service.LogoutAll(context.Background(), validLogoutAllSupportRequest()); err != nil {
		t.Fatalf("first support LogoutAll error = %v", err)
	}
	replayReq := validLogoutAllSupportRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333346"
	replay, err := service.LogoutAll(context.Background(), replayReq)
	if err != nil {
		t.Fatalf("support LogoutAll replay error = %v", err)
	}
	if !replay.Replayed {
		t.Fatalf("support logout-all replay = %#v, want replayed", replay)
	}
	if proof.calls.Load() != 1 {
		t.Fatalf("exact replay re-verified step-up proof %d times, want 1", proof.calls.Load())
	}
	if localStore.logoutAllCalls.Load() != 1 || service.KratosRevoker.(*fakeKratosSessionRevoker).actorCalls.Load() != 1 {
		t.Fatalf("replay duplicated support logout-all side effects local=%d kratos=%d", localStore.logoutAllCalls.Load(), service.KratosRevoker.(*fakeKratosSessionRevoker).actorCalls.Load())
	}
}

func TestLogoutAllSupportTargetRequiresCaseTargetAuthorizationBeforeProofAndRevocation(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"auth.session.revoke_any"},
		LoadedAt:     now,
	})
	denySupportTargetCase(service, now)
	proof := &countingStepUpVerifier{allowed: true}
	service.StepUpProofVerifier = proof
	service.ProtectedRouteGuard.TokenConsumer = proof

	_, err := service.LogoutAll(context.Background(), validLogoutAllSupportRequest())
	if problem := SessionProblemFromError(err); problem.Code != "auth.capability_denied" {
		t.Fatalf("support target authorization problem = %#v, err=%v", problem, err)
	}
	if proof.calls.Load() != 0 {
		t.Fatalf("case target denial verified proof before authorization: %d", proof.calls.Load())
	}
	if localStore.logoutAllCalls.Load() != 0 || service.KratosRevoker.(*fakeKratosSessionRevoker).actorCalls.Load() != 0 {
		t.Fatalf("case target denial mutated local=%d kratos=%d", localStore.logoutAllCalls.Load(), service.KratosRevoker.(*fakeKratosSessionRevoker).actorCalls.Load())
	}
}

func TestLogoutAllConsumesStepUpBeforeDownstreamFailureAndRejectsTokenReplay(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"auth.session.revoke_any"},
		LoadedAt:     now,
	})
	allowSupportTargetCase(service, now)
	consumer := &singleUseStepUpConsumer{}
	service.ProtectedRouteGuard.TokenConsumer = consumer
	revoker := service.KratosRevoker.(*fakeKratosSessionRevoker)
	localStore.err = errors.New("local session store unavailable after consume")

	firstRequest := validLogoutAllSupportRequest()
	_, err := service.LogoutAll(context.Background(), firstRequest)
	if problem := SessionProblemFromError(err); problem.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("first downstream failure problem = %#v, err=%v", problem, err)
	}
	if consumer.calls.Load() != 1 {
		t.Fatalf("first request token consume calls = %d, want 1", consumer.calls.Load())
	}
	if revoker.actorCalls.Load() != 1 {
		t.Fatalf("first request Kratos revocations = %d, want downstream failure after consume", revoker.actorCalls.Load())
	}
	if localStore.logoutAllCalls.Load() != 0 {
		t.Fatalf("first request mutated local sessions after downstream Kratos failure: %d", localStore.logoutAllCalls.Load())
	}

	secondRequest := validLogoutAllSupportRequest()
	secondRequest.StepUpToken = firstRequest.StepUpToken
	secondRequest.IdempotencyKey = "logout-all-support-retry-new-key-026"
	secondRequest.RequestID = "33333333-3333-4333-8333-333333333347"
	_, err = service.LogoutAll(context.Background(), secondRequest)
	if problem := SessionProblemFromError(err); problem.Code != CodeStepUpTokenConsumed {
		t.Fatalf("second consumed-token problem = %#v, err=%v", problem, err)
	}
	if consumer.calls.Load() != 2 {
		t.Fatalf("second request token consume calls = %d, want 2", consumer.calls.Load())
	}
	if revoker.actorCalls.Load() != 1 || localStore.logoutAllCalls.Load() != 0 {
		t.Fatalf("consumed-token replay reached downstream side effects kratos=%d local=%d", revoker.actorCalls.Load(), localStore.logoutAllCalls.Load())
	}
}

func TestLogoutAllPostBeginFailureReplaysProblemWithoutDuplicateRevocation(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"auth.session.revoke_any"},
		LoadedAt:     now,
	})
	allowSupportTargetCase(service, now)
	service.StepUpProofVerifier = fixedStepUpVerifier{allowed: true}
	localStore.err = errors.New("local session store down")
	revoker := service.KratosRevoker.(*fakeKratosSessionRevoker)

	_, err := service.LogoutAll(context.Background(), validLogoutAllSupportRequest())
	if problem := SessionProblemFromError(err); problem.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("first logout-all failure problem = %#v, err=%v", problem, err)
	}
	if revoker.actorCalls.Load() != 1 {
		t.Fatalf("first logout-all Kratos revocations = %d, want 1 before local failure is recorded", revoker.actorCalls.Load())
	}

	replayReq := validLogoutAllSupportRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333342"
	_, err = service.LogoutAll(context.Background(), replayReq)
	if problem := SessionProblemFromError(err); problem.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("replayed logout-all failure problem = %#v, err=%v", problem, err)
	}
	if revoker.actorCalls.Load() != 1 {
		t.Fatalf("replayed failed logout-all duplicated Kratos revocation: %d", revoker.actorCalls.Load())
	}
}

func validLogoutRequest() LogoutRequest {
	return LogoutRequest{
		Method:             "POST",
		Path:               "/v1/auth/logout",
		Body:               []byte(`{"reason":"user_logout"}`),
		Reason:             "user_logout",
		RequestID:          "33333333-3333-4333-8333-333333333338",
		IdempotencyKey:     "logout-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}

func validLogoutAllOwnRequest() LogoutAllRequest {
	return LogoutAllRequest{
		Method:             "POST",
		Path:               "/v1/auth/logout-all",
		Body:               []byte(`{"scope":"own_actor","reason":"user_requested"}`),
		Scope:              LogoutAllScopeOwnActor,
		Reason:             "user_requested",
		RequestID:          "33333333-3333-4333-8333-333333333341",
		IdempotencyKey:     "logout-all-own-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}

func validLogoutAllSupportRequest() LogoutAllRequest {
	caseID := testSupportCaseID
	targetActorID := testTargetActorID
	return LogoutAllRequest{
		Method:             "POST",
		Path:               "/v1/auth/logout-all",
		Body:               []byte(`{"scope":"target_actor","target_actor_id":"55555555-5555-4555-8555-555555555555","case_id":"66666666-6666-4666-8666-666666666666","reason":"support_case_revocation"}`),
		Scope:              LogoutAllScopeTargetActor,
		TargetActorID:      &targetActorID,
		CaseID:             &caseID,
		Reason:             "support_case_revocation",
		StepUpToken:        sessionCaseStepUpToken(StepUpActionSessionRevokeAny, CapabilityAuthSessionRevokeAny, testSessionActorID, testSupportCaseID),
		RequestID:          "33333333-3333-4333-8333-333333333342",
		IdempotencyKey:     "logout-all-support-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}

func testSessionService(t *testing.T, now time.Time, capabilities CapabilitySnapshot) (*SessionService, *fakeSessionEvidenceResolver, *fakeLocalSessionStore) {
	t.Helper()

	if capabilities.ActorID == "" {
		capabilities = CapabilitySnapshot{
			ActorID:      testSessionActorID,
			ActorType:    ActorTypeCustomer,
			TenantID:     testSessionTenantID,
			Version:      "test",
			Capabilities: []string{"customer.account.read"},
			LoadedAt:     now,
		}
	}
	resolved := validResolvedSessionEvidence(now)
	if capabilities.ActorType == ActorTypePlatformMember && capabilities.TenantID == "" {
		capabilities.TenantID = db.PlatformTenantID
	}
	resolved.TenantID = capabilities.TenantID
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: capabilities.ActorID, ActorType: capabilities.ActorType},
		device: DevicePosture{
			DeviceBindingID: resolved.DeviceBindingID,
			Trusted:         true,
		},
		capabilities: capabilities,
	}
	resolver := &fakeSessionEvidenceResolver{resolved: resolved}
	localStore := &fakeLocalSessionStore{
		activeDeviceCount: 1,
		logoutAllResult: LogoutAllResult{
			RevokedSessionIDs: []string{"zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"},
		},
	}
	idemStore := idempotency.NewMemoryStore()
	targetLoader := sessionTestTargetLoader(capabilities.ActorID)
	service := &SessionService{
		AdapterContext:      testAdapterContextService(t, store, &audit.MemorySecurityEventWriter{}, now),
		EvidenceResolver:    resolver,
		IdempotencyStore:    idemStore,
		AuditWriter:         &audit.MemoryWriter{},
		KratosRevoker:       &fakeKratosSessionRevoker{},
		LocalSessionStore:   localStore,
		TargetLoader:        &targetLoader,
		ProtectedRouteGuard: sessionTestProtectedRouteGuard(&targetLoader, fixedStepUpVerifier{allowed: true}, now),
		StepUpProofVerifier: fixedStepUpVerifier{allowed: true},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "44444444-4444-4444-8444-444444444444" },
	}
	concreteAdapterContextForTest(t, service).IdempotencyStore = idemStore
	return service, resolver, localStore
}

func concreteAdapterContextForTest(t *testing.T, service *SessionService) *AdapterContextService {
	t.Helper()
	adapter, ok := service.AdapterContext.(*AdapterContextService)
	if !ok {
		t.Fatalf("test fixture AdapterContext = %T, want *AdapterContextService", service.AdapterContext)
	}
	return adapter
}

func allowSupportTargetCase(service *SessionService, now time.Time) {
	allowSupportSessionTargetCase(service, now, CapabilityAuthSessionRevokeAny)
}

func allowSupportSessionTargetCase(service *SessionService, now time.Time, capability string) {
	loader := NewTargetLoader(TargetSources{
		Cases: fakeCaseTargets{byID: map[string]PlatformCaseTarget{
			testSupportCaseID: {
				CaseID:           testSupportCaseID,
				AssignedActorIDs: []string{testSessionActorID},
				AuthorizedTargets: []CaseAuthorizedTarget{
					{TargetType: "actor", TargetID: testTargetActorID, TenantID: testTargetTenantID},
				},
				Exists:    true,
				ExpiresAt: now.Add(time.Hour),
			},
		}},
		Capabilities: fakeTargetCapabilities{
			caseCapabilities: map[string]bool{testSessionActorID + "|" + testSupportCaseID + "|" + capability: true},
		},
	})
	service.TargetLoader = &loader
	if service.ProtectedRouteGuard != nil {
		service.ProtectedRouteGuard.TargetLoader = &loader
	}
}

func denySupportTargetCase(service *SessionService, now time.Time) {
	loader := NewTargetLoader(TargetSources{
		Cases: fakeCaseTargets{byID: map[string]PlatformCaseTarget{
			testSupportCaseID: {
				CaseID:           testSupportCaseID,
				AssignedActorIDs: []string{testSessionActorID},
				AuthorizedTargets: []CaseAuthorizedTarget{
					{TargetType: "actor", TargetID: "99999999-9999-4999-8999-999999999999"},
				},
				Exists:    true,
				ExpiresAt: now.Add(time.Hour),
			},
		}},
		Capabilities: fakeTargetCapabilities{
			caseCapabilities: map[string]bool{},
		},
	})
	service.TargetLoader = &loader
	if service.ProtectedRouteGuard != nil {
		service.ProtectedRouteGuard.TargetLoader = &loader
	}
}

func validResolvedSessionEvidence(now time.Time) ResolvedSessionEvidence {
	return ResolvedSessionEvidence{
		TenantID:        testSessionTenantID,
		DeviceBindingID: testSessionDeviceID,
		Evidence: KratosEvidence{
			KratosIdentityID:   "kratos-identity-026",
			RawKratosSessionID: "kratos-session-raw-026",
			AssuranceLevel:     AssuranceLevel2,
			AuthTime:           now.Add(-20 * time.Minute),
			AuthenticatedAt:    now.Add(-10 * time.Minute),
			ExpiresAt:          now.Add(30 * time.Minute),
			ActiveMethods:      []ProofMethod{ProofMethodPassword, ProofMethodOTP},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		},
	}
}

type fakeSessionEvidenceResolver struct {
	resolved ResolvedSessionEvidence
	err      error
}

func (r *fakeSessionEvidenceResolver) ResolveSessionEvidence(context.Context, SessionEvidenceRequest) (ResolvedSessionEvidence, error) {
	if r.err != nil {
		return ResolvedSessionEvidence{}, r.err
	}
	return r.resolved, nil
}

type fakeKratosSessionRevoker struct {
	currentCalls atomic.Int64
	actorCalls   atomic.Int64
	sessionCalls atomic.Int64
	err          error
	lastSession  KratosSessionRevocation
}

func (r *fakeKratosSessionRevoker) RevokeCurrentSession(context.Context, KratosCurrentSessionRevocation) error {
	if r.err != nil {
		return r.err
	}
	r.currentCalls.Add(1)
	return nil
}

func (r *fakeKratosSessionRevoker) RevokeActorSessions(context.Context, KratosActorSessionRevocation) error {
	if r.err != nil {
		return r.err
	}
	r.actorCalls.Add(1)
	return nil
}

func (r *fakeKratosSessionRevoker) RevokeSession(_ context.Context, mutation KratosSessionRevocation) error {
	if r.err != nil {
		return r.err
	}
	r.sessionCalls.Add(1)
	r.lastSession = mutation
	return nil
}

type fakeLocalSessionStore struct {
	logoutCalls         atomic.Int64
	logoutAllCalls      atomic.Int64
	listCalls           atomic.Int64
	lookupCalls         atomic.Int64
	revokeSessionCalls  atomic.Int64
	activeDeviceCount   int
	logoutAllResult     LogoutAllResult
	revokeSessionResult SessionRevokeResult
	sessions            []SessionRecord
	lastLogout          LogoutMutation
	lastLogoutAll       LogoutAllMutation
	lastList            SessionListQuery
	lastLookup          SessionLookupQuery
	lastRevoke          SessionRevokeMutation
	err                 error
}

func (s *fakeLocalSessionStore) RevokeCurrentSession(_ context.Context, mutation LogoutMutation) error {
	if s.err != nil {
		return s.err
	}
	s.logoutCalls.Add(1)
	s.lastLogout = mutation
	return nil
}

func (s *fakeLocalSessionStore) ActiveDeviceCount(context.Context, ActorBinding, string) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	return s.activeDeviceCount, nil
}

func (s *fakeLocalSessionStore) RevokeActorSessions(_ context.Context, mutation LogoutAllMutation) (LogoutAllResult, error) {
	if s.err != nil {
		return LogoutAllResult{}, s.err
	}
	s.logoutAllCalls.Add(1)
	s.lastLogoutAll = mutation
	return s.logoutAllResult, nil
}

func (s *fakeLocalSessionStore) ListSessions(_ context.Context, query SessionListQuery) ([]SessionRecord, error) {
	if s.err != nil {
		return nil, s.err
	}
	s.listCalls.Add(1)
	s.lastList = query
	result := make([]SessionRecord, 0, len(s.sessions))
	for _, session := range s.sessions {
		if session.ActorID == query.TargetActorID {
			result = append(result, session)
		}
	}
	return result, nil
}

func (s *fakeLocalSessionStore) LookupSession(_ context.Context, query SessionLookupQuery) (SessionRecord, error) {
	if s.err != nil {
		return SessionRecord{}, s.err
	}
	s.lookupCalls.Add(1)
	s.lastLookup = query
	for _, session := range s.sessions {
		if query.ActorID != "" && session.ActorID != query.ActorID {
			continue
		}
		if query.TenantID != "" && session.TenantID != "" && session.TenantID != query.TenantID {
			continue
		}
		if session.SessionID == query.SessionID {
			return session, nil
		}
	}
	return SessionRecord{}, ErrDeviceBindingNotFound
}

func (s *fakeLocalSessionStore) RevokeSession(_ context.Context, mutation SessionRevokeMutation) (SessionRevokeResult, error) {
	if s.err != nil {
		return SessionRevokeResult{}, s.err
	}
	s.revokeSessionCalls.Add(1)
	s.lastRevoke = mutation
	if s.revokeSessionResult.SessionID != "" {
		return s.revokeSessionResult, nil
	}
	return SessionRevokeResult{
		SessionID:      mutation.Session.SessionID,
		Status:         "revoked",
		RevokedAt:      mutation.RevokedAt,
		AlreadyRevoked: mutation.Session.Status == "revoked",
	}, nil
}

func testSessionRecord(actorID string, tenantID string, deviceBindingID string, status string, now time.Time, current bool) SessionRecord {
	return SessionRecord{
		SessionID:       zapnaSessionIDFromLocalBinding(deviceBindingID),
		DeviceBindingID: deviceBindingID,
		ClientSurface:   "customer_app",
		Status:          status,
		RiskLevel:       "low",
		CreatedAt:       now.Add(-2 * time.Hour).UTC(),
		LastSeenAt:      now.UTC(),
		ExpiresAt:       now.Add(30 * time.Minute).UTC(),
		Current:         current,
		ActorID:         actorID,
		TenantID:        tenantID,
	}
}

type fixedStepUpVerifier struct {
	allowed bool
	err     error
}

func (v fixedStepUpVerifier) VerifyStepUpProof(context.Context, StepUpProofRequest) (AuthorizationDecision, error) {
	if v.err != nil {
		return AuthorizationDecision{}, v.err
	}
	if !v.allowed {
		return denyAuthorization(CodeStepUpRequired, DenialReasonStepUpRequired, AuditEventProtectedActionDenied, nil), nil
	}
	return allowAuthorization(AuditEventProtectedActionAllowed, nil), nil
}

func (v fixedStepUpVerifier) ConsumeStepUpToken(ctx context.Context, request StepUpTokenConsumeRequest) (AuthorizationDecision, error) {
	return v.VerifyStepUpProof(ctx, request.Proof)
}

type countingStepUpVerifier struct {
	allowed bool
	err     error
	calls   atomic.Int64
	last    StepUpProofRequest
}

func (v *countingStepUpVerifier) VerifyStepUpProof(ctx context.Context, request StepUpProofRequest) (AuthorizationDecision, error) {
	v.calls.Add(1)
	v.last = request
	return fixedStepUpVerifier{allowed: v.allowed, err: v.err}.VerifyStepUpProof(ctx, request)
}

func (v *countingStepUpVerifier) ConsumeStepUpToken(ctx context.Context, request StepUpTokenConsumeRequest) (AuthorizationDecision, error) {
	return v.VerifyStepUpProof(ctx, request.Proof)
}

type singleUseStepUpConsumer struct {
	calls atomic.Int64
}

func (c *singleUseStepUpConsumer) ConsumeStepUpToken(context.Context, StepUpTokenConsumeRequest) (AuthorizationDecision, error) {
	if c.calls.Add(1) == 1 {
		return allowAuthorization(AuditEventProtectedActionAllowed, nil), nil
	}
	return stepUpProofDenied(CodeStepUpTokenConsumed, "token_consumed"), nil
}

func sessionTestProtectedRouteGuard(loader *TargetLoader, consumer StepUpTokenConsumer, now time.Time) *ProtectedRouteGuard {
	return &ProtectedRouteGuard{
		Registry:            sessionStepUpRegistry{},
		TargetLoader:        loader,
		PepperProvider:      targetHashTestPepperProvider(),
		TokenConsumer:       consumer,
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee" },
	}
}

func sessionTestTargetLoader(actorID string) TargetLoader {
	if actorID == "" {
		actorID = testSessionActorID
	}
	return NewTargetLoader(TargetSources{
		Actors: fakeActorTargets{byID: map[string]ActorTarget{
			actorID:            {ActorID: actorID, Exists: true},
			testSessionActorID: {ActorID: testSessionActorID, Exists: true},
			testTargetActorID:  {ActorID: testTargetActorID, Exists: true},
		}},
	})
}

type sessionStepUpRegistry struct{}

func (sessionStepUpRegistry) LookupStepUpAction(_ context.Context, actionKey string) (StepUpAction, AuthorizationDecision, error) {
	switch actionKey {
	case StepUpActionSessionLogoutAll:
		return StepUpAction{
			ActionKey:         StepUpActionSessionLogoutAll,
			OwnerSpecID:       "V2-026",
			Capability:        CapabilityAuthSessionLogoutAllOwn,
			AllowedActorTypes: []ActorType{ActorTypeCustomer, ActorTypeTenantMember, ActorTypePlatformMember},
			ProofPolicy:       ProofPolicyCustomerOrStaffStrong,
			TTLSeconds:        120,
			TargetBinding:     TargetBindingActor,
			TwoPersonPolicy:   TwoPersonPolicyNotRequired,
			RoutePatterns:     []string{"POST /v1/auth/logout-all", "DELETE /v1/auth/sessions/{session_id}"},
			AuditEvent:        string(EventAuthStepUpDenied),
			Enabled:           true,
			EnforcementMode:   EnforcementModeEnforce,
			RegistryVersion:   7,
		}, allowAuthorization(AuditEventProtectedActionAllowed, nil), nil
	case StepUpActionSessionReadAny:
		return StepUpAction{
			ActionKey:         StepUpActionSessionReadAny,
			OwnerSpecID:       "V2-026",
			Capability:        CapabilityAuthSessionReadAny,
			AllowedActorTypes: []ActorType{ActorTypePlatformMember},
			ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
			TTLSeconds:        120,
			TargetBinding:     TargetBindingCase,
			TwoPersonPolicy:   TwoPersonPolicyNotRequired,
			RoutePatterns:     []string{"GET /v1/auth/sessions"},
			AuditEvent:        string(EventAuthStepUpDenied),
			Enabled:           true,
			EnforcementMode:   EnforcementModeEnforce,
			RegistryVersion:   7,
		}, allowAuthorization(AuditEventProtectedActionAllowed, nil), nil
	case StepUpActionSessionRevokeAny:
		return StepUpAction{
			ActionKey:         StepUpActionSessionRevokeAny,
			OwnerSpecID:       "V2-026",
			Capability:        CapabilityAuthSessionRevokeAny,
			AllowedActorTypes: []ActorType{ActorTypePlatformMember},
			ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
			TTLSeconds:        120,
			TargetBinding:     TargetBindingCase,
			TwoPersonPolicy:   TwoPersonPolicyNotRequired,
			RoutePatterns:     []string{"DELETE /v1/auth/sessions/{session_id}", "POST /v1/auth/logout-all"},
			AuditEvent:        string(EventAuthStepUpDenied),
			Enabled:           true,
			EnforcementMode:   EnforcementModeEnforce,
			RegistryVersion:   7,
		}, allowAuthorization(AuditEventProtectedActionAllowed, nil), nil
	default:
		return StepUpAction{}, denyAuthorization(CodeStepUpActionNotRegistered, DenialReasonRegistryMissing, string(EventAuthStepUpDenied), nil), nil
	}
}

func sessionActorStepUpToken(actionKey string, capability string, actorID string) string {
	return sessionStepUpToken(actionKey, capability, sessionActorTargetHash(actionKey, actorID))
}

func sessionCaseStepUpToken(actionKey string, capability string, actorID string, caseID string) string {
	return sessionStepUpToken(actionKey, capability, sessionCaseTargetHash(actionKey, actorID, caseID))
}

func sessionStepUpToken(actionKey string, capability string, targetHash string) string {
	now := tokenTestNow()
	input := validTokenIssueInput(now)
	input.ChallengeID = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	input.SessionID = challengeTestSession
	input.DeviceBindingID = testSessionDeviceID
	input.ActionKey = actionKey
	input.Capability = capability
	input.TargetHash = targetHash
	input.ChallengeTargetHash = targetHash
	input.RegistryVersion = 7
	input.ChallengeRegistryVersion = 7
	input.TTLSeconds = 120
	input.ExpiresAt = now.Add(120 * time.Second)
	issued, err := tokenTestSigner(now).Sign(context.Background(), input)
	if err != nil {
		panic(err)
	}
	return issued.Compact
}

func sessionActorTargetHash(actionKey string, actorID string) string {
	targetHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), Target{
		ActionKey:    actionKey,
		ActorID:      actorID,
		Binding:      TargetBindingActor,
		OwnerActorID: actorID,
		TargetID:     actorID,
		TargetType:   "actor",
	})
	if err != nil {
		panic(err)
	}
	return targetHash.Value
}

func sessionCaseTargetHash(actionKey string, actorID string, caseID string) string {
	targetHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), Target{
		ActionKey:  actionKey,
		ActorID:    actorID,
		Binding:    TargetBindingCase,
		CaseID:     caseID,
		TargetID:   caseID,
		TargetType: "platform_case",
	})
	if err != nil {
		panic(err)
	}
	return targetHash.Value
}

func testStringSliceContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
