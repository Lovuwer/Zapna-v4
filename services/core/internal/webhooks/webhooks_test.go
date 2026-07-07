package webhooks

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

const (
	testRequestID = "33333333-3333-4333-8333-333333333333"
	testTenantA   = "11111111-1111-4111-8111-111111111111"
)

func TestIngressVerifiesSignatureBeforeParsingBody(t *testing.T) {
	store := NewMemoryReceiptStore()
	auditor := &recordingSecurityAuditor{}
	extractor := func(context.Context, *http.Request) (ProviderEvent, error) {
		t.Fatal("extractor must not parse JSON before signature verification succeeds")
		return ProviderEvent{}, nil
	}
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return ErrSignatureInvalid
		}),
		Extractor: extractor,
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			t.Fatal("resolver must not run on invalid signatures")
			return TenantResolution{}, nil
		}),
		Receipts:        store,
		SecurityAuditor: auditor,
		Now:             fixedNow,
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", brokenJSON())
	req.Header.Set("Authorization", "Bearer attacker-token")
	req.Header.Set("X-Request-ID", testRequestID)

	result, err := ingress.Receive(context.Background(), req)
	if err != nil {
		t.Fatalf("Receive returned unexpected error: %v", err)
	}
	if result.Status != http.StatusUnauthorized || result.Problem.Code != "webhook.signature_invalid" {
		t.Fatalf("result = %#v, want 401 webhook.signature_invalid", result)
	}
	if len(store.All()) != 1 {
		t.Fatalf("receipt count = %d, want 1 failed receipt", len(store.All()))
	}
	if got := store.All()[0].SignatureStatus; got != SignatureFailed {
		t.Fatalf("signature status = %s, want %s", got, SignatureFailed)
	}
	if len(auditor.events) != 1 {
		t.Fatalf("security audit events = %#v, want one", auditor.events)
	}
	if auditor.events[0].TenantID != "" {
		t.Fatalf("signature failure audit tenant = %q, want empty", auditor.events[0].TenantID)
	}
}

func TestIngressPersistsVerifiedMalformedJSONReceipt(t *testing.T) {
	store := NewMemoryReceiptStore()
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return nil
		}),
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			t.Fatal("resolver must not run when verified body is malformed JSON")
			return TenantResolution{}, nil
		}),
		Receipts: store,
		Now:      fixedNow,
	})
	body := []byte(`{"provider_event_id":`)
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(body))
	req.Header.Set("X-Request-ID", testRequestID)

	result, err := ingress.Receive(context.Background(), req)
	if err != nil {
		t.Fatalf("Receive returned unexpected error: %v", err)
	}
	if result.Status != http.StatusBadRequest || result.Problem.Code != "request.invalid_json" {
		t.Fatalf("result = %#v, want 400 request.invalid_json", result)
	}

	receipts := store.All()
	if len(receipts) != 1 {
		t.Fatalf("receipt count = %d, want one verified malformed-json receipt", len(receipts))
	}
	receipt := receipts[0]
	if receipt.SignatureStatus != SignatureVerified ||
		receipt.State != ReceiptDeadLettered ||
		receipt.ErrorCode != "request.invalid_json" ||
		receipt.RawBodyHash != SHA256Hex(body) ||
		receipt.ResolvedTenantID != "" ||
		receipt.ProviderEventID != "" {
		t.Fatalf("malformed-json receipt = %#v, want verified dead-letter with raw hash and no tenant/event authority", receipt)
	}
}

