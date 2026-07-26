package idempotency

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
)

func TestCanonicalRequestHashIgnoresJSONOrderAndQueryOrder(t *testing.T) {
	left, err := CanonicalRequestHash(HashInput{Method: "post", Path: "/v1/customer/orders", RawQuery: "b=2&a=1", Body: []byte(`{"b":2,"a":1}`), ActorID: "a", ActorType: "customer", TenantID: "t", OperationID: "createOrder", Scope: "orders.create.v1"})
	if err != nil {
		t.Fatal(err)
	}
	right, err := CanonicalRequestHash(HashInput{Method: "POST", Path: "/v1/customer/orders", RawQuery: "a=1&b=2", Body: []byte(`{"a":1,"b":2}`), ActorID: "a", ActorType: "customer", TenantID: "t", OperationID: "createOrder", Scope: "orders.create.v1"})
	if err != nil {
		t.Fatal(err)
	}
	if left != right {
		t.Fatalf("expected canonical hashes to match")
	}
}

func TestIdempotencyCanonicalRequestHashExcludesRequestCorrelationAndClientOperationIDs(t *testing.T) {
	left, err := CanonicalRequestHash(HashInput{
		Method:             "POST",
		Path:               "/v1/auth/session/context",
		Body:               []byte(`{"device_binding_id":"device-a"}`),
		ActorID:            "actor-a",
		ActorType:          "customer",
		TenantID:           "tenant-a",
		Scope:              "auth.session.context.v1",
		ReplayEvidenceHash: "sha256:evidence-a",
		RequestID:          "11111111-1111-4111-8111-111111111111",
		CorrelationID:      "corr-a",
		ClientOperationID:  "client-op-a",
	})
	if err != nil {
		t.Fatal(err)
	}
	right, err := CanonicalRequestHash(HashInput{
		Method:             "POST",
		Path:               "/v1/auth/session/context",
		Body:               []byte(`{"device_binding_id":"device-a"}`),
		ActorID:            "actor-a",
		ActorType:          "customer",
		TenantID:           "tenant-a",
		Scope:              "auth.session.context.v1",
		ReplayEvidenceHash: "sha256:evidence-a",
		RequestID:          "22222222-2222-4222-8222-222222222222",
		CorrelationID:      "corr-b",
		ClientOperationID:  "client-op-b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if left != right {
		t.Fatalf("request, correlation, and client operation IDs must not affect canonical hash")
	}

	changedEvidence, err := CanonicalRequestHash(HashInput{
		Method:             "POST",
		Path:               "/v1/auth/session/context",
		Body:               []byte(`{"device_binding_id":"device-a"}`),
		ActorID:            "actor-a",
		ActorType:          "customer",
		TenantID:           "tenant-a",
		Scope:              "auth.session.context.v1",
		ReplayEvidenceHash: "sha256:evidence-b",
		RequestID:          "22222222-2222-4222-8222-222222222222",
		CorrelationID:      "corr-b",
		ClientOperationID:  "client-op-b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if changedEvidence == left {
		t.Fatalf("replay evidence fingerprint must affect canonical hash")
	}
}

func TestIdempotencyReplayConflictTenantSeparationAndConcurrentDuplicates(t *testing.T) {
	store := NewMemoryStore()
	record := Record{TenantID: "tenant-a", Scope: "auth.session.context.v1", Key: "idem-key-plan-026", RequestHash: "hash-a"}
	result, err := store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("first begin = %#v err=%v", result, err)
	}
	if err := store.Complete(ContextWithIdempotencyAttempt(context.Background(), result.Record.RequestID), record.TenantID, record.Scope, record.Key, 200, []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("complete: %v", err)
	}
	result, err = store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginReplay || string(result.Record.ResponseBody) != `{"ok":true}` {
		t.Fatalf("exact replay = %#v err=%v", result, err)
	}

	conflict := record
	conflict.RequestHash = "hash-b"
	result, err = store.Begin(context.Background(), conflict)
	if err != nil || result.Outcome != BeginKeyReuse {
		t.Fatalf("conflict replay = %#v err=%v", result, err)
	}

	tenantB := record
	tenantB.TenantID = "tenant-b"
	result, err = store.Begin(context.Background(), tenantB)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("same key should be isolated per tenant, got %#v err=%v", result, err)
	}

	concurrent := Record{TenantID: "tenant-a", Scope: "auth.session.context.v1", Key: "idem-key-concurrent-026", RequestHash: "hash-c"}
	var started atomic.Int32
	var inProgress atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := store.Begin(context.Background(), concurrent)
			if err != nil {
				t.Errorf("concurrent begin: %v", err)
				return
			}
			switch result.Outcome {
			case BeginStarted:
				started.Add(1)
			case BeginInProgress:
				inProgress.Add(1)
			default:
				t.Errorf("concurrent outcome = %#v", result)
			}
		}()
	}
	wg.Wait()
	if started.Load() != 1 || inProgress.Load() != 19 {
		t.Fatalf("concurrent duplicate outcomes started=%d in_progress=%d", started.Load(), inProgress.Load())
	}
}

