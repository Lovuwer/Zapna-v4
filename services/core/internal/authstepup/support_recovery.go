package authstepup

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	CapabilitySupportAuthRecoveryRiskUnlock = "support.auth_recovery.risk_unlock"
	SupportRecoveryRiskUnlockRoutePattern   = "/v1/admin/auth-support-recovery/{case_id}/risk-unlock"
	DefaultSupportRecoveryIdempotencyScope  = "auth.support_recovery.risk_unlock.v1"

	SupportRecoveryStatusOpened                = "opened"
	SupportRecoveryStatusAwaitingEvidence      = "awaiting_evidence"
	SupportRecoveryStatusPendingSecondApproval = "pending_second_approval"
	SupportRecoveryStatusApproved              = "approved"
	SupportRecoveryStatusExecuted              = "executed"
	SupportRecoveryStatusDenied                = "denied"
	SupportRecoveryStatusRolledBack            = "rolled_back"
	SupportRecoveryStatusExpired               = "expired"
)

var (
	errSupportRecoveryNotApproved = errors.New("support recovery case is not approved")
	evidencePhonePattern          = regexp.MustCompile(`(?i)(\+?\d[\d\s().-]{8,}\d)`)
	evidenceTokenPattern          = regexp.MustCompile(`(?i)(bearer\s+|otp|token|password|secret|session=|authorization:)`)
)

type SupportRecoveryAPI interface {
	RiskUnlock(context.Context, SupportRecoveryRiskUnlockRequest) (SupportRecoveryRiskUnlockResponse, error)
}

type SupportRecoveryRiskUnlockRequest struct {
	RiskStateAfter PhoneRiskState `json:"risk_state_after"`
	ReasonCode     string         `json:"reason_code"`
	EvidenceRefs   []string       `json:"evidence_refs"`

	CaseID             string `json:"-"`
	Method             string `json:"-"`
	Path               string `json:"-"`
	RoutePattern       string `json:"-"`
	RawQuery           string `json:"-"`
	Body               []byte `json:"-"`
	RequestID          string `json:"-"`
	CorrelationID      string `json:"-"`
	ClientOperationID  string `json:"-"`
	IdempotencyKey     string `json:"-"`
	RawSessionEvidence string `json:"-"`
	StepUpToken        string `json:"-"`
	DeviceBindingProof string `json:"-"`
}

type SupportRecoveryRiskUnlockResponse struct {
	CaseID          string         `json:"case_id"`
	Status          string         `json:"status"`
	RiskStateBefore PhoneRiskState `json:"risk_state_before"`
	RiskStateAfter  PhoneRiskState `json:"risk_state_after"`
	ExecutedAt      time.Time      `json:"executed_at"`
	Replayed        bool           `json:"-"`
}

type SupportRecoveryCase struct {
	CaseID           string
	PhoneHMAC        []byte
	TargetActorID    string
	RiskStateBefore  PhoneRiskState
	RiskStateAfter   PhoneRiskState
	RequesterActorID string
	ApproverActorID  string
	Status           string
	EvidenceRefs     []string
	CreatedAt        time.Time
	ExpiresAt        time.Time
	ApprovedAt       time.Time
	ExecutedAt       time.Time
	RolledBackAt     time.Time
	RollbackReason   string
}

type SupportRecoveryRiskUnlockMutation struct {
	AuthContext        AuthContext
	CaseID             string
	RiskStateAfter     PhoneRiskState
	ReasonCode         string
	EvidenceRefs       []string
	RequestID          string
	IdempotencyKey     string
	ExpectedTargetHash string
	TwoPersonApproval  TwoPersonApproval
}

type SupportRecoveryRollbackMutation struct {
	AuthContext    AuthContext
	CaseID         string
	ReasonCode     string
	RollbackReason string
	RequestID      string
}

type SupportRecoveryRollbackResponse struct {
	CaseID          string         `json:"case_id"`
	Status          string         `json:"status"`
	RiskStateBefore PhoneRiskState `json:"risk_state_before"`
	RiskStateAfter  PhoneRiskState `json:"risk_state_after"`
	RiskRestored    bool           `json:"risk_restored"`
	RevokedSessions int            `json:"revoked_sessions"`
	RolledBackAt    time.Time      `json:"rolled_back_at"`
}

