package catalogimport

import (
	"context"
	"strings"
)

type DecisionCommand struct {
	ImportRunID        string
	StagedRowID        string
	ExpectedRunVersion uint64
	ExpectedRowVersion uint64
	Decision           RowDecision
	ApprovedCandidate  *NormalizedCandidate
	IdempotencyKey     string
}

type DecisionResult struct {
	Decision                RowDecision
	RowVersion              uint64
	RunVersion              uint64
	ApprovedDecisionSetHash string
}

func (service *workflowService) Decide(ctx context.Context, scope Scope, command DecisionCommand) (DecisionResult, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate)
	if err != nil {
		return DecisionResult{}, err
	}
	if err := normalizedScope.requireCapability(CapabilityDecisionWrite); err != nil {
		return DecisionResult{}, err
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return DecisionResult{}, err
	}
	if command.StagedRowID, err = normalizeUUID("staged_row_id", command.StagedRowID); err != nil {
		return DecisionResult{}, err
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
	}
	return service.store.Decide(ctx, normalizedScope, command)
}
