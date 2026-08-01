package catalogimport

import (
	"context"
	"strings"
)

// DecisionObservation is the caller-supplied, transport-independent claim
// describing the source stock observation attached to an accepted decision.
// ServerReceivedAt is deliberately absent: the repository stamps that value
// from its trusted clock when it persists the decision.
type DecisionObservation struct {
	Kind              ObservationProvenanceKind
	SourceReference   string
	OriginalValue     string
	Timezone          string
	Precision         ObservationPrecision
	EvidenceHash      string
	AttestedByActorID string
}

func (observation DecisionObservation) canonicalBytes() ([]byte, error) {
	return canonicalBytes(
		"zapna.catalog-import.decision-observation.v1",
		[]byte(observation.Kind), []byte(observation.SourceReference),
		[]byte(observation.OriginalValue), []byte(observation.Timezone),
		[]byte(observation.Precision), []byte(observation.EvidenceHash),
		[]byte(observation.AttestedByActorID),
	)
}

type DecisionCommand struct {
	DecisionID         string
	ImportRunID        string
	StagedRowID        string
	ExpectedRunVersion uint64
	ExpectedRowVersion uint64
	Decision           RowDecision
	ApprovedCandidate  *NormalizedCandidate
	Observation        *DecisionObservation
	// ReopenRevokedApproval is an explicit, approval-capability-gated request
	// to reopen an approval_revoked run.  Decision-write callers must not be
	// able to trigger this recovery transition implicitly.
	ReopenRevokedApproval bool
	IdempotencyKey        string
}

type DecisionResult struct {
	Decision                RowDecision
	RowVersion              uint64
	RunVersion              uint64
	ApprovedDecisionSetHash string
}

func (service *workflowService) Decide(ctx context.Context, scope Scope, command DecisionCommand) (DecisionResult, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate, CapabilityDecisionWrite)
	if err != nil {
		return DecisionResult{}, err
	}
	if command.ReopenRevokedApproval {
		normalizedScope, err = service.guardedScope(ctx, normalizedScope, GuardedActionApprove, CapabilityApprove)
		if err != nil {
			return DecisionResult{}, err
		}
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return DecisionResult{}, err
	}
	if command.StagedRowID, err = normalizeUUID("staged_row_id", command.StagedRowID); err != nil {
		return DecisionResult{}, err
	}
	if strings.TrimSpace(command.DecisionID) != "" {
		command.DecisionID, err = normalizeUUID("decision_id", command.DecisionID)
		if err != nil {
			return DecisionResult{}, err
		}
	}
	if command.ExpectedRunVersion == 0 || command.ExpectedRowVersion == 0 || !command.Decision.Valid() {
		return DecisionResult{}, invalidDomainValue("decision", "invalid_expected_version_or_decision")
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.IdempotencyKey == "" {
		return DecisionResult{}, invalidDomainValue("idempotency_key", "required")
	}
	switch command.Decision {
	case DecisionEditAccept:
		if command.ApprovedCandidate == nil {
			return DecisionResult{}, invalidDomainValue("approved_candidate", "full_candidate_required")
		}
		normalized, normalizeErr := NormalizeCandidate(*command.ApprovedCandidate)
		if normalizeErr != nil {
			return DecisionResult{}, normalizeErr
		}
		command.ApprovedCandidate = &normalized
	case DecisionAccept:
		if command.ApprovedCandidate != nil {
			return DecisionResult{}, invalidDomainValue("approved_candidate", "accept_uses_preview_candidate")
		}
	case DecisionReject, DecisionHold:
		if command.ApprovedCandidate != nil {
			return DecisionResult{}, invalidDomainValue("approved_candidate", "excluded_decision_cannot_publish")
		}
		if command.Observation != nil {
			return DecisionResult{}, invalidDomainValue("observation", "excluded_decision_cannot_publish")
		}
	}
	return service.store.Decide(ctx, normalizedScope, command)
}
