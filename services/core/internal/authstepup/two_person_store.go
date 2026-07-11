package authstepup

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

type PostgresTwoPersonApprovalStore struct {
	DB                  db.Beginner
	SecurityEventWriter audit.SecurityEventTxWriter
	Now                 func() time.Time
	NewEventID          func() string
}

type TwoPersonApprovalMutation func(context.Context, db.Tx) error

const (
	twoPersonLifecycleOperationRequest = "request"
	twoPersonLifecycleOperationApprove = "approve"
)

type twoPersonApprovalLifecycleContext struct {
	Operation          string
	ApprovalActionKey  string
	RequestID          string
	TargetHash         string
	TenantID           string
	CaseID             string
	RequiredCapability string
}

func NewPostgresTwoPersonApprovalStore(database db.Beginner, writer audit.SecurityEventTxWriter) *PostgresTwoPersonApprovalStore {
	return &PostgresTwoPersonApprovalStore{DB: database, SecurityEventWriter: writer}
}

func (s *PostgresTwoPersonApprovalStore) RequestTwoPersonApproval(ctx context.Context, request TwoPersonApprovalCreateRequest) (TwoPersonApproval, AuthorizationDecision, error) {
	if !s.available() {
		decision := twoPersonRequiredDecision("store_unavailable")
		recordTwoPersonApprovalMetric(request.Action.ActionKey, "denied", decision)
		return TwoPersonApproval{}, decision, ErrTwoPersonApprovalUnavailable
	}
	if err := ValidateTwoPersonApprovalCreateRequest(request); err != nil {
		if errors.Is(err, ErrTwoPersonRequesterProofMissing) {
			decision := stepUpProofDenied(CodeStepUpRequired, "requester_proof_missing")
			recordTwoPersonApprovalMetric(request.Action.ActionKey, "denied", decision)
			return TwoPersonApproval{}, decision, nil
		}
		decision := stepUpProofDenied(CodeStepUpProofInvalid, err.Error())
		recordTwoPersonApprovalMetric(request.Action.ActionKey, "denied", decision)
		return TwoPersonApproval{}, decision, nil
	}
	now := twoPersonFirstNonZeroTime(request.CreatedAt, s.now())
	var approval TwoPersonApproval
	decision := allowAuthorization(string(EventAuthTwoPersonRequested), nil)
	err := s.withApprovalLifecycleTx(ctx, request.TenantID, request.RequestID, request.Requester.ActorID, "auth.two_person.requested", twoPersonApprovalLifecycleContext{
		Operation:          twoPersonLifecycleOperationRequest,
		ApprovalActionKey:  request.Action.ActionKey,
		RequestID:          request.RequestID,
		TargetHash:         request.TargetHash,
		TenantID:           request.TenantID,
		CaseID:             request.CaseID,
		RequiredCapability: request.Action.Capability,
	}, func(ctx context.Context, tx db.Tx) error {
		action, actionDecision, err := loadTwoPersonRegistryAction(ctx, tx, request.Action.ActionKey)
		if err != nil {
			return err
		}
		if !actionDecision.Allowed {
			decision = actionDecision
			return nil
		}
		request.Action = action
		if err := ValidateTwoPersonApprovalCreateRequest(request); err != nil {
			if errors.Is(err, ErrTwoPersonRequesterProofMissing) {
				decision = stepUpProofDenied(CodeStepUpRequired, "requester_proof_missing")
				return nil
			}
			decision = stepUpProofDenied(CodeStepUpProofInvalid, err.Error())
			return nil
		}
		if err := lockTwoPersonApprovalActiveKey(ctx, tx, request.Action.ActionKey, request.TargetHash, request.Requester.ActorID); err != nil {
			return err
		}
		if err := expireActiveTwoPersonApprovals(ctx, tx, request.Action.ActionKey, request.TargetHash, request.Requester.ActorID, now); err != nil {
			return err
		}
		existing, err := loadActiveTwoPersonApproval(ctx, tx, request.Action.ActionKey, request.TargetHash, request.Requester.ActorID, now)
		if err == nil {
			if !bytes.Equal(existing.RequesterStepUpTokenJTIHash, request.RequesterStepUpTokenJTIHash) {
				decision = stepUpProofDenied(CodeStepUpProofInvalid, "active_requester_proof_mismatch")
				return nil
			}
			approval = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		proofDecision, err := validateTwoPersonConsumedProof(ctx, tx, twoPersonConsumedProofValidation{
			Hash:                    request.RequesterStepUpTokenJTIHash,
			Proof:                   request.RequesterStepUpProof,
			Actor:                   request.Requester,
			Action:                  action,
			ApprovalRequestID:       request.RequestID,
			ExpectedProofTargetHash: request.TargetHash,
			TenantID:                request.TenantID,
			CaseID:                  request.CaseID,
			Now:                     now,
		})
		if err != nil {
			return err
		}
		if !proofDecision.Allowed {
			decision = proofDecision
			return nil
		}
		event, err := s.twoPersonEvent(EventAuthTwoPersonRequested, twoPersonEventInput{
			ApprovalRequestID: approvalRequestID(request.RequestID),
			EventActor:        request.Requester,
			TenantID:          request.TenantID,
			CaseID:            request.CaseID,
			ActionKey:         request.Action.ActionKey,
			TargetHash:        request.TargetHash,
			RequesterActorID:  request.Requester.ActorID,
			ApproverActorID:   "pending",
			Result:            "requested",
			ReasonCode:        "none",
			CreatedAt:         now,
			ExtraPayload: map[string]any{
				"expires_at":                         request.ExpiresAt.UTC().Format(time.RFC3339),
				"two_person_approval_status":         TwoPersonApprovalStatusPendingApproval,
				"two_person_approval_schema_version": "v1",
			},
		})
		if err != nil {
			return err
		}
		return RequireTwoPersonApprovalExecutionSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			row, err := insertTwoPersonApproval(ctx, tx, request)
			if err != nil {
				return err
			}
			approval = row
			return nil
		})
	})
	if err != nil {
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			recordAuthAuditWriteFailureFromContext(ctx, "two_person_approval")
			decision := denyAuthorization(CodeAuditUnavailable, DenialReasonReferenceUnavailable, string(EventAuthStepUpDenied), map[string]any{"two_person_approval": "audit_unavailable"})
			recordTwoPersonApprovalMetric(request.Action.ActionKey, "denied", decision)
			return TwoPersonApproval{}, decision, err
		}
		decision := twoPersonRequiredDecision("store_write_failed")
		recordTwoPersonApprovalMetric(request.Action.ActionKey, "denied", decision)
		return TwoPersonApproval{}, decision, err
	}
	outcome := "approved"
	if !decision.Allowed {
		outcome = "denied"
	}
	recordTwoPersonApprovalMetric(request.Action.ActionKey, outcome, decision)
	return approval, decision, nil
}

