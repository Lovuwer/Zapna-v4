package catalog

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

var (
	ErrPublishRecoveryEvidenceInvalid = errors.New("catalog publish recovery evidence invalid")
	ErrPublishRecoveryProofMismatch   = errors.New("catalog publish recovery proof mismatch")
	ErrPublishRecoveryState           = errors.New("catalog publish recovery state invalid")
)

type PublishRecoveryEvidence struct {
	Scope           PublishApplyScope
	PublishLedgerID string
	StoredResponse  idempotency.StoredResponseCompletion
	proof           publishAmbiguousOutcomeProof
}

type publishAmbiguousOutcomeKind uint8

const (
	publishAmbiguousCommitAcknowledgement publishAmbiguousOutcomeKind = iota + 1
	publishAmbiguousPostCommitEvidence
	publishAmbiguousOutcomeMarker = "v2-024:ambiguous-publish-outcome"
)

type publishAmbiguousOutcomeProof struct {
	kind    publishAmbiguousOutcomeKind
	binding string
}

type publishAmbiguousOutcomeError struct {
	cause error
	kind  publishAmbiguousOutcomeKind
}

func (e publishAmbiguousOutcomeError) Error() string {
	return e.cause.Error()
}

func (e publishAmbiguousOutcomeError) Unwrap() error {
	return e.cause
}

func newPublishCommitAcknowledgementError(cause error) error {
	return publishAmbiguousOutcomeError{cause: cause, kind: publishAmbiguousCommitAcknowledgement}
}

func newPublishPostCommitEvidenceError(cause error) error {
	return publishAmbiguousOutcomeError{cause: cause, kind: publishAmbiguousPostCommitEvidence}
}

func publishRecoveryEvidenceFromFailure(
	scope PublishApplyScope,
	publishLedgerID string,
	completion idempotency.StoredResponseCompletion,
	failure error,
) (PublishRecoveryEvidence, bool) {
	var outcome publishAmbiguousOutcomeError
	if !errors.As(failure, &outcome) ||
		(outcome.kind != publishAmbiguousCommitAcknowledgement && outcome.kind != publishAmbiguousPostCommitEvidence) {
		return PublishRecoveryEvidence{}, false
	}
	evidence := PublishRecoveryEvidence{
		Scope:           scope,
		PublishLedgerID: publishLedgerID,
		StoredResponse:  completion,
	}
	evidence.proof = publishAmbiguousOutcomeProof{
		kind:    outcome.kind,
		binding: publishRecoveryProofBinding(evidence),
	}
	return evidence, true
}

func publishRecoveryProofBinding(evidence PublishRecoveryEvidence) string {
	return publishSafeHash(
		publishAmbiguousOutcomeMarker + ":" +
			strings.TrimSpace(evidence.Scope.TenantID) + ":" +
			strings.TrimSpace(evidence.Scope.StoreID) + ":" +
			strings.TrimSpace(evidence.Scope.OutletID) + ":" +
			strings.TrimSpace(evidence.PublishLedgerID) + ":" +
			strings.TrimSpace(evidence.StoredResponse.RequestHash),
	)
}

type PublishRecoveryService struct {
	dataSource PublishApplyDataSource
	now        func() time.Time
}

func NewPublishRecoveryService(dataSource PublishApplyDataSource, now func() time.Time) PublishRecoveryService {
	if now == nil {
		now = time.Now
	}
	return PublishRecoveryService{dataSource: dataSource, now: now}
}

func PublishRecoveryIdentity(evidence PublishRecoveryEvidence) string {
	return publishSafeHash(
		"v2-024:publish-recovery:" +
			strings.TrimSpace(evidence.Scope.TenantID) + ":" +
			strings.TrimSpace(evidence.PublishLedgerID) + ":" +
			strings.TrimSpace(evidence.StoredResponse.RequestHash),
	)
}

