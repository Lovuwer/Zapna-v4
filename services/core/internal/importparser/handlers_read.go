package importparser

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/pagination"
	"github.com/zapna/core/internal/uploads"
)

const (
	parseRunSummaryOperationID = "getImportParseRun"
	parseRunRowsOperationID    = "listImportParseRunRows"
	parseRunReadCursorMaxAge   = 24 * time.Hour
	parseRunReadDefaultLimit   = 25
	parseRunReadMaxLimit       = 99
	parseRunReadCursorMaxLen   = 4096
)

var (
	ErrParseRunReadConfiguration = errors.New("parse-run read configuration is invalid")
	ErrParseRunReadRequest       = errors.New("parse-run read request is invalid")
	ErrParseRunReadCapability    = errors.New("auth.capability_denied")
	ErrParseRunReadNotFound      = errors.New("parse-run not found")
	ErrParseRunReadDependency    = errors.New("parse-run read dependency unavailable")
	ErrParseRunReadAudit         = errors.New("parse-run read audit unavailable")
	ErrParseRunHandoffIntegrity  = errors.New("parse-run handoff integrity failed")
)

type ParseRunReadRequest struct {
	Scope        uploads.Scope
	ActorType    string
	ActorID      string
	RequestID    string
	TraceID      string
	Capabilities []string
}

