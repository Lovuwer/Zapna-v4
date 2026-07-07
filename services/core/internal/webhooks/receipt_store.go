package webhooks

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/zapna/core/internal/api"
)

type SignatureStatus string

const (
	SignatureVerified SignatureStatus = "verified"
	SignatureFailed   SignatureStatus = "failed"
	SignatureFixture  SignatureStatus = "not_applicable_for_internal_test_fixture"
)

type ReceiptState string

const (
	ReceiptReceived         ReceiptState = "received"
	ReceiptVerified         ReceiptState = "verified"
	ReceiptTenantUnresolved ReceiptState = "tenant_unresolved"
	ReceiptTenantResolved   ReceiptState = "tenant_resolved"
	ReceiptDispatched       ReceiptState = "dispatched"
	ReceiptProcessed        ReceiptState = "processed"
	ReceiptDuplicate        ReceiptState = "duplicate"
	ReceiptDeadLettered     ReceiptState = "dead_lettered"
)

var (
	ErrDuplicateReceiptConflict  = errors.New("duplicate webhook receipt has different raw body hash")
	ErrReceiptTransitionDenied   = errors.New("webhook receipt state transition denied")
	ErrReceiptInvariantViolation = errors.New("webhook receipt state invariant violated")
	ErrReceiptAuditRequired      = errors.New("webhook receipt transition requires durable audit")
)

type WebhookReceipt struct {
	ID                 string
	Provider           string
	ProviderEventID    string
	RawBodyHash        string
	SignatureStatus    SignatureStatus
	ProviderAccountRef string
	ResolvedTenantID   string
	ObjectRefType      string
	ObjectRefID        string
	State              ReceiptState
	ErrorCode          string
	RequestID          string
	ReceivedAt         time.Time
	ProcessedAt        time.Time
}

type DuplicatePolicy struct {
	RawBodyHashUnique bool
}

type InsertReceiptResult struct {
	Receipt   WebhookReceipt
	Duplicate bool
}

type ReceiptStore interface {
	Insert(context.Context, WebhookReceipt, DuplicatePolicy) (InsertReceiptResult, error)
	UpdateState(context.Context, string, ReceiptState, TransitionAudit, string, time.Time) (WebhookReceipt, error)
	ResolveTenant(context.Context, string, string) (WebhookReceipt, error)
}

type MemoryReceiptStore struct {
	mu       sync.Mutex
	receipts []WebhookReceipt
}

func NewMemoryReceiptStore() *MemoryReceiptStore {
	return &MemoryReceiptStore{}
}

func (s *MemoryReceiptStore) Insert(ctx context.Context, receipt WebhookReceipt, policy DuplicatePolicy) (InsertReceiptResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if receipt.ID == "" {
		receipt.ID, _ = api.ResolveRequestID("")
	}
	if err := ValidateReceiptInvariants(receipt); err != nil {
		return InsertReceiptResult{}, err
	}
	for _, existing := range s.receipts {
		if existing.Provider != receipt.Provider {
			continue
		}
		if receipt.ProviderEventID != "" && existing.ProviderEventID == receipt.ProviderEventID {
			return duplicateResult(existing, receipt)
		}
		if policy.RawBodyHashUnique && existing.RawBodyHash == receipt.RawBodyHash {
			return duplicateResult(existing, receipt)
		}
	}
	s.receipts = append(s.receipts, receipt)
	return InsertReceiptResult{Receipt: receipt}, nil
}

func (s *MemoryReceiptStore) All() []WebhookReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]WebhookReceipt(nil), s.receipts...)
}

func (s *MemoryReceiptStore) UpdateState(ctx context.Context, id string, to ReceiptState, audit TransitionAudit, errorCode string, processedAt time.Time) (WebhookReceipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, existing := range s.receipts {
		if existing.ID != id {
			continue
		}
		candidate := existing
		candidate.ErrorCode = errorCode
		candidate.ProcessedAt = processedAt
		updated, err := ApplyReceiptTransition(ctx, candidate, to, audit, nil)
		if err != nil {
			return WebhookReceipt{}, err
		}
		s.receipts[index] = updated
		return updated, nil
	}
	return WebhookReceipt{}, ErrReceiptTransitionDenied
}

func (s *MemoryReceiptStore) ResolveTenant(ctx context.Context, id string, tenantID string) (WebhookReceipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, existing := range s.receipts {
		if existing.ID != id {
			continue
		}
		updated, err := ApplyReceiptTenantResolution(ctx, existing, tenantID)
		if err != nil {
			return WebhookReceipt{}, err
		}
		s.receipts[index] = updated
		return updated, nil
	}
	return WebhookReceipt{}, ErrReceiptTransitionDenied
}

func duplicateResult(existing WebhookReceipt, incoming WebhookReceipt) (InsertReceiptResult, error) {
	if existing.RawBodyHash != incoming.RawBodyHash {
		return InsertReceiptResult{}, ErrDuplicateReceiptConflict
	}
	duplicate := existing
	duplicate.State = ReceiptDuplicate
	duplicate.ErrorCode = ""
	return InsertReceiptResult{Receipt: duplicate, Duplicate: true}, nil
}

type TransitionAudit struct {
	Capability string
	Reason     string
	ActorID    string
	RequestID  string
	At         time.Time
}