func (s *PostgresTwoPersonApprovalStore) ApproveTwoPersonApproval(ctx context.Context, request TwoPersonApprovalApproveRequest) (TwoPersonApproval, AuthorizationDecision, error) {
	if !s.available() {
		decision := twoPersonRequiredDecision("store_unavailable")
		recordTwoPersonApprovalMetric(StepUpActionTwoPersonApprove, "denied", decision)
		return TwoPersonApproval{}, decision, ErrTwoPersonApprovalUnavailable
	}
	now := twoPersonFirstNonZeroTime(request.ApprovedAt, s.now())
	request.ApprovedAt = now
	if decision := ValidateTwoPersonApprovalApproveRequest(request); !decision.Allowed {
		recordTwoPersonApprovalMetric(StepUpActionTwoPersonApprove, "denied", decision)
		return TwoPersonApproval{}, decision, nil
	}
	var approval TwoPersonApproval
	var decision AuthorizationDecision
	err := s.withApprovalLifecycleTx(ctx, request.Approver.TenantID, request.RequestID, request.Approver.ActorID, "auth.two_person.approved", twoPersonApprovalLifecycleContext{
		Operation:          twoPersonLifecycleOperationApprove,
		ApprovalActionKey:  request.ExpectedActionKey,
		RequestID:          request.RequestID,
		TargetHash:         request.TargetHash,
		TenantID:           request.Approver.TenantID,
		CaseID:             request.ApproverStepUpProof.CaseID,
		RequiredCapability: CapabilityGovernanceApprovalApprove,
	}, func(ctx context.Context, tx db.Tx) error {
		row, err := loadTwoPersonApprovalForUpdate(ctx, tx, request.RequestID)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			decision = twoPersonRequiredDecision("approval_missing")
			return nil
		}
		if err != nil {
			return err
		}
		if strings.TrimSpace(request.ExpectedActionKey) != "" && row.ActionKey != strings.TrimSpace(request.ExpectedActionKey) {
			decision = targetMismatchDecision("two_person_action_mismatch")
			return nil
		}
		if row.TargetHash != strings.TrimSpace(request.TargetHash) {
			decision = targetMismatchDecision("two_person_target_mismatch")
			return nil
		}
		if row.TenantID != strings.TrimSpace(request.ApproverStepUpProof.TenantID) || row.CaseID != strings.TrimSpace(request.ApproverStepUpProof.CaseID) {
			decision = targetMismatchDecision("two_person_proof_scope_mismatch")
			return nil
		}
		if row.Status == TwoPersonApprovalStatusApproved {
			if !row.ExpiresAt.After(now) {
				if err := markTwoPersonApprovalExpired(ctx, tx, row.RequestID); err != nil {
					return err
				}
				decision = twoPersonRequiredDecision("approval_expired")
				return nil
			}
			decision = ValidateTwoPersonSeparation(row.requesterEvidence(), authContextTwoPersonEvidence(request.Approver))
			if !decision.Allowed {
				return s.writeTwoPersonSeparationDenial(ctx, tx, row, request, now)
			}
			if !row.matchesApprovedRetry(request) {
				decision = stepUpProofDenied(CodeStepUpProofInvalid, "approved_proof_mismatch")
				return nil
			}
			approval = row
			decision = allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{"two_person_approval": "already_approved"})
			return nil
		}
		if row.Status != TwoPersonApprovalStatusPendingApproval && row.Status != TwoPersonApprovalStatusRequested {
			decision = twoPersonRequiredDecision("approval_" + row.Status)
			return nil
		}
		if !row.ExpiresAt.After(now) {
			if err := markTwoPersonApprovalExpired(ctx, tx, row.RequestID); err != nil {
				return err
			}
			decision = twoPersonRequiredDecision("approval_expired")
			return nil
		}
		decision = ValidateTwoPersonSeparation(row.requesterEvidence(), authContextTwoPersonEvidence(request.Approver))
		if !decision.Allowed {
			return s.writeTwoPersonSeparationDenial(ctx, tx, row, request, now)
		}
		action, actionDecision, err := loadTwoPersonRegistryAction(ctx, tx, StepUpActionTwoPersonApprove)
		if err != nil {
			return err
		}
		if !actionDecision.Allowed {
			decision = actionDecision
			return nil
		}
		proofDecision, err := validateTwoPersonConsumedProof(ctx, tx, twoPersonConsumedProofValidation{
			Hash:                    request.ApproverStepUpTokenJTIHash,
			Proof:                   request.ApproverStepUpProof,
			Actor:                   request.Approver,
			Action:                  action,
			ApprovalRequestID:       request.RequestID,
			ExpectedProofTargetHash: request.ApproverStepUpProof.TargetHash,
			TenantID:                request.Approver.TenantID,
			CaseID:                  request.ApproverStepUpProof.CaseID,
			Now:                     now,
		})
		if err != nil {
			return err
		}
		if !proofDecision.Allowed {
			decision = proofDecision
			return nil
		}
		event, err := s.twoPersonEvent(EventAuthTwoPersonApproved, twoPersonEventInput{
			ApprovalRequestID: row.RequestID,
			EventActor:        request.Approver,
			TenantID:          row.TenantID,
			CaseID:            row.CaseID,
			ActionKey:         row.ActionKey,
			TargetHash:        row.TargetHash,
			RequesterActorID:  row.RequesterActorID,
			ApproverActorID:   request.Approver.ActorID,
			Result:            "approved",
			ReasonCode:        "none",
			CreatedAt:         now,
			ExtraPayload: map[string]any{
				"approved_at": now.UTC().Format(time.RFC3339),
			},
		})
		if err != nil {
			return err
		}
		return RequireTwoPersonApprovalExecutionSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			updated, err := approveTwoPersonApproval(ctx, tx, row, request, now)
			if err != nil {
				return err
			}
			approval = updated
			decision = allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{
				"two_person_approval": "approved",
				"request_id":          row.RequestID,
			})
			return nil
		})
	})
	if err != nil {
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			recordAuthAuditWriteFailureFromContext(ctx, "two_person_approval")
			decision := denyAuthorization(CodeAuditUnavailable, DenialReasonReferenceUnavailable, string(EventAuthStepUpDenied), map[string]any{"two_person_approval": "audit_unavailable"})
			recordTwoPersonApprovalMetric(StepUpActionTwoPersonApprove, "denied", decision)
			return TwoPersonApproval{}, decision, err
		}
		decision := twoPersonRequiredDecision("approval_failed")
		recordTwoPersonApprovalMetric(StepUpActionTwoPersonApprove, "denied", decision)
		return TwoPersonApproval{}, decision, err
	}
	if decision.Code == "" && !decision.Allowed {
		decision = twoPersonRequiredDecision("approval_missing")
	}
	outcome := "approved"
	if !decision.Allowed {
		outcome = "denied"
	}
	recordTwoPersonApprovalMetric(StepUpActionTwoPersonApprove, outcome, decision)
	return approval, decision, nil
}