func TestValidateKeyRejectsPIIAndBearerLikeValues(t *testing.T) {
	for _, key := range []string{"short", "Bearer.abc.def", "customer@example.com", "phone-9876543210"} {
		if err := ValidateKey(key); !errors.Is(err, ErrKeyInvalid) && !errors.Is(err, ErrKeyMissing) {
			t.Fatalf("expected invalid key for %q, got %v", key, err)
		}
	}
}

func TestMemoryStoreReplayInProgressAndMismatch(t *testing.T) {
	store := NewMemoryStore()
	record := Record{TenantID: "t", Scope: "s", Key: "idem-key-1", RequestHash: "hash-1"}
	result, err := store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("expected started, got %#v err=%v", result, err)
	}
	result, err = store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginInProgress {
		t.Fatalf("expected in progress, got %#v err=%v", result, err)
	}
	mismatch := record
	mismatch.RequestHash = "hash-2"
	result, err = store.Begin(context.Background(), mismatch)
	if err != nil || result.Outcome != BeginKeyReuse {
		t.Fatalf("expected key reuse, got %#v err=%v", result, err)
	}
	if err := store.Complete(ContextWithIdempotencyAttempt(context.Background(), result.Record.RequestID), "t", "s", "idem-key-1", 201, []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	result, err = store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginReplay || result.Record.ResponseStatus != 201 {
		t.Fatalf("expected replay, got %#v err=%v", result, err)
	}
}

func TestMemoryStoreExpiredCompletedKeyStartsFreshRequest(t *testing.T) {
	store := NewMemoryStore()
	expired := Record{
		TenantID:    "tenant-a",
		Scope:       "orders.create.v1",
		Key:         "idem-key-expired-1",
		RequestHash: "hash-old",
		ExpiresAt:   time.Now().UTC().Add(-time.Minute),
	}
	result, err := store.Begin(context.Background(), expired)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("expired first begin = %#v err=%v", result, err)
	}
	if err := store.Complete(ContextWithIdempotencyAttempt(context.Background(), result.Record.RequestID), expired.TenantID, expired.Scope, expired.Key, 201, []byte(`{"old":true}`)); err != nil {
		t.Fatalf("complete expired record: %v", err)
	}

	fresh := expired
	fresh.RequestHash = "hash-new"
	fresh.ExpiresAt = time.Now().UTC().Add(time.Hour)
	result, err = store.Begin(context.Background(), fresh)
	if err != nil || result.Outcome != BeginStarted || result.Record.RequestHash != "hash-new" {
		t.Fatalf("expired key should start fresh request, got %#v err=%v", result, err)
	}
	if err := store.Complete(ContextWithIdempotencyAttempt(context.Background(), result.Record.RequestID), fresh.TenantID, fresh.Scope, fresh.Key, 202, []byte(`{"new":true}`)); err != nil {
		t.Fatalf("complete fresh record: %v", err)
	}
	result, err = store.Begin(context.Background(), fresh)
	if err != nil || result.Outcome != BeginReplay || result.Record.ResponseStatus != 202 || string(result.Record.ResponseBody) != `{"new":true}` {
		t.Fatalf("fresh replay = %#v err=%v", result, err)
	}
}

func TestMemoryStoreFixedClockReplayDoesNotExpireAgainstWallClock(t *testing.T) {
	store := NewMemoryStore()
	fixedNow := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	record := Record{
		TenantID:    "tenant-a",
		Scope:       "auth.session.context.v1",
		Key:         "idem-key-fixed-clock",
		RequestHash: "hash-a",
		ExpiresAt:   fixedNow.Add(time.Hour),
	}
	result, err := store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("first fixed-clock begin = %#v err=%v", result, err)
	}
	if err := store.Complete(ContextWithIdempotencyAttempt(context.Background(), result.Record.RequestID), record.TenantID, record.Scope, record.Key, 200, []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("complete fixed-clock record: %v", err)
	}
	result, err = store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginReplay {
		t.Fatalf("fixed-clock replay = %#v err=%v", result, err)
	}
}

func TestMiddlewareDuplicateStormRunsOneSideEffect(t *testing.T) {
	store := NewMemoryStore()
	var sideEffects atomic.Int32
	handler := Middleware(MiddlewareConfig{
		Store:       store,
		Scope:       "orders.create.v1",
		OperationID: "createOrder",
		TenantID:    "tenant-a",
		ActorID:     "actor-a",
		ActorType:   "customer",
		TTL:         time.Hour,
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sideEffects.Add(1)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", nil)
			req.Header.Set(Header, "idem-key-1")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
		}()
	}
	wg.Wait()
	if sideEffects.Load() != 1 {
		t.Fatalf("expected one side effect, got %d", sideEffects.Load())
	}
}

