package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/observability"
)

type ProviderEvent struct {
	ProviderEventID string
	ObjectRefType   string
	ObjectRefID     string
}

type EventExtractor func(context.Context, *http.Request) (ProviderEvent, error)

func JSONEventExtractor(ctx context.Context, r *http.Request) (ProviderEvent, error) {
	var payload struct {
		ProviderEventID string `json:"provider_event_id"`
		ObjectRefType   string `json:"object_ref_type"`
		ObjectRefID     string `json:"object_ref_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return ProviderEvent{}, err
	}
	return ProviderEvent{
		ProviderEventID: payload.ProviderEventID,
		ObjectRefType:   payload.ObjectRefType,
		ObjectRefID:     payload.ObjectRefID,
	}, nil
}

type TenantResolutionRequest struct {
	Provider           string
	ProviderAccountRef string
	ProviderEventID    string
	ObjectRefType      string
	ObjectRefID        string
	SpoofedTenantID    string
}

type TenantResolution struct {
	Resolved bool
	TenantID string
}

type TenantResolver interface {
	ResolveTenant(context.Context, TenantResolutionRequest) (TenantResolution, error)
}

type TenantResolverFunc func(context.Context, TenantResolutionRequest) (TenantResolution, error)

func (f TenantResolverFunc) ResolveTenant(ctx context.Context, req TenantResolutionRequest) (TenantResolution, error) {
	return f(ctx, req)
}

type SecurityAuditEvent struct {
	Provider           string
	ProviderAccountRef string
	RequestID          string
	Code               string
	TenantID           string
	At                 time.Time
}

type SecurityAuditor interface {
	RecordProviderSecurity(context.Context, SecurityAuditEvent) error
}

var ErrSecurityAuditorRequired = errors.New("provider security auditor required")

type IngressOptions struct {
	Provider                 string
	ProviderAccountRef       string
	Verifier                 SignatureVerifier
	Extractor                EventExtractor
	Resolver                 TenantResolver
	Receipts                 ReceiptStore
	SecurityAuditor          SecurityAuditor
	DuplicatePolicy          DuplicatePolicy
	SignatureTimestampHeader string
	Tolerance                time.Duration
	MaxBodyBytes             int64
	Now                      func() time.Time
}

type Ingress struct {
	options IngressOptions
}

type IngressResult struct {
	Status    int
	Problem   api.Problem
	Receipt   WebhookReceipt
	Duplicate bool
}

func NewIngress(options IngressOptions) Ingress {
	if options.Extractor == nil {
		options.Extractor = JSONEventExtractor
	}
	if options.Tolerance == 0 {
		options.Tolerance = 5 * time.Minute
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	return Ingress{options: options}
}

func (i Ingress) Receive(ctx context.Context, r *http.Request) (IngressResult, error) {
	captured, err := CaptureRawBody(r, i.options.MaxBodyBytes)
	if errors.Is(err, ErrRawBodyTooLarge) {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		return IngressResult{
			Status:  http.StatusRequestEntityTooLarge,
			Problem: api.NewProblem("request.body_too_large", requestID, nil, nil),
		}, nil
	}
	if err != nil {
		return IngressResult{}, err
	}
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "webhook.receipt", map[string]string{
		"request_id": captured.RequestID,
		"provider":   i.options.Provider,
	})
	if i.options.Verifier == nil || i.options.Receipts == nil {
		return IngressResult{}, errors.New("webhook ingress requires verifier and receipt store")
	}

	verifyReq := VerificationRequest{
		Provider:           i.options.Provider,
		Headers:            r.Header.Clone(),
		Timestamp:          signatureTimestamp(r, i.options.SignatureTimestampHeader),
		Tolerance:          i.options.Tolerance,
		ProviderAccountRef: i.options.ProviderAccountRef,
		RawBody:            captured.Raw,
	}
	if err := i.options.Verifier.Verify(ctx, verifyReq); err != nil {
		receipt := i.baseReceipt(captured, SignatureFailed, ReceiptDeadLettered)
		receipt.ErrorCode = "webhook.signature_invalid"
		_, insertErr := i.options.Receipts.Insert(ctx, receipt, i.options.DuplicatePolicy)
		if insertErr != nil && !errors.Is(insertErr, ErrDuplicateReceiptConflict) {
			return IngressResult{}, insertErr
		}
		recordWebhookReceiptTelemetry(receipt, false, i.options.Now())
		if auditErr := i.recordProviderSecurity(ctx, SecurityAuditEvent{
			Provider:           i.options.Provider,
			ProviderAccountRef: i.options.ProviderAccountRef,
			RequestID:          captured.RequestID,
			Code:               "webhook.signature_invalid",
		}); auditErr != nil {
			return IngressResult{}, auditErr
		}
		return IngressResult{
			Status:  http.StatusUnauthorized,
			Problem: api.NewProblem("webhook.signature_invalid", captured.RequestID, nil, nil),
			Receipt: receipt,
		}, nil
	}

	event, err := i.options.Extractor(ctx, r)
	if err != nil {
		receipt := i.baseReceipt(captured, SignatureVerified, ReceiptDeadLettered)
		receipt.ErrorCode = "request.invalid_json"
		inserted, insertErr := i.options.Receipts.Insert(ctx, receipt, i.options.DuplicatePolicy)
		if insertErr != nil && !errors.Is(insertErr, ErrDuplicateReceiptConflict) {
			return IngressResult{}, insertErr
		}
		if insertErr == nil {
			receipt = inserted.Receipt
		}
		recordWebhookReceiptTelemetry(receipt, insertErr == nil && inserted.Duplicate, i.options.Now())
		return IngressResult{
			Status:    http.StatusBadRequest,
			Problem:   api.NewProblem("request.invalid_json", captured.RequestID, nil, nil),
			Receipt:   receipt,
			Duplicate: insertErr == nil && inserted.Duplicate,
		}, nil
	}

	if prohibitedTenantAuthorityPresent(r.Header, captured.Raw) {
		if auditErr := i.recordProviderSecurity(ctx, SecurityAuditEvent{
			Provider:           i.options.Provider,
			ProviderAccountRef: i.options.ProviderAccountRef,
			RequestID:          captured.RequestID,
			Code:               "webhook.tenant_authority_prohibited",
		}); auditErr != nil {
			return IngressResult{}, auditErr
		}
	}

	receipt := i.baseReceipt(captured, SignatureVerified, ReceiptVerified)
	receipt.ProviderEventID = event.ProviderEventID
	receipt.ObjectRefType = event.ObjectRefType
	receipt.ObjectRefID = event.ObjectRefID
	inserted, err := i.options.Receipts.Insert(ctx, receipt, i.options.DuplicatePolicy)
	if errors.Is(err, ErrDuplicateReceiptConflict) {
		recordWebhookReceiptTelemetry(receipt, true, i.options.Now())
		if auditErr := i.recordProviderSecurity(ctx, SecurityAuditEvent{
			Provider:           i.options.Provider,
			ProviderAccountRef: i.options.ProviderAccountRef,
			RequestID:          captured.RequestID,
			Code:               "webhook.duplicate_conflict",
		}); auditErr != nil {
			return IngressResult{}, auditErr
		}
		return IngressResult{
			Status:  http.StatusConflict,
			Problem: api.NewProblem("idempotency.key_reuse", captured.RequestID, nil, nil),
		}, nil
	}
	if err != nil {
		return IngressResult{}, err
	}
	recordWebhookReceiptTelemetry(inserted.Receipt, inserted.Duplicate, i.options.Now())
	if inserted.Duplicate {
		return IngressResult{Status: http.StatusAccepted, Receipt: inserted.Receipt, Duplicate: true}, nil
	}

	resolution := TenantResolution{Resolved: false}
	if i.options.Resolver != nil {
		resolutionStartedAt := time.Now()
		observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "webhook.tenant_map", map[string]string{
			"request_id": captured.RequestID,
			"provider":   i.options.Provider,
		})
		resolution, err = i.options.Resolver.ResolveTenant(ctx, TenantResolutionRequest{
			Provider:           i.options.Provider,
			ProviderAccountRef: i.options.ProviderAccountRef,
			ProviderEventID:    event.ProviderEventID,
			ObjectRefType:      event.ObjectRefType,
			ObjectRefID:        event.ObjectRefID,
		})
		_ = observability.RecordStorefrontHistogram("storefront_api_webhook_tenant_resolution_seconds_bucket", map[string]string{
			"provider": i.options.Provider,
		}, time.Since(resolutionStartedAt).Seconds())
		if err != nil {
			return i.failTenantResolution(ctx, inserted.Receipt.ID, err)
		}
	}

	var updated WebhookReceipt
	if resolution.Resolved {
		if strings.TrimSpace(resolution.TenantID) == "" {
			return i.failTenantResolution(ctx, inserted.Receipt.ID, ErrReceiptInvariantViolation)
		}
		updated, err = i.options.Receipts.ResolveTenant(ctx, inserted.Receipt.ID, resolution.TenantID)
		if err != nil {
			return i.failTenantResolution(ctx, inserted.Receipt.ID, err)
		}
	} else {
		updated, err = i.options.Receipts.UpdateState(ctx, inserted.Receipt.ID, ReceiptTenantUnresolved, TransitionAudit{}, "webhook.tenant_unresolved", time.Time{})
	}
	if err != nil {
		return IngressResult{}, err
	}
	recordWebhookReceiptTelemetry(updated, false, i.options.Now())
	if updated.State == ReceiptTenantUnresolved {
		return IngressResult{
			Status:  http.StatusAccepted,
			Problem: api.NewProblem("webhook.tenant_unresolved", captured.RequestID, nil, nil),
			Receipt: updated,
		}, nil
	}
	return IngressResult{Status: http.StatusAccepted, Receipt: updated}, nil
}

func (i Ingress) failTenantResolution(ctx context.Context, receiptID string, cause error) (IngressResult, error) {
	updated, transitionErr := i.options.Receipts.UpdateState(ctx, receiptID, ReceiptDeadLettered, TransitionAudit{}, "webhook.tenant_resolution_failed", time.Time{})
	if transitionErr != nil {
		return IngressResult{}, transitionErr
	}
	recordWebhookReceiptTelemetry(updated, false, i.options.Now())
	return IngressResult{}, cause
}

func recordWebhookReceiptTelemetry(receipt WebhookReceipt, duplicate bool, now time.Time) {
	provider := receipt.Provider
	if strings.TrimSpace(provider) == "" {
		provider = "unknown"
	}
	state := string(receipt.State)
	if strings.TrimSpace(state) == "" {
		state = "unknown"
	}
	_ = observability.RecordStorefrontMetric("storefront_api_webhook_receipts_total", map[string]string{
		"provider": provider,
		"state":    state,
	})
	if receipt.State != ReceiptTenantUnresolved && receipt.State != ReceiptDeadLettered {
		return
	}
	errorCode := receipt.ErrorCode
	if strings.TrimSpace(errorCode) == "" {
		errorCode = "none"
	}
	resolutionState := "unresolved"
	if strings.TrimSpace(receipt.ResolvedTenantID) != "" {
		resolutionState = "resolved"
	}
	duplicateLabel := "false"
	if duplicate {
		duplicateLabel = "true"
	}
	age := 0.0
	if !receipt.ReceivedAt.IsZero() {
		age = now.UTC().Sub(receipt.ReceivedAt.UTC()).Seconds()
	}
	_ = observability.RecordStorefrontGauge("storefront_api_webhook_receipt_age_seconds", map[string]string{
		"provider":         provider,
		"state":            state,
		"error_code":       errorCode,
		"resolution_state": resolutionState,
		"duplicate":        duplicateLabel,
		"route_class":      "provider",
	}, age)
}

func (i Ingress) baseReceipt(captured CapturedBody, signature SignatureStatus, state ReceiptState) WebhookReceipt {
	return WebhookReceipt{
		Provider:           i.options.Provider,
		RawBodyHash:        captured.RawBodyHash,
		SignatureStatus:    signature,
		ProviderAccountRef: i.options.ProviderAccountRef,
		State:              state,
		RequestID:          captured.RequestID,
		ReceivedAt:         i.options.Now(),
	}
}

func (i Ingress) recordProviderSecurity(ctx context.Context, event SecurityAuditEvent) error {
	if i.options.SecurityAuditor == nil {
		return ErrSecurityAuditorRequired
	}
	if event.At.IsZero() {
		event.At = i.options.Now()
	}
	return i.options.SecurityAuditor.RecordProviderSecurity(ctx, event)
}

func prohibitedTenantAuthorityPresent(headers http.Header, raw []byte) bool {
	for _, header := range []string{"X-Zapna-Tenant-ID", "X-Tenant-ID", "Tenant-ID"} {
		if strings.TrimSpace(headers.Get(header)) != "" {
			return true
		}
	}

	var payload map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return false
	}
	for key, value := range payload {
		normalized := strings.ToLower(strings.TrimSpace(key))
		if normalized != "tenant_id" && normalized != "tenantid" && normalized != "resolved_tenant_id" {
			continue
		}
		if len(bytes.TrimSpace(value)) > 0 && string(bytes.TrimSpace(value)) != "null" {
			return true
		}
	}
	return false
}

func signatureTimestamp(r *http.Request, header string) time.Time {
	if header == "" {
		header = "X-Zapna-Signature-Timestamp"
	}
	value := r.Header.Get(header)
	if value == "" {
		return time.Time{}
	}
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed
	}
	if unix, err := strconv.ParseInt(value, 10, 64); err == nil {
		return time.Unix(unix, 0).UTC()
	}
	return time.Time{}
}