func (s *PostgresTwoPersonApprovalStore) RequireApprovedTwoPersonApproval(ctx context.Context, request TwoPersonApprovalLookupRequest) (TwoPersonApproval, AuthorizationDecision, error) {
	if !s.available() {
		return TwoPersonApproval{}, twoPersonRequiredDecision("store_unavailable"), ErrTwoPersonApprovalUnavailable
	}
	now := twoPersonFirstNonZeroTime(request.Now, s.now())
	var approval TwoPersonApproval
	var decision AuthorizationDecision
	err := s.withApprovalTx(ctx, request.TenantID, firstNonEmpty(request.RequestContextID, request.RequestID), firstNonEmpty(request.RequestContextActorID, request.RequesterActorID), "auth.two_person.require", func(ctx context.Context, tx db.Tx) error {
		row, rowDecision, err := loadApprovedTwoPersonApprovalForRequest(ctx, tx, request, now)
		if err != nil {
			return err
		}
		approval = row
		decision = rowDecision
		return nil
	})
	return approval, decision, err
}

func (s *PostgresTwoPersonApprovalStore) ConsumeApprovedTwoPersonApproval(ctx context.Context, request TwoPersonApprovalConsumeRequest, mutation TwoPersonApprovalMutation) (AuthorizationDecision, error) {
	if mutation == nil {
		decision := twoPersonRequiredDecision("mutation_missing")
		recordTwoPersonApprovalMetric(request.ActionKey, "denied", decision)
		return decision, errors.New("two-person approval downstream mutation is required")
	}
	if !s.available() {
		decision := twoPersonRequiredDecision("store_unavailable")
		recordTwoPersonApprovalMetric(request.ActionKey, "denied", decision)
		return decision, ErrTwoPersonApprovalUnavailable
	}
	now := twoPersonFirstNonZeroTime(request.ExecutedAt, s.now())
	var decision AuthorizationDecision
	err := s.withApprovalTx(ctx, request.TenantID, firstNonEmpty(request.RequestContextID, request.RequestID), firstNonEmpty(request.RequestContextActorID, request.RequesterActorID), "auth.two_person.consume", func(ctx context.Context, tx db.Tx) error {
		var consumeErr error
		decision, consumeErr = s.consumeApprovedTwoPersonApprovalTx(ctx, tx, request, mutation, now)
		return consumeErr
	})
	if err != nil {
		if decision.Allowed {
			recordTwoPersonApprovalMetric(request.ActionKey, "approved", decision)
			return decision, err
		}
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			recordAuthAuditWriteFailureFromContext(ctx, "two_person_approval")
			decision := denyAuthorization(CodeAuditUnavailable, DenialReasonReferenceUnavailable, string(EventAuthStepUpDenied), map[string]any{"two_person_approval": "audit_unavailable"})
			recordTwoPersonApprovalMetric(request.ActionKey, "denied", decision)
			return decision, err
		}
		decision := twoPersonRequiredDecision("consume_failed")
		recordTwoPersonApprovalMetric(request.ActionKey, "denied", decision)
		return decision, err
	}
	if decision.Code == "" && !decision.Allowed {
		decision = twoPersonRequiredDecision("approval_missing")
	}
	outcome := "executed"
	if !decision.Allowed {
		outcome = "denied"
	}
	recordTwoPersonApprovalMetric(request.ActionKey, outcome, decision)
	return decision, nil
}

// ConsumeApprovedTwoPersonApprovalTx consumes an approved request inside the
// caller's transaction so the protected mutation, execution audit, and
// approval state transition commit or roll back together.
func (s *PostgresTwoPersonApprovalStore) ConsumeApprovedTwoPersonApprovalTx(ctx context.Context, tx db.Tx, request TwoPersonApprovalConsumeRequest, mutation TwoPersonApprovalMutation) (AuthorizationDecision, error) {
	if mutation == nil {
		return twoPersonRequiredDecision("mutation_missing"), errors.New("two-person approval downstream mutation is required")
	}
	if s == nil || s.SecurityEventWriter == nil || tx == nil {
		return twoPersonRequiredDecision("store_unavailable"), ErrTwoPersonApprovalUnavailable
	}

	now := twoPersonFirstNonZeroTime(request.ExecutedAt, s.now())
	decision, err := s.consumeApprovedTwoPersonApprovalTx(ctx, tx, request, mutation, now)
	if err != nil {
		return decision, err
	}
	if decision.Code == "" && !decision.Allowed {
		decision = twoPersonRequiredDecision("approval_missing")
	}
	return decision, nil
}

