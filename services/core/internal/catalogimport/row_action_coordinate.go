package catalogimport

import (
	"context"

	"github.com/zapna/core/internal/idempotency"
)

// RowActionCoordinate is the product-owned handoff from a safe preview row to
// the canonical public decision coordinate. DecisionID is intentionally not a
// field on PreviewRow's JSON representation; callers must obtain it through
// this exact run/staged-row lookup.
type RowActionCoordinate struct {
	DecisionID      string `json:"decision_id"`
	ImportRunID     string `json:"import_run_id"`
	StagedRowID     string `json:"staged_row_id"`
	RunVersion      uint64 `json:"run_version"`
	DecisionVersion uint64 `json:"decision_version"`
}

type RowActionCoordinateQuery struct {
	ImportRunID string
	StagedRowID string
}

// RowActionCoordinateReader is deliberately narrower than WorkflowStore. It
// is a read-only product seam and carries no persistence or transaction type.
type RowActionCoordinateReader interface {
	ReadRowActionCoordinate(context.Context, Scope, RowActionCoordinateQuery) (RowActionCoordinate, error)
}

// ErrRowActionCoordinateNotFound is kept as a product-specific alias while
// preserving the existing concealed run-not-found transport mapping.
var ErrRowActionCoordinateNotFound = ErrImportRunNotFound

// ReadRowActionCoordinate checks the mutation capability and validate guard
// before looking up the exact safe row pair. Absence, including wrong scope,
// is concealed; malformed durable facts fail closed as state corruption.
func (service *workflowService) ReadRowActionCoordinate(
	ctx context.Context,
	scope Scope,
	query RowActionCoordinateQuery,
) (RowActionCoordinate, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate, CapabilityDecisionWrite)
	if err != nil {
		return RowActionCoordinate{}, err
	}
	if query.ImportRunID, err = normalizeUUID("import_run_id", query.ImportRunID); err != nil {
		return RowActionCoordinate{}, err
	}
	if query.StagedRowID, err = normalizeUUID("staged_row_id", query.StagedRowID); err != nil {
		return RowActionCoordinate{}, err
	}
	reader, ok := service.store.(RowActionCoordinateReader)
	if !ok {
		return RowActionCoordinate{}, idempotency.ErrStoreUnavailable
	}
	return reader.ReadRowActionCoordinate(ctx, normalizedScope, query)
}