func TestMiddlewareAuditsReplayAndKeyReuse(t *testing.T) {
	store := NewMemoryStore()
	writer := &audit.MemoryWriter{}
	var sideEffects atomic.Int32
	handler := Middleware(MiddlewareConfig{
		Store:       store,
		Scope:       "orders.create.v1",
		OperationID: "createOrder",
		TenantID:    "tenant-a",
		ActorID:     "actor-a",
		ActorType:   "customer",
		TTL:         time.Hour,
		AuditWriter: writer,
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sideEffects.Add(1)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))

	first := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc","qty":1}`))
	first.Header.Set(Header, "idem-key-audit-1")
	first.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333333")
	firstRec := httptest.NewRecorder()
	handler.ServeHTTP(firstRec, first)
	if firstRec.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want 201", firstRec.Code)
	}

	replay := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"qty":1,"sku":"abc"}`))
	replay.Header.Set(Header, "idem-key-audit-1")
	replay.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333334")
	replayRec := httptest.NewRecorder()
	handler.ServeHTTP(replayRec, replay)
	if replayRec.Code != http.StatusCreated ||
		replayRec.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
		replayRec.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay status/headers = %d/%q/%q, want replayed 201", replayRec.Code, replayRec.Header().Get("X-Zapna-Idempotency-Replayed"), replayRec.Header().Get("Idempotency-Replayed"))
	}

	keyReuse := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc","qty":2}`))
	keyReuse.Header.Set(Header, "idem-key-audit-1")
	keyReuse.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333335")
	keyReuseRec := httptest.NewRecorder()
	handler.ServeHTTP(keyReuseRec, keyReuse)
	if keyReuseRec.Code != http.StatusConflict {
		t.Fatalf("key reuse status = %d, want 409", keyReuseRec.Code)
	}
	if sideEffects.Load() != 1 {
		t.Fatalf("side effects = %d, want 1", sideEffects.Load())
	}
	if len(writer.Entries) != 2 {
		t.Fatalf("audit entries = %#v, want replay and key reuse", writer.Entries)
	}
	if writer.Entries[0].Action != "idempotency.replay" || writer.Entries[0].Decision != "replay" {
		t.Fatalf("replay audit = %#v", writer.Entries[0])
	}
	if writer.Entries[1].Action != "idempotency.key_reuse" || writer.Entries[1].Decision != "deny" {
		t.Fatalf("key reuse audit = %#v", writer.Entries[1])
	}
}

func TestMiddlewareFailsClosedWhenIdempotencyAuditFails(t *testing.T) {
	store := NewMemoryStore()
	writer := &audit.MemoryWriter{Err: errors.New("audit sink unavailable")}
	handler := Middleware(MiddlewareConfig{
		Store:       store,
		Scope:       "orders.create.v1",
		OperationID: "createOrder",
		TenantID:    "tenant-a",
		ActorID:     "actor-a",
		ActorType:   "customer",
		TTL:         time.Hour,
		AuditWriter: writer,
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))

	first := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc"}`))
	first.Header.Set(Header, "idem-key-audit-2")
	first.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333336")
	handler.ServeHTTP(httptest.NewRecorder(), first)

	replay := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc"}`))
	replay.Header.Set(Header, "idem-key-audit-2")
	replay.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333337")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, replay)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 when replay audit fails", rec.Code)
	}
}

func TestMiddlewareFailsClosedWhenIdempotencyAuditWriterMissing(t *testing.T) {
	store := NewMemoryStore()
	handler := Middleware(MiddlewareConfig{
		Store:       store,
		Scope:       "orders.create.v1",
		OperationID: "createOrder",
		TenantID:    "tenant-a",
		ActorID:     "actor-a",
		ActorType:   "customer",
		TTL:         time.Hour,
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))

	first := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc"}`))
	first.Header.Set(Header, "idem-key-audit-missing")
	first.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333346")
	handler.ServeHTTP(httptest.NewRecorder(), first)

	replay := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc"}`))
	replay.Header.Set(Header, "idem-key-audit-missing")
	replay.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333347")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, replay)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 when replay audit writer is missing", rec.Code)
	}
}

