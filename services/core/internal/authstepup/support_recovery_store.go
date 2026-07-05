package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

var ErrSupportRecoveryStoreUnavailable = errors.New("support recovery store unavailable")

type SupportRecoveryTwoPersonStore interface {
	RequireApprovedTwoPersonApproval(context.Context, TwoPersonApprovalLookupRequest) (TwoPersonApproval, AuthorizationDecision, error)
	ConsumeApprovedTwoPersonApproval(context.Context, TwoPersonApprovalConsumeRequest, TwoPersonApprovalMutation) (AuthorizationDecision, error)
}

type PostgresSupportRecoveryStore struct {
	DB                  db.Beginner
	SecurityEventWriter audit.SecurityEventTxWriter
	TwoPerson           SupportRecoveryTwoPersonStore
	Now                 func() time.Time
	NewEventID          func() string
}

func NewPostgresSupportRecoveryStore(database db.Beginner, writer audit.SecurityEventTxWriter, twoPerson SupportRecoveryTwoPersonStore) *PostgresSupportRecoveryStore {
	return &PostgresSupportRecoveryStore{DB: database, SecurityEventWriter: writer, TwoPerson: twoPerson}
}

func (s *PostgresSupportRecoveryStore) RiskUnlock(ctx context.Context, mutation SupportRecoveryRiskUnlockMutation) (SupportRecoveryRiskUnlockResponse, error) {
	if err := ValidateSupportRecoveryRiskUnlockRequest(SupportRecoveryRiskUnlockRequest{
		CaseID:         mutation.CaseID,
		RiskStateAfter: mutation.RiskStateAfter,
		ReasonCode:     mutation.ReasonCode,
		EvidenceRefs:   mutation.EvidenceRefs,
	}); err != nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem("request.validation_failed", err)
	}
	if s == nil || s.TwoPerson == nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, ErrSupportRecoveryStoreUnavailable)
	}
	if mutation.AuthContext.ActorType != ActorTypePlatformMember ||
		mutation.AuthContext.ActorID == "" ||
		!mutation.AuthContext.Capabilities.HasExactCapability(CapabilitySupportAuthRecoveryRiskUnlock) ||
		mutation.AuthContext.Capabilities.CaseID != mutation.CaseID {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeCapabilityDenied, errors.New("support recovery capability denied"))
	}

	now := s.now()
	approval := mutation.TwoPersonApproval
	if approval.RequestID == "" {
		loaded, decision, err := s.loadApprovedTwoPersonApprovalForCase(ctx, mutation, now)
		if err != nil {
			return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, err)
		}
		if !decision.Allowed {
			return SupportRecoveryRiskUnlockResponse{}, supportRecoveryProblemFromDecision(decision)
		}
		approval = loaded
	}
	if approval.RequestID == "" {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, errSupportRecoveryNotApproved)
	}
	if reason := supportRecoveryApprovalViolationReason(approval); reason != "none" {
		recordSupportRecoveryTwoPersonViolation(reason)
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, errSupportRecoveryNotApproved)
	}
	expectedTargetHash := strings.TrimSpace(mutation.ExpectedTargetHash)
	if expectedTargetHash == "" {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeStepUpTargetMismatch, errors.New("support recovery expected target hash is required"))
	}
	if strings.TrimSpace(approval.TargetHash) != expectedTargetHash {
		return SupportRecoveryRiskUnlockResponse{}, supportRecoveryProblemFromDecision(targetMismatchDecision("support_recovery_target_hash_mismatch"))
	}

	var executedCase SupportRecoveryCase
	decision, err := s.TwoPerson.ConsumeApprovedTwoPersonApproval(ctx, TwoPersonApprovalConsumeRequest{
		RequestID:             approval.RequestID,
		ActionKey:             StepUpActionSupportRecoveryRiskUnlock,
		TargetHash:            approval.TargetHash,
		RequesterActorID:      mutation.AuthContext.ActorID,
		CaseID:                mutation.CaseID,
		RequestContextID:      mutation.RequestID,
		RequestContextActorID: mutation.AuthContext.ActorID,
		ExecutedAt:            now,
	}, func(ctx context.Context, tx db.Tx) error {
		var mutationErr error
		executedCase, mutationErr = s.executeRiskUnlockTx(ctx, tx, mutation, approval, now)
		return mutationErr
	})
	if err != nil {
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeAuditUnavailable, err)
		}
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, err)
	}
	if !decision.Allowed {
		return SupportRecoveryRiskUnlockResponse{}, supportRecoveryProblemFromDecision(decision)
	}
	return SupportRecoveryRiskUnlockResponse{
		CaseID:          mutation.CaseID,
		Status:          SupportRecoveryStatusExecuted,
		RiskStateBefore: executedCase.RiskStateBefore,
		RiskStateAfter:  mutation.RiskStateAfter,
		ExecutedAt:      now,
	}, nil
}