func ValidateSupportRecoveryRiskUnlockRequest(request SupportRecoveryRiskUnlockRequest) error {
	caseID := strings.TrimSpace(request.CaseID)
	if !uuidStringPattern.MatchString(caseID) {
		return errors.New("case_id is required")
	}
	if !supportRecoveryTargetAllowed(request.RiskStateAfter) {
		return fmt.Errorf("risk_state_after %q is not allowed for support recovery", request.RiskStateAfter)
	}
	reason := strings.TrimSpace(request.ReasonCode)
	if reason == "" {
		reason = "none"
	}
	if !validAuthReasonCode(reason) {
		return errors.New("reason_code is invalid")
	}
	if len(request.EvidenceRefs) == 0 {
		return errors.New("evidence_refs are required")
	}
	if len(request.EvidenceRefs) > 20 {
		return errors.New("evidence_refs exceeds maximum")
	}
	seen := map[string]struct{}{}
	for _, ref := range request.EvidenceRefs {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			return errors.New("evidence_refs cannot contain blanks")
		}
		if _, exists := seen[ref]; exists {
			return errors.New("evidence_refs cannot contain duplicates")
		}
		seen[ref] = struct{}{}
		if !safeSupportRecoveryEvidenceRef(ref) {
			return errors.New("evidence_refs must contain only opaque references")
		}
	}
	return nil
}

func (c SupportRecoveryCase) ApprovedRiskUnlockDecision(now time.Time, requesterActorID string, requestedAfter PhoneRiskState) AuthorizationDecision {
	now = supportRecoveryFirstNonZeroTime(now, time.Now().UTC())
	requesterActorID = strings.TrimSpace(requesterActorID)
	switch {
	case !uuidStringPattern.MatchString(strings.TrimSpace(c.CaseID)):
		return supportRecoveryDenied("case_missing")
	case len(c.PhoneHMAC) != 32:
		return supportRecoveryDenied("phone_reference_missing")
	case c.Status != SupportRecoveryStatusApproved:
		return supportRecoveryDenied("case_" + firstNonEmpty(c.Status, "missing"))
	case c.ApprovedAt.IsZero():
		return supportRecoveryDenied("approval_missing")
	case !c.ExpiresAt.IsZero() && !c.ExpiresAt.After(now):
		return supportRecoveryDenied("case_expired")
	case strings.TrimSpace(c.RequesterActorID) == "" || strings.TrimSpace(c.ApproverActorID) == "":
		return supportRecoveryDenied("two_person_missing")
	case c.RequesterActorID == c.ApproverActorID:
		return supportRecoveryDenied("same_actor")
	case requesterActorID == "" || requesterActorID != c.RequesterActorID:
		return supportRecoveryDenied("requester_mismatch")
	case !supportRecoverySourceAllowed(c.RiskStateBefore):
		return supportRecoveryDenied("source_risk_not_allowed")
	case !supportRecoveryTargetAllowed(requestedAfter):
		return supportRecoveryDenied("target_risk_not_allowed")
	case c.RiskStateAfter != "" && c.RiskStateAfter != requestedAfter:
		return supportRecoveryDenied("approved_target_mismatch")
	case len(c.EvidenceRefs) == 0:
		return supportRecoveryDenied("evidence_missing")
	default:
		return allowAuthorization(string(EventAuthSupportRecoveryExecuted), map[string]any{
			"case_id":          c.CaseID,
			"risk_state_after": requestedAfter,
		})
	}
}

func supportRecoveryDenied(reason string) AuthorizationDecision {
	return denyAuthorization(CodeSupportRecoveryNotApproved, DenialReasonTwoPersonRequired, string(EventAuthSupportRecoveryExecuted), map[string]any{
		"support_recovery": reason,
	})
}

func safeSupportRecoveryEvidenceRef(ref string) bool {
	if len(ref) > 160 {
		return false
	}
	if evidencePhonePattern.MatchString(ref) || evidenceTokenPattern.MatchString(ref) {
		return false
	}
	for _, r := range ref {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == ':' || r == '_' || r == '-' || r == '/' || r == '.':
		default:
			return false
		}
	}
	return true
}

func supportRecoveryFirstNonZeroTime(value time.Time, fallback time.Time) time.Time {
	if !value.IsZero() {
		return value.UTC()
	}
	return fallback.UTC()
}

func supportRecoveryProblemFromDecision(decision AuthorizationDecision) error {
	if decision.Allowed {
		return nil
	}
	code := decision.Code
	if code == "" || code == CodePermissionDenied || code == CodeCapabilityDenied {
		code = CodeSupportRecoveryNotApproved
	}
	return SessionProblem(code, errSupportRecoveryNotApproved)
}

func supportRecoveryHTTPMethod(request SupportRecoveryRiskUnlockRequest) string {
	return firstNonEmpty(request.Method, http.MethodPost)
}
