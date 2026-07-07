package authstepup_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authstepup/testfixtures"
	"github.com/zapna/core/internal/idempotency"
)

func TestConcurrencyMatrixCoversRequiredRaces(t *testing.T) {
	required := []string{
		"parallel_adapter_context_mutation",
		"concurrent_kratos_revocation_during_challenge_create",
		"concurrent_assurance_downgrade_during_challenge_create",
		"exactly_one_token_consume_success",
		"otp_resend_race_all_buckets",
		"registry_disable_during_challenge_or_consume",
	}
	seen := map[string]testfixtures.ConcurrencyCase{}
	for _, row := range testfixtures.ConcurrencyCaseRows() {
		if row.Name == "" || row.Invariant == "" || row.ExpectedObservation == "" {
			t.Fatalf("concurrency row incomplete: %#v", row)
		}
		seen[row.Name] = row
	}
	for _, name := range required {
		if _, ok := seen[name]; !ok {
			t.Fatalf("concurrency matrix missing %s", name)
		}
	}
	if !seen["exactly_one_token_consume_success"].RequiresPostgres {
		t.Fatalf("durable token consume race must be marked Postgres-required")
	}
	if !seen["otp_resend_race_all_buckets"].RequiresRedis {
		t.Fatalf("OTP resend threshold race must be marked Redis-required")
	}
}

func TestConcurrencyAdapterContextReplayMutatesRevokedDeviceOnce(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	hasher, err := authstepup.NewReferenceHasher([]byte("v2-026-concurrency-matrix-hasher-32"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	store := &concurrencyAdapterStore{
		actor: authstepup.ActorBinding{ActorID: testfixtures.CustomerActorID(), ActorType: authstepup.ActorTypeCustomer},
	}
	service := &authstepup.AdapterContextService{
		Store:               store,
		IdempotencyStore:    idempotency.NewMemoryStoreWithClock(func() time.Time { return now }),
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		ReferenceHasher:     hasher,
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "77777777-7777-4777-8777-777777777777" },
	}
	request := authstepup.AdapterContextRequest{
		Method:                 "POST",
		Path:                   "/v1/auth/session/context",
		Body:                   []byte(`{"device_binding_id":"44444444-4444-4444-8444-444444444444"}`),
		DeviceBindingID:        testfixtures.DeviceBindingID(),
		RequestID:              "88888888-8888-4888-8888-888888888888",
		CorrelationID:          "corr-v2-026-concurrency",
		IdempotencyKey:         "adapter-context-concurrency-v2-026",
		IdempotencyScope:       authstepup.DefaultAdapterContextIdempotencyScope,
		RequiredAssuranceLevel: authstepup.AssuranceLevel2,
		Evidence: authstepup.KratosEvidence{
			KratosIdentityID:   "kratos-identity-v2-026",
			RawKratosSessionID: "kratos-session-v2-026",
			AssuranceLevel:     authstepup.AssuranceLevel2,
			AuthTime:           now.Add(-10 * time.Minute),
			AuthenticatedAt:    now.Add(-time.Minute),
			ExpiresAt:          now.Add(time.Minute),
			ActiveMethods:      []authstepup.ProofMethod{authstepup.ProofMethodOTP},
			IdentityState:      authstepup.IdentityStateActive,
			SessionState:       authstepup.SessionStateRevoked,
		},
	}

	var wg sync.WaitGroup
	results := make(chan authstepup.AdapterContextResult, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := service.ValidateAdapterContext(context.Background(), request)
			if err != nil {
				t.Errorf("ValidateAdapterContext returned error: %v", err)
				return
			}
			results <- result
		}()
	}
	wg.Wait()
	close(results)

	var denied int
	for result := range results {
		if result.Decision.Code == authstepup.CodeIdentitySessionInvalid || result.Decision.Code == "idempotency.in_progress" {
			denied++
		}
	}
	if denied != 12 {
		t.Fatalf("denied adapter-context results = %d, want 12", denied)
	}
	if got := store.deviceMutations.Load(); got != 1 {
		t.Fatalf("revoked device mutations = %d, want exactly one", got)
	}
	if status := store.lastStatus.Load(); status != authstepup.DeviceStatusRevoked {
		t.Fatalf("last device status = %v, want %s", status, authstepup.DeviceStatusRevoked)
	}
}