func TestMiddlewareDoesNotExposeSuccessWhenDurableCompleteFails(t *testing.T) {
	store := &completeFailingStore{RetryStore: NewMemoryStore(), err: errors.New("durable complete failed")}
	var sideEffects atomic.Int32
	handler := Middleware(MiddlewareConfig{
		Store:       store,
		Scope:       "orders.create.v1",
		OperationID: "createOrder",
		TenantID:    "tenant-a",
		ActorID:     "actor-a",
		ActorType:   "customer",
		TTL:         time.Hour,
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sideEffects.Add(1)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))

	req := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(`{"sku":"abc"}`))
	req.Header.Set(Header, "idem-key-complete-fail")
	req.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333338")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if sideEffects.Load() != 1 {
		t.Fatalf("side effects = %d, want handler to run once before completion failure", sideEffects.Load())
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 when durable completion fails; body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"created":true`) {
		t.Fatalf("durable completion failure exposed success body: %s", rec.Body.String())
	}
}

func TestMiddlewareCarriesStartedStoredResponseIdentityIntoHandlerContext(t *testing.T) {
	var captured StoredResponseCompletion
	handler := Middleware(MiddlewareConfig{
		Store: NewMemoryStore(), Scope: "upload.cancel.v1", OperationID: "cancelUpload",
		TenantID: "tenant-a", ActorID: "actor-a", ActorType: "tenant_member", TTL: time.Hour,
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ok bool
		captured, ok = StoredResponseCompletionFromContext(r.Context(), http.StatusOK, []byte(`{"ok":true}`))
		if !ok {
			t.Fatal("started request was missing stored-response execution identity")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	request.Header.Set(Header, "cancel-key")
	request.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333348")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || captured.TenantID != "tenant-a" || captured.Scope != "upload.cancel.v1" || captured.Key != "cancel-key" {
		t.Fatalf("response/completion = %d/%#v", response.Code, captured)
	}
}

func TestMiddlewarePreservesDomainCommittedStoredResponseWithoutOuterOverwrite(t *testing.T) {
	store := &countingCompleteStore{RetryStore: NewMemoryStore()}
	wantBody := []byte(`{"data":{"state":"cancelled"},"meta":{"served_at":"fixed"}}` + "\n")
	handler := Middleware(MiddlewareConfig{
		Store: store, Scope: "upload.cancel.v1", OperationID: "cancelUpload",
		TenantID: "tenant-a", ActorID: "actor-a", ActorType: "tenant_member", TTL: time.Hour,
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, ok := StoredResponseCompletionFromContext(r.Context(), http.StatusOK, wantBody)
		if !ok {
			t.Fatal("missing stored-response execution context")
		}
		if err := store.Complete(r.Context(), completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, completion.ResponseBody); err != nil {
			t.Fatalf("domain completion: %v", err)
		}
		if err := PrepareStoredResponseCompletion(r.Context(), completion); err != nil {
			t.Fatalf("prepare committed response: %v", err)
		}
		if err := CommitStoredResponseCompletion(r.Context()); err != nil {
			t.Fatalf("commit stored response: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(wantBody)
	}))

	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	request.Header.Set(Header, "atomic-cancel-key")
	request.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333349")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), wantBody) {
		t.Fatalf("response = %d/%q", response.Code, response.Body.Bytes())
	}
	if store.completeCalls.Load() != 1 {
		t.Fatalf("Complete calls = %d, want domain completion only", store.completeCalls.Load())
	}
}

func TestMiddlewareFailsClosedOnCommittedStoredResponseMismatch(t *testing.T) {
	store := NewMemoryStore()
	writer := &audit.MemoryWriter{}
	handler := Middleware(MiddlewareConfig{
		Store: store, Scope: "upload.cancel.v1", OperationID: "cancelUpload",
		TenantID: "tenant-a", ActorID: "actor-a", ActorType: "tenant_member", TTL: time.Hour,
		AuditWriter: writer,
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, ok := StoredResponseCompletionFromContext(r.Context(), http.StatusOK, []byte(`{"stored":true}`))
		if !ok {
			t.Fatal("missing stored-response execution context")
		}
		if err := store.Complete(r.Context(), completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, completion.ResponseBody); err != nil {
			t.Fatalf("domain completion: %v", err)
		}
		if err := PrepareStoredResponseCompletion(r.Context(), completion); err != nil {
			t.Fatalf("prepare stored response: %v", err)
		}
		if err := CommitStoredResponseCompletion(r.Context()); err != nil {
			t.Fatalf("commit stored response: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"different":true}`))
	}))

	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	request.Header.Set(Header, "atomic-mismatch-key")
	request.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333350")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "different") {
		t.Fatalf("mismatched response = %d/%q, want closed 500", response.Code, response.Body.String())
	}
	retry := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	retry.Header = request.Header.Clone()
	replayed := httptest.NewRecorder()
	handler.ServeHTTP(replayed, retry)
	if replayed.Code != http.StatusOK || replayed.Body.String() != `{"stored":true}` {
		t.Fatalf("durable artifact was overwritten: replay=%d/%q", replayed.Code, replayed.Body.String())
	}
}

func TestMiddlewareFailsClosedWhenPreparedStoredResponseDidNotCommit(t *testing.T) {
	store := NewMemoryStore()
	writer := &audit.MemoryWriter{}
	handler := Middleware(MiddlewareConfig{
		Store: store, Scope: "upload.cancel.v1", OperationID: "cancelUpload",
		TenantID: "tenant-a", ActorID: "actor-a", ActorType: "tenant_member", TTL: time.Hour,
		AuditWriter: writer,
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, ok := StoredResponseCompletionFromContext(r.Context(), http.StatusOK, []byte(`{"must_not_escape":true}`))
		if !ok {
			t.Fatal("missing stored-response execution context")
		}
		if err := PrepareStoredResponseCompletion(r.Context(), completion); err != nil {
			t.Fatalf("prepare stored response: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(completion.ResponseBody)
	}))

	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	request.Header.Set(Header, "atomic-rollback-key")
	request.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333351")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "must_not_escape") {
		t.Fatalf("uncommitted prepared response = %d/%q, want closed 500", response.Code, response.Body.String())
	}
	retry := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	retry.Header = request.Header.Clone()
	replayed := httptest.NewRecorder()
	handler.ServeHTTP(replayed, retry)
	if replayed.Code != http.StatusConflict || replayed.Header().Get("Retry-After") != "1" {
		t.Fatalf("uncommitted artifact became replayable: replay=%d/%q", replayed.Code, replayed.Body.String())
	}
}