func (s *PostgresSupportRecoveryStore) executeRiskUnlockTx(ctx context.Context, tx db.Tx, mutation SupportRecoveryRiskUnlockMutation, approval TwoPersonApproval, now time.Time) (SupportRecoveryCase, error) {
	if tx == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return SupportRecoveryCase{}, audit.ErrAuditWriteFailed
	}
	supportCase, err := loadSupportRecoveryCaseForUpdate(ctx, tx, mutation.CaseID)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	if err != nil {
		return SupportRecoveryCase{}, err
	}
	if supportCase.RequesterActorID == "" {
		supportCase.RequesterActorID = approval.RequesterActorID
	}
	if supportCase.ApproverActorID == "" {
		supportCase.ApproverActorID = approval.ApproverActorID
	}
	if reason := supportRecoveryTwoPersonViolationReason(supportCase, approval, mutation.AuthContext.ActorID); reason != "none" {
		recordSupportRecoveryTwoPersonViolation(reason)
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	if !supportRecoveryEvidenceRefsEqual(supportCase.EvidenceRefs, mutation.EvidenceRefs) {
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	if decision := supportCase.ApprovedRiskUnlockDecision(now, mutation.AuthContext.ActorID, mutation.RiskStateAfter); !decision.Allowed {
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	currentRisk, err := loadSupportRecoveryPhoneRiskForUpdate(ctx, tx, supportCase.PhoneHMAC)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	if err != nil {
		return SupportRecoveryCase{}, err
	}
	if currentRisk.State != supportCase.RiskStateBefore || !supportRecoverySourceAllowed(currentRisk.State) {
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	if !supportRecoveryTargetAllowed(mutation.RiskStateAfter) || lockedPhoneRiskState(currentRisk.State) {
		return SupportRecoveryCase{}, errSupportRecoveryNotApproved
	}
	reasonCode := supportRecoveryReasonCode(mutation.ReasonCode, mutation.RiskStateAfter)
	effectiveUntil := supportRecoveryEffectiveUntil(mutation.RiskStateAfter, now)
	event, err := s.supportRecoverySecurityEvent(EventAuthSupportRecoveryExecuted, supportRecoveryEventInput{
		AuthContext:     mutation.AuthContext,
		Case:            supportCase,
		Approval:        approval,
		RequestID:       mutation.RequestID,
		Result:          "executed",
		ReasonCode:      reasonCode,
		CreatedAt:       now,
		RiskStateAfter:  mutation.RiskStateAfter,
		RevokedSessions: -1,
	})
	if err != nil {
		return SupportRecoveryCase{}, err
	}
	err = RequireSupportRecoveryExecutionSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
		if err := updateSupportRecoveryPhoneRisk(ctx, tx, supportCase.PhoneHMAC, supportCase.RiskStateBefore, mutation.RiskStateAfter, reasonCode, effectiveUntil, now); err != nil {
			return err
		}
		if err := markSupportRecoveryCaseExecuted(ctx, tx, supportCase, mutation, approval, now); err != nil {
			return err
		}
		_, err := revokeSupportRecoveryTargetSessions(ctx, tx, supportCase.TargetActorID, supportCase.ApprovedAt, now)
		return err
	})
	if err != nil {
		return SupportRecoveryCase{}, err
	}
	return supportCase, nil
}

func supportRecoveryApprovalViolationReason(approval TwoPersonApproval) string {
	switch {
	case strings.TrimSpace(approval.RequestID) == "":
		return "two_person_required"
	case approval.Status != TwoPersonApprovalStatusApproved:
		return "two_person_required"
	case approval.ApprovedAt.IsZero():
		return "two_person_required"
	case strings.TrimSpace(approval.RequesterActorID) == "" || strings.TrimSpace(approval.ApproverActorID) == "":
		return "two_person_required"
	case approval.RequesterActorID == approval.ApproverActorID:
		return "same_actor_denied"
	default:
		return "none"
	}
}

func supportRecoveryTwoPersonViolationReason(supportCase SupportRecoveryCase, approval TwoPersonApproval, requesterActorID string) string {
	if reason := supportRecoveryApprovalViolationReason(approval); reason != "none" {
		return reason
	}
	switch {
	case strings.TrimSpace(supportCase.RequesterActorID) == "" || strings.TrimSpace(supportCase.ApproverActorID) == "":
		return "two_person_required"
	case supportCase.RequesterActorID == supportCase.ApproverActorID:
		return "same_actor_denied"
	case requesterActorID == "" || requesterActorID != supportCase.RequesterActorID:
		return "two_person_required"
	default:
		return "none"
	}
}

func (s *PostgresSupportRecoveryStore) Rollback(ctx context.Context, mutation SupportRecoveryRollbackMutation) (SupportRecoveryRollbackResponse, error) {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return SupportRecoveryRollbackResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, ErrSupportRecoveryStoreUnavailable)
	}
	if !uuidStringPattern.MatchString(strings.TrimSpace(mutation.CaseID)) {
		return SupportRecoveryRollbackResponse{}, SessionProblem("request.validation_failed", errors.New("case_id is required"))
	}
	if mutation.AuthContext.ActorType != ActorTypePlatformMember ||
		mutation.AuthContext.ActorID == "" ||
		!mutation.AuthContext.Capabilities.HasExactCapability(CapabilitySupportAuthRecoveryRiskUnlock) ||
		mutation.AuthContext.Capabilities.CaseID != mutation.CaseID {
		return SupportRecoveryRollbackResponse{}, SessionProblem(CodeCapabilityDenied, errors.New("support recovery rollback capability denied"))
	}
	now := s.now()
	var response SupportRecoveryRollbackResponse
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.rollback",
		RequestID: mutation.RequestID,
		ActorID:   mutation.AuthContext.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		supportCase, err := loadSupportRecoveryCaseForUpdate(ctx, tx, mutation.CaseID)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return errSupportRecoveryNotApproved
		}
		if err != nil {
			return err
		}
		if supportCase.Status != SupportRecoveryStatusExecuted || supportCase.ExecutedAt.IsZero() {
			return errSupportRecoveryNotApproved
		}
		currentRisk, err := loadSupportRecoveryPhoneRiskForUpdate(ctx, tx, supportCase.PhoneHMAC)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return errSupportRecoveryNotApproved
		}
		if err != nil {
			return err
		}
		reasonCode := supportRecoveryReasonCode(mutation.ReasonCode, supportCase.RiskStateBefore)
		restored := false
		if supportRecoveryRollbackCanRestore(currentRisk, supportCase) {
			if err := updateSupportRecoveryPhoneRisk(ctx, tx, supportCase.PhoneHMAC, currentRisk.State, supportCase.RiskStateBefore, reasonCode, supportRecoveryEffectiveUntil(supportCase.RiskStateBefore, now), now); err != nil {
				return err
			}
			restored = true
		}
		revokedSessions, err := revokeSupportRecoveryTargetSessions(ctx, tx, supportCase.TargetActorID, supportCase.ExecutedAt, now)
		if err != nil {
			return err
		}
		event, err := s.supportRecoverySecurityEvent(EventAuthSupportRecoveryRolledBack, supportRecoveryEventInput{
			AuthContext:      mutation.AuthContext,
			Case:             supportCase,
			RequestID:        mutation.RequestID,
			Result:           "rolled_back",
			ReasonCode:       reasonCode,
			CreatedAt:        now,
			RiskStateAfter:   supportCase.RiskStateBefore,
			RevokedSessions:  revokedSessions,
			RollbackRestored: restored,
		})
		if err != nil {
			return err
		}
		return RequireSupportRecoveryExecutionSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			reason := strings.TrimSpace(mutation.RollbackReason)
			if reason == "" {
				reason = "support_recovery_not_approved"
			}
			if err := markSupportRecoveryCaseRolledBack(ctx, tx, supportCase.CaseID, reason, now); err != nil {
				return err
			}
			response = SupportRecoveryRollbackResponse{
				CaseID:          supportCase.CaseID,
				Status:          SupportRecoveryStatusRolledBack,
				RiskStateBefore: supportCase.RiskStateBefore,
				RiskStateAfter:  supportCase.RiskStateAfter,
				RiskRestored:    restored,
				RevokedSessions: revokedSessions,
				RolledBackAt:    now,
			}
			return nil
		})
	})
	if err != nil {
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			return SupportRecoveryRollbackResponse{}, SessionProblem(CodeAuditUnavailable, err)
		}
		return SupportRecoveryRollbackResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, err)
	}
	return response, nil
}

