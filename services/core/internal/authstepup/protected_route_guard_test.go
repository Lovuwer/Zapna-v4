package authstepup

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/observability"
)

func TestProtectedRouteGuardRejectsRouteMismatchBeforeTokenConsume(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), nil)}
	writer := &audit.MemorySecurityEventWriter{}
	guard := protectedRouteGuardForTest(t, StepUpAction{
		ActionKey:         StepUpActionSessionLogoutAll,
		OwnerSpecID:       "V2-026",
		Capability:        CapabilityAuthSessionLogoutAllOwn,
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOrStaffStrong,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingActor,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/auth/logout-all"},
		AuditEvent:        string(EventAuthStepUpDenied),
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   7,
	}, consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "GET",
		RoutePattern:  "/v1/auth/sessions",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("decision = %#v, want route mismatch denial", decision)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0", consumer.calls)
	}
	if len(writer.Events) != 1 || writer.Events[0].EventName != string(EventAuthStepUpDenied) || writer.Events[0].ReasonCode != "registry_missing" {
		t.Fatalf("denial event = %#v, want registry_missing step-up denial", writer.Events)
	}
}

func TestProtectedRouteGuardMissingTokenStillRejectsUnregisteredRoute(t *testing.T) {
	now := tokenTestNow()
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), nil)}
	writer := &audit.MemorySecurityEventWriter{}
	guard := protectedRouteGuardForTest(t, StepUpAction{
		ActionKey:         StepUpActionSessionLogoutAll,
		OwnerSpecID:       "V2-026",
		Capability:        CapabilityAuthSessionLogoutAllOwn,
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOrStaffStrong,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingActor,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/auth/logout-all"},
		AuditEvent:        string(EventAuthStepUpDenied),
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   7,
	}, consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "GET",
		RoutePattern:  "/v1/auth/sessions",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("decision = %#v, want unregistered route denial before missing-token challenge", decision)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0", consumer.calls)
	}
	if len(writer.Events) != 1 || writer.Events[0].ReasonCode != "registry_missing" {
		t.Fatalf("denial event = %#v, want registry_missing", writer.Events)
	}
}

func TestProtectedRouteGuardMissingTokenOnRegisteredRouteReturnsStepUpRequiredBeforeCapability(t *testing.T) {
	now := tokenTestNow()
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), nil)}
	writer := &audit.MemorySecurityEventWriter{}
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), consumer, writer, now)
	authContext := guardAuthContext(now)
	authContext.Capabilities.Capabilities = []string{"customer.account.read"}

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   authContext,
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpRequired {
		t.Fatalf("decision = %#v, want step-up required before capability check", decision)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0", consumer.calls)
	}
	if len(writer.Events) != 1 || writer.Events[0].ReasonCode != "reauth_required" {
		t.Fatalf("denial event = %#v, want reauth_required", writer.Events)
	}
}

func TestProtectedRouteGuardRejectsTargetHashMismatchBeforeTokenConsume(t *testing.T) {
	now := tokenTestNow()
	currentHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	otherHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, "22222222-2222-4222-8222-222222222222")
	if currentHash == otherHash {
		t.Fatalf("test target hashes unexpectedly match")
	}
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), nil)}
	writer := &audit.MemorySecurityEventWriter{}
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, otherHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetMismatch {
		t.Fatalf("decision = %#v, want target mismatch denial", decision)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0", consumer.calls)
	}
	if len(writer.Events) != 1 {
		t.Fatalf("denial events = %#v, want one target mismatch event", writer.Events)
	}
	if writer.Events[0].TargetHash != "" {
		t.Fatalf("denial audit target_hash = %q, want empty because token diagnostics are unverified", writer.Events[0].TargetHash)
	}
	if _, ok := writer.Events[0].Payload["target_hash"]; ok {
		t.Fatalf("denial audit payload included unverified target_hash: %#v", writer.Events[0].Payload)
	}
}

func TestProtectedRouteGuardRejectsDisabledRegistryRowBeforeTokenConsume(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), nil)}
	writer := &audit.MemorySecurityEventWriter{}
	action := defaultGuardAction()
	action.Enabled = false
	action.EnforcementMode = EnforcementModeDisabled
	action.DisabledAt = now.Add(-time.Minute)
	action.DisabledReason = "rollback"
	action.DisabledByActorID = "security-review"
	guard := protectedRouteGuardForTest(t, action, consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpActionDisabled {
		t.Fatalf("decision = %#v, want disabled registry denial", decision)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0", consumer.calls)
	}
	if len(writer.Events) != 1 || writer.Events[0].ReasonCode != "registry_disabled" {
		t.Fatalf("denial event = %#v, want registry_disabled", writer.Events)
	}
}