func (s PublishRecoveryService) MarkAmbiguousCommit(
	ctx context.Context,
	evidence PublishRecoveryEvidence,
) (coredb.CatalogPublishLedger, error) {
	if err := validatePublishRecoveryEvidence(evidence); err != nil {
		return coredb.CatalogPublishLedger{}, err
	}
	if s.dataSource == nil {
		return coredb.CatalogPublishLedger{}, ErrPublishRecoveryEvidenceInvalid
	}
	scope, _ := validatePublishApplyScope(evidence.Scope)
	var result coredb.CatalogPublishLedger
	err := s.dataSource.WithTenant(ctx, publishTenantContext(scope), func(ctx context.Context, queries PublishApplyQueries) error {
		catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
		if err := queries.LockCatalogPublishScope(ctx, catalogScope); err != nil {
			return err
		}
		ledger, err := queries.GetCatalogPublishLedgerForRecovery(ctx, coredb.GetCatalogPublishLedgerForRecoveryParams{
			TenantID:        scope.TenantID,
			StoreID:         scope.StoreID,
			OutletID:        scope.OutletID,
			PublishLedgerID: evidence.PublishLedgerID,
		})
		if err != nil {
			return err
		}
		if ledger.Classification == PublishClassificationRepairRequired {
			if err := provePublishRecovery(ctx, queries, catalogScope, ledger, evidence.StoredResponse); err != nil {
				return err
			}
			result = ledger
			return nil
		}
		if ledger.Classification != PublishClassificationApplied {
			return ErrPublishRecoveryState
		}
		if err := provePublishRecovery(ctx, queries, catalogScope, ledger, evidence.StoredResponse); err != nil {
			return err
		}
		updated, err := queries.ReclassifyCatalogPublishLedgerRepairRequired(ctx, publishLedgerTransitionParams(ledger))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPublishRecoveryState
		}
		if err != nil {
			return err
		}
		if err := queries.AppendAudit(ctx, publishRecoveryAuditEntry(scope, updated, PublishRecoveryIdentity(evidence), s.now().UTC())); err != nil {
			return err
		}
		result = updated
		return nil
	})
	return result, err
}

func (s PublishRecoveryService) Recover(
	ctx context.Context,
	evidence PublishRecoveryEvidence,
) (coredb.CatalogPublishLedger, error) {
	if err := validatePublishRecoveryEvidence(evidence); err != nil {
		return coredb.CatalogPublishLedger{}, err
	}
	if s.dataSource == nil {
		return coredb.CatalogPublishLedger{}, ErrPublishRecoveryEvidenceInvalid
	}
	scope, _ := validatePublishApplyScope(evidence.Scope)
	var result coredb.CatalogPublishLedger
	err := s.dataSource.WithTenant(ctx, publishTenantContext(scope), func(ctx context.Context, queries PublishApplyQueries) error {
		catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
		if err := queries.LockCatalogPublishScope(ctx, catalogScope); err != nil {
			return err
		}
		ledger, err := queries.GetCatalogPublishLedgerForRecovery(ctx, coredb.GetCatalogPublishLedgerForRecoveryParams{
			TenantID:        scope.TenantID,
			StoreID:         scope.StoreID,
			OutletID:        scope.OutletID,
			PublishLedgerID: evidence.PublishLedgerID,
		})
		if err != nil {
			return err
		}
		if ledger.Classification != PublishClassificationRepairRequired &&
			ledger.Classification != PublishClassificationApplied {
			return ErrPublishRecoveryState
		}
		if err := provePublishRecovery(ctx, queries, catalogScope, ledger, evidence.StoredResponse); err != nil {
			return err
		}
		if ledger.Classification == PublishClassificationApplied {
			result = ledger
			return nil
		}
		updated, err := queries.RecoverCatalogPublishLedgerApplied(ctx, publishLedgerTransitionParams(ledger))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPublishRecoveryState
		}
		if err != nil {
			return err
		}
		result = updated
		return nil
	})
	return result, err
}