func supportRecoveryRollbackCanRestore(currentRisk PhoneRisk, supportCase SupportRecoveryCase) bool {
	if lockedPhoneRiskState(currentRisk.State) {
		return false
	}
	return currentRisk.State == supportCase.RiskStateAfter || currentRisk.Source == PhoneRiskSourceSupportRecovery
}

func supportRecoveryEvidenceRefsEqual(approved []string, requested []string) bool {
	if len(approved) == 0 || len(approved) != len(requested) {
		return false
	}
	for i := range approved {
		if strings.TrimSpace(approved[i]) != strings.TrimSpace(requested[i]) {
			return false
		}
	}
	return true
}

func loadSupportRecoveryCaseForUpdate(ctx context.Context, tx db.Tx, caseID string) (SupportRecoveryCase, error) {
	var row SupportRecoveryCase
	var targetActor sql.NullString
	var requester sql.NullString
	var approver sql.NullString
	var approvedAt sql.NullTime
	var executedAt sql.NullTime
	var rolledBackAt sql.NullTime
	var rollbackReason sql.NullString
	err := tx.QueryRow(ctx, `
		SELECT case_id::text,
		       phone_hmac,
		       target_actor_id::text,
		       risk_state_before,
		       risk_state_after,
		       requester_actor_id::text,
		       approver_actor_id::text,
		       status,
		       evidence_refs,
		       created_at,
		       expires_at,
		       approved_at,
		       executed_at,
		       rolled_back_at,
		       rollback_reason
		FROM auth_support_recovery_case
		WHERE case_id = $1::uuid
		FOR UPDATE
	`, caseID).Scan(
		&row.CaseID,
		&row.PhoneHMAC,
		&targetActor,
		&row.RiskStateBefore,
		&row.RiskStateAfter,
		&requester,
		&approver,
		&row.Status,
		&row.EvidenceRefs,
		&row.CreatedAt,
		&row.ExpiresAt,
		&approvedAt,
		&executedAt,
		&rolledBackAt,
		&rollbackReason,
	)
	if err != nil {
		return SupportRecoveryCase{}, err
	}
	row.TargetActorID = targetActor.String
	row.RequesterActorID = requester.String
	row.ApproverActorID = approver.String
	if approvedAt.Valid {
		row.ApprovedAt = approvedAt.Time.UTC()
	}
	if executedAt.Valid {
		row.ExecutedAt = executedAt.Time.UTC()
	}
	if rolledBackAt.Valid {
		row.RolledBackAt = rolledBackAt.Time.UTC()
	}
	row.RollbackReason = rollbackReason.String
	row.CreatedAt = row.CreatedAt.UTC()
	row.ExpiresAt = row.ExpiresAt.UTC()
	return row, nil
}