func TestConcurrencyKratosRevocationAndDowngradeDuringChallengeCreateDoNotIssueChallenges(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 0, 0, 0, time.UTC)
	hasher, err := authstepup.NewReferenceHasher([]byte("v2-026-challenge-race-hasher-32b"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*authstepup.KratosEvidence)
	}{
		{name: "revoked", mutate: func(e *authstepup.KratosEvidence) { e.SessionState = authstepup.SessionStateRevoked }},
		{name: "downgraded", mutate: func(e *authstepup.KratosEvidence) { e.AssuranceLevel = authstepup.AssuranceLevel1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			start := make(chan struct{})
			authenticator := &slice20EvidenceRaceAuthenticator{
				start:  start,
				now:    now,
				hasher: hasher,
				authContext: slice20ChallengeAuthContext(now, []string{
					"customer.account.delete",
				}),
				evidence: slice20ActiveKratosEvidence(now),
			}
			store := &slice20ChallengeStore{}
			service := &authstepup.StepUpChallengeService{
				IdempotencyStore: idempotency.NewMemoryStoreWithClock(func() time.Time { return now }),
				Authenticator:    authenticator,
				Store:            store,
				Now:              func() time.Time { return now },
			}

			results := make(chan error, 16)
			var wg sync.WaitGroup
			for i := 0; i < cap(results); i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					_, err := service.CreateStepUpChallenge(context.Background(), slice20ChallengeRequest(i))
					results <- err
				}(i)
			}

			mutated := slice20ActiveKratosEvidence(now)
			test.mutate(&mutated)
			authenticator.setEvidence(mutated)
			close(start)
			wg.Wait()
			close(results)

			for err := range results {
				if err == nil {
					t.Fatalf("CreateStepUpChallenge succeeded during %s race", test.name)
				}
				if problem := authstepup.StepUpChallengeProblemFromError(err); problem.Code != authstepup.CodeIdentitySessionInvalid {
					t.Fatalf("problem = %#v, want identity session invalid", problem)
				}
			}
			if got := store.creationCount(); got != 0 {
				t.Fatalf("challenge creations = %d, want 0", got)
			}
			if got := store.denialCount(); got != 0 {
				t.Fatalf("challenge denials = %d, want 0 before idempotency begins", got)
			}
		})
	}
}

func TestConcurrencyOTPResendRaceEnforcesEveryConfiguredBucketLimit(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 15, 0, 0, time.UTC)
	otpBuckets := []authstepup.RateLimitBucketID{
		authstepup.BucketOTPSendPhonePurpose10m,
		authstepup.BucketOTPSendPhonePurpose24h,
		authstepup.BucketOTPSendIPNetworkPurpose10m,
		authstepup.BucketOTPSendDevicePurpose10m,
		authstepup.BucketProofResendDecision30s,
		authstepup.BucketProofVerifyHandoffFlowTTL,
		authstepup.BucketProofVerifyHandoffPhonePurpose10m,
	}
	for _, bucketID := range otpBuckets {
		t.Run(string(bucketID), func(t *testing.T) {
			bucket, ok := authstepup.RateLimitBucketByID(bucketID)
			if !ok {
				t.Fatalf("bucket %s missing", bucketID)
			}
			evaluator := authstepup.RateLimitEvaluator{
				Redis:    authstepup.NewMemoryRateLimitCounterStore(),
				Fallback: authstepup.NewMemoryRateLimitCounterStore(),
				Peppers: slice20PepperProvider{peppers: map[string]authstepup.Pepper{
					authstepup.RateLimitKeyPepperPurpose: {ID: "rate-limit", Secret: []byte("slice20-rate-limit-key-pepper-32b")},
				}},
				Now: func() time.Time { return now },
			}
			attempts := bucket.Limit + 12
			results := make(chan authstepup.RateLimitDecision, attempts)
			var wg sync.WaitGroup
			for i := 0; i < attempts; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					decision, err := evaluator.Evaluate(context.Background(), []authstepup.RateLimitBucketID{bucketID}, slice20RateLimitInput())
					if err != nil {
						t.Errorf("Evaluate returned error: %v", err)
						return
					}
					results <- decision
				}()
			}
			wg.Wait()
			close(results)

			var allowed, denied int
			for decision := range results {
				if decision.Allowed {
					allowed++
					continue
				}
				if decision.Code != bucket.ErrorCode {
					t.Fatalf("denial code = %s, want %s for %s", decision.Code, bucket.ErrorCode, bucketID)
				}
				denied++
			}
			if allowed != bucket.Limit || denied != attempts-bucket.Limit {
				t.Fatalf("%s allowed/denied = %d/%d, want %d/%d", bucketID, allowed, denied, bucket.Limit, attempts-bucket.Limit)
			}
		})
	}
}

