package authstepup

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestAdapterContextIntegration(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	rawIdentityID := fmt.Sprintf("kratos-identity-%d", runID)
	rawSessionID := fmt.Sprintf("kratos-session-%d", runID)
	identityDigest, err := hasher.KratosIdentityDigest(rawIdentityID)
	if err != nil {
		t.Fatalf("KratosIdentityDigest: %v", err)
	}
	actorID := integrationUUID(runID, 501)
	deviceID := integrationUUID(runID, 502)
	capability := fmt.Sprintf("tenant.auth.context.%d", runID)

	insertAuthActorIdentity(t, ctx, pool, actorID, identityDigest, ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, capability)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	service := &AdapterContextService{
		Store:               NewPostgresAdapterContextStore(pool),
		IdempotencyStore:    idempotency.NewPostgresStore(pool),
		SecurityEventWriter: audit.NewPostgresWriter(pool),
		ReferenceHasher:     hasher,
		Now: func() time.Time {
			return now
		},
	}
	request := integrationAdapterContextRequest(now, rawIdentityID, rawSessionID, deviceID, "adapter-context-integration-key-a")

	first, err := service.ValidateAdapterContext(ctx, request)
	if err != nil {
		t.Fatalf("ValidateAdapterContext first: %v", err)
	}
	if !first.Decision.Allowed || first.Context.ActorID != actorID || first.Context.TenantID != storeTestTenantA || first.Context.SessionID == "" {
		t.Fatalf("first adapter context = %#v", first)
	}
	if strings.Contains(first.Context.SessionID, rawSessionID) || strings.Contains(first.Context.KratosSessionIDHash, rawSessionID) {
		t.Fatalf("adapter context leaked raw Kratos session: %#v", first.Context)
	}

	replayRequest := request
	replayRequest.RequestID = integrationUUID(runID, 503)
	replay, err := service.ValidateAdapterContext(ctx, replayRequest)
	if err != nil {
		t.Fatalf("ValidateAdapterContext replay: %v", err)
	}
	if !replay.Replayed || replay.Context.SessionID != first.Context.SessionID {
		t.Fatalf("replay adapter context = %#v, want replay of %q", replay, first.Context.SessionID)
	}

	conflictRequest := request
	conflictRequest.Body = []byte(fmt.Sprintf(`{"device_binding_id":%q,"client_hint":"changed"}`, deviceID))
	conflict, err := service.ValidateAdapterContext(ctx, conflictRequest)
	if err != nil {
		t.Fatalf("ValidateAdapterContext conflict: %v", err)
	}
	if conflict.Decision.Code != "idempotency.key_reuse" {
		t.Fatalf("conflict decision = %#v", conflict.Decision)
	}

	assertAdapterContextPersistence(t, ctx, pool, rawIdentityID, rawSessionID, request.IdempotencyKey)

	revokedRequest := integrationAdapterContextRequest(now, rawIdentityID, rawSessionID, deviceID, "adapter-context-integration-key-b")
	revokedRequest.Evidence.SessionState = SessionStateRevoked
	revoked, err := service.ValidateAdapterContext(ctx, revokedRequest)
	if err != nil {
		t.Fatalf("ValidateAdapterContext revoked: %v", err)
	}
	if revoked.Decision.Code != CodeIdentitySessionInvalid || revoked.Decision.DenialReason != DenialReasonSessionRevoked {
		t.Fatalf("revoked result = %#v", revoked)
	}
	assertDeviceStatus(t, ctx, pool, deviceID, DeviceStatusRevoked)
}

func TestAdapterContextIntegrationConcurrentDuplicateRevokedEvidence(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	rawIdentityID := fmt.Sprintf("kratos-identity-concurrent-%d", runID)
	rawSessionID := fmt.Sprintf("kratos-session-concurrent-%d", runID)
	identityDigest, err := hasher.KratosIdentityDigest(rawIdentityID)
	if err != nil {
		t.Fatalf("KratosIdentityDigest: %v", err)
	}
	actorID := integrationUUID(runID, 701)
	deviceID := integrationUUID(runID, 702)
	capability := fmt.Sprintf("tenant.auth.context.concurrent.%d", runID)

	insertAuthActorIdentity(t, ctx, pool, actorID, identityDigest, ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, capability)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	service := &AdapterContextService{
		Store:               NewPostgresAdapterContextStore(pool),
		IdempotencyStore:    idempotency.NewPostgresStore(pool),
		SecurityEventWriter: audit.NewPostgresWriter(pool),
		ReferenceHasher:     hasher,
		Now:                 func() time.Time { return now },
	}
	request := integrationAdapterContextRequest(now, rawIdentityID, rawSessionID, deviceID, "adapter-context-concurrent-key")
	request.Evidence.SessionState = SessionStateRevoked

	var wg sync.WaitGroup
	results := make(chan AdapterContextResult, 12)
	errors := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			req := request
			req.RequestID = integrationUUID(runID, int64(800+index))
			result, err := service.ValidateAdapterContext(ctx, req)
			if err != nil {
				errors <- err
				return
			}
			results <- result
		}(i)
	}
	wg.Wait()
	close(results)
	close(errors)

	for err := range errors {
		t.Fatalf("concurrent adapter context error: %v", err)
	}
	var denied int
	for result := range results {
		switch result.Decision.Code {
		case CodeIdentitySessionInvalid, "idempotency.in_progress":
			denied++
		default:
			t.Fatalf("unexpected concurrent result: %#v", result)
		}
	}
	if denied != 12 {
		t.Fatalf("concurrent denied results = %d, want 12", denied)
	}
	assertDeviceStatus(t, ctx, pool, deviceID, DeviceStatusRevoked)
	assertConcurrentAdapterContextPersistence(t, ctx, pool, deviceID, request.IdempotencyKey)
}

