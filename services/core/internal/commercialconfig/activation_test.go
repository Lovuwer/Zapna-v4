package commercialconfig

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

const (
	activationTestTenantID  = "11111111-1111-4111-8111-111111111111"
	activationTestStoreID   = "22222222-2222-4222-8222-222222222222"
	activationTestOutletID  = "33333333-3333-4333-8333-333333333333"
	activationTestActorID   = "44444444-4444-4444-8444-444444444444"
	activationTestRequestID = "55555555-5555-4555-8555-555555555555"
	activationTestKey       = "commercial-activation-test-key-0001"
)

func TestActivationPreflightRejectsBeforeHashOrDatabase(t *testing.T) {
	validCommand := activationTestCommand()
	validAuthorization := activationTestAuthorization(t, validCommand.Scope, validCommand.ExpectedVersion, true)
	differentScope := validCommand.Scope
	differentScope.OutletID = "66666666-6666-4666-8666-666666666666"

	tests := []struct {
		name          string
		authorization authstepup.ProtectedResourceRouteAuthorization
		command       ActivationCommand
		want          error
	}{
		{name: "zero sealed authorization", command: validCommand, want: ErrActivationTargetMismatch},
		{name: "guard denied authorization remains zero", authorization: activationTestAuthorization(t, validCommand.Scope, validCommand.ExpectedVersion, false), command: validCommand, want: ErrActivationTargetMismatch},
		{name: "different guard issued scope", authorization: activationTestAuthorization(t, differentScope, validCommand.ExpectedVersion, true), command: validCommand, want: ErrActivationTargetMismatch},
		{name: "different guard issued version", authorization: activationTestAuthorization(t, validCommand.Scope, validCommand.ExpectedVersion+1, true), command: validCommand, want: ErrActivationTargetMismatch},
		{name: "noncanonical command scope", authorization: validAuthorization, command: mutateActivationCommand(validCommand, func(command *ActivationCommand) { command.Scope.TenantID = "not-a-uuid" }), want: ErrActivationInvalidRequest},
		{name: "version overflow", authorization: validAuthorization, command: mutateActivationCommand(validCommand, func(command *ActivationCommand) { command.ExpectedVersion = math.MaxInt64 }), want: ErrActivationInvalidRequest},
		{name: "invalid facts", authorization: validAuthorization, command: mutateActivationCommand(validCommand, func(command *ActivationCommand) { command.MinimumOrderSubtotalPaise = 0 }), want: ErrInvalidMinimumOrderSubtotal},
		{name: "invalid idempotency key", authorization: validAuthorization, command: mutateActivationCommand(validCommand, func(command *ActivationCommand) { command.IdempotencyKey = "short" }), want: idempotency.ErrKeyInvalid},
		{name: "invalid request id", authorization: validAuthorization, command: mutateActivationCommand(validCommand, func(command *ActivationCommand) { command.RequestID = "not-a-uuid" }), want: ErrActivationInvalidRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hashCalls := 0
			service := &ActivationService{
				hashRequest: func(idempotency.HashInput) (string, error) {
					hashCalls++
					return "sha256:" + string(bytes.Repeat([]byte{'a'}, 64)), nil
				},
			}
			_, err := service.Activate(context.Background(), test.authorization, test.command)
			if !errors.Is(err, test.want) {
				t.Fatalf("Activate error = %v, want %v", err, test.want)
			}
			if hashCalls != 0 {
				t.Fatalf("hash calls = %d, want 0", hashCalls)
			}
		})
	}
}

