package mapping

import (
	"context"
	"strconv"
	"time"

	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/pagination"
)

const (
	MappingSuggestionDefaultPageSize = 25
	MappingSuggestionMaxPageSize     = 100
	mappingSuggestionCursorMaxAge    = 24 * time.Hour
	mappingSuggestionListOperation   = "listMappingSuggestions"
)

type SuggestionPageCursor struct {
	SourceKind        string
	SourceColumnIndex int32
	StagedRowID       string
	SuggestionID      string
}

type SuggestionListQuery struct {
	Context      RequestContext
	MappingRunID string
	Cursor       string
	Limit        int
}

type SuggestionPagePersistenceQuery struct {
	Context      RequestContext
	MappingRunID string
	After        SuggestionPageCursor
	Limit        int
}

type MappingReadPersistence interface {
	Run(context.Context, RequestContext, string) (MappingRun, error)
	Suggestions(context.Context, SuggestionPagePersistenceQuery) ([]StoredSuggestion, error)
}

type MappingReadServiceConfig struct {
	Store        MappingReadPersistence
	CursorSecret []byte
	Now          func() time.Time
}

type MappingReadService struct {
	config MappingReadServiceConfig
}

type SuggestionListResult struct {
	RunVersion  int64
	Suggestions []StoredSuggestion
	NextCursor  string
}

func NewMappingReadService(config MappingReadServiceConfig) *MappingReadService {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	config.CursorSecret = append([]byte(nil), config.CursorSecret...)
	return &MappingReadService{config: config}
}

func (service *MappingReadService) Run(
	ctx context.Context,
	request RequestContext,
	mappingRunID string,
) (MappingRun, error) {
	if service == nil || service.config.Store == nil ||
		!request.valid() || !canonicalMappingUUID(mappingRunID) {
		return MappingRun{}, ErrMappingRequest
	}
	run, err := service.config.Store.Run(ctx, request, mappingRunID)
	if err != nil {
		return MappingRun{}, err
	}
	if run.Scope != request.Scope || run.MappingRunID != mappingRunID {
		return MappingRun{}, ErrMappingNotFound
	}
	return run, nil
}

func (service *MappingReadService) Suggestions(
	ctx context.Context,
	query SuggestionListQuery,
) (SuggestionListResult, error) {
	if service == nil || service.config.Store == nil ||
		!query.Context.valid() || !canonicalMappingUUID(query.MappingRunID) ||
		len(service.config.CursorSecret) < 32 ||
		query.Limit < 0 || query.Limit > MappingSuggestionMaxPageSize {
		return SuggestionListResult{}, ErrMappingRequest
	}
	run, err := service.Run(ctx, query.Context, query.MappingRunID)
	if err != nil {
		return SuggestionListResult{}, err
	}
	now := service.config.Now().UTC()
	if now.IsZero() {
		return SuggestionListResult{}, ErrMappingConfiguration
	}
	limit := pagination.NormalizeLimit(
		query.Limit,
		MappingSuggestionDefaultPageSize,
		MappingSuggestionMaxPageSize,
	)
	filterHash := mappingSuggestionFilterHash(run)
	after := SuggestionPageCursor{}
	if query.Cursor != "" {
		payload, err := pagination.DecodeCursor(
			query.Cursor,
			service.config.CursorSecret,
			mappingSuggestionListOperation,
			authz.HashTenantHint(query.Context.Scope.TenantID),
			filterHash,
			mappingSuggestionCursorMaxAge,
			now,
		)
		if err != nil {
			return SuggestionListResult{}, err
		}
		after, err = mappingSuggestionCursorFromTuple(payload.LastRowTuple)
		if err != nil {
			return SuggestionListResult{}, pagination.ErrCursorInvalid
		}
	}
	suggestions, err := service.config.Store.Suggestions(ctx, SuggestionPagePersistenceQuery{
		Context: query.Context, MappingRunID: query.MappingRunID,
		After: after, Limit: limit + 1,
	})
	if err != nil {
		return SuggestionListResult{}, err
	}
	result := SuggestionListResult{RunVersion: run.StateVersion}
	if len(suggestions) <= limit {
		result.Suggestions = suggestions
		return result, nil
	}
	result.Suggestions = suggestions[:limit]
	cursor, err := cursorForStoredSuggestion(result.Suggestions[len(result.Suggestions)-1])
	if err != nil {
		return SuggestionListResult{}, err
	}
	result.NextCursor, err = pagination.EncodeCursor(pagination.CursorPayload{
		OperationID:  mappingSuggestionListOperation,
		TenantHash:   authz.HashTenantHint(query.Context.Scope.TenantID),
		FilterHash:   filterHash,
		SortTuple:    []string{"source_kind", "source_column_index", "staged_row_id", "suggestion_id"},
		LastRowTuple: mappingSuggestionCursorTuple(cursor),
		IssuedAtUnix: now.Unix(),
	}, service.config.CursorSecret)
	if err != nil {
		return SuggestionListResult{}, ErrMappingConfiguration
	}
	return result, nil
}

func mappingSuggestionFilterHash(run MappingRun) string {
	return pagination.FilterHash(map[string]string{
		"store_id": run.Scope.StoreID, "outlet_id": run.Scope.OutletID,
		"mapping_run_id": run.MappingRunID,
		"run_version":    strconv.FormatInt(run.StateVersion, 10),
	})
}

func cursorForStoredSuggestion(suggestion StoredSuggestion) (SuggestionPageCursor, error) {
	kind, column, rowID, err := mappingSourceRef(suggestion.Suggestion.SourceRef)
	if err != nil || !canonicalMappingUUID(suggestion.SuggestionID) {
		return SuggestionPageCursor{}, ErrMappingConfiguration
	}
	return SuggestionPageCursor{
		SourceKind: kind, SourceColumnIndex: column,
		StagedRowID: rowID, SuggestionID: suggestion.SuggestionID,
	}, nil
}

func mappingSuggestionCursorTuple(cursor SuggestionPageCursor) []string {
	return []string{
		cursor.SourceKind,
		strconv.FormatInt(int64(cursor.SourceColumnIndex), 10),
		cursor.StagedRowID,
		cursor.SuggestionID,
	}
}

func mappingSuggestionCursorFromTuple(values []string) (SuggestionPageCursor, error) {
	if len(values) != 4 {
		return SuggestionPageCursor{}, pagination.ErrCursorInvalid
	}
	column, err := strconv.ParseInt(values[1], 10, 32)
	if err != nil || column < 0 {
		return SuggestionPageCursor{}, pagination.ErrCursorInvalid
	}
	cursor := SuggestionPageCursor{
		SourceKind: values[0], SourceColumnIndex: int32(column),
		StagedRowID: values[2], SuggestionID: values[3],
	}
	if !canonicalMappingUUID(cursor.SuggestionID) {
		return SuggestionPageCursor{}, pagination.ErrCursorInvalid
	}
	switch cursor.SourceKind {
	case "column":
		if cursor.SourceColumnIndex < 1 || cursor.StagedRowID != "" {
			return SuggestionPageCursor{}, pagination.ErrCursorInvalid
		}
	case "staged_row":
		if cursor.SourceColumnIndex != 0 || !canonicalMappingUUID(cursor.StagedRowID) {
			return SuggestionPageCursor{}, pagination.ErrCursorInvalid
		}
	default:
		return SuggestionPageCursor{}, pagination.ErrCursorInvalid
	}
	return cursor, nil
}