func TestConcurrencyRegistryDisableDuringChallengeCreateOrTokenConsumeFailsClosed(t *testing.T) {
	now := time.Date(2026, 6, 30, 13, 30, 0, 0, time.UTC)
	t.Run("challenge_create", func(t *testing.T) {
		start := make(chan struct{})
		registry := &slice20BlockingRegistry{
			start:  start,
			action: slice20DisabledAccountDeleteAction(now),
		}
		store := &slice20ChallengeStore{idempotency: idempotency.NewMemoryStoreWithClock(func() time.Time { return now })}
		service := &authstepup.StepUpChallengeService{
			IdempotencyStore: store.idempotency,
			Authenticator: &slice20StaticChallengeAuthenticator{result: authstepup.StepUpChallengeAuthResult{
				Context:  slice20ChallengeAuthContext(now, []string{"customer.account.delete"}),
				Evidence: slice20ActiveKratosEvidence(now),
				Decision: slice20Allow(authstepup.AuditEventIdentityAdapterValidated),
			}},
			Registry: registry,
			Store:    store,
			Now:      func() time.Time { return now },
			NewEventID: func() string {
				return "aaaaaaaa-aaaa-4aaa-8aaa-000000000001"
			},
		}

		results := make(chan error, 12)
		var wg sync.WaitGroup
		for i := 0; i < cap(results); i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				_, err := service.CreateStepUpChallenge(context.Background(), slice20ChallengeRequest(i))
				results <- err
			}(i)
		}
		close(start)
		wg.Wait()
		close(results)

		for err := range results {
			if err == nil {
				t.Fatalf("CreateStepUpChallenge succeeded while registry disabled")
			}
			if problem := authstepup.StepUpChallengeProblemFromError(err); problem.Code != authstepup.CodeStepUpActionDisabled {
				t.Fatalf("problem = %#v, want disabled registry problem", problem)
			}
		}
		if got := store.creationCount(); got != 0 {
			t.Fatalf("challenge creations = %d, want 0", got)
		}
		if got := store.denialCount(); got != cap(results) {
			t.Fatalf("challenge denials = %d, want %d", got, cap(results))
		}
	})

	t.Run("token_consume", func(t *testing.T) {
		start := make(chan struct{})
		guard, consumer, writer := testfixtures.DisabledAccountDeleteProtectedRouteGuardFixture(now, start)
		authContext := slice20ChallengeAuthContext(now, []string{"customer.account.delete"})

		results := make(chan authstepup.AuthorizationDecision, 12)
		var wg sync.WaitGroup
		for i := 0; i < cap(results); i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				decision, err := guard.GuardProtectedRoute(context.Background(), authstepup.ProtectedRouteGuardRequest{
					AuthContext:   authContext,
					RouteMethod:   "DELETE",
					RoutePattern:  "/v1/users/me",
					ActionKey:     authstepup.StepUpActionAccountDelete,
					Capability:    "customer.account.delete",
					TargetActorID: authContext.ActorID,
					StepUpToken:   fmt.Sprintf("invalid-disabled-registry-token-%02d", i),
					RequestID:     fmt.Sprintf("req-slice20-disabled-consume-%02d", i),
				})
				if err != nil {
					t.Errorf("GuardProtectedRoute returned error: %v", err)
					return
				}
				results <- decision
			}(i)
		}
		close(start)
		wg.Wait()
		close(results)

		for decision := range results {
			if decision.Allowed || decision.Code != authstepup.CodeStepUpActionDisabled {
				t.Fatalf("guard decision = %#v, want disabled registry denial", decision)
			}
		}
		if got := consumer.Calls(); got != 0 {
			t.Fatalf("token consumer calls = %d, want 0", got)
		}
		if got := len(writer.Events); got != cap(results) {
			t.Fatalf("audit denial events = %d, want %d", got, cap(results))
		}
	})
}