func TestIngressPersistsVerifiedReceiptBeforeResolverFailure(t *testing.T) {
	store := NewMemoryReceiptStore()
	resolverErr := errors.New("server-owned tenant mapping unavailable")
	body := []byte(`{"provider_event_id":"evt_mapping_error","object_ref_type":"payment","object_ref_id":"pay_123"}`)
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return nil
		}),
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			return TenantResolution{}, resolverErr
		}),
		Receipts: store,
		Now:      fixedNow,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(body))
	req.Header.Set("X-Request-ID", testRequestID)

	_, err := ingress.Receive(context.Background(), req)
	if !errors.Is(err, resolverErr) {
		t.Fatalf("Receive error = %v, want resolver error", err)
	}
	receipts := store.All()
	if len(receipts) != 1 {
		t.Fatalf("receipt count = %d, want verified receipt persisted before resolver failure", len(receipts))
	}
	receipt := receipts[0]
	if receipt.ProviderEventID != "evt_mapping_error" ||
		receipt.State != ReceiptDeadLettered ||
		receipt.ErrorCode != "webhook.tenant_resolution_failed" ||
		receipt.ResolvedTenantID != "" {
		t.Fatalf("resolver failure receipt = %#v, want dead-lettered verified evidence without tenant authority", receipt)
	}
}

func TestIngressDeadLettersInvalidResolvedTenantInsteadOfLeavingVerifiedReceipt(t *testing.T) {
	store := NewMemoryReceiptStore()
	body := []byte(`{"provider_event_id":"evt_bad_tenant","object_ref_type":"payment","object_ref_id":"pay_bad_tenant"}`)
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return nil
		}),
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			return TenantResolution{Resolved: true}, nil
		}),
		Receipts: store,
		Now:      fixedNow,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(body))
	req.Header.Set("X-Request-ID", testRequestID)

	_, err := ingress.Receive(context.Background(), req)
	if !errors.Is(err, ErrReceiptInvariantViolation) {
		t.Fatalf("Receive error = %v, want invariant violation for missing resolved tenant", err)
	}
	receipts := store.All()
	if len(receipts) != 1 {
		t.Fatalf("receipt count = %d, want one failure-transitioned receipt", len(receipts))
	}
	if receipts[0].State != ReceiptDeadLettered || receipts[0].ErrorCode != "webhook.tenant_resolution_failed" {
		t.Fatalf("receipt after invalid tenant resolution = %#v, want dead-lettered tenant resolution failure", receipts[0])
	}
}

func TestIngressRejectsOversizedRawBodyBeforeSignatureVerification(t *testing.T) {
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			t.Fatal("verifier must not run for oversized raw bodies")
			return nil
		}),
		Extractor: JSONEventExtractor,
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			t.Fatal("resolver must not run for oversized raw bodies")
			return TenantResolution{}, nil
		}),
		Receipts: NewMemoryReceiptStore(),
		Now:      fixedNow,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", strings.NewReader(strings.Repeat("x", 1024*1024+1)))
	req.Header.Set("X-Request-ID", testRequestID)

	result, err := ingress.Receive(context.Background(), req)
	if err != nil {
		t.Fatalf("Receive returned unexpected error: %v", err)
	}
	if result.Status != http.StatusRequestEntityTooLarge || result.Problem.Code != "request.body_too_large" {
		t.Fatalf("result = %#v, want 413 request.body_too_large", result)
	}
}

func TestIngressFailsClosedWhenSignatureFailureCannotBeAudited(t *testing.T) {
	store := NewMemoryReceiptStore()
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return ErrSignatureInvalid
		}),
		Receipts: store,
		Now:      fixedNow,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", brokenJSON())
	req.Header.Set("X-Request-ID", testRequestID)

	_, err := ingress.Receive(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), "provider security auditor required") {
		t.Fatalf("Receive error = %v, want fail-closed missing security auditor error", err)
	}
	receipts := store.All()
	if len(receipts) != 1 || receipts[0].ErrorCode != "webhook.signature_invalid" {
		t.Fatalf("signature failure receipts = %#v, want persisted failed-signature evidence", receipts)
	}
}