func TestActivationHashUsesExactVerifiedBindingAndExcludesCorrelation(t *testing.T) {
	command := activationTestCommand()
	authorization := activationTestAuthorization(t, command.Scope, command.ExpectedVersion, true)
	var captured idempotency.HashInput
	service := &ActivationService{
		hashRequest: func(input idempotency.HashInput) (string, error) {
			captured = input
			return "sha256:" + string(bytes.Repeat([]byte{'a'}, 64)), nil
		},
	}

	_, err := service.Activate(context.Background(), authorization, command)
	if !errors.Is(err, ErrActivationUnavailable) {
		t.Fatalf("Activate error = %v, want unavailable after hash", err)
	}
	snapshot, _ := authorization.Snapshot()
	if captured.Method != http.MethodPost ||
		captured.Path != commercialConfigurationActivationPath ||
		captured.RawQuery != "" ||
		captured.ActorID != snapshot.ActorID ||
		captured.ActorType != string(snapshot.ActorType) ||
		captured.TenantID != snapshot.Scope.TenantID ||
		captured.OperationID != commercialConfigurationActivationOperationID ||
		captured.Scope != commercialConfigurationActivationIdempotencyScope ||
		captured.ReplayEvidenceHash != snapshot.TargetHash ||
		captured.RequestID != command.RequestID ||
		captured.CorrelationID != "" ||
		captured.ClientOperationID != "" {
		t.Fatalf("hash input = %#v, want exact Plan 09 binding", captured)
	}
	wantBody := `{"store_id":"22222222-2222-4222-8222-222222222222","outlet_id":"33333333-3333-4333-8333-333333333333","expected_version":0,"minimum_order_subtotal_paise":10000,"delivery_fee_paise":500,"free_delivery_subtotal_threshold_paise":20000}`
	if string(captured.Body) != wantBody {
		t.Fatalf("hash body = %s, want %s", captured.Body, wantBody)
	}

	left, err := idempotency.CanonicalRequestHash(captured)
	if err != nil {
		t.Fatal(err)
	}
	captured.RequestID = "77777777-7777-4777-8777-777777777777"
	right, err := idempotency.CanonicalRequestHash(captured)
	if err != nil {
		t.Fatal(err)
	}
	if left != right {
		t.Fatal("correlation request ID changed canonical hash")
	}
}

func activationTestCommand() ActivationCommand {
	return ActivationCommand{
		Scope:           tenantscope.Scope{TenantID: activationTestTenantID, StoreID: activationTestStoreID, OutletID: activationTestOutletID},
		ExpectedVersion: 0, MinimumOrderSubtotalPaise: 10000, DeliveryFeePaise: 500,
		FreeDeliverySubtotalThresholdPaise: 20000,
		IdempotencyKey:                     activationTestKey, RequestID: activationTestRequestID,
	}
}

func mutateActivationCommand(command ActivationCommand, mutate func(*ActivationCommand)) ActivationCommand {
	mutate(&command)
	return command
}

type activationTestFactsSource struct {
	scope   tenantscope.Scope
	version uint64
}

func (source activationTestFactsSource) LoadCommercialConfigurationTargetFacts(
	context.Context,
	authstepup.CommercialConfigurationTargetFactsLookup,
) (authstepup.CommercialConfigurationTargetFacts, error) {
	return authstepup.CommercialConfigurationTargetFacts{
		Scope: source.scope, OutletExists: true, CurrentVersion: source.version,
	}, nil
}

type activationTestCapabilities struct {
	now time.Time
}

func (source activationTestCapabilities) CurrentCapabilitySnapshot(
	_ context.Context, actor authstepup.ActorBinding, tenantID string,
) (authstepup.CapabilitySnapshot, error) {
	return authstepup.CapabilitySnapshot{
		ActorID: actor.ActorID, ActorType: actor.ActorType, TenantID: tenantID,
		Version: "activation-test", Capabilities: []string{"commercial.configuration.activate"},
		LoadedAt: source.now.Add(-time.Minute), ExpiresAt: source.now.Add(time.Minute),
	}, nil
}

func (activationTestCapabilities) LookupTenantCapability(context.Context, authstepup.ActorBinding, string, string) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true, AuditEvent: authstepup.AuditEventProtectedActionAllowed}, nil
}

func (activationTestCapabilities) LookupCaseCapability(context.Context, authstepup.ActorBinding, string, string) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true, AuditEvent: authstepup.AuditEventProtectedActionAllowed}, nil
}

type activationTestRegistry struct {
	action authstepup.StepUpAction
}