func TestProtectedRouteGuardAuditsProofInvalidWithoutProviderUnknown(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{decision: stepUpProofDenied(CodeStepUpProofInvalid, "challenge_context_mismatch")}
	writer := &audit.MemorySecurityEventWriter{}
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("decision = %#v, want proof invalid denial", decision)
	}
	if len(writer.Events) != 1 || writer.Events[0].ReasonCode != "target_mismatch" {
		t.Fatalf("denial event = %#v, want target_mismatch instead of provider_unknown", writer.Events)
	}
}

func TestProtectedRouteGuardRequiresConsumerAfterRegistryAndTargetChecks(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"token_consumed": true})}
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), consumer, &audit.MemorySecurityEventWriter{}, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("decision = %#v, want allowed", decision)
	}
	if consumer.calls != 1 {
		t.Fatalf("token consumer calls = %d, want 1", consumer.calls)
	}
	if consumer.last.Proof.ActorID != challengeTestActorID ||
		consumer.last.Proof.RoutePattern != "/v1/auth/logout-all" ||
		consumer.last.Proof.TargetType != "actor" ||
		consumer.last.Proof.TargetID != challengeTestActorID ||
		consumer.last.Proof.TargetHash != targetHash {
		t.Fatalf("consumer proof request = %#v, want server-verified target and route", consumer.last.Proof)
	}
}

func TestProtectedRouteGuardAllowsFreshRecentSessionForExplicitPilotAction(t *testing.T) {
	harness := newCommercialProtectedRouteGuardHarness(t, 7)
	harness.request.StepUpToken = ""
	harness.request.AuthContext.AuthenticatedAt = harness.now.Add(-5 * time.Minute)
	harness.guard.PilotPolicy = &ProtectedRoutePilotPolicy{
		RecentSessionMaxAge: 15 * time.Minute,
		RecentSessionActions: map[string]struct{}{
			StepUpActionCommercialConfigurationActivate: {},
		},
	}

	authorization, decision, err := harness.guard.AuthorizeProtectedResourceRoute(
		context.Background(),
		harness.request,
	)
	if err != nil || !decision.Allowed {
		t.Fatalf("recent-session authorization = %#v, err=%v", decision, err)
	}
	snapshot, ok := authorization.Snapshot()
	if !ok || snapshot.ActionKey != StepUpActionCommercialConfigurationActivate ||
		snapshot.TargetHash != harness.targetHash ||
		snapshot.ExpectedVersion != 7 {
		t.Fatalf("sealed authorization = %#v, want authoritative current target", snapshot)
	}
	if harness.consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0 for recent-session mode", harness.consumer.calls)
	}
}

func TestProtectedRouteGuardRecentSessionIsNarrowAndExpires(t *testing.T) {
	tests := []struct {
		name            string
		authenticatedAt time.Time
		actions         map[string]struct{}
	}{
		{
			name:            "expired",
			authenticatedAt: tokenTestNow().Add(-16 * time.Minute),
			actions: map[string]struct{}{
				StepUpActionCommercialConfigurationActivate: {},
			},
		},
		{
			name:            "action not allowlisted",
			authenticatedAt: tokenTestNow().Add(-time.Minute),
			actions:         map[string]struct{}{StepUpActionCatalogImportApprove: {}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			harness := newCommercialProtectedRouteGuardHarness(t, 7)
			harness.request.StepUpToken = ""
			harness.request.AuthContext.AuthenticatedAt = test.authenticatedAt
			harness.guard.PilotPolicy = &ProtectedRoutePilotPolicy{
				RecentSessionMaxAge:  15 * time.Minute,
				RecentSessionActions: test.actions,
			}
			_, decision, err := harness.guard.AuthorizeProtectedResourceRoute(
				context.Background(),
				harness.request,
			)
			if err != nil {
				t.Fatalf("guard returned error: %v", err)
			}
			if decision.Allowed || decision.Code != CodeStepUpRequired {
				t.Fatalf("decision = %#v, want %s", decision, CodeStepUpRequired)
			}
			if harness.consumer.calls != 0 {
				t.Fatalf("token consumer calls = %d, want 0", harness.consumer.calls)
			}
		})
	}
}