func integrationAdapterContextRequest(now time.Time, rawIdentityID string, rawSessionID string, deviceID string, key string) AdapterContextRequest {
	return AdapterContextRequest{
		Method:                 "POST",
		Path:                   "/v1/auth/session/context",
		Body:                   []byte(fmt.Sprintf(`{"device_binding_id":%q}`, deviceID)),
		TenantID:               storeTestTenantA,
		DeviceBindingID:        deviceID,
		DeviceBindingProof:     integrationDeviceBindingProof(deviceID),
		RequestID:              integrationUUID(now.UnixNano(), 601),
		CorrelationID:          "corr-integration",
		ClientOperationID:      "client-op-integration",
		IdempotencyKey:         key,
		IdempotencyScope:       DefaultAdapterContextIdempotencyScope,
		RequiredAssuranceLevel: AssuranceLevel2,
		Evidence: KratosEvidence{
			KratosIdentityID:   rawIdentityID,
			RawKratosSessionID: rawSessionID,
			AssuranceLevel:     AssuranceLevel2,
			AuthTime:           now.Add(-10 * time.Minute),
			AuthenticatedAt:    now.Add(-5 * time.Minute),
			ExpiresAt:          now.Add(10 * time.Minute),
			ActiveMethods:      []ProofMethod{ProofMethodTOTP},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		},
	}
}

func assertConcurrentAdapterContextPersistence(t *testing.T, ctx context.Context, beginner any, deviceID string, idempotencyKey string) {
	t.Helper()

	err := db.WithTenant(ctx, beginner, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "test:adapter-context-concurrency",
	}, func(ctx context.Context, tx db.Tx) error {
		var idempotencyRows int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM idempotency_record
			WHERE key = $1
			  AND state = 'completed'
		`, idempotencyKey).Scan(&idempotencyRows); err != nil {
			return fmt.Errorf("read concurrent idempotency_record: %w", err)
		}
		if idempotencyRows != 1 {
			return fmt.Errorf("concurrent idempotency rows = %d, want 1", idempotencyRows)
		}
		var revokedEvents int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM auth_security_event
			WHERE event_name = 'auth.identity_adapter.denied'
			  AND device_binding_id = $1
			  AND reason_code = 'session_revoked'
		`, deviceID).Scan(&revokedEvents); err != nil {
			return fmt.Errorf("read concurrent revoked events: %w", err)
		}
		if revokedEvents != 1 {
			return fmt.Errorf("concurrent revoked events = %d, want 1", revokedEvents)
		}
		var deniedEvents int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM auth_security_event
			WHERE event_name = 'auth.identity_adapter.denied'
			  AND device_binding_id = $1
		`, deviceID).Scan(&deniedEvents); err != nil {
			return fmt.Errorf("read concurrent denied events: %w", err)
		}
		if deniedEvents < 1 {
			return fmt.Errorf("concurrent denied events = %d, want at least 1", deniedEvents)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertAdapterContextPersistence(t *testing.T, ctx context.Context, beginner any, rawIdentityID string, rawSessionID string, idempotencyKey string) {
	t.Helper()

	err := db.WithTenant(ctx, beginner, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "test:adapter-context-assert",
	}, func(ctx context.Context, tx db.Tx) error {
		var idempotencyRows int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM idempotency_record
			WHERE key = $1
			  AND state = 'completed'
		`, idempotencyKey).Scan(&idempotencyRows); err != nil {
			return fmt.Errorf("read idempotency_record: %w", err)
		}
		if idempotencyRows != 1 {
			return fmt.Errorf("idempotency rows = %d, want 1", idempotencyRows)
		}

		var payloadText string
		if err := tx.QueryRow(ctx, `
			SELECT safe_payload::text
			FROM auth_security_event
			WHERE event_name = 'auth.identity_adapter.accepted'
			ORDER BY created_at DESC
			LIMIT 1
		`).Scan(&payloadText); err != nil {
			return fmt.Errorf("read auth_security_event payload: %w", err)
		}
		if strings.Contains(payloadText, rawIdentityID) || strings.Contains(payloadText, rawSessionID) {
			return fmt.Errorf("auth_security_event leaked raw Kratos material: %s", payloadText)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertDeviceStatus(t *testing.T, ctx context.Context, pool queryablePool, deviceID string, want string) {
	t.Helper()

	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "test:adapter-context-device-status",
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `
			SELECT status
			FROM auth_device_binding
			WHERE id = $1
		`, deviceID).Scan(&status); err != nil {
			return fmt.Errorf("read auth_device_binding status: %w", err)
		}
		if status != want {
			return fmt.Errorf("device status = %q, want %q", status, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

type queryablePool interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}