func (registry activationTestRegistry) LookupStepUpAction(context.Context, string) (authstepup.StepUpAction, authstepup.AuthorizationDecision, error) {
	return registry.action, authstepup.AuthorizationDecision{Allowed: true, AuditEvent: authstepup.AuditEventProtectedActionAllowed}, nil
}

type activationTestConsumer struct {
	allow bool
}

func (consumer activationTestConsumer) ConsumeStepUpToken(context.Context, authstepup.StepUpTokenConsumeRequest) (authstepup.AuthorizationDecision, error) {
	if !consumer.allow {
		return authstepup.AuthorizationDecision{Code: authstepup.CodeStepUpProofInvalid, AuditEvent: string(authstepup.EventAuthStepUpDenied)}, nil
	}
	return authstepup.AuthorizationDecision{Allowed: true, AuditEvent: string(authstepup.EventAuthStepUpConsumed)}, nil
}

func activationTestAuthorization(
	t *testing.T,
	scope tenantscope.Scope,
	expectedVersion uint64,
	allowConsume bool,
) authstepup.ProtectedResourceRouteAuthorization {
	t.Helper()
	now := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	targetID, err := authstepup.CommercialConfigurationTargetID(scope.StoreID, scope.OutletID)
	if err != nil {
		t.Fatal(err)
	}
	resourceSource, err := authstepup.NewCommercialConfigurationResourceTargetSource(
		activationTestFactsSource{scope: scope, version: expectedVersion},
	)
	if err != nil {
		t.Fatal(err)
	}
	capabilities := activationTestCapabilities{now: now}
	loader := authstepup.NewTargetLoader(authstepup.TargetSources{Resources: resourceSource, Capabilities: capabilities})
	action := authstepup.StepUpAction{
		ActionKey:   authstepup.StepUpActionCommercialConfigurationActivate,
		OwnerSpecID: "V2-039", Capability: "commercial.configuration.activate",
		AllowedActorTypes: []authstepup.ActorType{authstepup.ActorTypeTenantMember},
		ProofPolicy:       authstepup.ProofPolicyStaffTOTPOrWebAuthn, TTLSeconds: 120,
		TargetBinding:   authstepup.TargetBindingResource,
		TwoPersonPolicy: authstepup.TwoPersonPolicyNotRequired,
		RoutePatterns:   []string{"POST " + commercialConfigurationActivationPath},
		AuditEvent:      string(authstepup.EventAuthStepUpConsumed),
		Enabled:         true, EnforcementMode: authstepup.EnforcementModeEnforce, RegistryVersion: 7,
	}
	provider, err := authstepup.NewDerivedPepperProvider("activation-test-reference-secret-that-is-never-logged")
	if err != nil {
		t.Fatal(err)
	}
	targetHash := activationTestTargetHash(t, provider, scope, targetID, expectedVersion)
	nonce, err := authstepup.GenerateStepUpNonce(bytes.NewReader(bytes.Repeat([]byte{0x5a}, 64)))
	if err != nil {
		t.Fatal(err)
	}
	nonceHash, err := authstepup.ComputeNonceHash(context.Background(), provider, "88888888-8888-4888-8888-888888888888", nonce)
	if err != nil {
		t.Fatal(err)
	}
	seed := sha256.Sum256([]byte("v2-039-activation-test-signing-key"))
	privateKey := ed25519.NewKeyFromSeed(seed[:])
	signer, err := authstepup.NewStepUpTokenSigner(authstepup.StepUpTokenSignerConfig{
		Issuer: "https://auth.zapna.test",
		Key: authstepup.StepUpSigningKey{
			KeyID: "v2-039-activation-test", Algorithm: authstepup.StepUpTokenAlgorithm,
			Audience: authstepup.StepUpTokenAudience, Use: authstepup.StepUpKeyUseSignature,
			PrivateKey: privateKey, PublicKey: privateKey.Public().(ed25519.PublicKey),
			PublishAt: now.Add(-time.Hour),
		},
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	token, err := signer.Sign(context.Background(), authstepup.StepUpTokenIssueInput{
		JTI:         "99999999-9999-4999-8999-999999999999",
		ChallengeID: "88888888-8888-4888-8888-888888888888",
		SessionID:   "activation-test-session", DeviceBindingID: "activation-test-device",
		TenantID: scope.TenantID, ActionKey: action.ActionKey, Capability: action.Capability,
		TargetHash: targetHash, NonceHash: nonceHash.Value, RegistryVersion: action.RegistryVersion,
		TTLSeconds: action.TTLSeconds, ChallengeDurablyStored: true,
		ProofVerifiedAt: now.Add(-time.Second), TokenRowDurablyStored: true,
		IssuedAt: now, ExpiresAt: now.Add(120 * time.Second),
		ChallengeNonceHash: nonceHash.Value, ChallengeTargetHash: targetHash,
		ChallengeRegistryVersion: action.RegistryVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	guard := authstepup.ProtectedRouteGuard{
		Registry: activationTestRegistry{action: action}, TargetLoader: &loader,
		PepperProvider: provider, TokenConsumer: activationTestConsumer{allow: allowConsume},
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" },
	}
	expected := expectedVersion
	authorization, decision, err := guard.AuthorizeProtectedResourceRoute(context.Background(), authstepup.ProtectedRouteGuardRequest{
		AuthContext: authstepup.AuthContext{
			ActorID: activationTestActorID, ActorType: authstepup.ActorTypeTenantMember,
			TenantID: scope.TenantID, SessionID: "activation-test-session",
			DeviceBindingID: "activation-test-device",
			Capabilities: authstepup.CapabilitySnapshot{
				ActorID: activationTestActorID, ActorType: authstepup.ActorTypeTenantMember,
				TenantID: scope.TenantID, Capabilities: []string{action.Capability},
				Version: "activation-test", LoadedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
			},
		},
		RouteMethod: http.MethodPost, RoutePattern: commercialConfigurationActivationPath,
		ActionKey: action.ActionKey, Capability: action.Capability,
		TargetType: authstepup.CommercialConfigurationTargetType, TargetID: targetID,
		ExpectedVersion: &expected, ActorTenantIDs: []string{scope.TenantID},
		StepUpToken: token.Compact, RequestID: activationTestRequestID,
	})
	if err != nil {
		t.Fatalf("AuthorizeProtectedResourceRoute error: %v", err)
	}
	if allowConsume {
		if !decision.Allowed {
			t.Fatalf("guard decision = %#v, want allow", decision)
		}
		if _, ok := authorization.Snapshot(); !ok {
			t.Fatal("guard did not return sealed authorization")
		}
	} else if decision.Allowed {
		t.Fatalf("guard decision = %#v, want denial", decision)
	}
	return authorization
}

func activationTestTargetHash(
	t *testing.T,
	provider authstepup.PepperProvider,
	scope tenantscope.Scope,
	targetID string,
	expectedVersion uint64,
) string {
	t.Helper()
	payload := struct {
		ActionKey       string  `json:"action_key"`
		ActorID         string  `json:"actor_id"`
		Binding         string  `json:"binding"`
		CaseID          *string `json:"case_id"`
		ExpectedVersion *uint64 `json:"expected_version,omitempty"`
		OwnerActorID    *string `json:"owner_actor_id"`
		TargetID        string  `json:"target_id"`
		TargetType      string  `json:"target_type"`
		TenantID        *string `json:"tenant_id"`
		Version         string  `json:"v"`
	}{
		ActionKey: authstepup.StepUpActionCommercialConfigurationActivate,
		ActorID:   activationTestActorID, Binding: string(authstepup.TargetBindingResource),
		ExpectedVersion: &expectedVersion, TargetID: targetID,
		TargetType: authstepup.CommercialConfigurationTargetType,
		TenantID:   &scope.TenantID, Version: authstepup.TargetHashExpectedVersionBindingV2,
	}
	canonical, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	pepper, err := provider.ActivePepper(context.Background(), authstepup.TargetHashPepperPurpose)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, pepper.Secret)
	if _, err := mac.Write(canonical); err != nil {
		t.Fatal(err)
	}
	return "v1:" + pepper.ID + ":" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
