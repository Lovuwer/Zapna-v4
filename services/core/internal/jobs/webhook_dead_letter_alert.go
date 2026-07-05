package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/observability"
)

type JobDescriptor struct {
	Name      string
	RiverKind string
	Trigger   string
}

func RequiredBaseJobDescriptors() []JobDescriptor {
	descriptors := []JobDescriptor{
		{Name: "api.idempotency_cleanup", RiverKind: "api.idempotency_cleanup", Trigger: "scheduled"},
		{Name: "api.webhook_dead_letter_alert", RiverKind: "api.webhook_dead_letter_alert", Trigger: "scheduled"},
		{Name: "api.audit_write_health", RiverKind: "api.audit_write_health", Trigger: "scheduled/readiness"},
		{Name: "api.rate_limit_policy_sync", RiverKind: "api.rate_limit_policy_sync", Trigger: "deploy/config_change"},
		{Name: "api.eas_rollout_monitor", RiverKind: "api.eas_rollout_monitor", Trigger: "scheduled/5m-active-rollout"},
		{Name: "api.mobile_compatibility_aggregate", RiverKind: "api.mobile_compatibility_aggregate", Trigger: "scheduled/15m-complete-window"},
		{Name: "api.route_registry_reconcile", RiverKind: "api.route_registry_reconcile", Trigger: "startup/ci/hourly"},
		{Name: "api.contract_snapshot_generate", RiverKind: "api.contract_snapshot_generate", Trigger: "ci/contract-release"},
		{Name: "api.deprecation_header_audit", RiverKind: "api.deprecation_header_audit", Trigger: "scheduled/hourly"},
		{Name: "api.sunset_gate_evaluate", RiverKind: "api.sunset_gate_evaluate", Trigger: "scheduled/hourly"},
		{Name: "api.mobile_policy_deadline_enforcer", RiverKind: "api.mobile_policy_deadline_enforcer", Trigger: "scheduled/hourly"},
	}
	for _, descriptor := range RequiredV2026AuthJobDescriptors() {
		descriptors = append(descriptors, JobDescriptor{
			Name:      descriptor.Name,
			RiverKind: descriptor.Name,
			Trigger:   descriptor.Trigger,
		})
	}
	return descriptors
}

type WebhookDeadLetterAlertStore interface {
	SelectWebhookDeadLetterAlertReceipts(context.Context, WebhookDeadLetterAlertFilter) ([]WebhookDeadLetterAlertReceipt, error)
}

type WebhookDeadLetterAlertEmitter interface {
	EmitWebhookDeadLetterAlert(context.Context, WebhookDeadLetterAlertEvidence) error
}

type WebhookDeadLetterAlertJob struct {
	Store   WebhookDeadLetterAlertStore
	Emitter WebhookDeadLetterAlertEmitter
	Now     func() time.Time
}

type WebhookDeadLetterAlertFilter struct {
	States                   []string
	ErrorCode                string
	ResolvedTenantMustBeNull bool
	ReceivedBefore           time.Time
}

type WebhookDeadLetterAlertReceipt struct {
	ID              string
	Provider        string
	ProviderEventID string
	RawBodyHash     string
	ObjectRefID     string
	State           string
	ErrorCode       string
	ReceivedAt      time.Time
}

type WebhookDeadLetterAlertReceiptEvidence struct {
	ID                 string `json:"id"`
	Provider           string `json:"provider"`
	RawBodyHash        string `json:"raw_body_hash"`
	State              string `json:"state"`
	ErrorCode          string `json:"error_code"`
	ReceivedAgeSeconds int64  `json:"received_age_seconds"`
}

type WebhookDeadLetterAlertEvidence struct {
	GeneratedAt    time.Time                               `json:"generated_at"`
	ReceivedBefore time.Time                               `json:"received_before"`
	AlertCount     int                                     `json:"alert_count"`
	Receipts       []WebhookDeadLetterAlertReceiptEvidence `json:"receipts"`
}

type WebhookDeadLetterAlertResult struct {
	ShouldAlert bool
	AlertCount  int
	Evidence    WebhookDeadLetterAlertEvidence
}