func TestHMACVerifierValidatesRawBodyTimestampAndAccountSecret(t *testing.T) {
	raw := []byte(`{"provider_event_id":"evt_1"}`)
	occurredAt := fixedNow()
	verifier := HMACVerifier{
		SignatureHeader: "X-Test-Signature",
		Secret: StaticSecretResolver(map[string][]byte{
			"acct_test": []byte("test-secret"),
		}),
		Now: func() time.Time { return occurredAt.Add(time.Minute) },
	}
	signature := HMACSHA256Signature([]byte("test-secret"), occurredAt, raw)

	err := verifier.Verify(context.Background(), VerificationRequest{
		Provider:           "testpay",
		Headers:            http.Header{"X-Test-Signature": []string{signature}},
		Timestamp:          occurredAt,
		Tolerance:          5 * time.Minute,
		ProviderAccountRef: "acct_test",
		RawBody:            raw,
	})
	if err != nil {
		t.Fatalf("Verify valid signature returned error: %v", err)
	}

	err = verifier.Verify(context.Background(), VerificationRequest{
		Provider:           "testpay",
		Headers:            http.Header{"X-Test-Signature": []string{signature}},
		Timestamp:          occurredAt.Add(-10 * time.Minute),
		Tolerance:          5 * time.Minute,
		ProviderAccountRef: "acct_test",
		RawBody:            raw,
	})
	if !errors.Is(err, ErrSignatureInvalid) {
		t.Fatalf("stale Verify error = %v, want ErrSignatureInvalid", err)
	}
}

func TestIngressAuditsProhibitedTenantAuthoritySpoofWithSafeFields(t *testing.T) {
	store := NewMemoryReceiptStore()
	auditor := &recordingSecurityAuditor{}
	body := []byte(`{"provider_event_id":"evt_spoof","tenant_id":"` + testTenantA + `","object_ref_type":"order","object_ref_id":"ord_123"}`)
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return nil
		}),
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			return TenantResolution{Resolved: false}, nil
		}),
		Receipts:        store,
		SecurityAuditor: auditor,
		Now:             fixedNow,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(body))
	req.Header.Set("X-Zapna-Tenant-ID", testTenantA)
	req.Header.Set("X-Request-ID", testRequestID)

	result, err := ingress.Receive(context.Background(), req)
	if err != nil {
		t.Fatalf("Receive returned error: %v", err)
	}
	if result.Status != http.StatusAccepted {
		t.Fatalf("status = %d, want accepted after ignoring spoofed tenant authority", result.Status)
	}
	if len(auditor.events) != 1 {
		t.Fatalf("security audit events = %#v, want one spoofed-authority audit", auditor.events)
	}
	event := auditor.events[0]
	if event.Code != "webhook.tenant_authority_prohibited" ||
		event.Provider != "testpay" ||
		event.ProviderAccountRef != "acct_test" ||
		event.RequestID != testRequestID ||
		event.TenantID != "" {
		t.Fatalf("spoof audit event = %#v, want safe provider/request classification without raw tenant id", event)
	}
	if strings.Contains(strings.Join(anyArgsToStrings([]any{event.Provider, event.ProviderAccountRef, event.RequestID, event.Code, event.TenantID}), " "), testTenantA) {
		t.Fatalf("spoof audit event leaked raw spoofed tenant id: %#v", event)
	}
}