func TestMiddlewareOuterCompletionCannotOverwriteAlreadyCompletedRecord(t *testing.T) {
	store := NewMemoryStore()
	handler := Middleware(MiddlewareConfig{
		Store: store, Scope: "upload.cancel.v1", OperationID: "cancelUpload",
		TenantID: "tenant-a", ActorID: "actor-a", ActorType: "tenant_member", TTL: time.Hour,
		AuditWriter: &audit.MemoryWriter{},
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, ok := StoredResponseCompletionFromContext(r.Context(), http.StatusOK, []byte(`{"canonical":true}`))
		if !ok {
			t.Fatal("missing stored-response execution context")
		}
		if err := store.Complete(r.Context(), completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, completion.ResponseBody); err != nil {
			t.Fatalf("concurrent domain completion: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"outer":true}`))
	}))

	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	request.Header.Set(Header, "outer-cas-key")
	request.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333352")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "outer") {
		t.Fatalf("outer overwrite response = %d/%q", response.Code, response.Body.String())
	}
	retry := httptest.NewRequest(http.MethodPost, "/v1/uploads/upload-id/cancel", nil)
	retry.Header = request.Header.Clone()
	replay := httptest.NewRecorder()
	handler.ServeHTTP(replay, retry)
	if replay.Code != http.StatusOK || replay.Body.String() != `{"canonical":true}` {
		t.Fatalf("canonical completion was overwritten: replay=%d/%q", replay.Code, replay.Body.String())
	}
}

type countingCompleteStore struct {
	RetryStore
	completeCalls atomic.Int32
}

func (store *countingCompleteStore) Complete(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	store.completeCalls.Add(1)
	return store.RetryStore.Complete(ctx, tenantID, scope, key, status, body)
}

type completeFailingStore struct {
	RetryStore
	err error
}

func (s *completeFailingStore) Complete(context.Context, string, string, string, int, []byte) error {
	return s.err
}

func (s *completeFailingStore) CompleteInProgressCAS(context.Context, string, string, string, string, string, int, []byte) error {
	return s.err
}

func TestReplayDigestVersionedDomainSeparatedLengthDelimited(t *testing.T) {
	left, err := replayDigest("ab", "c", "key", "hash", 200, []byte(`{"ok":true}`))
	if err != nil {
		t.Fatal(err)
	}
	right, err := replayDigest("a", "bc", "key", "hash", 200, []byte(`{"ok":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if left == right {
		t.Fatal("length-delimited tenant and scope values must not collide")
	}
}

func TestReplayDigestUsesExactReplayBytes(t *testing.T) {
	left, err := replayDigest("tenant-a", "scope-a", "key-a", "hash-a", 200, []byte(`{"a":1,"b":2}`))
	if err != nil {
		t.Fatal(err)
	}
	right, err := replayDigest("tenant-a", "scope-a", "key-a", "hash-a", 200, []byte(`{"b":2,"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if left == right {
		t.Fatal("digest must bind exact replay bytes")
	}
	if _, err := replayDigest("tenant-a", "scope-a", "key-a", "hash-a", http.StatusResetContent, nil); err != nil {
		t.Fatalf("205 empty response must be digestible: %v", err)
	}
	if _, err := replayDigest("tenant-a", "scope-a", "key-a", "hash-a", http.StatusResetContent, []byte(`unexpected`)); !errors.Is(err, ErrDurableReplayUnverified) {
		t.Fatalf("205 body error = %v", err)
	}
}

func TestMemoryStoreMarkFailedRetryableRequiresSameHashAndDurablePrecondition(t *testing.T) {
	store, record := startedMemoryRecord(t, "tenant-a", "retry-key")
	if _, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		ExpectedAttemptID: record.RequestID, SafeStatus: http.StatusServiceUnavailable, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("empty hash error = %v", err)
	}
	if _, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: "wrong", ExpectedAttemptID: record.RequestID, SafeStatus: http.StatusServiceUnavailable, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("wrong hash error = %v", err)
	}
	if _, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: http.StatusServiceUnavailable, SafeResponse: []byte(`{"retry":true}`),
	}); !errors.Is(err, ErrProofReferenceInvalid) {
		t.Fatalf("missing proof error = %v", err)
	}
	for _, raw := range []string{record.TenantID, record.Scope, record.Key, record.RequestHash, `{"retry":true}`} {
		if _, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
			RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: http.StatusServiceUnavailable, SafeResponse: []byte(`{"retry":true}`), ProofReference: raw,
		}); !errors.Is(err, ErrProofReferenceInvalid) {
			t.Fatalf("raw proof reference %q error = %v", raw, err)
		}
	}
	result, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: http.StatusServiceUnavailable, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	})
	if err != nil || !result.Won || result.Record.State != StateFailedRetry {
		t.Fatalf("mark retryable = %#v err=%v", result, err)
	}
}

func TestMemoryStoreMarkFailedRetryableRollbackLeavesInProgress(t *testing.T) {
	store, record := startedMemoryRecord(t, "tenant-a", "rollback-key")
	_, _ = store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: 204, SafeResponse: []byte(`not-empty`), ProofReference: "reconciled:no-side-effect",
	})
	result, err := store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginInProgress {
		t.Fatalf("invalid failure mutated state: %#v err=%v", result, err)
	}
}