func (s *PostgresSupportRecoveryStore) loadApprovedTwoPersonApprovalForCase(ctx context.Context, mutation SupportRecoveryRiskUnlockMutation, now time.Time) (TwoPersonApproval, AuthorizationDecision, error) {
	if s == nil || s.DB == nil {
		return s.TwoPerson.RequireApprovedTwoPersonApproval(ctx, TwoPersonApprovalLookupRequest{
			ActionKey:             StepUpActionSupportRecoveryRiskUnlock,
			RequesterActorID:      mutation.AuthContext.ActorID,
			CaseID:                mutation.CaseID,
			RequestContextID:      mutation.RequestID,
			RequestContextActorID: mutation.AuthContext.ActorID,
			Now:                   now,
		})
	}
	var approval TwoPersonApproval
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.lookup_two_person",
		RequestID: mutation.RequestID,
		ActorID:   mutation.AuthContext.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		approval, err = scanTwoPersonApproval(tx.QueryRow(ctx, twoPersonApprovalSelectSQL()+`
			WHERE action_key = $1
			  AND requester_actor_id = $2::uuid
			  AND COALESCE(case_id::text, '') = $3
			  AND status = 'approved'
			  AND expires_at > $4
			ORDER BY approved_at DESC NULLS LAST, created_at DESC
			LIMIT 1
			FOR UPDATE
		`, StepUpActionSupportRecoveryRiskUnlock, mutation.AuthContext.ActorID, mutation.CaseID, now))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return TwoPersonApproval{}, twoPersonRequiredDecision("approval_missing"), nil
	}
	if err != nil {
		return TwoPersonApproval{}, AuthorizationDecision{}, err
	}
	return approval, allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{
		"two_person_approval": "approved",
		"request_id":          approval.RequestID,
	}), nil
}