type ParseRunSummary struct {
	ParseRunID     string       `json:"parse_run_id"`
	UploadID       string       `json:"upload_id"`
	UploadSHA256   string       `json:"upload_sha256"`
	ParserVersion  string       `json:"parser_version"`
	Version        uint64       `json:"version"`
	ImportKind     ImportKind   `json:"import_kind"`
	State          RunState     `json:"state"`
	SourceFormat   SourceFormat `json:"source_format"`
	RowCountTotal  int32        `json:"row_count_total"`
	RowCountStaged int32        `json:"row_count_staged"`
	RowCountError  int32        `json:"row_count_error"`
	StartedAt      *time.Time   `json:"started_at,omitempty"`
	CompletedAt    *time.Time   `json:"completed_at,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type SafeParserError struct {
	Code      string `json:"code"`
	FieldPath string `json:"field_path"`
}

type ParseRunReadRow struct {
	StagedRowID      string             `json:"staged_row_id"`
	SourceSheetName  string             `json:"source_sheet_name"`
	SourceRowNumber  int32              `json:"source_row_number"`
	SourceColumns    []string           `json:"source_columns"`
	RawValues        map[string]string  `json:"raw_values,omitempty"`
	NormalizedValues map[string]*string `json:"normalized_values"`
	ParserErrors     []SafeParserError  `json:"parser_errors"`
	RowHash          string             `json:"row_hash"`
	RowState         RowState           `json:"row_state"`
	CreatedAt        time.Time          `json:"created_at"`
}

type ParseRunRowsCursor struct {
	SourceSheetName string
	SourceRowNumber int32
	StagedRowID     string
}

type ParseRunReadStore interface {
	Summary(context.Context, ParseRunReadRequest, string) (ParseRunSummary, error)
	GuardSnapshot(context.Context, ParseRunReadRequest) (GuardSnapshot, error)
	Rows(context.Context, ParseRunReadRequest, string, ParseRunRowsCursor, int, bool) ([]ParseRunReadRow, error)
	SampleInput(context.Context, ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (ParseRunSample, error)
	HandoffInput(context.Context, ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (ParseRunHandoff, error)
}

type ParseRunReadServiceConfig struct {
	Store        ParseRunReadStore
	AuditWriter  audit.Writer
	CursorSecret []byte
	Now          func() time.Time
}

type ParseRunReadService struct{ config ParseRunReadServiceConfig }

type ParseRunRowsOptions struct {
	Cursor     string
	Limit      int
	IncludeRaw bool
}

type ParseRunRowsResult struct {
	ImportKind ImportKind
	Rows       []ParseRunReadRow
	Page       api.PageMetadata
}

func NewParseRunReadService(config ParseRunReadServiceConfig) *ParseRunReadService {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &ParseRunReadService{config: config}
}

func (service *ParseRunReadService) Summary(ctx context.Context, request ParseRunReadRequest, parseRunID string) (ParseRunSummary, error) {
	if err := service.validate(request, parseRunID); err != nil {
		return ParseRunSummary{}, err
	}
	summary, err := service.config.Store.Summary(ctx, request, parseRunID)
	if err != nil {
		recordParserSecurityError(err)
		return ParseRunSummary{}, err
	}
	if !validImportKind(summary.ImportKind) || summary.Version < 1 {
		return ParseRunSummary{}, ErrParseRunReadDependency
	}
	if err := service.writeAudit(ctx, request, parseRunID, parseRunSummaryOperationID, authz.CapabilityImportParserParseRead, "import.parse_run.summary.read", map[string]any{"state": string(summary.State), "import_kind": string(summary.ImportKind)}); err != nil {
		recordParserSecurityError(err)
		return ParseRunSummary{}, err
	}
	return summary, nil
}

func (service *ParseRunReadService) Rows(ctx context.Context, request ParseRunReadRequest, parseRunID string, options ParseRunRowsOptions) (ParseRunRowsResult, error) {
	if err := service.validate(request, parseRunID); err != nil {
		return ParseRunRowsResult{}, err
	}
	if options.IncludeRaw && (request.ActorType != "tenant_member" || !slices.Contains(request.Capabilities, authz.CapabilityImportParserRawValuesRead)) {
		return ParseRunRowsResult{}, ErrParseRunReadCapability
	}
	summary, err := service.config.Store.Summary(ctx, request, parseRunID)
	if err != nil {
		recordParserSecurityError(err)
		return ParseRunRowsResult{}, err
	}
	if summary.State != RunStateStaged {
		return ParseRunRowsResult{}, ErrParseRunReadNotFound
	}
	if !validImportKind(summary.ImportKind) || summary.Version < 1 {
		return ParseRunRowsResult{}, ErrParseRunReadDependency
	}
	if options.IncludeRaw {
		guards, err := service.config.Store.GuardSnapshot(ctx, request)
		if err != nil {
			recordParserSecurityError(err)
			return ParseRunRowsResult{}, ErrParseRunReadDependency
		}
		if !guards.AllowsSafeRawValues() {
			return ParseRunRowsResult{}, ProblemFeatureDisabled
		}
	}
	filterHash := pagination.FilterHash(map[string]string{"parse_run_id": parseRunID, "include_raw": strconv.FormatBool(options.IncludeRaw)})
	after, err := service.decodeCursor(request, options.Cursor, filterHash)
	if err != nil {
		return ParseRunRowsResult{}, err
	}
	limit := pagination.NormalizeLimit(options.Limit, parseRunReadDefaultLimit, parseRunReadMaxLimit)
	rows, err := service.config.Store.Rows(ctx, request, parseRunID, after, parseRunReadMaxLimit+1, options.IncludeRaw)
	if err != nil {
		recordParserSecurityError(err)
		return ParseRunRowsResult{}, err
	}
	if !options.IncludeRaw {
		rawValueInvariant := false
		for index := range rows {
			rawValueInvariant = rawValueInvariant || rows[index].RawValues != nil
			rows[index].RawValues = nil
		}
		if rawValueInvariant {
			recordParserSecurityOutcome("raw_value_invariant", "blocked")
		}
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	nextCursor := ""
	if hasMore {
		nextCursor, err = service.encodeCursor(request, filterHash, rows[len(rows)-1])
		if err != nil {
			return ParseRunRowsResult{}, ErrParseRunReadDependency
		}
	}
	capability := authz.CapabilityImportParserParseRead
	action := "import.parse_run.rows.read"
	if options.IncludeRaw {
		capability = authz.CapabilityImportParserRawValuesRead
		action = "import.parse_run.raw_values.read"
	}
	if err := service.writeAudit(ctx, request, parseRunID, parseRunRowsOperationID, capability, action, map[string]any{"include_raw": options.IncludeRaw, "returned_count": len(rows), "import_kind": string(summary.ImportKind)}); err != nil {
		recordParserSecurityError(err)
		return ParseRunRowsResult{}, err
	}
	return ParseRunRowsResult{ImportKind: summary.ImportKind, Rows: rows, Page: api.PageMetadata{Limit: limit, NextCursor: nextCursor, HasMore: hasMore, Sort: "source_sheet_name,source_row_number,staged_row_id"}}, nil
}

func (service *ParseRunReadService) validate(request ParseRunReadRequest, parseRunID string) error {
	if err := service.validateBase(request, parseRunID); err != nil {
		return err
	}
	if !slices.Contains(request.Capabilities, authz.CapabilityImportParserParseRead) {
		return ErrParseRunReadCapability
	}
	return nil
}

func (service *ParseRunReadService) validateBase(request ParseRunReadRequest, parseRunID string) error {
	if service == nil || service.config.Store == nil || service.config.AuditWriter == nil || service.config.Now == nil || len(service.config.CursorSecret) < 32 {
		return ErrParseRunReadConfiguration
	}
	if !request.Scope.Complete() {
		return ErrParseRunReadCapability
	}
	for _, value := range []string{request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID, request.ActorID, request.RequestID, parseRunID} {
		if value != strings.TrimSpace(value) {
			return ErrParseRunReadRequest
		}
		if _, err := uuid.Parse(value); err != nil {
			return ErrParseRunReadRequest
		}
	}
	if request.ActorType == "" {
		return ErrParseRunReadRequest
	}
	return nil
}

func (service *ParseRunReadService) decodeCursor(request ParseRunReadRequest, token, filterHash string) (ParseRunRowsCursor, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return ParseRunRowsCursor{}, nil
	}
	if len(token) > parseRunReadCursorMaxLen {
		return ParseRunRowsCursor{}, pagination.ErrCursorInvalid
	}
	now := service.config.Now().UTC()
	payload, err := pagination.DecodeCursor(token, service.config.CursorSecret, parseRunRowsOperationID, parseRunReadScopeHash(request.Scope), filterHash, parseRunReadCursorMaxAge, now)
	if err != nil || len(payload.SortTuple) != 3 || !slices.Equal(payload.SortTuple, []string{"source_sheet_name", "source_row_number", "staged_row_id"}) || len(payload.LastRowTuple) != 3 || payload.IssuedAtUnix > now.Unix() {
		return ParseRunRowsCursor{}, pagination.ErrCursorInvalid
	}
	rowNumber, err := strconv.ParseInt(payload.LastRowTuple[1], 10, 32)
	if err != nil || rowNumber < 1 {
		return ParseRunRowsCursor{}, pagination.ErrCursorInvalid
	}
	if _, err := uuid.Parse(payload.LastRowTuple[2]); err != nil || payload.LastRowTuple[0] == "" {
		return ParseRunRowsCursor{}, pagination.ErrCursorInvalid
	}
	return ParseRunRowsCursor{SourceSheetName: payload.LastRowTuple[0], SourceRowNumber: int32(rowNumber), StagedRowID: payload.LastRowTuple[2]}, nil
}

func (service *ParseRunReadService) encodeCursor(request ParseRunReadRequest, filterHash string, row ParseRunReadRow) (string, error) {
	return pagination.EncodeCursor(pagination.CursorPayload{
		OperationID: parseRunRowsOperationID, TenantHash: parseRunReadScopeHash(request.Scope), FilterHash: filterHash,
		SortTuple:    []string{"source_sheet_name", "source_row_number", "staged_row_id"},
		LastRowTuple: []string{row.SourceSheetName, strconv.Itoa(int(row.SourceRowNumber)), row.StagedRowID},
		IssuedAtUnix: service.config.Now().UTC().Unix(),
	}, service.config.CursorSecret)
}

func parseRunReadScopeHash(scope uploads.Scope) string {
	sum := sha256.Sum256([]byte("import-parse-read:" + scope.TenantID + "\x00" + scope.StoreID + "\x00" + scope.OutletID))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (service *ParseRunReadService) writeAudit(ctx context.Context, request ParseRunReadRequest, parseRunID, operationID, capability, action string, safeDiff map[string]any) error {
	err := audit.RequiredWrite(ctx, service.config.AuditWriter, service.auditEntry(request, parseRunID, operationID, capability, action, safeDiff))
	if err != nil {
		return errors.Join(ErrParseRunReadAudit, err)
	}
	return nil
}

func (service *ParseRunReadService) auditEntry(request ParseRunReadRequest, parseRunID, operationID, capability, action string, safeDiff map[string]any) audit.Entry {
	return audit.Entry{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID, TraceID: request.TraceID,
		ActorType: request.ActorType, ActorID: request.ActorID, Capability: capability,
		Action: action, TargetType: parseRunTargetType, TargetID: parseRunID,
		Decision: "allow", Reason: "authorized_read", SafeDiff: safeDiff,
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: service.config.Now().UTC(),
		OperationID: operationID, HighRiskAbortable: true,
	}
}

type ParseRunReadRequestResolver func(*http.Request) (ParseRunReadRequest, error)

type ParseRunReadHTTPHandlerConfig struct {
	Service        *ParseRunReadService
	ResolveRequest ParseRunReadRequestResolver
}

type ParseRunReadHTTPHandlers struct{ config ParseRunReadHTTPHandlerConfig }

func NewParseRunReadHTTPHandlers(config ParseRunReadHTTPHandlerConfig) *ParseRunReadHTTPHandlers {
	return &ParseRunReadHTTPHandlers{config: config}
}

type ParseRunSummaryEnvelope struct {
	Data ParseRunSummary  `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type ParseRunRowsData struct {
	ImportKind ImportKind        `json:"import_kind"`
	Rows       []ParseRunReadRow `json:"rows"`
	Page       api.PageMetadata  `json:"page"`
}

type ParseRunRowsEnvelope struct {
	Data ParseRunRowsData `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

func (handlers *ParseRunReadHTTPHandlers) Summary(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.request(w, r)
	if !ok {
		return
	}
	result, err := handlers.config.Service.Summary(r.Context(), request, strings.TrimSpace(chi.URLParam(r, "parse_run_id")))
	if err != nil {
		writeParseRunReadError(w, request.RequestID, err)
		return
	}
	writeParseRunReadJSON(w, ParseRunSummaryEnvelope{Data: result, Meta: parseRunReadMeta(request.RequestID, handlers.config.Service.config.Now())})
}

func (handlers *ParseRunReadHTTPHandlers) Rows(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.request(w, r)
	if !ok {
		return
	}
	limit, err := parseRunReadLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeParseRunReadError(w, request.RequestID, err)
		return
	}
	includeRaw, err := parseRunReadBool(r.URL.Query().Get("include_raw"))
	if err != nil {
		writeParseRunReadError(w, request.RequestID, err)
		return
	}
	result, err := handlers.config.Service.Rows(r.Context(), request, strings.TrimSpace(chi.URLParam(r, "parse_run_id")), ParseRunRowsOptions{
		Cursor: strings.TrimSpace(r.URL.Query().Get("cursor")), Limit: limit, IncludeRaw: includeRaw,
	})
	if err != nil {
		writeParseRunReadError(w, request.RequestID, err)
		return
	}
	writeParseRunReadJSON(w, ParseRunRowsEnvelope{Data: ParseRunRowsData{ImportKind: result.ImportKind, Rows: result.Rows, Page: result.Page}, Meta: parseRunReadMeta(request.RequestID, handlers.config.Service.config.Now())})
}

func (handlers *ParseRunReadHTTPHandlers) request(w http.ResponseWriter, r *http.Request) (ParseRunReadRequest, bool) {
	requestID := strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
	if handlers == nil || handlers.config.Service == nil || handlers.config.ResolveRequest == nil {
		writeParseRunProblem(w, requestID, "system.dependency_unready")
		return ParseRunReadRequest{}, false
	}
	request, err := handlers.config.ResolveRequest(r)
	if err != nil {
		writeParseRunProblem(w, requestID, "object.not_found")
		return ParseRunReadRequest{}, false
	}
	return request, true
}

func parseRunReadLimit(value string) (int, error) {
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 || limit > parseRunReadMaxLimit {
		return 0, pagination.ErrCursorInvalid
	}
	return limit, nil
}

func parseRunReadBool(value string) (bool, error) {
	switch strings.TrimSpace(value) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, pagination.ErrCursorInvalid
	}
}

func parseRunReadMeta(requestID string, servedAt time.Time) api.ResponseMeta {
	return api.ResponseMeta{RequestID: requestID, ServedAt: servedAt.UTC().Format(time.RFC3339Nano), APIVersion: "v1", SchemaVersion: "1.0.0"}
}

func writeParseRunReadJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(value)
}

func writeParseRunReadError(w http.ResponseWriter, requestID string, err error) {
	code := "system.dependency_unready"
	switch {
	case errors.Is(err, ErrParseRunReadNotFound):
		code = "object.not_found"
	case errors.Is(err, pagination.ErrCursorInvalid), errors.Is(err, ErrParseRunReadRequest):
		code = "request.validation_failed"
	case errors.Is(err, ErrParseRunReadAudit):
		code = "audit.write_unavailable"
	case errors.Is(err, ProblemFeatureDisabled):
		code = string(ProblemFeatureDisabled)
	case errors.Is(err, ErrParseRunReadCapability):
		code = "auth.capability_denied"
	case errors.Is(err, ErrParseRunHandoffIntegrity):
		code = "import_parser.handoff_integrity_failed"
	}
	writeParseRunProblem(w, requestID, code)
}