func TestMemoryStoreRestartFailedRetryableSingleWinner(t *testing.T) {
	store, record := retryableMemoryRecord(t, "tenant-a", "restart-key")
	if _, err := store.RestartFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, ""); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("empty restart hash error = %v", err)
	}
	first, err := store.RestartFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || !first.Won || first.Record.State != StateInProgress || first.Record.RequestID == record.RequestID || first.Record.ResponseStatus != 0 || len(first.Record.ResponseBody) != 0 {
		t.Fatalf("first restart = %#v err=%v", first, err)
	}
	second, err := store.RestartFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || second.Won || second.Record.State != StateInProgress || second.Record.RequestID != first.Record.RequestID {
		t.Fatalf("second restart = %#v err=%v", second, err)
	}
	if _, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: first.Record.RequestID,
		SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); err != nil {
		t.Fatal(err)
	}
	third, err := store.RestartFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || !third.Won || third.Record.RequestID == first.Record.RequestID || third.Record.RequestID == record.RequestID {
		t.Fatalf("second generation restart = %#v err=%v", third, err)
	}
	if err := store.CompleteInProgressCAS(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash, first.Record.RequestID, 200, []byte(`{"stale":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("prior generation completion error = %v", err)
	}
}

func TestMemoryStoreRestartDoesNotTouchCompletedOrFailedTerminal(t *testing.T) {
	for _, state := range []string{StateCompleted, StateFailedTerminal} {
		store := NewMemoryStore()
		record := Record{TenantID: "tenant-a", Scope: "scope-a", Key: "terminal-" + state, RequestHash: "hash-a", State: state, ResponseStatus: 409, ResponseBody: []byte(`{"safe":true}`)}
		store.records[recordID(record.TenantID, record.Scope, record.Key)] = record
		if _, err := store.RestartFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash); !errors.Is(err, ErrRestartNotAllowed) {
			t.Fatalf("%s restart error = %v", state, err)
		}
		if got := store.records[recordID(record.TenantID, record.Scope, record.Key)]; got.State != state || string(got.ResponseBody) != `{"safe":true}` {
			t.Fatalf("%s changed: %#v", state, got)
		}
	}
}

func TestMemoryStoreCompletionCASRejectsStaleHash(t *testing.T) {
	store, record := startedMemoryRecord(t, "tenant-a", "complete-cas-key")
	if err := store.CompleteInProgressCAS(context.Background(), record.TenantID, record.Scope, record.Key, "", record.RequestID, 200, []byte(`{"ok":true}`)); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("empty completion hash error = %v", err)
	}
	if err := store.CompleteInProgressCAS(context.Background(), record.TenantID, record.Scope, record.Key, "stale", record.RequestID, 200, []byte(`{"ok":true}`)); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("stale completion error = %v", err)
	}
	result, _ := store.Begin(context.Background(), record)
	if result.Outcome != BeginInProgress {
		t.Fatalf("stale completion changed state: %#v", result)
	}

	restarted, restartRecord := retryableMemoryRecord(t, "tenant-a", "stale-attempt")
	restartResult, err := restarted.RestartFailedRetryable(context.Background(), restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, restartRecord.RequestHash)
	if err != nil {
		t.Fatal(err)
	}
	if err := restarted.Complete(context.Background(), restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, 200, []byte(`{"stale":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("unfenced stale legacy completion error = %v", err)
	}
	if _, err := restarted.MarkFailedRetryable(context.Background(), restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, RetryableFailure{
		RequestHash: restartRecord.RequestHash, ExpectedAttemptID: restartRecord.RequestID,
		SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("stale attempt failure mark error = %v", err)
	}
	if err := restarted.CompleteInProgressCAS(context.Background(), restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, restartRecord.RequestHash, restartRecord.RequestID, 200, []byte(`{"stale":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("stale attempt completion error = %v", err)
	}
	if err := restarted.CompleteInProgressCAS(context.Background(), restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, restartRecord.RequestHash, restartResult.Record.RequestID, 200, []byte(`{"winner":true}`)); err != nil {
		t.Fatalf("winner completion: %v", err)
	}
}

func TestMemoryStoreTerminalReplayPreservesExactStatusAndBytes(t *testing.T) {
	store := NewMemoryStore()
	record := Record{TenantID: "tenant-a", Scope: "scope-a", Key: "terminal-replay", RequestHash: "hash-a", State: StateFailedTerminal, ResponseStatus: 422, ResponseBody: []byte("{\"safe\":true}\n")}
	store.records[recordID(record.TenantID, record.Scope, record.Key)] = record
	replay, err := store.LoadStoredReplay(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || replay.ResponseStatus != 422 || !bytes.Equal(replay.ResponseBody, record.ResponseBody) || len(replay.ExecutionDigest) != 32 {
		t.Fatalf("terminal replay = %#v err=%v", replay, err)
	}
}

func TestMemoryStoreBeginReturnsTerminalReplayOutcome(t *testing.T) {
	store := NewMemoryStore()
	record := Record{TenantID: "tenant-a", Scope: "scope-a", Key: "terminal-begin", RequestHash: "hash-a", State: StateFailedTerminal, ResponseStatus: 409, ResponseBody: []byte(`{"safe":true}`)}
	store.records[recordID(record.TenantID, record.Scope, record.Key)] = record
	result, err := store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginTerminalReplay {
		t.Fatalf("terminal begin = %#v err=%v", result, err)
	}
}

func TestMemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal(t *testing.T) {
	store, record := startedMemoryRecord(t, "tenant-a", "legacy-complete")
	if err := store.Complete(context.Background(), record.TenantID, record.Scope, record.Key, 200, []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := store.Complete(context.Background(), record.TenantID, record.Scope, record.Key, 201, []byte(`{"overwritten":true}`)); !errors.Is(err, ErrTerminalStateProtected) {
		t.Fatalf("terminal overwrite error = %v", err)
	}
	replay, err := store.LoadStoredReplay(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || replay.ResponseStatus != 200 || string(replay.ResponseBody) != `{"ok":true}` {
		t.Fatalf("legacy replay = %#v err=%v", replay, err)
	}
}

func TestStoredResponseExecutionPreservesExplicitAttemptFence(t *testing.T) {
	ctx := ContextWithIdempotencyAttempt(context.Background(), "attempt-explicit")
	ctx = ContextWithStoredResponseExecution(ctx, "tenant-a", "scope-a", "key-a", "hash-a")
	completion, ok := StoredResponseCompletionFromContext(ctx, 200, []byte(`{"ok":true}`))
	if !ok || completion.AttemptID != "attempt-explicit" {
		t.Fatalf("stored response completion = %#v ok=%v", completion, ok)
	}
	legacy := completion
	legacy.RequestHash = ""
	legacy.AttemptID = ""
	if err := PrepareStoredResponseCompletion(ctx, legacy); err != nil {
		t.Fatalf("prepare legacy completion: %v", err)
	}
}

func TestMemoryStoreRecoveryFailsClosedOnMalformedStoredReplay(t *testing.T) {
	store := NewMemoryStore()
	record := Record{TenantID: "tenant-a", Scope: "scope-a", Key: "malformed", RequestHash: "hash-a", State: StateCompleted, ResponseStatus: 204, ResponseBody: []byte(`unexpected`)}
	store.records[recordID(record.TenantID, record.Scope, record.Key)] = record
	if _, err := store.LoadStoredReplay(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash); !errors.Is(err, ErrDurableReplayUnverified) {
		t.Fatalf("malformed replay error = %v", err)
	}
}

func TestMemoryStoreTwoTenantsSameScopeKeyAreIsolated(t *testing.T) {
	storeA, recordA := startedMemoryRecord(t, "tenant-a", "shared-key")
	recordB := recordA
	recordB.TenantID = "tenant-b"
	result, err := storeA.Begin(context.Background(), recordB)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("tenant B begin = %#v err=%v", result, err)
	}
}

func TestMemoryStoreRejectsInvalidTenantIdentity(t *testing.T) {
	store := NewMemoryStore()
	for _, record := range []Record{
		{TenantID: " tenant-a", Scope: "scope-a", Key: "key-a", RequestHash: "hash-a"},
		{TenantID: "tenant-a\x00scope-a", Scope: "scope-b", Key: "key-a", RequestHash: "hash-a"},
		{TenantID: "tenant-a", Scope: "scope-a\x00key-a", Key: "key-b", RequestHash: "hash-a"},
		{TenantID: "tenant-a", Scope: "scope-a", Key: "key-a\x00suffix", RequestHash: "hash-a"},
	} {
		if _, err := store.Begin(context.Background(), record); !errors.Is(err, ErrTenantIdentityInvalid) {
			t.Fatalf("invalid identity %#v error = %v", record, err)
		}
	}
	if _, err := store.Begin(context.Background(), Record{TenantID: "tenant-a", Scope: "scope-a", Key: "key-a", RequestHash: ""}); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("empty begin hash error = %v", err)
	}
	if err := store.CompleteInProgress(context.Background(), "tenant-a\x00scope-a", "scope-b", "key-a", 200, []byte(`{"ok":true}`)); !errors.Is(err, ErrTenantIdentityInvalid) {
		t.Fatalf("invalid legacy completion identity error = %v", err)
	}
}

func TestMemoryStoreConcurrentRestartSingleWinner(t *testing.T) {
	store, record := retryableMemoryRecord(t, "tenant-a", "concurrent-restart")
	var winners atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := store.RestartFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, record.RequestHash)
			if err != nil {
				t.Errorf("restart: %v", err)
				return
			}
			if result.Won {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	if winners.Load() != 1 {
		t.Fatalf("restart winners = %d", winners.Load())
	}
}

func TestMiddlewareNeverAutomaticallyRestartsFailedRetryable(t *testing.T) {
	store, record := retryableMemoryRecord(t, "tenant-a", "middleware-no-restart")
	var calls atomic.Int32
	handler := retryMiddleware(store, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	rec := serveRetryRequest(handler, record.Key)
	if rec.Code != http.StatusConflict || calls.Load() != 0 {
		t.Fatalf("response/calls = %d/%d", rec.Code, calls.Load())
	}
}

func TestMiddlewarePreparedCompletionNeverFlushesSuccess(t *testing.T) {
	store := NewMemoryStore()
	handler := retryMiddleware(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, _ := StoredResponseCompletionFromContext(r.Context(), 200, []byte(`{"secret":true}`))
		if err := PrepareStoredResponseCompletion(r.Context(), completion); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(200)
		_, _ = w.Write(completion.ResponseBody)
	}))
	rec := serveRetryRequest(handler, "prepared-only")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("prepared response escaped: %d/%q", rec.Code, rec.Body.String())
	}
}

func TestMiddlewareCommittedCompletionRequiresDurableExactReplay(t *testing.T) {
	store := NewMemoryStore()
	handler := retryMiddleware(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, _ := StoredResponseCompletionFromContext(r.Context(), 200, []byte(`{"stored":true}`))
		if err := store.CompleteInProgressCAS(r.Context(), completion.TenantID, completion.Scope, completion.Key, completion.RequestHash, completion.AttemptID, completion.ResponseStatus, completion.ResponseBody); err != nil {
			t.Fatal(err)
		}
		if err := PrepareStoredResponseCompletion(r.Context(), completion); err != nil {
			t.Fatal(err)
		}
		if err := CommitStoredResponseCompletion(r.Context()); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"different":true}`))
	}))
	rec := serveRetryRequest(handler, "committed-exact")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "different") {
		t.Fatalf("mismatch escaped: %d/%q", rec.Code, rec.Body.String())
	}
}