func TestProtectedRouteGuardRecordsUnregisteredRouteConsumeSuccessInvariant(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	action := defaultGuardAction()
	postConsumeAction := action
	postConsumeAction.RoutePatterns = []string{"GET /v1/auth/sessions"}
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"token_consumed": true})}
	writer := &audit.MemorySecurityEventWriter{}
	guard := protectedRouteGuardForTest(t, action, consumer, writer, now)
	guard.Registry = &sequencedGuardRegistry{actions: []StepUpAction{action, postConsumeAction}}

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("decision = %#v, want post-consume route drift denial", decision)
	}
	if consumer.calls != 1 {
		t.Fatalf("token consumer calls = %d, want consumed before invariant detection", consumer.calls)
	}
	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name == "auth_step_up_unregistered_route_consume_success_total" &&
			sample.Labels["action_key"] == StepUpActionSessionLogoutAll &&
			sample.Count == 1 {
			return
		}
	}
	t.Fatalf("missing unregistered route consume-success metric: %#v", observability.AuthMetricSamples())
}

func TestProtectedRouteGuardFailsClosedWhenTwoPersonApprovalRequired(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"token_consumed": true})}
	writer := &audit.MemorySecurityEventWriter{}
	action := defaultGuardAction()
	action.ProofPolicy = ProofPolicyStaffStrongPlusTwoPerson
	action.TwoPersonPolicy = TwoPersonPolicyRequired
	guard := protectedRouteGuardForTest(t, action, consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeTwoPersonRequired {
		t.Fatalf("decision = %#v, want %s", decision, CodeTwoPersonRequired)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0 so downstream can retry with the same proof", consumer.calls)
	}
	if len(writer.Events) != 1 || writer.Events[0].ReasonCode != "two_person_required" {
		t.Fatalf("denial event = %#v, want two_person_required", writer.Events)
	}
}

func TestProtectedRouteGuardMissingTokenOnTwoPersonRouteReturnsTwoPersonRequired(t *testing.T) {
	now := tokenTestNow()
	consumer := &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"token_consumed": true})}
	writer := &audit.MemorySecurityEventWriter{}
	action := defaultGuardAction()
	action.ProofPolicy = ProofPolicyStaffStrongPlusTwoPerson
	action.TwoPersonPolicy = TwoPersonPolicyRequired
	guard := protectedRouteGuardForTest(t, action, consumer, writer, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeTwoPersonRequired {
		t.Fatalf("decision = %#v, want %s", decision, CodeTwoPersonRequired)
	}
	if consumer.calls != 0 {
		t.Fatalf("token consumer calls = %d, want 0", consumer.calls)
	}
	if len(writer.Events) != 1 || writer.Events[0].ReasonCode != "two_person_required" {
		t.Fatalf("denial event = %#v, want two_person_required", writer.Events)
	}
}

func TestProtectedRouteGuardFailsClosedWhenConsumerDenies(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{decision: denyAuthorization(CodeStepUpTokenConsumed, DenialReasonStepUpRequired, string(EventAuthStepUpDenied), nil)}
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), consumer, &audit.MemorySecurityEventWriter{}, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTokenConsumed {
		t.Fatalf("decision = %#v, want consumed-token denial", decision)
	}
}

func TestProtectedRouteGuardFailsClosedWhenDenialAuditUnavailable(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), &recordingStepUpTokenConsumer{}, &audit.MemorySecurityEventWriter{Err: errors.New("audit down")}, now)

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "GET",
		RoutePattern:  "/v1/auth/sessions",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err == nil || decision.Code != CodeAuditUnavailable {
		t.Fatalf("decision=%#v err=%v, want fail-closed audit unavailable", decision, err)
	}
}

func TestProtectedRouteGuardAuditsGuardDependencyUnavailable(t *testing.T) {
	now := tokenTestNow()
	writer := &audit.MemorySecurityEventWriter{}
	guard := ProtectedRouteGuard{
		SecurityEventWriter: writer,
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee" },
	}

	decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
		AuthContext:  guardAuthContext(now),
		RouteMethod:  "POST",
		RoutePattern: "/v1/auth/logout-all",
		ActionKey:    StepUpActionSessionLogoutAll,
		Capability:   CapabilityAuthSessionLogoutAllOwn,
		StepUpToken:  guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)),
		RequestID:    "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if err != nil {
		t.Fatalf("GuardProtectedRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpUnavailable {
		t.Fatalf("decision = %#v, want guard unavailable denial", decision)
	}
	if len(writer.Events) != 1 || writer.Events[0].EventName != string(EventAuthStepUpDenied) || writer.Events[0].ActionKey != StepUpActionSessionLogoutAll {
		t.Fatalf("denial event = %#v, want audited guard dependency failure", writer.Events)
	}
}

