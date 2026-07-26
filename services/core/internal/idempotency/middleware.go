package idempotency

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/observability"
)

const Header = "Idempotency-Key"

const DefaultMaxRequestBodyBytes int64 = 64 * 1024

var ErrRequestBodyTooLarge = errors.New("request body too large")

type MiddlewareConfig struct {
	Store              Store
	Scope              string
	OperationID        string
	TenantID           string
	ActorID            string
	ActorType          string
	Identity           func(*http.Request) Identity
	TTL                time.Duration
	AuditWriter        audit.Writer
	ReplayEvidenceHash func(*http.Request, []byte) string
	ReplayHeaders      func(Record) http.Header
	CanonicalizeBody   func([]byte) ([]byte, error)
	MaxBodyBytes       int64
}

type Identity struct {
	TenantID  string
	ActorID   string
	ActorType string
}

func Middleware(config MiddlewareConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get(Header)
		if err := ValidateKey(key); err != nil {
			writeProblem(w, api.NewProblem(err.Error(), r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		if config.Store == nil {
			writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		retryStore, ok := config.Store.(RetryStore)
		if !ok {
			writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		body, err := readRequestBody(r.Body, maxRequestBodyBytes(config.MaxBodyBytes))
		_ = r.Body.Close()
		if err != nil {
			writeProblem(w, api.NewProblem(requestBodyProblemCode(err), r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		hashBody := body
		if config.CanonicalizeBody != nil {
			hashBody, err = config.CanonicalizeBody(body)
			if err != nil {
				writeProblem(w, api.NewProblem("request.validation_failed", r.Header.Get(api.RequestIDHeader), nil, nil))
				return
			}
		}
		identity := requestIdentity(config, r)
		requestHash, err := CanonicalRequestHash(HashInput{
			Method:             r.Method,
			Path:               r.URL.Path,
			RawQuery:           r.URL.RawQuery,
			Body:               hashBody,
			ActorID:            identity.ActorID,
			ActorType:          identity.ActorType,
			TenantID:           identity.TenantID,
			OperationID:        config.OperationID,
			Scope:              config.Scope,
			ReplayEvidenceHash: replayEvidenceHash(config, r, body),
		})
		if err != nil {
			writeProblem(w, api.NewProblem("request.validation_failed", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		observability.RecordRuntimeTraceSpan(r.Header.Get(api.TraceparentHeader), "api.idempotency", map[string]string{
			"request_id":        r.Header.Get(api.RequestIDHeader),
			"idempotency_scope": config.Scope,
		})
		result, err := config.Store.Begin(r.Context(), Record{
			TenantID:    identity.TenantID,
			Scope:       config.Scope,
			Key:         key,
			RequestHash: requestHash,
			ActorType:   identity.ActorType,
			ActorID:     identity.ActorID,
			RequestID:   r.Header.Get(api.RequestIDHeader),
			ExpiresAt:   time.Now().UTC().Add(config.TTL),
		})
		if err != nil {
			writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		switch result.Outcome {
		case BeginReplay, BeginTerminalReplay:
			replay, err := retryStore.LoadStoredReplay(r.Context(), identity.TenantID, config.Scope, key, requestHash)
			if err != nil {
				writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
				return
			}
			recordStorefrontIdempotencyReplay(config.Scope, "replayed")
			if err := recordAudit(r.Context(), config, identity, key, r.Header.Get(api.RequestIDHeader), "idempotency.replay", "replay", "completed_response_replayed"); err != nil {
				writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
				return
			}
			w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
			w.Header().Set("Idempotency-Replayed", "true")
			applyReplayHeaders(w.Header(), config.ReplayHeaders, replay)
			w.WriteHeader(replay.ResponseStatus)
			_, _ = w.Write(replay.ResponseBody)
			return
		case BeginInProgress:
			recordStorefrontIdempotencyConflict(config.Scope, "in_progress")
			if err := recordAudit(r.Context(), config, identity, key, r.Header.Get(api.RequestIDHeader), "idempotency.in_progress", "deny", "same_request_in_progress"); err != nil {
				writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
				return
			}
			w.Header().Set("Retry-After", "1")
			writeProblem(w, api.NewProblem("idempotency.in_progress", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		case BeginKeyReuse:
			recordStorefrontIdempotencyConflict(config.Scope, "key_reuse")
			if err := recordAudit(r.Context(), config, identity, key, r.Header.Get(api.RequestIDHeader), "idempotency.key_reuse", "deny", "canonical_request_hash_mismatch"); err != nil {
				writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
				return
			}
			writeProblem(w, api.NewProblem("idempotency.key_reuse", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		recorder := newResponseRecorder()
		r = r.WithContext(ContextWithStoredResponseExecution(r.Context(), identity.TenantID, config.Scope, key, requestHash, result.Record.RequestID))
		next.ServeHTTP(recorder, r)
		if completion, ok := CommittedStoredResponseFromContext(r.Context()); ok {
			replay, err := retryStore.LoadStoredReplay(r.Context(), identity.TenantID, config.Scope, key, requestHash)
			if err != nil ||
				completion.ResponseStatus != recorder.status ||
				!bytes.Equal(completion.ResponseBody, recorder.body.Bytes()) ||
				replay.ResponseStatus != completion.ResponseStatus ||
				!bytes.Equal(replay.ResponseBody, completion.ResponseBody) ||
				len(completion.ExecutionDigest) != sha256.Size ||
				len(replay.ExecutionDigest) != sha256.Size ||
				!hmac.Equal(replay.ExecutionDigest, completion.ExecutionDigest) {
				writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
				return
			}
			recorder.flushTo(w)
			return
		}
		if _, ok := PreparedStoredResponseFromContext(r.Context()); ok {
			writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		if err := retryStore.CompleteInProgressCAS(r.Context(), identity.TenantID, config.Scope, key, requestHash, result.Record.RequestID, recorder.status, recorder.body.Bytes()); err != nil {
			writeProblem(w, api.NewProblem("system.internal", r.Header.Get(api.RequestIDHeader), nil, nil))
			return
		}
		recorder.flushTo(w)
	})
}

func applyReplayHeaders(destination http.Header, resolve func(Record) http.Header, record Record) {
	if resolve == nil {
		return
	}
	for key, values := range resolve(record) {
		destination.Del(key)
		for _, value := range values {
			destination.Add(key, value)
		}
	}
}

func recordStorefrontIdempotencyReplay(scope string, outcome string) {
	_ = observability.RecordStorefrontMetric("storefront_api_idempotency_replays_total", map[string]string{
		"scope":   scope,
		"outcome": outcome,
	})
}

func recordStorefrontIdempotencyConflict(scope string, reason string) {
	_ = observability.RecordStorefrontMetric("storefront_api_idempotency_conflicts_total", map[string]string{
		"scope":  scope,
		"reason": reason,
	})
}

func requestIdentity(config MiddlewareConfig, r *http.Request) Identity {
	identity := Identity{
		TenantID:  config.TenantID,
		ActorID:   config.ActorID,
		ActorType: config.ActorType,
	}
	if config.Identity != nil {
		resolved := config.Identity(r)
		if resolved.TenantID != "" {
			identity.TenantID = resolved.TenantID
		}
		if resolved.ActorID != "" {
			identity.ActorID = resolved.ActorID
		}
		if resolved.ActorType != "" {
			identity.ActorType = resolved.ActorType
		}
	}
	return identity
}

func maxRequestBodyBytes(configured int64) int64 {
	if configured > 0 {
		return configured
	}
	return DefaultMaxRequestBodyBytes
}

func readRequestBody(body io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrRequestBodyTooLarge
	}
	return data, nil
}

func requestBodyProblemCode(err error) string {
	if errors.Is(err, ErrRequestBodyTooLarge) {
		return "request.body_too_large"
	}
	return "request.invalid_json"
}

func replayEvidenceHash(config MiddlewareConfig, r *http.Request, body []byte) string {
	if config.ReplayEvidenceHash == nil {
		return ""
	}
	return config.ReplayEvidenceHash(r, body)
}

func recordAudit(ctx context.Context, config MiddlewareConfig, identity Identity, key string, requestID string, action string, decision string, reason string) error {
	startedAt := time.Now()
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "api.audit_write", map[string]string{
		"request_id":  requestID,
		"audit_event": action,
	})
	err := audit.RequiredWrite(ctx, config.AuditWriter, audit.Entry{
		TenantID:          identity.TenantID,
		RequestID:         requestID,
		ActorType:         identity.ActorType,
		ActorID:           identity.ActorID,
		Capability:        config.OperationID,
		Action:            action,
		TargetType:        "idempotency_record",
		Decision:          decision,
		Reason:            reason,
		IdempotencyScope:  config.Scope,
		IdempotencyKey:    audit.SafeIdempotencyReference(key),
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         time.Now().UTC(),
		OperationID:       config.OperationID,
		HighRiskAbortable: true,
	})
	_ = observability.RecordStorefrontHistogram("storefront_api_audit_write_duration_seconds_bucket", map[string]string{
		"event_class": "idempotency",
	}, time.Since(startedAt).Seconds())
	_ = observability.RecordStorefrontMetric("storefront_api_audit_events_total", map[string]string{
		"event_class": "idempotency",
		"risk":        "high",
	})
	if err != nil {
		_ = observability.RecordStorefrontMetric("storefront_api_audit_write_failures_total", map[string]string{
			"event_class": "idempotency",
		})
	}
	return err
}

type responseRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func newResponseRecorder() *responseRecorder {
	return &responseRecorder{header: http.Header{}, status: http.StatusOK}
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
}

func (r *responseRecorder) Write(body []byte) (int, error) {
	return r.body.Write(body)
}

func (r *responseRecorder) flushTo(w http.ResponseWriter) {
	for key, values := range r.header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(r.status)
	_, _ = w.Write(r.body.Bytes())
}

func writeProblem(w http.ResponseWriter, problem api.Problem) {
	w.Header().Set("Content-Type", api.ProblemContentType)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