func loadSupportRecoveryPhoneRiskForUpdate(ctx context.Context, tx db.Tx, phoneHMAC []byte) (PhoneRisk, error) {
	var risk PhoneRisk
	var effectiveUntil sql.NullTime
	err := tx.QueryRow(ctx, `
		SELECT phone_hmac,
		       risk_state,
		       risk_reasons,
		       source,
		       effective_until,
		       last_checked_at
		FROM auth_phone_risk
		WHERE phone_hmac = $1
		FOR UPDATE
	`, phoneHMAC).Scan(
		&risk.PhoneHMAC,
		&risk.State,
		&risk.Reasons,
		&risk.Source,
		&effectiveUntil,
		&risk.LastCheckedAt,
	)
	if err != nil {
		return PhoneRisk{}, err
	}
	if effectiveUntil.Valid {
		risk.EffectiveUntil = effectiveUntil.Time.UTC()
	}
	risk.LastCheckedAt = risk.LastCheckedAt.UTC()
	return risk, nil
}

func updateSupportRecoveryPhoneRisk(ctx context.Context, tx db.Tx, phoneHMAC []byte, expectedCurrent PhoneRiskState, next PhoneRiskState, reasonCode string, effectiveUntil time.Time, now time.Time) error {
	var effectiveUntilArg any
	if !effectiveUntil.IsZero() {
		effectiveUntilArg = effectiveUntil.UTC()
	}
	tag, err := tx.Exec(ctx, `
		UPDATE auth_phone_risk
		SET risk_state = $2,
		    risk_reasons = $3::text[],
		    source = 'support_recovery',
		    effective_until = $4::timestamptz,
		    last_checked_at = $5
		WHERE phone_hmac = $1
		  AND risk_state = $6
		  AND risk_state NOT IN ('blocklisted', 'dpdp_phone_lock', 'denied')
	`, phoneHMAC, string(next), []string{supportRecoveryReasonCode(reasonCode, next)}, effectiveUntilArg, now, string(expectedCurrent))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errSupportRecoveryNotApproved
	}
	return nil
}

func markSupportRecoveryCaseExecuted(ctx context.Context, tx db.Tx, supportCase SupportRecoveryCase, mutation SupportRecoveryRiskUnlockMutation, approval TwoPersonApproval, now time.Time) error {
	if err := ValidateStateTransition(StateMachineSupportRecoveryCase, supportCase.Status, SupportRecoveryStatusExecuted, StateTransitionGuardData{
		CaseStatus:              supportCase.Status,
		StepUpProofVerified:     strings.TrimSpace(mutation.ExpectedTargetHash) != "",
		TwoPersonApprovalStatus: approval.Status,
		AuditWritten:            true,
	}); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE auth_support_recovery_case
		SET status = 'executed',
		    risk_state_after = $2,
		    evidence_refs = $3::text[],
		    requester_actor_id = COALESCE(requester_actor_id, $4::uuid),
		    approver_actor_id = COALESCE(approver_actor_id, $5::uuid),
		    approved_at = COALESCE(approved_at, $6),
		    executed_at = $7
		WHERE case_id = $1::uuid
		  AND status = 'approved'
		  AND expires_at > $7
		  AND (requester_actor_id IS NULL OR requester_actor_id = $4::uuid)
		  AND (approver_actor_id IS NULL OR approver_actor_id = $5::uuid)
		  AND ($4::uuid <> $5::uuid)
	`, supportCase.CaseID, string(mutation.RiskStateAfter), mutation.EvidenceRefs, approval.RequesterActorID, approval.ApproverActorID, approval.ApprovedAt, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errSupportRecoveryNotApproved
	}
	return nil
}

func markSupportRecoveryCaseRolledBack(ctx context.Context, tx db.Tx, caseID string, reason string, now time.Time) error {
	if err := ValidateStateTransition(StateMachineSupportRecoveryCase, SupportRecoveryStatusExecuted, SupportRecoveryStatusRolledBack, StateTransitionGuardData{AuditWritten: true}); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE auth_support_recovery_case
		SET status = 'rolled_back',
		    rolled_back_at = $2,
		    rollback_reason = $3
		WHERE case_id = $1::uuid
		  AND status = 'executed'
		  AND executed_at IS NOT NULL
	`, caseID, now, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errSupportRecoveryNotApproved
	}
	return nil
}