func TestIngressIgnoresBearerAndSpoofedTenantForUnresolvedReceipt(t *testing.T) {
	store := NewMemoryReceiptStore()
	auditor := &recordingSecurityAuditor{}
	var resolverInput TenantResolutionRequest
	body := []byte(`{"provider_event_id":"evt_unmapped","tenant_id":"` + testTenantA + `","object_ref_type":"order","object_ref_id":"ord_123"}`)
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return nil
		}),
		Extractor: JSONEventExtractor,
		Resolver: TenantResolverFunc(func(ctx context.Context, req TenantResolutionRequest) (TenantResolution, error) {
			resolverInput = req
			return TenantResolution{Resolved: false}, nil
		}),
		Receipts:        store,
		SecurityAuditor: auditor,
		Now:             fixedNow,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(body))
	req.Header.Set("Authorization", "Bearer attacker-token")
	req.Header.Set("X-Zapna-Tenant-ID", "22222222-2222-4222-8222-222222222222")
	req.Header.Set("X-Request-ID", testRequestID)

	result, err := ingress.Receive(context.Background(), req)
	if err != nil {
		t.Fatalf("Receive returned error: %v", err)
	}
	if result.Status != http.StatusAccepted || result.Problem.Code != "webhook.tenant_unresolved" {
		t.Fatalf("result = %#v, want 202 webhook.tenant_unresolved", result)
	}
	receipts := store.All()
	if len(receipts) != 1 {
		t.Fatalf("receipt count = %d, want 1", len(receipts))
	}
	receipt := receipts[0]
	if receipt.State != ReceiptTenantUnresolved || receipt.ErrorCode != "webhook.tenant_unresolved" || receipt.ResolvedTenantID != "" {
		t.Fatalf("receipt unresolved fields = %#v", receipt)
	}
	if resolverInput.ProviderAccountRef != "acct_test" || resolverInput.ProviderEventID != "evt_unmapped" {
		t.Fatalf("resolver input = %#v, want server-owned account and provider event", resolverInput)
	}
	if resolverInput.SpoofedTenantID != "" {
		t.Fatalf("resolver must not receive spoofed tenant authority, got %q", resolverInput.SpoofedTenantID)
	}
	if len(auditor.events) != 1 || auditor.events[0].Code != "webhook.tenant_authority_prohibited" {
		t.Fatalf("spoof audit events = %#v, want one prohibited-authority audit", auditor.events)
	}
}

func TestIngressMapsConflictingDuplicateProviderEventToControlledConflict(t *testing.T) {
	store := NewMemoryReceiptStore()
	auditor := &recordingSecurityAuditor{}
	ingress := NewIngress(IngressOptions{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		Verifier: SignatureVerifierFunc(func(context.Context, VerificationRequest) error {
			return nil
		}),
		Resolver: TenantResolverFunc(func(context.Context, TenantResolutionRequest) (TenantResolution, error) {
			return TenantResolution{Resolved: false}, nil
		}),
		Receipts:        store,
		SecurityAuditor: auditor,
		Now:             fixedNow,
	})

	firstBody := []byte(`{"provider_event_id":"evt_conflict","object_ref_type":"payment","object_ref_id":"pay_original"}`)
	firstReq := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(firstBody))
	firstReq.Header.Set("X-Request-ID", testRequestID)
	firstResult, err := ingress.Receive(context.Background(), firstReq)
	if err != nil {
		t.Fatalf("first Receive returned error: %v", err)
	}
	if firstResult.Status != http.StatusAccepted || firstResult.Problem.Code != "webhook.tenant_unresolved" {
		t.Fatalf("first result = %#v, want accepted unresolved receipt", firstResult)
	}

	conflictingBody := []byte(`{"provider_event_id":"evt_conflict","object_ref_type":"payment","object_ref_id":"pay_conflicting"}`)
	conflictingReq := httptest.NewRequest(http.MethodPost, "/v1/webhooks/testpay/events", bytesReader(conflictingBody))
	conflictingReq.Header.Set("X-Request-ID", testRequestID)
	conflict, err := ingress.Receive(context.Background(), conflictingReq)
	if err != nil {
		t.Fatalf("conflicting Receive returned error: %v, want controlled conflict result", err)
	}
	if conflict.Status != http.StatusConflict || conflict.Problem.Code != "idempotency.key_reuse" {
		t.Fatalf("conflicting result = %#v, want 409 idempotency.key_reuse", conflict)
	}
	if len(auditor.events) != 1 {
		t.Fatalf("security audit events = %#v, want one duplicate-conflict audit", auditor.events)
	}
	event := auditor.events[0]
	if event.Code != "webhook.duplicate_conflict" ||
		event.Provider != "testpay" ||
		event.ProviderAccountRef != "acct_test" ||
		event.RequestID != testRequestID ||
		event.TenantID != "" {
		t.Fatalf("duplicate-conflict audit event = %#v, want safe provider/request classification without tenant", event)
	}
}