func TestMiddlewareReplaysFailedTerminalSafeResponseWithoutNext(t *testing.T) {
	store := NewMemoryStore()
	record := Record{TenantID: "tenant-a", Scope: "scope-a", Key: "terminal-http", RequestHash: retryRequestHash(t), State: StateFailedTerminal, ResponseStatus: 422, ResponseBody: []byte(`{"safe":true}`)}
	store.records[recordID(record.TenantID, record.Scope, record.Key)] = record
	var calls atomic.Int32
	handler := retryMiddleware(store, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	rec := serveRetryRequest(handler, record.Key)
	if rec.Code != 422 || rec.Body.String() != `{"safe":true}` || calls.Load() != 0 {
		t.Fatalf("terminal response/calls = %d/%q/%d", rec.Code, rec.Body.String(), calls.Load())
	}
}

func TestMiddlewareAmbiguousCommitFailsClosed(t *testing.T) {
	store := &ambiguousReplayStore{RetryStore: NewMemoryStore()}
	handler := retryMiddleware(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, _ := StoredResponseCompletionFromContext(r.Context(), 200, []byte(`{"ok":true}`))
		_ = store.RetryStore.CompleteInProgressCAS(r.Context(), completion.TenantID, completion.Scope, completion.Key, completion.RequestHash, completion.AttemptID, completion.ResponseStatus, completion.ResponseBody)
		_ = PrepareStoredResponseCompletion(r.Context(), completion)
		_ = CommitStoredResponseCompletion(r.Context())
		w.WriteHeader(200)
		_, _ = w.Write(completion.ResponseBody)
	}))
	rec := serveRetryRequest(handler, "ambiguous-commit")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("ambiguous response escaped: %d/%q", rec.Code, rec.Body.String())
	}
}