func (s *PostgresTwoPersonApprovalStore) consumeApprovedTwoPersonApprovalTx(ctx context.Context, tx db.Tx, request TwoPersonApprovalConsumeRequest, mutation TwoPersonApprovalMutation, now time.Time) (AuthorizationDecision, error) {
	_, registryDecision, err := loadTwoPersonRegistryAction(ctx, tx, request.ActionKey)
	if err != nil {
		return AuthorizationDecision{}, err
	}
	if !registryDecision.Allowed {
		return registryDecision, nil
	}

	row, decision, err := loadApprovedTwoPersonApprovalForRequest(ctx, tx, TwoPersonApprovalLookupRequest{
		RequestID:             request.RequestID,
		ActionKey:             request.ActionKey,
		TargetHash:            request.TargetHash,
		RequesterActorID:      request.RequesterActorID,
		TenantID:              request.TenantID,
		CaseID:                request.CaseID,
		RequestContextID:      request.RequestContextID,
		RequestContextActorID: request.RequestContextActorID,
		Now:                   now,
	}, now)
	if err != nil || !decision.Allowed {
		return decision, err
	}

	event, err := s.twoPersonExecutionEvent(row, request, now)
	if err != nil {
		return AuthorizationDecision{}, err
	}
	err = RequireTwoPersonApprovalExecutionSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
		if err := mutation(ctx, tx); err != nil {
			return err
		}
		return markTwoPersonApprovalExecuted(ctx, tx, row, request, now)
	})
	return decision, err
}

func (s *PostgresTwoPersonApprovalStore) available() bool {
	return s != nil && s.DB != nil && s.SecurityEventWriter != nil
}

func (s *PostgresTwoPersonApprovalStore) withApprovalTx(ctx context.Context, tenantID string, requestID string, actorID string, action string, fn func(context.Context, db.Tx) error) error {
	if strings.TrimSpace(tenantID) != "" {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  strings.TrimSpace(tenantID),
			RequestID: requestID,
			ActorID:   firstNonEmpty(actorID, "service:two-person-approval"),
		}, fn)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    action,
		RequestID: requestID,
		ActorID:   firstNonEmpty(actorID, "service:two-person-approval"),
	}, fn)
}