type concurrencyAdapterStore struct {
	actor           authstepup.ActorBinding
	deviceMutations atomic.Int64
	lastStatus      atomic.Value
}

func (s *concurrencyAdapterStore) LookupActiveActorByKratosIdentityHash(context.Context, []byte) (authstepup.ActorBinding, authstepup.AuthorizationDecision, error) {
	if s.actor.ActorID == "" {
		return authstepup.ActorBinding{}, authstepup.AuthorizationDecision{Code: authstepup.CodeIdentitySessionInvalid}, nil
	}
	return s.actor, authstepup.AuthorizationDecision{Allowed: true, AuditEvent: authstepup.AuditEventIdentityAdapterValidated}, nil
}

func (s *concurrencyAdapterStore) CurrentCapabilitySnapshot(context.Context, authstepup.ActorBinding, string) (authstepup.CapabilitySnapshot, error) {
	return authstepup.CapabilitySnapshot{
		ActorID:      testfixtures.CustomerActorID(),
		ActorType:    authstepup.ActorTypeCustomer,
		Capabilities: []string{authstepup.CapabilityAuthSessionLogoutAllOwn},
		LoadedAt:     time.Now().Add(-time.Minute),
		ExpiresAt:    time.Now().Add(time.Minute),
	}, nil
}

func (s *concurrencyAdapterStore) LookupActiveDevice(context.Context, authstepup.ActorBinding, string, authstepup.DeviceBindingProof) (authstepup.DevicePosture, authstepup.AuthorizationDecision, error) {
	return authstepup.DevicePosture{DeviceBindingID: testfixtures.DeviceBindingID(), Trusted: true}, authstepup.AuthorizationDecision{Allowed: true, AuditEvent: string(authstepup.EventAuthIdentityAdapterAccepted)}, nil
}

func (s *concurrencyAdapterStore) UpdateDeviceStatusWithSecurityEventAndIdempotency(context.Context, audit.SecurityEventTxWriter, audit.SecurityEvent, authstepup.AdapterContextIdempotencyCompletion, authstepup.ActorBinding, string, string, string, time.Time) error {
	if s.lastStatus.Load() == authstepup.DeviceStatusRevoked {
		return errors.New("duplicate revoked device mutation")
	}
	s.deviceMutations.Add(1)
	s.lastStatus.Store(authstepup.DeviceStatusRevoked)
	return nil
}

type slice20EvidenceRaceAuthenticator struct {
	start       <-chan struct{}
	now         time.Time
	hasher      authstepup.ReferenceHasher
	authContext authstepup.AuthContext
	mu          sync.Mutex
	evidence    authstepup.KratosEvidence
}

func (a *slice20EvidenceRaceAuthenticator) setEvidence(evidence authstepup.KratosEvidence) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.evidence = evidence
}

func (a *slice20EvidenceRaceAuthenticator) AuthenticateStepUpChallenge(context.Context, authstepup.StepUpChallengeAuthRequest) (authstepup.StepUpChallengeAuthResult, error) {
	<-a.start
	a.mu.Lock()
	evidence := a.evidence
	a.mu.Unlock()
	adapterDecision := authstepup.ValidateKratosEvidence(evidence, authstepup.EvidencePolicy{
		Now:                    a.now,
		RequiredAssuranceLevel: authstepup.AssuranceLevel2,
		ReferenceHasher:        a.hasher,
	})
	return authstepup.StepUpChallengeAuthResult{
		Context:  a.authContext,
		Evidence: evidence,
		Decision: authstepup.AuthorizationDecision{
			Allowed:      adapterDecision.Allowed,
			Code:         adapterDecision.Code,
			DenialReason: adapterDecision.DenialReason,
			AuditEvent:   adapterDecision.AuditEvent,
			SafeDiff:     adapterDecision.SafeAuditFields,
		},
	}, nil
}