func validatePublishRecoveryEvidence(evidence PublishRecoveryEvidence) error {
	if _, code := validatePublishApplyScope(evidence.Scope); code != "" ||
		!api.IsUUID(strings.TrimSpace(evidence.PublishLedgerID)) ||
		(evidence.proof.kind != publishAmbiguousCommitAcknowledgement &&
			evidence.proof.kind != publishAmbiguousPostCommitEvidence) ||
		evidence.proof.binding != publishRecoveryProofBinding(evidence) {
		return ErrPublishRecoveryEvidenceInvalid
	}
	completion := evidence.StoredResponse
	if completion.TenantID != strings.TrimSpace(evidence.Scope.TenantID) ||
		completion.Scope != "catalog.publish.apply.v1" ||
		strings.TrimSpace(completion.Key) == "" ||
		!publishSafeHashPattern.MatchString(strings.TrimSpace(completion.RequestHash)) ||
		completion.ResponseStatus != 202 ||
		len(completion.ResponseBody) == 0 {
		return ErrPublishRecoveryEvidenceInvalid
	}
	return nil
}

func provePublishRecovery(
	ctx context.Context,
	queries PublishApplyQueries,
	scope CatalogScope,
	ledger coredb.CatalogPublishLedger,
	completion idempotency.StoredResponseCompletion,
) error {
	if ledger.IdempotencyKeyHash != audit.SafeIdempotencyReference(completion.Key) {
		return ErrPublishRecoveryProofMismatch
	}
	stateHash, err := queries.ReadCatalogPublishStateHash(ctx, scope)
	if err != nil {
		return err
	}
	if stateHash != ledger.AfterHash {
		return ErrPublishRecoveryProofMismatch
	}
	replay, err := queries.LoadStoredReplay(
		ctx,
		completion.TenantID,
		completion.Scope,
		completion.Key,
		completion.RequestHash,
	)
	if err != nil {
		return err
	}
	if replay.State != idempotency.StateCompleted ||
		replay.ResponseStatus != completion.ResponseStatus ||
		!bytes.Equal(replay.ResponseBody, completion.ResponseBody) {
		return ErrPublishRecoveryProofMismatch
	}
	return nil
}

func publishLedgerTransitionParams(ledger coredb.CatalogPublishLedger) coredb.CatalogPublishLedgerTransitionParams {
	return coredb.CatalogPublishLedgerTransitionParams{
		TenantID:                  ledger.TenantID,
		StoreID:                   ledger.StoreID,
		OutletID:                  ledger.OutletID,
		PublishLedgerID:           ledger.PublishLedgerID,
		SourceImportRunID:         ledger.SourceImportRunID,
		IdempotencyKeyHash:        ledger.IdempotencyKeyHash,
		BeforeHash:                ledger.BeforeHash,
		AfterHash:                 ledger.AfterHash,
		ApprovedRowCount:          ledger.ApprovedRowCount,
		ListingFanoutUpdatedCount: ledger.ListingFanoutUpdatedCount,
	}
}

func publishRecoveryAuditEntry(
	scope PublishApplyScope,
	ledger coredb.CatalogPublishLedger,
	recoveryIdentity string,
	createdAt time.Time,
) audit.Entry {
	return audit.Entry{
		TenantID:         scope.TenantID,
		RequestID:        scope.RequestID,
		ActorType:        "service",
		ActorID:          scope.ActorID,
		Capability:       publishApplyCapability,
		Action:           "catalog.publish.repair_required",
		TargetType:       publishApplyAuditTarget,
		TargetID:         ledger.PublishLedgerID,
		Decision:         "system",
		Reason:           "ambiguous_commit_acknowledgement_proven",
		IdempotencyScope: "catalog.publish.apply.v1",
		IdempotencyKey:   ledger.IdempotencyKeyHash,
		SafeNew: map[string]any{
			"classification":               PublishClassificationRepairRequired,
			"recovery_identity":            recoveryIdentity,
			"approved_row_count":           ledger.ApprovedRowCount,
			"listing_fanout_updated_count": ledger.ListingFanoutUpdatedCount,
			"before_hash":                  ledger.BeforeHash,
			"after_hash":                   ledger.AfterHash,
		},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         createdAt,
		OperationID:       publishApplyOperationID,
		HighRiskAbortable: false,
	}
}