func (s *PostgresTwoPersonApprovalStore) withApprovalLifecycleTx(ctx context.Context, tenantID string, requestID string, actorID string, action string, lifecycle twoPersonApprovalLifecycleContext, fn func(context.Context, db.Tx) error) error {
	return s.withApprovalTx(ctx, tenantID, requestID, actorID, action, func(ctx context.Context, tx db.Tx) error {
		if err := setTwoPersonApprovalLifecycleContext(ctx, tx, lifecycle); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

// setTwoPersonApprovalLifecycleContext narrows the exceptional combined
// tenant-and-support-case approval path. Tenant-only and case-only V2-026
// approvals continue to use their existing RLS context unchanged.
func setTwoPersonApprovalLifecycleContext(ctx context.Context, tx db.Tx, lifecycle twoPersonApprovalLifecycleContext) error {
	tenantID := strings.TrimSpace(lifecycle.TenantID)
	caseID := strings.TrimSpace(lifecycle.CaseID)
	if tenantID == "" || caseID == "" {
		return nil
	}

	operation := strings.TrimSpace(lifecycle.Operation)
	actionKey := strings.TrimSpace(lifecycle.ApprovalActionKey)
	requestID := strings.TrimSpace(lifecycle.RequestID)
	targetHash := strings.TrimSpace(lifecycle.TargetHash)
	capability := strings.TrimSpace(lifecycle.RequiredCapability)
	if (operation != twoPersonLifecycleOperationRequest && operation != twoPersonLifecycleOperationApprove) ||
		actionKey == "" || !uuidStringPattern.MatchString(requestID) || targetHash == "" ||
		!uuidStringPattern.MatchString(tenantID) || !uuidStringPattern.MatchString(caseID) || capability == "" {
		return errors.New("combined tenant and case two-person lifecycle context is invalid")
	}

	_, err := tx.Exec(ctx, `
		SELECT set_config('app.two_person_lifecycle_operation', $1, true),
		       set_config('app.two_person_lifecycle_action_key', $2, true),
		       set_config('app.two_person_request_id', $3, true),
		       set_config('app.two_person_target_hash', $4, true),
		       set_config('app.support_case_id', $5, true),
		       set_config('app.two_person_required_capability', $6, true)
	`, operation, actionKey, requestID, targetHash, caseID, capability)
	if err != nil {
		return fmt.Errorf("set combined tenant and case two-person lifecycle context: %w", err)
	}
	return nil
}

func (s *PostgresTwoPersonApprovalStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *PostgresTwoPersonApprovalStore) newEventID() string {
	if s != nil && s.NewEventID != nil {
		return s.NewEventID()
	}
	return uuidV4String(nil)
}

func (s *PostgresTwoPersonApprovalStore) writeTwoPersonSeparationDenial(ctx context.Context, tx db.Tx, row TwoPersonApproval, request TwoPersonApprovalApproveRequest, now time.Time) error {
	event, err := s.twoPersonEvent(EventAuthTwoPersonApproved, twoPersonEventInput{
		ApprovalRequestID: row.RequestID,
		EventActor:        request.Approver,
		TenantID:          row.TenantID,
		CaseID:            row.CaseID,
		ActionKey:         row.ActionKey,
		TargetHash:        row.TargetHash,
		RequesterActorID:  row.RequesterActorID,
		ApproverActorID:   request.Approver.ActorID,
		Result:            "denied",
		ReasonCode:        "same_actor_denied",
		CreatedAt:         now,
		ExtraPayload: map[string]any{
			"two_person_approval_status": row.Status,
		},
	})
	if err != nil {
		return err
	}
	return audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event)
}

type twoPersonEventInput struct {
	ApprovalRequestID string
	EventActor        AuthContext
	TenantID          string
	CaseID            string
	ActionKey         string
	TargetHash        string
	RequesterActorID  string
	ApproverActorID   string
	Result            string
	ReasonCode        string
	CreatedAt         time.Time
	ExtraPayload      map[string]any
}

func (s *PostgresTwoPersonApprovalStore) twoPersonEvent(name SecurityEventName, input twoPersonEventInput) (audit.SecurityEvent, error) {
	payload := map[string]any{
		"request_id":         input.ApprovalRequestID,
		"action_key":         input.ActionKey,
		"target_hash":        input.TargetHash,
		"requester_actor_id": input.RequesterActorID,
		"approver_actor_id":  firstNonEmpty(input.ApproverActorID, "pending"),
		"outcome":            input.Result,
		"reason_code":        input.ReasonCode,
	}
	for key, value := range input.ExtraPayload {
		payload[key] = value
	}
	return NewSecurityEvent(name, SecurityEventInput{
		EventID:         s.newEventID(),
		TenantID:        input.TenantID,
		ActorID:         input.EventActor.ActorID,
		SessionID:       input.EventActor.SessionID,
		DeviceBindingID: input.EventActor.DeviceBindingID,
		ActionKey:       input.ActionKey,
		TargetHash:      input.TargetHash,
		CaseID:          input.CaseID,
		RequestID:       input.ApprovalRequestID,
		Result:          input.Result,
		ReasonCode:      input.ReasonCode,
		RiskLevel:       "low",
		CreatedAt:       input.CreatedAt,
		Payload:         payload,
	})
}

func (s *PostgresTwoPersonApprovalStore) twoPersonExecutionEvent(row TwoPersonApproval, request TwoPersonApprovalConsumeRequest, executedAt time.Time) (audit.SecurityEvent, error) {
	return s.twoPersonEvent(EventAuthTwoPersonApproved, twoPersonEventInput{
		ApprovalRequestID: row.RequestID,
		EventActor: AuthContext{
			ActorID:         firstNonEmpty(request.RequestContextActorID, row.RequesterActorID),
			TenantID:        row.TenantID,
			SessionID:       row.RequesterSessionID,
			DeviceBindingID: row.RequesterDeviceBindingID,
		},
		TenantID:         row.TenantID,
		CaseID:           row.CaseID,
		ActionKey:        row.ActionKey,
		TargetHash:       row.TargetHash,
		RequesterActorID: row.RequesterActorID,
		ApproverActorID:  row.ApproverActorID,
		Result:           "executed",
		ReasonCode:       "none",
		CreatedAt:        executedAt,
		ExtraPayload: map[string]any{
			"approved_at":          row.ApprovedAt.UTC().Format(time.RFC3339),
			"executed_at":          executedAt.UTC().Format(time.RFC3339),
			"consuming_request_id": request.RequestContextID,
		},
	})
}

func insertTwoPersonApproval(ctx context.Context, tx db.Tx, request TwoPersonApprovalCreateRequest) (TwoPersonApproval, error) {
	return scanTwoPersonApproval(tx.QueryRow(ctx, `
		INSERT INTO auth_two_person_approval (
		  request_id,
		  action_key,
		  target_hash,
		  tenant_id,
		  case_id,
		  requester_actor_id,
		  requester_session_id,
		  requester_device_binding_id,
		  requester_step_up_token_jti_hash,
		  status,
		  created_at,
		  expires_at,
		  reason_code
		)
		VALUES (
		  $1::uuid,
		  $2,
		  $3,
		  $4::uuid,
		  $5::uuid,
		  $6::uuid,
		  $7,
		  $8::uuid,
		  $9,
		  $10,
		  $11,
		  $12,
		  'none'
		)
		RETURNING request_id::text,
		          action_key,
		          target_hash,
		          COALESCE(tenant_id::text, ''),
		          COALESCE(case_id::text, ''),
		          requester_actor_id::text,
		          requester_session_id,
		          requester_device_binding_id::text,
		          COALESCE(approver_actor_id::text, ''),
		          COALESCE(approver_session_id, ''),
		          COALESCE(approver_device_binding_id::text, ''),
		          requester_step_up_token_jti_hash,
		          approver_step_up_token_jti_hash,
		          status,
		          created_at,
		          expires_at,
		          approved_at,
		          executed_at,
		          reason_code
	`, request.RequestID, request.Action.ActionKey, request.TargetHash, nullableUUIDAny(request.TenantID), nullableUUIDAny(request.CaseID),
		request.Requester.ActorID, request.Requester.SessionID, request.Requester.DeviceBindingID, request.RequesterStepUpTokenJTIHash,
		TwoPersonApprovalStatusPendingApproval, request.CreatedAt, request.ExpiresAt))
}

type twoPersonConsumedProofValidation struct {
	Hash                    []byte
	Proof                   TwoPersonStepUpProofBinding
	Actor                   AuthContext
	Action                  StepUpAction
	ApprovalRequestID       string
	ExpectedProofTargetHash string
	TenantID                string
	CaseID                  string
	Now                     time.Time
}

type twoPersonConsumedProofRow struct {
	TokenActionKey           string
	TokenCapability          string
	TokenRegistryVersion     int
	TokenSessionID           string
	TokenDeviceBindingID     string
	TokenTenantID            string
	TokenTargetHash          string
	TokenNonceHash           string
	TokenStatus              string
	TokenExpiresAt           time.Time
	TokenConsumingRequestID  string
	TokenConsumed            bool
	ChallengeActionKey       string
	ChallengeCapability      string
	ChallengeRegistryVersion int
	ChallengeActorID         string
	ChallengeSessionID       string
	ChallengeDeviceBindingID string
	ChallengeTenantID        string
	ChallengeCaseID          string
	ChallengeTargetType      string
	ChallengeTargetID        string
	ChallengeTargetHash      string
	ChallengeNonceHash       string
	ChallengeStatus          string
	ChallengeExpiresAt       time.Time
}

func loadTwoPersonRegistryAction(ctx context.Context, tx db.Tx, actionKey string) (StepUpAction, AuthorizationDecision, error) {
	row, err := db.New(tx).GetAuthStepUpAction(ctx, strings.TrimSpace(actionKey))
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return StepUpAction{}, registryMissingDecision(actionKey, "two_person_approval"), nil
	}
	if err != nil {
		return StepUpAction{}, AuthorizationDecision{}, err
	}
	action, err := stepUpActionFromDB(row)
	if err != nil {
		return StepUpAction{}, registryUnavailableDecision(err.Error()), nil
	}
	if !action.Enabled || action.EnforcementMode != EnforcementModeEnforce {
		return action, registryDisabledDecision(action.ActionKey, action.EnforcementMode), nil
	}
	return action, allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{
		"action_key":       action.ActionKey,
		"registry_version": action.RegistryVersion,
	}), nil
}