func revokeSupportRecoveryTargetSessions(ctx context.Context, tx db.Tx, targetActorID string, since time.Time, now time.Time) (int, error) {
	if strings.TrimSpace(targetActorID) == "" || since.IsZero() {
		return 0, nil
	}
	tag, err := tx.Exec(ctx, `
		UPDATE auth_device_binding
		SET status = 'revoked',
		    last_seen_at = $3
		WHERE actor_id = $1::uuid
		  AND status = 'active'
		  AND created_at >= $2
	`, targetActorID, since.UTC(), now.UTC())
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

type supportRecoveryEventInput struct {
	AuthContext      AuthContext
	Case             SupportRecoveryCase
	Approval         TwoPersonApproval
	RequestID        string
	Result           string
	ReasonCode       string
	CreatedAt        time.Time
	RiskStateAfter   PhoneRiskState
	RevokedSessions  int
	RollbackRestored bool
}

func (s *PostgresSupportRecoveryStore) supportRecoverySecurityEvent(name SecurityEventName, input supportRecoveryEventInput) (audit.SecurityEvent, error) {
	targetActorID := firstNonEmpty(input.Case.TargetActorID, "unresolved")
	riskStateAfter := input.RiskStateAfter
	if riskStateAfter == "" {
		riskStateAfter = input.Case.RiskStateAfter
	}
	payload := map[string]any{
		"case_id":            input.Case.CaseID,
		"target_actor_id":    targetActorID,
		"risk_state_before":  input.Case.RiskStateBefore,
		"risk_state_after":   riskStateAfter,
		"evidence_ref_count": len(input.Case.EvidenceRefs),
		"two_person_request": firstNonEmpty(input.Approval.RequestID, "unavailable"),
		"requester_actor_id": firstNonEmpty(input.Case.RequesterActorID, input.Approval.RequesterActorID, "unavailable"),
		"approver_actor_id":  firstNonEmpty(input.Case.ApproverActorID, input.Approval.ApproverActorID, "unavailable"),
		"revoked_sessions":   input.RevokedSessions,
		"rollback_restored":  input.RollbackRestored,
		"support_recovery_v": "v1",
	}
	return NewSecurityEvent(name, SecurityEventInput{
		EventID:         s.newEventID(),
		ActorID:         input.AuthContext.ActorID,
		SessionID:       input.AuthContext.SessionID,
		DeviceBindingID: input.AuthContext.DeviceBindingID,
		PhoneHMAC:       input.Case.PhoneHMAC,
		ActionKey:       StepUpActionSupportRecoveryRiskUnlock,
		TargetHash:      input.Approval.TargetHash,
		CaseID:          input.Case.CaseID,
		RequestID:       input.RequestID,
		Result:          input.Result,
		ReasonCode:      supportRecoveryReasonCode(input.ReasonCode, riskStateAfter),
		RiskLevel:       "high",
		CreatedAt:       input.CreatedAt,
		Payload:         payload,
	})
}

func supportRecoveryReasonCode(reason string, riskState PhoneRiskState) string {
	reason = strings.TrimSpace(reason)
	if validAuthReasonCode(reason) {
		return reason
	}
	switch riskState {
	case PhoneRiskStateManualMonitoring:
		return "manual_monitoring"
	case PhoneRiskStateRecentPort:
		return "sim_swap_risk"
	case PhoneRiskStateRecycledSuspected:
		return "recycled_number_risk"
	case PhoneRiskStateBlocklisted:
		return "phone_blocklisted"
	case PhoneRiskStateDPDPPhoneLock:
		return "dpdp_phone_lock"
	default:
		return "none"
	}
}

func supportRecoveryEffectiveUntil(state PhoneRiskState, now time.Time) time.Time {
	if transientPhoneRiskState(state) {
		return now.UTC().Add(24 * time.Hour)
	}
	return time.Time{}
}

func (s *PostgresSupportRecoveryStore) newEventID() string {
	if s != nil && s.NewEventID != nil {
		return s.NewEventID()
	}
	return uuidV4String(nil)
}

func (s *PostgresSupportRecoveryStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