func TestSessionRequireStepUpFailsClosedWithoutProtectedRouteGuard(t *testing.T) {
	now := tokenTestNow()
	service := &SessionService{StepUpProofVerifier: fixedStepUpVerifier{allowed: true}}

	err := service.requireStepUp(context.Background(), guardAuthContext(now), sessionStepUpRequirement{
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		TargetType:    "actor",
		TargetID:      challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	})
	if problem := SessionProblemFromError(err); problem.Code != CodeStepUpUnavailable {
		t.Fatalf("problem = %#v, err=%v, want protected guard unavailable", problem, err)
	}
}

func TestProtectedRouteGuardRecordsConsumeLatencyUnder80msP95(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	metrics := &guardLatencyMetrics{}
	guard := protectedRouteGuardForTest(t, defaultGuardAction(), &recordingStepUpTokenConsumer{decision: allowAuthorization(string(EventAuthStepUpConsumed), nil)}, &audit.MemorySecurityEventWriter{}, now)
	guard.Metrics = metrics

	for i := 0; i < 100; i++ {
		decision, err := guard.GuardProtectedRoute(context.Background(), ProtectedRouteGuardRequest{
			AuthContext:   guardAuthContext(now),
			RouteMethod:   "POST",
			RoutePattern:  "/v1/auth/logout-all",
			ActionKey:     StepUpActionSessionLogoutAll,
			Capability:    CapabilityAuthSessionLogoutAllOwn,
			TargetActorID: challengeTestActorID,
			StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
			RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		})
		if err != nil || !decision.Allowed {
			t.Fatalf("GuardProtectedRoute %d decision=%#v err=%v", i, decision, err)
		}
	}
	if metrics.count() != 100 {
		t.Fatalf("latency samples = %d, want 100", metrics.count())
	}
	if got := metrics.p95(); got > 80*time.Millisecond {
		t.Fatalf("guard p95 latency = %s, want <= 80ms", got)
	}
}

func TestProtectedRouteGuardBindsAuthoritativeExpectedVersionBeforeConsume(t *testing.T) {
	t.Run("current positive version", func(t *testing.T) {
		harness := newCommercialProtectedRouteGuardHarness(t, 7)

		decision, err := harness.guard.GuardProtectedRoute(context.Background(), harness.request)
		if err != nil {
			t.Fatalf("GuardProtectedRoute returned error: %v", err)
		}
		if !decision.Allowed || harness.consumer.calls != 1 {
			t.Fatalf("decision/calls = %#v/%d, want allowed/1", decision, harness.consumer.calls)
		}
	})

	t.Run("zero version", func(t *testing.T) {
		harness := newCommercialProtectedRouteGuardHarness(t, 0)

		decision, err := harness.guard.GuardProtectedRoute(context.Background(), harness.request)
		if err != nil {
			t.Fatalf("GuardProtectedRoute returned error: %v", err)
		}
		if !decision.Allowed || harness.consumer.calls != 1 {
			t.Fatalf("decision/calls = %#v/%d, want allowed/1", decision, harness.consumer.calls)
		}
	})

	for _, test := range []struct {
		name     string
		mutate   func(*commercialProtectedRouteGuardHarness)
		wantCode string
	}{
		{
			name: "stale expected version",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				stale := uint64(6)
				h.request.ExpectedVersion = &stale
			},
			wantCode: CodeStepUpTargetMismatch,
		},
		{
			name: "missing authoritative version",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.resourceSource.resource.AuthoritativeVersion = nil
			},
			wantCode: CodeStepUpUnavailable,
		},
		{
			name: "missing caller version",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.ExpectedVersion = nil
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "revision advanced after challenge",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				issuedVersion := uint64(6)
				h.request.ExpectedVersion = &issuedVersion
				issuedHash := commercialConfigurationTargetHash(t, challengeTestActorID, h.request.TargetID, issuedVersion)
				h.request.StepUpToken = guardSignedToken(
					t,
					h.now,
					h.action.ActionKey,
					h.action.Capability,
					issuedHash,
				)
			},
			wantCode: CodeStepUpTargetMismatch,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newCommercialProtectedRouteGuardHarness(t, 7)
			test.mutate(harness)

			decision, err := harness.guard.GuardProtectedRoute(context.Background(), harness.request)
			if err != nil {
				t.Fatalf("GuardProtectedRoute returned error: %v", err)
			}
			if decision.Allowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want denial %s", decision, test.wantCode)
			}
			if harness.consumer.calls != 0 {
				t.Fatalf("token consumer calls = %d, want 0", harness.consumer.calls)
			}
		})
	}
}