func validateTwoPersonConsumedProof(ctx context.Context, tx db.Tx, input twoPersonConsumedProofValidation) (AuthorizationDecision, error) {
	row, err := loadTwoPersonConsumedProofForUpdate(ctx, tx, input.Hash)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_token_missing"), nil
	}
	if err != nil {
		return AuthorizationDecision{}, err
	}
	now := twoPersonFirstNonZeroTime(input.Now, time.Now().UTC())
	if !row.TokenExpiresAt.After(now) || !row.ChallengeExpiresAt.After(now) {
		return stepUpProofDenied(CodeStepUpTokenExpired, "proof_token_expired"), nil
	}
	if row.TokenStatus != StepUpTokenStatusConsumed || row.ChallengeStatus != ChallengeStatusConsumed {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_token_not_consumed"), nil
	}
	expectedTargetHash := strings.TrimSpace(input.ExpectedProofTargetHash)
	if expectedTargetHash == "" {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_target_missing"), nil
	}
	if row.TokenActionKey != input.Action.ActionKey ||
		row.TokenCapability != input.Action.Capability ||
		row.TokenRegistryVersion != input.Action.RegistryVersion ||
		row.ChallengeActionKey != input.Action.ActionKey ||
		row.ChallengeCapability != input.Action.Capability ||
		row.ChallengeRegistryVersion != input.Action.RegistryVersion ||
		row.TokenTargetHash != expectedTargetHash ||
		row.ChallengeTargetHash != expectedTargetHash ||
		strings.TrimSpace(input.Proof.TargetHash) != expectedTargetHash {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_action_context_mismatch"), nil
	}
	if strings.TrimSpace(row.TokenNonceHash) == "" ||
		row.TokenNonceHash != row.ChallengeNonceHash {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_nonce_mismatch"), nil
	}
	if input.Action.ActionKey == StepUpActionTwoPersonApprove &&
		(row.ChallengeTargetType != "two_person_approval" || row.ChallengeTargetID != strings.TrimSpace(input.ApprovalRequestID)) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_request_target_mismatch"), nil
	}
	if strings.TrimSpace(row.TokenConsumingRequestID) != strings.TrimSpace(input.ApprovalRequestID) || !row.TokenConsumed {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_request_context_mismatch"), nil
	}
	if row.TokenSessionID != strings.TrimSpace(input.Actor.SessionID) ||
		row.ChallengeSessionID != strings.TrimSpace(input.Actor.SessionID) ||
		row.TokenDeviceBindingID != strings.TrimSpace(input.Actor.DeviceBindingID) ||
		row.ChallengeDeviceBindingID != strings.TrimSpace(input.Actor.DeviceBindingID) ||
		row.ChallengeActorID != strings.TrimSpace(input.Actor.ActorID) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_actor_context_mismatch"), nil
	}
	if row.TokenTenantID != strings.TrimSpace(input.TenantID) || row.ChallengeTenantID != strings.TrimSpace(input.TenantID) || row.ChallengeCaseID != strings.TrimSpace(input.CaseID) {
		return targetMismatchDecision("proof_scope_mismatch"), nil
	}
	if !bytes.Equal(input.Hash, input.Proof.JTIHash) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_hash_mismatch"), nil
	}
	return allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{"proof_token": "bound"}), nil
}

func loadTwoPersonConsumedProofForUpdate(ctx context.Context, tx db.Tx, hash []byte) (twoPersonConsumedProofRow, error) {
	var row twoPersonConsumedProofRow
	err := tx.QueryRow(ctx, `
		SELECT token.action_key,
		       token.capability,
		       token.registry_version,
		       COALESCE(token.session_id, ''),
		       COALESCE(token.device_binding_id::text, ''),
		       COALESCE(token.tenant_id::text, ''),
		       token.target_hash,
		       token.challenge_nonce_hash,
		       token.status,
		       token.expires_at,
		       COALESCE(token.consuming_request_id::text, ''),
		       token.consumed_at IS NOT NULL,
		       challenge.action_key,
		       challenge.capability,
		       challenge.registry_version,
		       challenge.actor_id::text,
		       challenge.session_id,
		       COALESCE(challenge.device_binding_id::text, ''),
		       COALESCE(challenge.tenant_id::text, ''),
		       COALESCE(challenge.case_id::text, ''),
		       challenge.target_type,
		       challenge.target_id,
		       challenge.target_hash,
		       challenge.challenge_nonce_hash,
		       challenge.status,
		       challenge.expires_at
		FROM auth_step_up_token token
		JOIN auth_step_up_challenge challenge ON challenge.id = token.challenge_id
		WHERE token.jti_hash = $1
		FOR UPDATE OF token, challenge
	`, hash).Scan(
		&row.TokenActionKey,
		&row.TokenCapability,
		&row.TokenRegistryVersion,
		&row.TokenSessionID,
		&row.TokenDeviceBindingID,
		&row.TokenTenantID,
		&row.TokenTargetHash,
		&row.TokenNonceHash,
		&row.TokenStatus,
		&row.TokenExpiresAt,
		&row.TokenConsumingRequestID,
		&row.TokenConsumed,
		&row.ChallengeActionKey,
		&row.ChallengeCapability,
		&row.ChallengeRegistryVersion,
		&row.ChallengeActorID,
		&row.ChallengeSessionID,
		&row.ChallengeDeviceBindingID,
		&row.ChallengeTenantID,
		&row.ChallengeCaseID,
		&row.ChallengeTargetType,
		&row.ChallengeTargetID,
		&row.ChallengeTargetHash,
		&row.ChallengeNonceHash,
		&row.ChallengeStatus,
		&row.ChallengeExpiresAt,
	)
	if err != nil {
		return twoPersonConsumedProofRow{}, err
	}
	row.TokenExpiresAt = row.TokenExpiresAt.UTC()
	row.ChallengeExpiresAt = row.ChallengeExpiresAt.UTC()
	return row, nil
}

