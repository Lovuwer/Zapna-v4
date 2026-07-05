package authstepup

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestSessionRevokeOwnCurrentLastDeviceRequiresStepUpAndReplays(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 20, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read", CapabilityAuthSessionLogoutAllOwn},
		LoadedAt:     now,
	})
	localStore.sessions = []SessionRecord{
		testSessionRecord(testSessionActorID, testSessionTenantID, testSessionDeviceID, "active", now, true),
	}
	localStore.revokeSessionResult = SessionRevokeResult{
		SessionID:      testSessionZapnaID,
		Status:         "revoked",
		RevokedAt:      now,
		AlreadyRevoked: false,
	}
	proof := &countingStepUpVerifier{allowed: true}
	service.StepUpProofVerifier = proof
	service.ProtectedRouteGuard.TokenConsumer = proof

	first, err := service.RevokeSession(context.Background(), validSessionRevokeOwnCurrentRequest())
	if err != nil {
		t.Fatalf("first RevokeSession error = %v", err)
	}
	if first.Replayed || first.SessionID != testSessionZapnaID || !first.RevokedAt.Equal(now) || first.AlreadyRevoked {
		t.Fatalf("first revoke response = %#v", first)
	}
	revoker := service.KratosRevoker.(*fakeKratosSessionRevoker)
	if localStore.revokeSessionCalls.Load() != 1 || revoker.sessionCalls.Load() != 1 {
		t.Fatalf("single-session revoke side effects local=%d kratos=%d, want one each", localStore.revokeSessionCalls.Load(), revoker.sessionCalls.Load())
	}
	if proof.calls.Load() != 1 || proof.last.ActionKey != StepUpActionSessionLogoutAll || proof.last.Capability != CapabilityAuthSessionLogoutAllOwn {
		t.Fatalf("own last-device proof calls=%d last=%#v", proof.calls.Load(), proof.last)
	}

	replayReq := validSessionRevokeOwnCurrentRequest()
	replayReq.RequestID = "33333333-3333-4333-8333-333333333356"
	replay, err := service.RevokeSession(context.Background(), replayReq)
	if err != nil {
		t.Fatalf("replay RevokeSession error = %v", err)
	}
	if !replay.Replayed || replay.SessionID != first.SessionID || !replay.RevokedAt.Equal(first.RevokedAt) {
		t.Fatalf("replay response = %#v, first = %#v", replay, first)
	}
	if localStore.revokeSessionCalls.Load() != 1 || revoker.sessionCalls.Load() != 1 || proof.calls.Load() != 1 {
		t.Fatalf("replay duplicated effects local=%d kratos=%d proof=%d", localStore.revokeSessionCalls.Load(), revoker.sessionCalls.Load(), proof.calls.Load())
	}
}

func TestSessionRevokeSupportTargetRequiresCaseCapabilityStaffProofAndAudit(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 20, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{},
		LoadedAt:     now,
	})
	allowSupportSessionTargetCase(service, now, CapabilityAuthSessionRevokeAny)
	localStore.sessions = []SessionRecord{
		testSessionRecord(testTargetActorID, testTargetTenantID, "88888888-8888-4888-8888-888888888888", "active", now, false),
	}
	localStore.revokeSessionResult = SessionRevokeResult{
		SessionID:      "zs_88888888-88884888-88888888-88888888",
		Status:         "revoked",
		RevokedAt:      now,
		AlreadyRevoked: false,
	}
	proof := &countingStepUpVerifier{allowed: true}
	service.StepUpProofVerifier = proof
	service.ProtectedRouteGuard.TokenConsumer = proof

	missingCase := validSessionRevokeSupportRequest()
	missingCase.CaseID = nil
	missingCase.IdempotencyKey = "session-revoke-missing-case-key-026"
	missingCase.Body = []byte(`{"reason":"support_case_revocation"}`)
	_, err := service.RevokeSession(context.Background(), missingCase)
	if problem := SessionProblemFromError(err); problem.Code != CodeCaseRequired {
		t.Fatalf("missing case problem = %#v, err=%v", problem, err)
	}
	if localStore.lookupCalls.Load() != 0 {
		t.Fatalf("missing case performed session lookup before case authorization: %d", localStore.lookupCalls.Load())
	}

	noCapabilityService, _, noCapabilityStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	noCapabilityStore.sessions = []SessionRecord{
		testSessionRecord(testTargetActorID, testTargetTenantID, "88888888-8888-4888-8888-888888888888", "active", now, false),
	}
	denySupportTargetCase(noCapabilityService, now)
	noCapabilityService.StepUpProofVerifier = fixedStepUpVerifier{allowed: true}
	noCapabilityRequest := validSessionRevokeSupportRequest()
	noCapabilityRequest.IdempotencyKey = "session-revoke-no-capability-key-026"
	_, err = noCapabilityService.RevokeSession(context.Background(), noCapabilityRequest)
	if problem := SessionProblemFromError(err); problem.Code != CodeCapabilityDenied {
		t.Fatalf("capability problem = %#v, err=%v", problem, err)
	}

	response, err := service.RevokeSession(context.Background(), validSessionRevokeSupportRequest())
	if err != nil {
		t.Fatalf("support RevokeSession error = %v", err)
	}
	if response.SessionID != "zs_88888888-88884888-88888888-88888888" || response.Status != "revoked" {
		t.Fatalf("support revoke response = %#v", response)
	}
	if localStore.lastRevoke.CaseID != testSupportCaseID || localStore.lastRevoke.ActionKey != StepUpActionSessionRevokeAny || localStore.lastRevoke.TenantID != testTargetTenantID {
		t.Fatalf("support revoke mutation = %#v", localStore.lastRevoke)
	}
	if localStore.lastLookup.ActorID != testTargetActorID || localStore.lastLookup.TenantID != testTargetTenantID {
		t.Fatalf("support revoke lookup was not constrained to case target: %#v", localStore.lastLookup)
	}
	if proof.calls.Load() != 1 || proof.last.ActionKey != StepUpActionSessionRevokeAny || proof.last.Capability != CapabilityAuthSessionRevokeAny {
		t.Fatalf("support revoke proof calls=%d last=%#v", proof.calls.Load(), proof.last)
	}
	auditWriter := service.AuditWriter.(*audit.MemoryWriter)
	if len(auditWriter.Entries) == 0 {
		t.Fatalf("support revoke did not write audit")
	}
	entry := auditWriter.Entries[len(auditWriter.Entries)-1]
	if entry.TenantID != testTargetTenantID || entry.Action != "auth.session.revoked" || entry.TargetID != response.SessionID {
		t.Fatalf("support revoke audit = %#v", entry)
	}
	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"kratos-session-raw-026", "kratos-identity-026", "Bearer"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("session revoke response leaked forbidden value %q: %s", forbidden, string(body))
		}
	}
}