type ambiguousReplayStore struct {
	RetryStore
}

func (*ambiguousReplayStore) LoadStoredReplay(context.Context, string, string, string, string) (Record, error) {
	return Record{}, ErrDurableReplayUnverified
}

func startedMemoryRecord(t *testing.T, tenant, key string) (*MemoryStore, Record) {
	t.Helper()
	store := NewMemoryStore()
	record := Record{TenantID: tenant, Scope: "scope-a", Key: key, RequestHash: "hash-a", RequestID: "attempt-old", ExpiresAt: time.Now().Add(time.Hour)}
	result, err := store.Begin(context.Background(), record)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("begin = %#v err=%v", result, err)
	}
	return store, record
}

func retryableMemoryRecord(t *testing.T, tenant, key string) (*MemoryStore, Record) {
	t.Helper()
	store, record := startedMemoryRecord(t, tenant, key)
	result, err := store.MarkFailedRetryable(context.Background(), record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	})
	if err != nil || !result.Won {
		t.Fatalf("mark retryable = %#v err=%v", result, err)
	}
	return store, record
}

func retryMiddleware(store Store, next http.Handler) http.Handler {
	return Middleware(MiddlewareConfig{
		Store: store, Scope: "scope-a", OperationID: "retryOperation",
		TenantID: "tenant-a", ActorID: "actor-a", ActorType: "tenant_member",
		TTL: time.Hour, AuditWriter: &audit.MemoryWriter{},
	}, next)
}

func serveRetryRequest(handler http.Handler, key string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/retry", nil)
	req.Header.Set(Header, key)
	req.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333399")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func retryRequestHash(t *testing.T) string {
	t.Helper()
	hash, err := CanonicalRequestHash(HashInput{
		Method: "POST", Path: "/v1/retry", ActorID: "actor-a", ActorType: "tenant_member",
		TenantID: "tenant-a", OperationID: "retryOperation", Scope: "scope-a",
	})
	if err != nil {
		t.Fatal(err)
	}
	return hash
}