func loadTwoPersonApprovalForUpdate(ctx context.Context, tx db.Tx, requestID string) (TwoPersonApproval, error) {
	return scanTwoPersonApproval(tx.QueryRow(ctx, twoPersonApprovalSelectSQL()+`
		WHERE request_id = $1::uuid
		FOR UPDATE
	`, requestID))
}

func loadActiveTwoPersonApproval(ctx context.Context, tx db.Tx, actionKey string, targetHash string, requesterActorID string, now time.Time) (TwoPersonApproval, error) {
	return scanTwoPersonApproval(tx.QueryRow(ctx, twoPersonApprovalSelectSQL()+`
		WHERE action_key = $1
		  AND target_hash = $2
		  AND requester_actor_id = $3::uuid
		  AND status IN ('requested', 'pending_approval', 'approved')
		  AND expires_at > $4
		ORDER BY created_at DESC
		LIMIT 1
		FOR UPDATE
	`, actionKey, targetHash, requesterActorID, now))
}

// lockTwoPersonApprovalActiveKey serializes the missing-row path before the
// active unique index can race. The lock is transaction-scoped and shared by
// every two-person action, while the length-prefixed key avoids ambiguous
// concatenations. Hash collisions only serialize unrelated requests.
func lockTwoPersonApprovalActiveKey(ctx context.Context, tx db.Tx, actionKey string, targetHash string, requesterActorID string) error {
	actionKey = strings.TrimSpace(actionKey)
	targetHash = strings.TrimSpace(targetHash)
	requesterActorID = strings.TrimSpace(requesterActorID)
	lockKey := fmt.Sprintf(
		"two-person-approval:%d:%s:%d:%s:%d:%s",
		len(actionKey), actionKey,
		len(targetHash), targetHash,
		len(requesterActorID), requesterActorID,
	)
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey)
	return err
}

func loadApprovedTwoPersonApprovalForRequest(ctx context.Context, tx db.Tx, request TwoPersonApprovalLookupRequest, now time.Time) (TwoPersonApproval, AuthorizationDecision, error) {
	row, err := loadTwoPersonApprovalForUpdate(ctx, tx, request.RequestID)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return TwoPersonApproval{}, twoPersonRequiredDecision("approval_missing"), nil
	}
	if err != nil {
		return TwoPersonApproval{}, AuthorizationDecision{}, err
	}
	if row.ActionKey != strings.TrimSpace(request.ActionKey) || row.TargetHash != strings.TrimSpace(request.TargetHash) || row.RequesterActorID != strings.TrimSpace(request.RequesterActorID) {
		return row, targetMismatchDecision("two_person_context_mismatch"), nil
	}
	if strings.TrimSpace(request.TenantID) != row.TenantID || strings.TrimSpace(request.CaseID) != row.CaseID {
		return row, targetMismatchDecision("two_person_scope_mismatch"), nil
	}
	if row.Status == TwoPersonApprovalStatusApproved && !row.ExpiresAt.After(now) {
		if err := markTwoPersonApprovalExpired(ctx, tx, row.RequestID); err != nil {
			return row, AuthorizationDecision{}, err
		}
		row.Status = TwoPersonApprovalStatusExpired
	}
	if row.Status != TwoPersonApprovalStatusApproved {
		return row, twoPersonRequiredDecision("approval_" + row.Status), nil
	}
	return row, allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{
		"two_person_approval": "approved",
		"request_id":          row.RequestID,
	}), nil
}

func approveTwoPersonApproval(ctx context.Context, tx db.Tx, row TwoPersonApproval, request TwoPersonApprovalApproveRequest, approvedAt time.Time) (TwoPersonApproval, error) {
	if err := validateTwoPersonApprovalStateTransition(row, request); err != nil {
		return TwoPersonApproval{}, err
	}
	return scanTwoPersonApproval(tx.QueryRow(ctx, `
		UPDATE auth_two_person_approval
		SET status = 'approved',
		    approver_actor_id = $2::uuid,
		    approver_session_id = $3,
		    approver_device_binding_id = $4::uuid,
		    approver_step_up_token_jti_hash = $5,
		    approved_at = $6,
		    reason_code = 'none'
		WHERE request_id = $1::uuid
		  AND action_key = $7
		  AND target_hash = $8
		  AND requester_actor_id = $9::uuid
		  AND COALESCE(tenant_id::text, '') = $10
		  AND COALESCE(case_id::text, '') = $11
		  AND status IN ('requested', 'pending_approval')
		  AND expires_at > $6
		  AND requester_actor_id <> $2::uuid
		  AND requester_session_id <> $3
		  AND requester_device_binding_id <> $4::uuid
		RETURNING request_id::text,
		          action_key,
		          target_hash,
		          COALESCE(tenant_id::text, ''),
		          COALESCE(case_id::text, ''),
		          requester_actor_id::text,
		          requester_session_id,
		          requester_device_binding_id::text,
		          COALESCE(approver_actor_id::text, ''),
		          COALESCE(approver_session_id, ''),
		          COALESCE(approver_device_binding_id::text, ''),
		          requester_step_up_token_jti_hash,
		          approver_step_up_token_jti_hash,
		          status,
		          created_at,
		          expires_at,
		          approved_at,
		          executed_at,
		          reason_code
	`, row.RequestID, request.Approver.ActorID, request.Approver.SessionID, request.Approver.DeviceBindingID, request.ApproverStepUpTokenJTIHash, approvedAt,
		row.ActionKey, row.TargetHash, row.RequesterActorID, row.TenantID, row.CaseID))
}

func validateTwoPersonApprovalStateTransition(row TwoPersonApproval, request TwoPersonApprovalApproveRequest) error {
	guard := StateTransitionGuardData{
		RequesterActorID:         row.RequesterActorID,
		RequesterSessionID:       row.RequesterSessionID,
		RequesterDeviceBindingID: row.RequesterDeviceBindingID,
		ApproverActorID:          request.Approver.ActorID,
		ApproverSessionID:        request.Approver.SessionID,
		ApproverDeviceBindingID:  request.Approver.DeviceBindingID,
		StaffStrongProofVerified: strings.TrimSpace(request.ApproverStepUpProof.ActionKey) == StepUpActionTwoPersonApprove,
		AuditWritten:             true,
	}
	if row.Status == TwoPersonApprovalStatusRequested {
		if err := ValidateStateTransition(StateMachineTwoPersonApproval, TwoPersonApprovalStatusRequested, TwoPersonApprovalStatusPendingApproval, StateTransitionGuardData{}); err != nil {
			return err
		}
		return ValidateStateTransition(StateMachineTwoPersonApproval, TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusApproved, guard)
	}
	return ValidateStateTransition(StateMachineTwoPersonApproval, row.Status, TwoPersonApprovalStatusApproved, guard)
}