func TestReceiptStoreResolvesTenantUnresolvedWithServerOwnedTenantID(t *testing.T) {
	store := NewMemoryReceiptStore()
	receipt := WebhookReceipt{
		Provider:           "testpay",
		ProviderEventID:    "evt_late_mapping",
		RawBodyHash:        "hash_late_mapping",
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		State:              ReceiptTenantUnresolved,
		ErrorCode:          "webhook.tenant_unresolved",
		RequestID:          testRequestID,
		ReceivedAt:         fixedNow(),
	}
	inserted, err := store.Insert(context.Background(), receipt, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("insert unresolved receipt returned error: %v", err)
	}

	resolved, err := store.ResolveTenant(context.Background(), inserted.Receipt.ID, testTenantA)
	if err != nil {
		t.Fatalf("ResolveTenant returned error: %v", err)
	}
	if resolved.State != ReceiptTenantResolved ||
		resolved.ResolvedTenantID != testTenantA ||
		resolved.ErrorCode != "" ||
		resolved.SignatureStatus != SignatureVerified {
		t.Fatalf("resolved receipt = %#v, want tenant_resolved with server-owned tenant and cleared unresolved error", resolved)
	}
}

func TestReceiptStoreDetectsDuplicateProviderEventsAndHashConflicts(t *testing.T) {
	store := NewMemoryReceiptStore()
	first := WebhookReceipt{
		Provider:           "testpay",
		ProviderEventID:    "evt_dup",
		RawBodyHash:        "hash_a",
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		State:              ReceiptVerified,
		RequestID:          testRequestID,
		ReceivedAt:         fixedNow(),
	}
	inserted, err := store.Insert(context.Background(), first, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("first insert returned error: %v", err)
	}
	if inserted.Duplicate {
		t.Fatalf("first insert marked duplicate")
	}

	replay, err := store.Insert(context.Background(), first, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("exact replay returned error: %v", err)
	}
	if !replay.Duplicate || replay.Receipt.State != ReceiptDuplicate {
		t.Fatalf("exact replay = %#v, want duplicate terminal receipt", replay)
	}

	conflicting := first
	conflicting.RawBodyHash = "hash_b"
	_, err = store.Insert(context.Background(), conflicting, DuplicatePolicy{})
	if !errors.Is(err, ErrDuplicateReceiptConflict) {
		t.Fatalf("conflicting duplicate error = %v, want ErrDuplicateReceiptConflict", err)
	}
}

func TestReceiptStoreRawBodyHashDeduplicationRequiresProviderOptIn(t *testing.T) {
	store := NewMemoryReceiptStore()
	first := WebhookReceipt{
		Provider:           "testpay",
		RawBodyHash:        "hash_without_event_id",
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		State:              ReceiptVerified,
		RequestID:          testRequestID,
		ReceivedAt:         fixedNow(),
	}
	if _, err := store.Insert(context.Background(), first, DuplicatePolicy{}); err != nil {
		t.Fatalf("first insert returned error: %v", err)
	}
	second := first
	second.ID = "44444444-4444-4444-8444-444444444444"
	replay, err := store.Insert(context.Background(), second, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("second non-opt-in insert returned error: %v", err)
	}
	if replay.Duplicate {
		t.Fatalf("raw body replay without opt-in was marked duplicate: %#v", replay)
	}

	optInStore := NewMemoryReceiptStore()
	if _, err := optInStore.Insert(context.Background(), first, DuplicatePolicy{RawBodyHashUnique: true}); err != nil {
		t.Fatalf("first opt-in insert returned error: %v", err)
	}
	replay, err = optInStore.Insert(context.Background(), second, DuplicatePolicy{RawBodyHashUnique: true})
	if err != nil {
		t.Fatalf("raw body opt-in replay returned error: %v", err)
	}
	if !replay.Duplicate || replay.Receipt.State != ReceiptDuplicate {
		t.Fatalf("raw body opt-in replay = %#v, want duplicate receipt", replay)
	}
}