type slice20StaticChallengeAuthenticator struct {
	result authstepup.StepUpChallengeAuthResult
}

func (a *slice20StaticChallengeAuthenticator) AuthenticateStepUpChallenge(context.Context, authstepup.StepUpChallengeAuthRequest) (authstepup.StepUpChallengeAuthResult, error) {
	return a.result, nil
}

type slice20BlockingRegistry struct {
	start  <-chan struct{}
	action authstepup.StepUpAction
}

func (r *slice20BlockingRegistry) LookupStepUpAction(context.Context, string) (authstepup.StepUpAction, authstepup.AuthorizationDecision, error) {
	<-r.start
	return r.action, slice20Deny(authstepup.CodeStepUpActionDisabled, string(authstepup.EventAuthStepUpDenied)), nil
}

type slice20ChallengeStore struct {
	idempotency idempotency.Store
	mu          sync.Mutex
	creations   int
	denials     int
}

func (s *slice20ChallengeStore) RecordStepUpChallengeCreation(ctx context.Context, _ authstepup.StepUpChallengeRecord, _ audit.SecurityEvent, completion authstepup.StepUpChallengeIdempotencyCompletion) error {
	s.mu.Lock()
	s.creations++
	s.mu.Unlock()
	if s.idempotency != nil {
		return s.idempotency.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body)
	}
	return nil
}

func (s *slice20ChallengeStore) RecordStepUpChallengeDenial(ctx context.Context, _ audit.SecurityEvent, completion authstepup.StepUpChallengeIdempotencyCompletion) error {
	s.mu.Lock()
	s.denials++
	s.mu.Unlock()
	if s.idempotency != nil {
		return s.idempotency.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body)
	}
	return nil
}

func (s *slice20ChallengeStore) creationCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.creations
}

func (s *slice20ChallengeStore) denialCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.denials
}

type slice20PepperProvider struct {
	peppers map[string]authstepup.Pepper
}

func (p slice20PepperProvider) ActivePepper(_ context.Context, purpose string) (authstepup.Pepper, error) {
	pepper, ok := p.peppers[purpose]
	if !ok {
		return authstepup.Pepper{}, authstepup.ErrPepperUnavailable
	}
	return pepper, nil
}

func (p slice20PepperProvider) PepperByID(_ context.Context, purpose string, pepperID string) (authstepup.Pepper, error) {
	pepper, ok := p.peppers[purpose]
	if !ok || pepper.ID != pepperID {
		return authstepup.Pepper{}, authstepup.ErrPepperUnavailable
	}
	return pepper, nil
}

func slice20ChallengeRequest(index int) authstepup.StepUpChallengeRequest {
	return authstepup.StepUpChallengeRequest{
		ActionKey:          authstepup.StepUpActionAccountDelete,
		TargetType:         "actor",
		TargetID:           testfixtures.CustomerActorID(),
		DeviceBindingProof: "v1:44444444-4444-4444-8444-444444444444:slice20-device-proof",
		Method:             "POST",
		Path:               authstepup.DefaultStepUpChallengePath,
		Body:               []byte(`{"action_key":"account_delete","target_type":"actor","target_id":"11111111-1111-4111-8111-111111111111"}`),
		RequestID:          fmt.Sprintf("req-slice20-challenge-%02d", index),
		IdempotencyKey:     fmt.Sprintf("slice20-challenge-key-%02d", index),
		RawSessionEvidence: "kratos-session",
	}
}

