package authstepup

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestSessionListOwnActorReturnsSafeRowsWithoutStepUpOrRawKratos(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 0, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	localStore.sessions = []SessionRecord{
		testSessionRecord(testSessionActorID, testSessionTenantID, testSessionDeviceID, "active", now, true),
		testSessionRecord(testSessionActorID, testSessionTenantID, "44444444-4444-4444-8444-444444444444", "revoked", now.Add(-time.Hour), false),
	}
	service.StepUpProofVerifier = fixedStepUpVerifier{allowed: false}

	response, err := service.ListSessions(context.Background(), validSessionListOwnRequest())
	if err != nil {
		t.Fatalf("ListSessions error = %v", err)
	}
	if len(response.Sessions) != 2 {
		t.Fatalf("sessions = %#v, want 2 rows", response.Sessions)
	}
	if !response.Sessions[0].Current || response.Sessions[0].SessionID != testSessionZapnaID {
		t.Fatalf("first session = %#v, want current Zapna-local session", response.Sessions[0])
	}
	if localStore.listCalls.Load() != 1 || localStore.lastList.TargetActorID != testSessionActorID {
		t.Fatalf("list mutation = calls:%d input:%#v", localStore.listCalls.Load(), localStore.lastList)
	}
	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"kratos-session-raw-026", "kratos-identity-026", "Bearer"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("session list response leaked forbidden value %q: %s", forbidden, string(body))
		}
	}
}

func TestSessionListSupportTargetRequiresCaseCapabilityStaffProofAndAudit(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 0, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{},
		LoadedAt:     now,
	})
	allowSupportSessionTargetCase(service, now, CapabilityAuthSessionReadAny)
	proof := &countingStepUpVerifier{allowed: true}
	service.StepUpProofVerifier = proof
	service.ProtectedRouteGuard.TokenConsumer = proof
	localStore.sessions = []SessionRecord{
		testSessionRecord(testTargetActorID, testTargetTenantID, "88888888-8888-4888-8888-888888888888", "active", now, false),
	}

	missingCase := validSessionListSupportRequest()
	missingCase.CaseID = nil
	_, err := service.ListSessions(context.Background(), missingCase)
	if problem := SessionProblemFromError(err); problem.Code != CodeCaseRequired {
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
	_, err = noCapabilityService.ListSessions(context.Background(), validSessionListSupportRequest())
	if problem := SessionProblemFromError(err); problem.Code != CodeCapabilityDenied {
		t.Fatalf("capability problem = %#v, err=%v", problem, err)
	}

	response, err := service.ListSessions(context.Background(), validSessionListSupportRequest())
	if err != nil {
		t.Fatalf("support ListSessions error = %v", err)
	}
	if len(response.Sessions) != 1 {
		t.Fatalf("support sessions = %#v, want one row", response.Sessions)
	}
	if localStore.lastList.TargetActorID != testTargetActorID || localStore.lastList.TenantID != testTargetTenantID {
		t.Fatalf("support list target = %#v", localStore.lastList)
	}
	if proof.calls.Load() != 1 || proof.last.ActionKey != StepUpActionSessionReadAny || proof.last.Capability != CapabilityAuthSessionReadAny {
		t.Fatalf("support list proof calls=%d last=%#v", proof.calls.Load(), proof.last)
	}
	auditWriter := service.AuditWriter.(*audit.MemoryWriter)
	if len(auditWriter.Entries) == 0 {
		t.Fatalf("support list did not write audit")
	}
	entry := auditWriter.Entries[len(auditWriter.Entries)-1]
	if entry.TenantID != testTargetTenantID || entry.Action != "auth.session.read_any" || entry.TargetID != testTargetActorID {
		t.Fatalf("support list audit = %#v", entry)
	}
}

func TestSessionListSupportTargetRequiresCaseAuthorizedTenant(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 5, 0, 0, time.UTC)
	service, _, localStore := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypePlatformMember,
		Version:      "test",
		Capabilities: []string{},
		LoadedAt:     now,
	})
	loader := NewTargetLoader(TargetSources{
		Cases: fakeCaseTargets{byID: map[string]PlatformCaseTarget{
			testSupportCaseID: {
				CaseID:           testSupportCaseID,
				AssignedActorIDs: []string{testSessionActorID},
				AuthorizedTargets: []CaseAuthorizedTarget{
					{TargetType: "actor", TargetID: testTargetActorID},
				},
				Exists:    true,
				ExpiresAt: now.Add(time.Hour),
			},
		}},
		Capabilities: fakeTargetCapabilities{
			caseCapabilities: map[string]bool{testSessionActorID + "|" + testSupportCaseID + "|" + CapabilityAuthSessionReadAny: true},
		},
	})
	service.TargetLoader = &loader
	service.StepUpProofVerifier = fixedStepUpVerifier{allowed: true}
	localStore.sessions = []SessionRecord{
		testSessionRecord(testTargetActorID, testTargetTenantID, "88888888-8888-4888-8888-888888888888", "active", now, false),
	}

	_, err := service.ListSessions(context.Background(), validSessionListSupportRequest())
	if problem := SessionProblemFromError(err); problem.Code != CodeCapabilityDenied {
		t.Fatalf("missing case tenant problem = %#v, err=%v", problem, err)
	}
	if localStore.listCalls.Load() != 0 {
		t.Fatalf("missing case tenant performed session list under platform-global context: %d", localStore.listCalls.Load())
	}
}

func validSessionListOwnRequest() SessionListRequest {
	return SessionListRequest{
		Method:             "GET",
		Path:               "/v1/auth/sessions",
		RequestID:          "33333333-3333-4333-8333-333333333350",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}

func validSessionListSupportRequest() SessionListRequest {
	caseID := testSupportCaseID
	targetActorID := testTargetActorID
	return SessionListRequest{
		Method:             "GET",
		Path:               "/v1/auth/sessions",
		RawQuery:           "target_actor_id=" + testTargetActorID + "&case_id=" + testSupportCaseID,
		TargetActorID:      &targetActorID,
		CaseID:             &caseID,
		StepUpToken:        sessionCaseStepUpToken(StepUpActionSessionReadAny, CapabilityAuthSessionReadAny, testSessionActorID, testSupportCaseID),
		RequestID:          "33333333-3333-4333-8333-333333333351",
		RawSessionEvidence: "Bearer kratos-session-proof",
	}
}