type ReceiptTransitionAuditEvent struct {
	ReceiptID          string
	Provider           string
	ProviderAccountRef string
	ResolvedTenantID   string
	FromState          ReceiptState
	ToState            ReceiptState
	Capability         string
	Reason             string
	ActorID            string
	RequestID          string
	At                 time.Time
}

type ReceiptTransitionAuditor interface {
	RecordReceiptTransition(context.Context, ReceiptTransitionAuditEvent) error
}

func ValidateTransition(from ReceiptState, to ReceiptState, audit TransitionAudit) error {
	if from == ReceiptDeadLettered && to == ReceiptDispatched {
		if audit.Capability == "webhook.receipt.replay" && audit.Reason != "" {
			return nil
		}
		return ErrReceiptTransitionDenied
	}
	allowed := map[ReceiptState]map[ReceiptState]bool{
		ReceiptReceived:         {ReceiptVerified: true, ReceiptDeadLettered: true},
		ReceiptVerified:         {ReceiptTenantResolved: true, ReceiptTenantUnresolved: true, ReceiptDeadLettered: true},
		ReceiptTenantUnresolved: {ReceiptTenantResolved: true, ReceiptDeadLettered: true},
		ReceiptTenantResolved:   {ReceiptDispatched: true, ReceiptDuplicate: true, ReceiptDeadLettered: true},
		ReceiptDispatched:       {ReceiptProcessed: true, ReceiptDeadLettered: true},
	}
	if allowed[from][to] {
		return nil
	}
	return ErrReceiptTransitionDenied
}

func ValidateReceiptInvariants(receipt WebhookReceipt) error {
	if stateRequiresResolvedTenant(receipt.State) {
		if receipt.ResolvedTenantID == "" || receipt.SignatureStatus != SignatureVerified || receipt.ErrorCode != "" {
			return ErrReceiptInvariantViolation
		}
	}
	if receipt.State == ReceiptTenantUnresolved {
		if receipt.ResolvedTenantID != "" || receipt.ErrorCode != "webhook.tenant_unresolved" || receipt.SignatureStatus != SignatureVerified {
			return ErrReceiptInvariantViolation
		}
	}
	return nil
}

func ApplyReceiptTransition(ctx context.Context, receipt WebhookReceipt, to ReceiptState, audit TransitionAudit, auditor ReceiptTransitionAuditor) (WebhookReceipt, error) {
	updated, event, needsAudit, err := prepareReceiptTransition(receipt, to, audit)
	if err != nil {
		return WebhookReceipt{}, err
	}
	if needsAudit {
		if auditor == nil || audit.ActorID == "" || audit.RequestID == "" || audit.At.IsZero() {
			return WebhookReceipt{}, ErrReceiptAuditRequired
		}
		if err := auditor.RecordReceiptTransition(ctx, event); err != nil {
			return WebhookReceipt{}, err
		}
	}
	return updated, nil
}

func prepareReceiptTransition(receipt WebhookReceipt, to ReceiptState, audit TransitionAudit) (WebhookReceipt, ReceiptTransitionAuditEvent, bool, error) {
	if err := ValidateTransition(receipt.State, to, audit); err != nil {
		return WebhookReceipt{}, ReceiptTransitionAuditEvent{}, false, err
	}
	updated := receipt
	updated.State = to
	if to == ReceiptDispatched {
		updated.ErrorCode = ""
	}
	if err := ValidateReceiptInvariants(updated); err != nil {
		return WebhookReceipt{}, ReceiptTransitionAuditEvent{}, false, err
	}
	if receipt.State != ReceiptDeadLettered || to != ReceiptDispatched {
		return updated, ReceiptTransitionAuditEvent{}, false, nil
	}
	if audit.ActorID == "" || audit.RequestID == "" || audit.At.IsZero() {
		return WebhookReceipt{}, ReceiptTransitionAuditEvent{}, true, ErrReceiptAuditRequired
	}
	return updated, ReceiptTransitionAuditEvent{
		ReceiptID:          receipt.ID,
		Provider:           receipt.Provider,
		ProviderAccountRef: receipt.ProviderAccountRef,
		ResolvedTenantID:   receipt.ResolvedTenantID,
		FromState:          receipt.State,
		ToState:            to,
		Capability:         audit.Capability,
		Reason:             audit.Reason,
		ActorID:            audit.ActorID,
		RequestID:          audit.RequestID,
		At:                 audit.At,
	}, true, nil
}

func ApplyReceiptTenantResolution(ctx context.Context, receipt WebhookReceipt, tenantID string) (WebhookReceipt, error) {
	if tenantID == "" {
		return WebhookReceipt{}, ErrReceiptInvariantViolation
	}
	if err := ValidateTransition(receipt.State, ReceiptTenantResolved, TransitionAudit{}); err != nil {
		return WebhookReceipt{}, err
	}
	updated := receipt
	updated.State = ReceiptTenantResolved
	updated.ResolvedTenantID = tenantID
	updated.ErrorCode = ""
	if err := ValidateReceiptInvariants(updated); err != nil {
		return WebhookReceipt{}, err
	}
	return updated, nil
}

func stateRequiresResolvedTenant(state ReceiptState) bool {
	switch state {
	case ReceiptTenantResolved, ReceiptDispatched, ReceiptProcessed:
		return true
	default:
		return false
	}
}