func protectedRouteGuardForTest(t *testing.T, action StepUpAction, consumer *recordingStepUpTokenConsumer, writer audit.SecurityEventWriter, now time.Time) ProtectedRouteGuard {
	t.Helper()
	loader := NewTargetLoader(TargetSources{
		Actors: fakeActorTargets{byID: map[string]ActorTarget{
			challengeTestActorID: {ActorID: challengeTestActorID, Exists: true},
		}},
	})
	return ProtectedRouteGuard{
		Registry:            fakeChallengeRegistry{action: action, decision: allowAuthorization(AuditEventProtectedActionAllowed, nil)},
		TargetLoader:        &loader,
		PepperProvider:      targetHashTestPepperProvider(),
		TokenConsumer:       consumer,
		SecurityEventWriter: writer,
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee" },
	}
}

func defaultGuardAction() StepUpAction {
	return StepUpAction{
		ActionKey:         StepUpActionSessionLogoutAll,
		OwnerSpecID:       "V2-026",
		Capability:        CapabilityAuthSessionLogoutAllOwn,
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOrStaffStrong,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingActor,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/auth/logout-all", "DELETE /v1/auth/sessions/{session_id}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   7,
	}
}

func guardAuthContext(now time.Time) AuthContext {
	return AuthContext{
		ActorID:         challengeTestActorID,
		ActorType:       ActorTypeCustomer,
		SessionID:       challengeTestSession,
		DeviceBindingID: testSessionDeviceID,
		AssuranceLevel:  AssuranceLevel1,
		Capabilities: CapabilitySnapshot{
			ActorID:      challengeTestActorID,
			ActorType:    ActorTypeCustomer,
			Capabilities: []string{CapabilityAuthSessionLogoutAllOwn},
			Version:      "test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(time.Minute),
		},
	}
}

func guardSignedToken(t *testing.T, now time.Time, actionKey string, capability string, targetHash string) string {
	t.Helper()
	input := validTokenIssueInput(now)
	input.ChallengeID = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	input.SessionID = challengeTestSession
	input.DeviceBindingID = testSessionDeviceID
	input.TenantID = ""
	input.ActionKey = actionKey
	input.Capability = capability
	input.TargetHash = targetHash
	input.ChallengeTargetHash = targetHash
	input.RegistryVersion = 7
	input.ChallengeRegistryVersion = 7
	input.TTLSeconds = 120
	input.ExpiresAt = now.Add(120 * time.Second)
	return mustSignToken(t, now, input).Compact
}

func mustActorTargetHash(t *testing.T, actionKey string, actorID string) string {
	t.Helper()
	targetHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), Target{
		ActionKey:    actionKey,
		ActorID:      actorID,
		Binding:      TargetBindingActor,
		OwnerActorID: actorID,
		TargetID:     actorID,
		TargetType:   "actor",
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash: %v", err)
	}
	return targetHash.Value
}

type recordingStepUpTokenConsumer struct {
	decision AuthorizationDecision
	err      error
	calls    int
	last     StepUpTokenConsumeRequest
}

type sequencedGuardRegistry struct {
	mu      sync.Mutex
	actions []StepUpAction
}

func (r *sequencedGuardRegistry) LookupStepUpAction(_ context.Context, _ string) (StepUpAction, AuthorizationDecision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.actions) == 0 {
		return StepUpAction{}, registryMissingDecision(StepUpActionSessionLogoutAll, ""), nil
	}
	action := r.actions[0]
	if len(r.actions) > 1 {
		r.actions = r.actions[1:]
	}
	return action, allowAuthorization(AuditEventProtectedActionAllowed, nil), nil
}

func (c *recordingStepUpTokenConsumer) ConsumeStepUpToken(_ context.Context, request StepUpTokenConsumeRequest) (AuthorizationDecision, error) {
	c.calls++
	c.last = request
	return c.decision, c.err
}

type guardLatencyMetrics struct {
	mu        sync.Mutex
	durations []time.Duration
}

func (m *guardLatencyMetrics) ObserveStepUpTokenConsume(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.durations = append(m.durations, duration)
}

func (m *guardLatencyMetrics) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.durations)
}

func (m *guardLatencyMetrics) p95() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.durations) == 0 {
		return 0
	}
	values := append([]time.Duration(nil), m.durations...)
	sortDurations(values)
	index := int(float64(len(values))*0.95) - 1
	if index < 0 {
		index = 0
	}
	return values[index]
}