var ErrWebhookDeadLetterAlertStoreRequired = errors.New("webhook dead-letter alert store required")

type WebhookUnresolvedFilter struct {
	State                    string
	ErrorCode                string
	ResolvedTenantMustBeNull bool
	ReceivedBefore           time.Time
}

func (WebhookDeadLetterAlertJob) UnresolvedFilter(now time.Time) WebhookUnresolvedFilter {
	return WebhookUnresolvedFilter{
		State:                    "tenant_unresolved",
		ErrorCode:                "webhook.tenant_unresolved",
		ResolvedTenantMustBeNull: true,
		ReceivedBefore:           now.Add(-15 * time.Minute),
	}
}

func (j WebhookDeadLetterAlertJob) AlertFilter(now time.Time) WebhookDeadLetterAlertFilter {
	return WebhookDeadLetterAlertFilter{
		States:                   []string{"tenant_unresolved", "dead_lettered"},
		ErrorCode:                "webhook.tenant_unresolved",
		ResolvedTenantMustBeNull: true,
		ReceivedBefore:           now.Add(-15 * time.Minute),
	}
}

func (j WebhookDeadLetterAlertJob) Run(ctx context.Context) (WebhookDeadLetterAlertResult, error) {
	if j.Store == nil {
		return WebhookDeadLetterAlertResult{}, ErrWebhookDeadLetterAlertStoreRequired
	}
	now := time.Now().UTC()
	if j.Now != nil {
		now = j.Now().UTC()
	}
	requestID, _ := api.ResolveRequestID("")
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "worker.unit", map[string]string{
		"request_id": requestID,
		"job":        "api.webhook_dead_letter_alert",
	})
	filter := j.AlertFilter(now)
	receipts, err := j.Store.SelectWebhookDeadLetterAlertReceipts(ctx, filter)
	if err != nil {
		return WebhookDeadLetterAlertResult{}, err
	}
	evidence := WebhookDeadLetterAlertEvidence{
		GeneratedAt:    now,
		ReceivedBefore: filter.ReceivedBefore,
		AlertCount:     len(receipts),
		Receipts:       make([]WebhookDeadLetterAlertReceiptEvidence, 0, len(receipts)),
	}
	for _, receipt := range receipts {
		recordWebhookDeadLetterAgeMetric(receipt, now)
		evidence.Receipts = append(evidence.Receipts, WebhookDeadLetterAlertReceiptEvidence{
			ID:                 receipt.ID,
			Provider:           receipt.Provider,
			RawBodyHash:        receipt.RawBodyHash,
			State:              receipt.State,
			ErrorCode:          receipt.ErrorCode,
			ReceivedAgeSeconds: int64(now.Sub(receipt.ReceivedAt).Seconds()),
		})
	}
	if len(receipts) > 0 && j.Emitter != nil {
		if err := j.Emitter.EmitWebhookDeadLetterAlert(ctx, evidence); err != nil {
			return WebhookDeadLetterAlertResult{}, err
		}
	}
	return WebhookDeadLetterAlertResult{
		ShouldAlert: len(receipts) > 0,
		AlertCount:  len(receipts),
		Evidence:    evidence,
	}, nil
}

func recordWebhookDeadLetterAgeMetric(receipt WebhookDeadLetterAlertReceipt, now time.Time) {
	provider := receipt.Provider
	if provider == "" {
		provider = "unknown"
	}
	state := receipt.State
	if state == "" {
		state = "unknown"
	}
	errorCode := receipt.ErrorCode
	if errorCode == "" {
		errorCode = "none"
	}
	age := 0.0
	if !receipt.ReceivedAt.IsZero() {
		age = now.UTC().Sub(receipt.ReceivedAt.UTC()).Seconds()
	}
	_ = observability.RecordStorefrontGauge("storefront_api_webhook_receipt_age_seconds", map[string]string{
		"provider":         provider,
		"state":            state,
		"error_code":       errorCode,
		"resolution_state": "unresolved",
		"duplicate":        "false",
		"route_class":      "provider",
	}, age)
}
