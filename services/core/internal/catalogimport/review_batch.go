package catalogimport

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
)

const MaxReviewBatchRows = 10_000

type ReviewBatchAcceptedRow struct {
	StagedRowID        string
	ExpectedRowVersion uint64
	ApprovedCandidate  NormalizedCandidate
	Observation        *DecisionObservation
	IdentitySelection  catalog.CatalogRowIdentityRequest
}

type ReviewBatchCommand struct {
	ImportRunID         string
	ExpectedRunVersion  uint64
	ExpectedPreviewHash string
	AcceptedRows        []ReviewBatchAcceptedRow
	RejectUnlisted      bool
	IdempotencyKey      string
}

type ReviewBatchResult struct {
	AcceptedCount          uint64 `json:"accepted_count"`
	RejectedCount          uint64 `json:"rejected_count"`
	RunVersion             uint64 `json:"run_version"`
	DecisionSetHash        string `json:"decision_set_hash"`
	IdentityBindingSetHash string `json:"identity_binding_set_hash"`
}

type reviewBatchStore interface {
	ReviewBatch(context.Context, Scope, ReviewBatchCommand) (ReviewBatchResult, error)
}

func (service *workflowService) ReviewBatch(
	ctx context.Context,
	scope Scope,
	command ReviewBatchCommand,
) (ReviewBatchResult, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate, CapabilityDecisionWrite)
	if err != nil {
		return ReviewBatchResult{}, err
	}
	command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID)
	if err != nil {
		return ReviewBatchResult{}, err
	}
	if command.ExpectedRunVersion == 0 || !validSHA256Digest(command.ExpectedPreviewHash) {
		return ReviewBatchResult{}, invalidDomainValue("review_batch", "expected_preview_required")
	}
	if !command.RejectUnlisted {
		return ReviewBatchResult{}, invalidDomainValue("reject_unlisted", "must_be_true")
	}
	if len(command.AcceptedRows) > MaxReviewBatchRows {
		return ReviewBatchResult{}, invalidDomainValue("accepted_rows", "too_many_rows")
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.IdempotencyKey == "" {
		return ReviewBatchResult{}, invalidDomainValue("idempotency_key", "required")
	}
	seen := make(map[string]struct{}, len(command.AcceptedRows))
	for index := range command.AcceptedRows {
		row := &command.AcceptedRows[index]
		row.StagedRowID, err = normalizeUUID("staged_row_id", row.StagedRowID)
		if err != nil {
			return ReviewBatchResult{}, err
		}
		if row.ExpectedRowVersion == 0 {
			return ReviewBatchResult{}, invalidDomainValue("expected_row_version", "zero_version")
		}
		if _, duplicate := seen[row.StagedRowID]; duplicate {
			return ReviewBatchResult{}, invalidDomainValue("accepted_rows", "duplicate_staged_row")
		}
		seen[row.StagedRowID] = struct{}{}
		row.ApprovedCandidate, err = NormalizeCandidate(row.ApprovedCandidate)
		if err != nil {
			return ReviewBatchResult{}, err
		}
		if err := catalog.ValidateCatalogIdentityRowRequest(row.IdentitySelection); err != nil {
			return ReviewBatchResult{}, err
		}
		if row.IdentitySelection.BindingRowID != row.StagedRowID {
			return ReviewBatchResult{}, invalidDomainValue("identity_selection", "binding_row_mismatch")
		}
	}
	store, ok := service.store.(reviewBatchStore)
	if !ok {
		return ReviewBatchResult{}, idempotency.ErrStoreUnavailable
	}
	return store.ReviewBatch(ctx, normalizedScope, command)
}

func reviewBatchRequestHash(scope Scope, command ReviewBatchCommand) (string, error) {
	body, err := json.Marshal(struct {
		ImportRunID         string
		ExpectedRunVersion  uint64
		ExpectedPreviewHash string
		AcceptedRows        []ReviewBatchAcceptedRow
		RejectUnlisted      bool
	}{
		ImportRunID: command.ImportRunID, ExpectedRunVersion: command.ExpectedRunVersion,
		ExpectedPreviewHash: command.ExpectedPreviewHash, AcceptedRows: command.AcceptedRows,
		RejectUnlisted: command.RejectUnlisted,
	})
	if err != nil {
		return "", err
	}
	return workflowRequestHash("zapna.catalog-import.review-batch-request.v1", scope, body)
}