func slice20ChallengeAuthContext(now time.Time, capabilities []string) authstepup.AuthContext {
	return authstepup.AuthContext{
		ActorID:         testfixtures.CustomerActorID(),
		ActorType:       authstepup.ActorTypeCustomer,
		SessionID:       testfixtures.SessionID(),
		DeviceBindingID: testfixtures.DeviceBindingID(),
		AssuranceLevel:  authstepup.AssuranceLevel2,
		Capabilities: authstepup.CapabilitySnapshot{
			ActorID:      testfixtures.CustomerActorID(),
			ActorType:    authstepup.ActorTypeCustomer,
			Capabilities: append([]string(nil), capabilities...),
			Version:      "slice20-concurrency",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(time.Minute),
		},
	}
}

func slice20ActiveKratosEvidence(now time.Time) authstepup.KratosEvidence {
	return authstepup.KratosEvidence{
		KratosIdentityID:   "kratos-identity-slice20",
		RawKratosSessionID: "kratos-session-slice20",
		AssuranceLevel:     authstepup.AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-time.Minute),
		ExpiresAt:          now.Add(time.Minute),
		ActiveMethods:      []authstepup.ProofMethod{authstepup.ProofMethodOTP},
		IdentityState:      authstepup.IdentityStateActive,
		SessionState:       authstepup.SessionStateActive,
	}
}

func slice20RateLimitInput() authstepup.RateLimitKeyInput {
	return authstepup.RateLimitKeyInput{
		PhoneHMAC:             testfixtures.NonZeroDigest(0x41),
		Purpose:               authstepup.ProofPurposeLogin,
		IPNetworkHash:         testfixtures.NonZeroDigest(0x51),
		DeviceBindingID:       testfixtures.DeviceBindingID(),
		ClientFingerprintHash: "hmac-sha256:" + "1111111111111111111111111111111111111111111111111111111111111111",
		ProofSendDecisionID:   "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		KratosFlowRefHash:     testfixtures.NonZeroDigest(0x61),
		ActorID:               testfixtures.CustomerActorID(),
		ActionKey:             authstepup.StepUpActionAccountDelete,
		TargetHash:            "v1:target:" + base64.RawURLEncoding.EncodeToString(testfixtures.NonZeroDigest(0x71)),
		ChallengeID:           "cccccccc-dddd-4eee-8fff-111111111111",
		ProofFlowTTL:          2 * time.Minute,
	}
}

func slice20DisabledAccountDeleteAction(now time.Time) authstepup.StepUpAction {
	return authstepup.StepUpAction{
		ActionKey:         authstepup.StepUpActionAccountDelete,
		OwnerSpecID:       "V2-027",
		Capability:        "customer.account.delete",
		AllowedActorTypes: []authstepup.ActorType{authstepup.ActorTypeCustomer},
		ProofPolicy:       authstepup.ProofPolicyCustomerOTPDevice,
		TTLSeconds:        180,
		TargetBinding:     authstepup.TargetBindingActor,
		TwoPersonPolicy:   authstepup.TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/users/me"},
		AuditEvent:        string(authstepup.EventAuthStepUpDenied),
		Enabled:           false,
		EnforcementMode:   authstepup.EnforcementModeDisabled,
		RegistryVersion:   7,
		DisabledAt:        now.Add(-time.Minute),
		DisabledReason:    "slice20_concurrency_test",
		DisabledByActorID: testfixtures.PlatformActorID(),
	}
}

func slice20Allow(event string) authstepup.AuthorizationDecision {
	return authstepup.AuthorizationDecision{
		Allowed:    true,
		AuditEvent: event,
		SafeDiff:   map[string]any{"authz_outcome": "allow"},
	}
}

func slice20Deny(code string, event string) authstepup.AuthorizationDecision {
	return authstepup.AuthorizationDecision{
		Code:         code,
		DenialReason: authstepup.DenialReasonRegistryDisabled,
		AuditEvent:   event,
		SafeDiff:     map[string]any{"authz_outcome": "deny"},
	}
}

func slice20IncrementingUUID(prefix string) func() string {
	var value atomic.Int64
	return func() string {
		next := value.Add(1)
		return fmt.Sprintf("%s%012x", prefix, next)
	}
}