func TestReceiptStoreRejectsResolvedStatesWithoutTenant(t *testing.T) {
	store := NewMemoryReceiptStore()
	for _, state := range []ReceiptState{ReceiptTenantResolved, ReceiptDispatched, ReceiptProcessed} {
		_, err := store.Insert(context.Background(), WebhookReceipt{
			Provider:           "testpay",
			RawBodyHash:        "hash_missing_tenant_" + string(state),
			SignatureStatus:    SignatureVerified,
			ProviderAccountRef: "acct_test",
			State:              state,
			RequestID:          testRequestID,
			ReceivedAt:         fixedNow(),
		}, DuplicatePolicy{})
		if !errors.Is(err, ErrReceiptInvariantViolation) {
			t.Fatalf("insert state %s error = %v, want ErrReceiptInvariantViolation", state, err)
		}
	}
}

func TestReceiptStateMachineAllowsUnresolvedAndAuditedDeadLetterReplay(t *testing.T) {
	allowed := []ReceiptState{
		ReceiptReceived,
		ReceiptVerified,
		ReceiptTenantUnresolved,
		ReceiptDeadLettered,
		ReceiptDispatched,
	}
	got := []ReceiptState{ReceiptReceived}
	for _, next := range allowed[1:] {
		if err := ValidateTransition(got[len(got)-1], next, TransitionAudit{
			Capability: "webhook.receipt.replay",
			Reason:     "operator requested safe replay",
		}); err != nil {
			t.Fatalf("transition %s -> %s returned error: %v", got[len(got)-1], next, err)
		}
		got = append(got, next)
	}
	if !reflect.DeepEqual(got, allowed) {
		t.Fatalf("states = %#v, want %#v", got, allowed)
	}

	err := ValidateTransition(ReceiptDeadLettered, ReceiptDispatched, TransitionAudit{
		Capability: "webhook.receipt.replay",
	})
	if !errors.Is(err, ErrReceiptTransitionDenied) {
		t.Fatalf("dead-letter replay without reason error = %v, want ErrReceiptTransitionDenied", err)
	}

	err = ValidateTransition(ReceiptProcessed, ReceiptDispatched, TransitionAudit{
		Capability: "webhook.receipt.replay",
		Reason:     "try to replay terminal processed",
	})
	if !errors.Is(err, ErrReceiptTransitionDenied) {
		t.Fatalf("processed replay error = %v, want ErrReceiptTransitionDenied", err)
	}
}

func TestDeadLetterReplayTransitionRequiresDurableAudit(t *testing.T) {
	receipt := WebhookReceipt{
		ID:                 "55555555-5555-4555-8555-555555555555",
		Provider:           "testpay",
		RawBodyHash:        "hash_replay",
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		ResolvedTenantID:   testTenantA,
		State:              ReceiptDeadLettered,
		RequestID:          testRequestID,
		ReceivedAt:         fixedNow(),
	}
	audit := TransitionAudit{
		Capability: "webhook.receipt.replay",
		Reason:     "case CASE-123 confirmed provider retry is safe",
		ActorID:    "99999999-9999-4999-8999-999999999999",
		RequestID:  testRequestID,
		At:         fixedNow(),
	}

	_, err := ApplyReceiptTransition(context.Background(), receipt, ReceiptDispatched, audit, nil)
	if !errors.Is(err, ErrReceiptAuditRequired) {
		t.Fatalf("dead-letter replay without durable auditor error = %v, want ErrReceiptAuditRequired", err)
	}

	auditor := &recordingReceiptTransitionAuditor{}
	updated, err := ApplyReceiptTransition(context.Background(), receipt, ReceiptDispatched, audit, auditor)
	if err != nil {
		t.Fatalf("audited dead-letter replay returned error: %v", err)
	}
	if updated.State != ReceiptDispatched {
		t.Fatalf("updated state = %s, want %s", updated.State, ReceiptDispatched)
	}
	if len(auditor.events) != 1 {
		t.Fatalf("audit events = %#v, want one durable replay event", auditor.events)
	}
	event := auditor.events[0]
	if event.Capability != "webhook.receipt.replay" ||
		event.Reason != audit.Reason ||
		event.ActorID != audit.ActorID ||
		event.RequestID != testRequestID ||
		event.ReceiptID != receipt.ID ||
		event.FromState != ReceiptDeadLettered ||
		event.ToState != ReceiptDispatched {
		t.Fatalf("replay audit event = %#v, want exact capability/reason/request evidence", event)
	}
}