func TestSessionRevokeSupportIdempotencyUsesCaseAuthorizedTenant(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 25, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{},
		LoadedAt:     now,
	})
	allowSupportSessionTargetCase(service, now, CapabilityAuthSessionRevokeAny)
	localStore.sessions = []SessionRecord{
		testSessionRecord(testTargetActorID, testTargetTenantID, "88888888-8888-4888-8888-888888888888", "active", now, false),
	}
	service.StepUpProofVerifier = fixedStepUpVerifier{allowed: true}
	recordingStore := &recordingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	service.IdempotencyStore = recordingStore

	_, err := service.RevokeSession(context.Background(), validSessionRevokeSupportRequest())
	if err != nil {
		t.Fatalf("support RevokeSession error = %v", err)
	}
	if len(recordingStore.begins) != 1 {
		t.Fatalf("idempotency begins = %#v, want one session revoke begin", recordingStore.begins)
	}
	if recordingStore.begins[0].TenantID != testTargetTenantID {
		t.Fatalf("idempotency tenant = %q, want case target tenant %q", recordingStore.begins[0].TenantID, testTargetTenantID)
	}
}

func TestSessionRevokeRejectsRawKratosSessionReference(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 20, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	request := validSessionRevokeOwnCurrentRequest()
	request.SessionID = "kratos-session-raw-026"
	request.Path = "/v1/auth/sessions/kratos-session-raw-026"
	request.IdempotencyKey = "session-revoke-raw-kratos-key-026"

	_, err := service.RevokeSession(context.Background(), request)
	if problem := SessionProblemFromError(err); problem.Code != "request.validation_failed" {
		t.Fatalf("raw Kratos session problem = %#v, err=%v", problem, err)
	}
	if localStore.lookupCalls.Load() != 0 || localStore.revokeSessionCalls.Load() != 0 || service.KratosRevoker.(*fakeKratosSessionRevoker).sessionCalls.Load() != 0 {
		t.Fatalf("raw Kratos reference reached side effects lookup=%d local=%d kratos=%d", localStore.lookupCalls.Load(), localStore.revokeSessionCalls.Load(), service.KratosRevoker.(*fakeKratosSessionRevoker).sessionCalls.Load())
	}
}

type recordingIdempotencyStore struct {
	*idempotency.MemoryStore
	begins []idempotency.Record
}

func (s *recordingIdempotencyStore) Begin(ctx context.Context, record idempotency.Record) (idempotency.BeginResult, error) {
	s.begins = append(s.begins, record)
	return s.MemoryStore.Begin(ctx, record)
}

func validSessionRevokeOwnCurrentRequest() SessionRevokeRequest {
	return SessionRevokeRequest{
		SessionID:          testSessionZapnaID,
		Method:             "DELETE",
		Path:               "/v1/auth/sessions/" + testSessionZapnaID,
		Body:               []byte(`{"reason":"lost_device"}`),
		Reason:             "lost_device",
		StepUpToken:        sessionActorStepUpToken(StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, testSessionActorID),
		RequestID:          "33333333-3333-4333-8333-333333333352",
		IdempotencyKey:     "session-revoke-own-current-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}

func validSessionRevokeSupportRequest() SessionRevokeRequest {
	caseID := testSupportCaseID
	return SessionRevokeRequest{
		SessionID:          "zs_88888888-88884888-88888888-88888888",
		CaseID:             &caseID,
		Method:             "DELETE",
		Path:               "/v1/auth/sessions/zs_88888888-88884888-88888888-88888888",
		Body:               []byte(`{"case_id":"66666666-6666-4666-8666-666666666666","reason":"support_case_revocation"}`),
		Reason:             "support_case_revocation",
		StepUpToken:        sessionCaseStepUpToken(StepUpActionSessionRevokeAny, CapabilityAuthSessionRevokeAny, testSessionActorID, testSupportCaseID),
		RequestID:          "33333333-3333-4333-8333-333333333353",
		IdempotencyKey:     "session-revoke-support-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}