func expireActiveTwoPersonApprovals(ctx context.Context, tx db.Tx, actionKey string, targetHash string, requesterActorID string, now time.Time) error {
	for _, status := range []string{TwoPersonApprovalStatusRequested, TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusApproved} {
		if err := ValidateStateTransition(StateMachineTwoPersonApproval, status, TwoPersonApprovalStatusExpired, StateTransitionGuardData{}); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `
		UPDATE auth_two_person_approval
		SET status = 'expired',
		    reason_code = 'two_person_required'
		WHERE action_key = $1
		  AND target_hash = $2
		  AND requester_actor_id = $3::uuid
		  AND status IN ('requested', 'pending_approval', 'approved')
		  AND expires_at <= $4
	`, actionKey, targetHash, requesterActorID, now)
	return err
}

func markTwoPersonApprovalExpired(ctx context.Context, tx db.Tx, requestID string) error {
	for _, status := range []string{TwoPersonApprovalStatusRequested, TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusApproved} {
		if err := ValidateStateTransition(StateMachineTwoPersonApproval, status, TwoPersonApprovalStatusExpired, StateTransitionGuardData{}); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `
		UPDATE auth_two_person_approval
		SET status = 'expired',
		    reason_code = 'two_person_required'
		WHERE request_id = $1::uuid
		  AND status IN ('requested', 'pending_approval', 'approved')
	`, requestID)
	return err
}

func markTwoPersonApprovalExecuted(ctx context.Context, tx db.Tx, row TwoPersonApproval, request TwoPersonApprovalConsumeRequest, executedAt time.Time) error {
	if err := ValidateStateTransition(StateMachineTwoPersonApproval, row.Status, TwoPersonApprovalStatusExecuted, StateTransitionGuardData{AuditWritten: true}); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE auth_two_person_approval
		SET status = 'executed',
		    executed_at = $2,
		    reason_code = 'none'
		WHERE request_id = $1::uuid
		  AND action_key = $3
		  AND target_hash = $4
		  AND requester_actor_id = $5::uuid
		  AND COALESCE(tenant_id::text, '') = $6
		  AND COALESCE(case_id::text, '') = $7
		  AND status = 'approved'
		  AND expires_at > $2
	`, row.RequestID, executedAt, request.ActionKey, request.TargetHash, request.RequesterActorID, strings.TrimSpace(request.TenantID), strings.TrimSpace(request.CaseID))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrStepUpTokenConsumed
	}
	return nil
}

func twoPersonApprovalSelectSQL() string {
	return `
		SELECT request_id::text,
		       action_key,
		       target_hash,
		       COALESCE(tenant_id::text, ''),
		       COALESCE(case_id::text, ''),
		       requester_actor_id::text,
		       requester_session_id,
		       requester_device_binding_id::text,
		       COALESCE(approver_actor_id::text, ''),
		       COALESCE(approver_session_id, ''),
		       COALESCE(approver_device_binding_id::text, ''),
		       requester_step_up_token_jti_hash,
		       approver_step_up_token_jti_hash,
		       status,
		       created_at,
		       expires_at,
		       approved_at,
		       executed_at,
		       reason_code
		FROM auth_two_person_approval
	`
}

func scanTwoPersonApproval(row pgx.Row) (TwoPersonApproval, error) {
	var approval TwoPersonApproval
	var approvedAt sql.NullTime
	var executedAt sql.NullTime
	var approverHash []byte
	if err := row.Scan(
		&approval.RequestID,
		&approval.ActionKey,
		&approval.TargetHash,
		&approval.TenantID,
		&approval.CaseID,
		&approval.RequesterActorID,
		&approval.RequesterSessionID,
		&approval.RequesterDeviceBindingID,
		&approval.ApproverActorID,
		&approval.ApproverSessionID,
		&approval.ApproverDeviceBindingID,
		&approval.RequesterStepUpTokenJTIHash,
		&approverHash,
		&approval.Status,
		&approval.CreatedAt,
		&approval.ExpiresAt,
		&approvedAt,
		&executedAt,
		&approval.ReasonCode,
	); err != nil {
		return TwoPersonApproval{}, err
	}
	approval.ApproverStepUpTokenJTIHash = append([]byte(nil), approverHash...)
	if approvedAt.Valid {
		approval.ApprovedAt = approvedAt.Time.UTC()
	}
	if executedAt.Valid {
		approval.ExecutedAt = executedAt.Time.UTC()
	}
	approval.CreatedAt = approval.CreatedAt.UTC()
	approval.ExpiresAt = approval.ExpiresAt.UTC()
	return approval, nil
}

func (a TwoPersonApproval) requesterEvidence() TwoPersonActorEvidence {
	return TwoPersonActorEvidence{
		ActorID:         a.RequesterActorID,
		SessionID:       a.RequesterSessionID,
		DeviceBindingID: a.RequesterDeviceBindingID,
	}
}

func (a TwoPersonApproval) matchesApprovedRetry(request TwoPersonApprovalApproveRequest) bool {
	return a.ApproverActorID == strings.TrimSpace(request.Approver.ActorID) &&
		a.ApproverSessionID == strings.TrimSpace(request.Approver.SessionID) &&
		a.ApproverDeviceBindingID == strings.TrimSpace(request.Approver.DeviceBindingID) &&
		bytes.Equal(a.ApproverStepUpTokenJTIHash, request.ApproverStepUpTokenJTIHash)
}

func twoPersonFirstNonZeroTime(value time.Time, fallback time.Time) time.Time {
	if !value.IsZero() {
		return value.UTC()
	}
	return fallback.UTC()
}

func approvalRequestID(value string) string {
	return strings.TrimSpace(value)
}