func TestPostgresReceiptTransitionAuditorWritesSafeAdminAudit(t *testing.T) {
	db := newRecordingAuditBeginner()
	auditor := NewPostgresReceiptTransitionAuditor(db)
	event := ReceiptTransitionAuditEvent{
		ReceiptID:          "55555555-5555-4555-8555-555555555555",
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		ResolvedTenantID:   testTenantA,
		FromState:          ReceiptDeadLettered,
		ToState:            ReceiptDispatched,
		Capability:         "webhook.receipt.replay",
		Reason:             "case CASE-123 confirmed provider retry is safe",
		ActorID:            "99999999-9999-4999-8999-999999999999",
		RequestID:          testRequestID,
		At:                 fixedNow(),
	}

	if err := auditor.RecordReceiptTransition(context.Background(), event); err != nil {
		t.Fatalf("RecordReceiptTransition returned error: %v", err)
	}
	if db.directExec {
		t.Fatalf("RecordReceiptTransition wrote audit outside tenant transaction")
	}
	if !db.tx.committed || db.tx.rolledBack {
		t.Fatalf("audit transaction committed=%v rolled_back=%v, want committed only", db.tx.committed, db.tx.rolledBack)
	}
	assertSQLContains(t, db.tx.execSQL, "SET LOCAL app.tenant_id")
	assertSQLContains(t, db.tx.execSQL, "INSERT INTO api_audit_log")
	assertAuditArg := func(want any) {
		t.Helper()
		for _, got := range db.tx.execArgs {
			if got == want {
				return
			}
		}
		t.Fatalf("audit args = %#v, missing %v", db.tx.execArgs, want)
	}
	assertAuditArg("webhook.receipt.replay")
	assertAuditArg("case CASE-123 confirmed provider retry is safe")
	assertAuditArg("api_webhook_receipt")
	assertAuditArg(event.ReceiptID)
	if strings.Contains(strings.ToLower(strings.Join(anyArgsToStrings(db.tx.execArgs), " ")), "provider_event_id") {
		t.Fatalf("audit args include provider event id field: %#v", db.tx.execArgs)
	}
}

func TestPostgresProviderSecurityAuditorWritesPlatformGlobalAudit(t *testing.T) {
	db := newRecordingAuditBeginner()
	auditor := NewPostgresProviderSecurityAuditor(db)

	err := auditor.RecordProviderSecurity(context.Background(), SecurityAuditEvent{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		RequestID:          testRequestID,
		Code:               "webhook.signature_invalid",
		At:                 fixedNow(),
	})
	if err != nil {
		t.Fatalf("RecordProviderSecurity returned error: %v", err)
	}
	if db.directExec {
		t.Fatalf("RecordProviderSecurity wrote audit outside platform transaction")
	}
	assertSQLContains(t, db.tx.execSQL, "SET LOCAL app.tenant_id")
	assertAuditArg := func(want any) {
		t.Helper()
		for _, got := range db.tx.execArgs {
			if got == want {
				return
			}
		}
		t.Fatalf("audit args = %#v, missing %v", db.tx.execArgs, want)
	}
	assertAuditArg("00000000-0000-0000-0000-000000000000")
	assertAuditArg("webhook.signature_invalid")
	assertSQLContains(t, db.tx.execSQL, "provider_webhook")
	if strings.Contains(strings.ToLower(strings.Join(anyArgsToStrings(db.tx.execArgs), " ")), testTenantA) {
		t.Fatalf("provider security audit leaked spoofed tenant: %#v", db.tx.execArgs)
	}
}

