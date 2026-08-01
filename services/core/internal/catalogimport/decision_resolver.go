package catalogimport

import (
	"context"
	"errors"

	"github.com/zapna/core/internal/idempotency"
)

// ScopedDecisionCoordinate is the closed product handoff from a public
// decision ID to the exact import-run and staged-row coordinates it names.
// Persistence rows, request scope, and source values deliberately stay behind
// this boundary.
type ScopedDecisionCoordinate struct {
	DecisionID  string
	ImportRunID string
	StagedRowID string
}

type ScopedDecisionCoordinateResolver interface {
	ResolveScopedDecisionCoordinate(
		context.Context,
		Scope,
		string,
	) (ScopedDecisionCoordinate, error)
}

var (
	ErrDecisionCoordinateNotFound = errors.New("catalog_import.decision_not_found")
	ErrDecisionCoordinateCorrupt  = errors.New("catalog_import.decision_coordinate_corrupt")
)

type scopedDecisionCoordinateStore interface {
	ResolveScopedDecisionCoordinate(context.Context, Scope, string) (ScopedDecisionCoordinate, error)
}

func (service *workflowService) ResolveScopedDecisionCoordinate(
	ctx context.Context,
	scope Scope,
	decisionID string,
) (ScopedDecisionCoordinate, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate, CapabilityDecisionWrite)
	if err != nil {
		return ScopedDecisionCoordinate{}, err
	}
	decisionID, err = normalizeUUID("decision_id", decisionID)
	if err != nil {
		return ScopedDecisionCoordinate{}, err
	}
	store, ok := service.store.(scopedDecisionCoordinateStore)
	if !ok {
		return ScopedDecisionCoordinate{}, idempotency.ErrStoreUnavailable
	}
	return store.ResolveScopedDecisionCoordinate(ctx, normalizedScope, decisionID)
}