func TestWebhookReceiptRepairMigrationAddsOptInRawHashAndStateConstraints(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "202607021002_v2_004_webhook_receipt_invariant_repair.sql")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read repair migration: %v", err)
	}
	sql := string(body)
	required := []string{
		"DROP INDEX IF EXISTS api_webhook_receipt_provider_raw_body_empty_event_uidx",
		"raw_body_hash_dedupe_enabled",
		"api_webhook_receipt_provider_raw_body_opt_in_uidx",
		"api_webhook_receipt_resolved_state_requires_tenant_chk",
		"VALIDATE CONSTRAINT api_webhook_receipt_resolved_state_requires_tenant_chk",
		"VALIDATE CONSTRAINT api_webhook_receipt_unresolved_state_requires_error_chk",
	}
	for _, needle := range required {
		if !strings.Contains(sql, needle) {
			t.Fatalf("repair migration missing %q:\n%s", needle, sql)
		}
	}
	down := sql[strings.Index(sql, "-- +goose Down"):]
	for _, forbidden := range []string{"DROP CONSTRAINT", "DROP COLUMN IF EXISTS raw_body_hash_dedupe_enabled"} {
		if strings.Contains(down, forbidden) {
			t.Fatalf("repair migration down is destructive (%q):\n%s", forbidden, down)
		}
	}
}

func brokenJSON() *strings.Reader {
	return strings.NewReader("{")
}

func bytesReader(body []byte) *strings.Reader {
	return strings.NewReader(string(body))
}

func fixedNow() time.Time {
	return time.Date(2026, 6, 28, 10, 30, 0, 0, time.UTC)
}

type recordingSecurityAuditor struct {
	events []SecurityAuditEvent
}

func (r *recordingSecurityAuditor) RecordProviderSecurity(ctx context.Context, event SecurityAuditEvent) error {
	r.events = append(r.events, event)
	return nil
}

type recordingReceiptTransitionAuditor struct {
	events []ReceiptTransitionAuditEvent
}

func (r *recordingReceiptTransitionAuditor) RecordReceiptTransition(ctx context.Context, event ReceiptTransitionAuditEvent) error {
	r.events = append(r.events, event)
	return nil
}

type recordingAuditBeginner struct {
	tx         *recordingAuditTx
	directExec bool
}

func newRecordingAuditBeginner() *recordingAuditBeginner {
	return &recordingAuditBeginner{tx: &recordingAuditTx{}}
}

func (r *recordingAuditBeginner) Begin(context.Context) (coredb.Tx, error) {
	return r.tx, nil
}

func (r *recordingAuditBeginner) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.directExec = true
	return r.tx.Exec(ctx, sql, args...)
}

type recordingAuditTx struct {
	execSQL    []string
	execArgs   []any
	committed  bool
	rolledBack bool
}

func (r *recordingAuditTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.execSQL = append(r.execSQL, sql)
	r.execArgs = append(r.execArgs, args...)
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (r *recordingAuditTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return recordingAuditRows{}, nil
}

func (r *recordingAuditTx) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("recordingAuditTx.QueryRow is not used")
}

func (r *recordingAuditTx) Commit(context.Context) error {
	r.committed = true
	return nil
}

func (r *recordingAuditTx) Rollback(context.Context) error {
	r.rolledBack = true
	return nil
}

type recordingAuditRows struct{}

func (recordingAuditRows) Close() {}

func (recordingAuditRows) Err() error { return nil }

func (recordingAuditRows) CommandTag() pgconn.CommandTag { return pgconn.NewCommandTag("SELECT 0") }

func (recordingAuditRows) FieldDescriptions() []pgconn.FieldDescription { return nil }

func (recordingAuditRows) Next() bool { return false }

func (recordingAuditRows) Scan(...any) error { return nil }

func (recordingAuditRows) Values() ([]any, error) { return nil, nil }

func (recordingAuditRows) RawValues() [][]byte { return nil }

func (recordingAuditRows) Conn() *pgx.Conn { return nil }

func assertSQLContains(t *testing.T, statements []string, want string) {
	t.Helper()
	for _, statement := range statements {
		if strings.Contains(statement, want) {
			return
		}
	}
	t.Fatalf("SQL statements = %#v, missing %q", statements, want)
}

func anyArgsToStrings(values []any) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, strings.ToLower(strings.TrimSpace(reflect.ValueOf(value).String())))
	}
	return result
}
