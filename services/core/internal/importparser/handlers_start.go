package importparser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

const (
	ParseRunCreateIdempotencyScope = "import_parser.parse_run.create"
	ParseRunCreatedAuditEvent      = "import.parse_run.created"
	parseRunCreateOperationID      = "createImportParseRun"
	parseRunTargetType             = "stock_import_parse_run"
)

var (
	ErrParseRunConfiguration     = errors.New("parse-run start configuration is invalid")
	ErrParseRunRequestValidation = errors.New("parse-run start request is invalid")
	ErrParseRunDependency        = errors.New("parse-run start dependency is unavailable")
	ErrParseRunEnqueueFailed     = errors.New("parse-run enqueue failed")
	ErrParseRunAuditUnavailable  = errors.New("parse-run audit write unavailable")
)

type ParseRunCreateInput struct {
	UploadID        string `json:"upload_id"`
	StoreID         string `json:"store_id"`
	OutletID        string `json:"outlet_id"`
	SourceSheetName string `json:"source_sheet_name,omitempty"`
	HeaderRowNumber uint64 `json:"header_row_number,omitempty"`
}

type ParseTableSelection struct {
	SourceSheetName string `json:"source_sheet_name"`
	HeaderRowNumber uint64 `json:"header_row_number"`
}

type ParseRunStartCommand struct {
	Request uploads.UploadRequestContext
	Input   ParseRunCreateInput
}

type ParseRunCreateResult struct {
	ParseRunID    string       `json:"parse_run_id"`
	UploadID      string       `json:"upload_id"`
	ImportKind    ImportKind   `json:"import_kind"`
	State         RunState     `json:"state"`
	SourceFormat  SourceFormat `json:"source_format"`
	ParserVersion string       `json:"parser_version"`
	Version       uint64       `json:"version"`
	responseBody  []byte
}

// ParseRunCreated is the persistence-owned identity returned by parse-run
// creation. Version is read from the database rather than inferred from the
// parser build or lifecycle state.
type ParseRunCreated struct {
	ImportKind ImportKind
	Version    int64
}

type ParseRunRecord struct {
	Scope            uploads.Scope
	ParseRunID       string
	UploadID         string
	UploadSHA256     string
	ImportKind       ImportKind
	ParserVersion    string
	State            RunState
	SourceFormat     SourceFormat
	StartedByActorID string
}

// ParseRunJob contains lookup keys only. The worker reloads every scope,
// upload, checksum, and storage authority from the parse-run record.
type ParseRunJob struct {
	ParseRunID     string
	RequestRef     string
	IdempotencyRef string
	TableSelection *ParseTableSelection
}

type ParseRunStartStore interface {
	WithParseRunTenant(context.Context, uploads.UploadRequestContext, func(context.Context, ParseRunStartTransaction) error) error
}

type ParseRunStartTransaction interface {
	GuardSnapshot(context.Context, uploads.Scope) (GuardSnapshot, error)
	CreateParseRun(context.Context, ParseRunRecord) (ParseRunCreated, error)
	EnqueueParseRun(context.Context, ParseRunJob) error
	WriteAudit(context.Context, audit.Entry) error
	CompleteStoredResponse(context.Context, idempotency.StoredResponseCompletion) error
}

type ParseRunStarterConfig struct {
	Readiness     UploadReadinessReader
	Store         ParseRunStartStore
	ParserVersion string
	NewParseRunID func() string
	Now           func() time.Time
}

type ParseRunStarter struct {
	readiness     UploadReadinessReader
	store         ParseRunStartStore
	parserVersion string
	newParseRunID func() string
	now           func() time.Time
}

type ParseRunRequestResolver func(*http.Request) (uploads.UploadRequestContext, error)

type ParseRunHTTPHandlerConfig struct {
	Starter        *ParseRunStarter
	ResolveRequest ParseRunRequestResolver
}

type ParseRunHTTPHandlers struct {
	config ParseRunHTTPHandlerConfig
}

func NewParseRunHTTPHandlers(config ParseRunHTTPHandlerConfig) *ParseRunHTTPHandlers {
	return &ParseRunHTTPHandlers{config: config}
}

func (handlers *ParseRunHTTPHandlers) Create(w http.ResponseWriter, r *http.Request) {
	requestID := strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
	if handlers == nil || handlers.config.ResolveRequest == nil {
		writeParseRunProblem(w, requestID, "system.dependency_unready")
		return
	}
	request, err := handlers.config.ResolveRequest(r)
	if err != nil {
		writeParseRunProblem(w, requestID, "object.not_found")
		return
	}
	if handlers.config.Starter == nil {
		writeParseRunProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	if strings.TrimSpace(r.Header.Get(idempotency.Header)) == "" {
		writeParseRunProblem(w, request.RequestID, "idempotency.key_missing")
		return
	}
	input, ok := decodeParseRunCreateInput(w, request.RequestID, r)
	if !ok {
		return
	}
	result, err := handlers.config.Starter.Start(r.Context(), ParseRunStartCommand{Request: request, Input: input})
	if err != nil {
		writeParseRunStartError(w, request.RequestID, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if completion, committed := idempotency.CommittedStoredResponseFromContext(r.Context()); committed {
		w.WriteHeader(completion.ResponseStatus)
		_, _ = w.Write(completion.ResponseBody)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write(result.responseBody)
}

func decodeParseRunCreateInput(w http.ResponseWriter, requestID string, r *http.Request) (ParseRunCreateInput, bool) {
	const bodyLimit = int64(4 * 1024)
	reader := http.MaxBytesReader(w, r.Body, bodyLimit)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	var input ParseRunCreateInput
	if err := decoder.Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeParseRunProblem(w, requestID, "request.body_too_large")
		} else {
			writeParseRunProblem(w, requestID, "request.validation_failed")
		}
		return ParseRunCreateInput{}, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeParseRunProblem(w, requestID, "request.validation_failed")
		return ParseRunCreateInput{}, false
	}
	return input, true
}

func writeParseRunStartError(w http.ResponseWriter, requestID string, err error) {
	if code, ok := ProblemCodeOf(err); ok {
		writeParseRunProblem(w, requestID, string(code))
		return
	}
	switch {
	case errors.Is(err, ErrParseRunAuditUnavailable):
		writeParseRunProblem(w, requestID, "audit.write_unavailable")
	case errors.Is(err, ErrParseRunDependency), errors.Is(err, ErrParseRunEnqueueFailed):
		writeParseRunProblem(w, requestID, "system.dependency_unready")
	case errors.Is(err, ErrParseRunConfiguration):
		writeParseRunProblem(w, requestID, "system.internal")
	case errors.Is(err, ErrParseRunRequestValidation):
		writeParseRunProblem(w, requestID, "request.validation_failed")
	default:
		writeParseRunProblem(w, requestID, "system.internal")
	}
}

func writeParseRunProblem(w http.ResponseWriter, requestID string, code string) {
	var problem api.Problem
	if code == "request.validation_failed" {
		problem = api.NewValidationProblem(requestID, api.ValidationDiagnostic{})
	} else {
		problem = api.NewProblem(code, requestID, nil, nil)
	}
	w.Header().Set("Content-Type", api.ProblemContentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func NewParseRunStarter(config ParseRunStarterConfig) *ParseRunStarter {
	if config.NewParseRunID == nil {
		config.NewParseRunID = func() string { return uuid.NewString() }
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &ParseRunStarter{
		readiness: config.Readiness, store: config.Store, parserVersion: strings.TrimSpace(config.ParserVersion),
		newParseRunID: config.NewParseRunID, now: config.Now,
	}
}

func (starter *ParseRunStarter) Start(ctx context.Context, command ParseRunStartCommand) (ParseRunCreateResult, error) {
	startedAt := time.Now()
	if err := starter.validate(command); err != nil {
		return ParseRunCreateResult{}, err
	}
	if command.Input.StoreID != command.Request.Scope.StoreID || command.Input.OutletID != command.Request.Scope.OutletID {
		return ParseRunCreateResult{}, ProblemWrongStoreOrOutlet
	}
	readiness, err := starter.readiness.ReadyForParse(ctx, command.Request, command.Input.UploadID)
	if err != nil {
		mapped := mapUploadReadinessError(err)
		if _, ok := ProblemCodeOf(mapped); ok {
			return ParseRunCreateResult{}, mapped
		}
		return ParseRunCreateResult{}, fmt.Errorf("%w: readiness", ErrParseRunDependency)
	}
	importKind, sourceFormat, err := validatedImportSource(readiness, command.Request, command.Input.UploadID)
	if err != nil {
		return ParseRunCreateResult{}, err
	}
	parseRunID := strings.TrimSpace(starter.newParseRunID())
	if _, err := uuid.Parse(parseRunID); err != nil {
		return ParseRunCreateResult{}, ErrParseRunConfiguration
	}
	result := ParseRunCreateResult{
		ParseRunID: parseRunID, UploadID: readiness.UploadID, State: RunStateCreated,
		ImportKind: importKind, SourceFormat: sourceFormat, ParserVersion: starter.parserVersion,
	}
	var transactionErr error
	err = starter.store.WithParseRunTenant(ctx, command.Request, func(ctx context.Context, tx ParseRunStartTransaction) error {
		guards, err := tx.GuardSnapshot(ctx, command.Request.Scope)
		if err != nil {
			transactionErr = err
			return fmt.Errorf("%w: guard snapshot", ErrParseRunDependency)
		}
		if !guards.AllowsParseStart() {
			return ProblemFeatureDisabled
		}
		record := ParseRunRecord{
			Scope: command.Request.Scope, ParseRunID: result.ParseRunID, UploadID: readiness.UploadID,
			UploadSHA256: readiness.ContentSHA256, ImportKind: importKind, ParserVersion: starter.parserVersion,
			State: RunStateCreated, SourceFormat: sourceFormat, StartedByActorID: command.Request.ActorID,
		}
		created, err := tx.CreateParseRun(ctx, record)
		if err != nil {
			transactionErr = err
			return fmt.Errorf("%w: create", ErrParseRunDependency)
		}
		if !validImportKind(created.ImportKind) || created.ImportKind != importKind || created.Version < 1 {
			return fmt.Errorf("%w: persisted parse-run identity mismatch", ErrParseRunDependency)
		}
		result.ImportKind = created.ImportKind
		result.Version = uint64(created.Version)
		result.responseBody, err = encodeParseRunResponse(result, command.Request.RequestID, starter.now().UTC())
		if err != nil {
			transactionErr = err
			return ErrParseRunConfiguration
		}
		completion, ok := idempotency.StoredResponseCompletionFromContext(ctx, http.StatusCreated, result.responseBody)
		if !ok {
			return ErrParseRunConfiguration
		}
		job := ParseRunJob{
			ParseRunID:     result.ParseRunID,
			RequestRef:     audit.HashValue("request_id", command.Request.RequestID),
			IdempotencyRef: audit.SafeIdempotencyReference(completion.Key),
			TableSelection: parseTableSelection(command.Input, sourceFormat),
		}
		if err := tx.EnqueueParseRun(ctx, job); err != nil {
			transactionErr = err
			return fmt.Errorf("%w: enqueue", ErrParseRunEnqueueFailed)
		}
		if err := tx.WriteAudit(ctx, parseRunCreatedAudit(command.Request, record, completion.Key, starter.now().UTC())); err != nil {
			transactionErr = err
			return fmt.Errorf("%w: write audit", ErrParseRunAuditUnavailable)
		}
		if err := tx.CompleteStoredResponse(ctx, completion); err != nil {
			transactionErr = err
			return fmt.Errorf("%w: complete idempotency", ErrParseRunDependency)
		}
		return idempotency.PrepareStoredResponseCompletion(ctx, completion)
	})
	if err != nil {
		recordParserSecurityError(errors.Join(err, transactionErr))
		return ParseRunCreateResult{}, err
	}
	emitParserRunOutcome(sourceFormat, RunStateCreated, "none", "accepted", parserTelemetry{
		EventName:     "import_parser.run",
		RequestID:     command.Request.RequestID,
		ParseRunRef:   "parse_run:" + result.ParseRunID,
		UploadRef:     "upload:" + result.UploadID,
		ParserVersion: result.ParserVersion,
		ImportKind:    result.ImportKind,
		Duration:      time.Since(startedAt),
		DigestPrefix:  parserDigestPrefix(readiness.ContentSHA256),
	}, nil)
	return result, nil
}

func (starter *ParseRunStarter) validate(command ParseRunStartCommand) error {
	if starter == nil || starter.readiness == nil || starter.store == nil || starter.newParseRunID == nil || starter.now == nil || starter.parserVersion == "" {
		return ErrParseRunConfiguration
	}
	if !command.Request.Scope.Complete() {
		return ErrParseRunConfiguration
	}
	for _, value := range []string{
		command.Request.Scope.TenantID, command.Request.Scope.StoreID, command.Request.Scope.OutletID,
		command.Request.ActorID, command.Request.RequestID,
	} {
		if value == "" || value != strings.TrimSpace(value) {
			return ErrParseRunConfiguration
		}
		if _, err := uuid.Parse(value); err != nil {
			return ErrParseRunConfiguration
		}
	}
	if strings.TrimSpace(command.Request.ActorType) == "" {
		return ErrParseRunConfiguration
	}
	for _, value := range []string{command.Input.UploadID, command.Input.StoreID, command.Input.OutletID} {
		if value == "" || value != strings.TrimSpace(value) {
			return ErrParseRunRequestValidation
		}
		if _, err := uuid.Parse(value); err != nil {
			return ErrParseRunRequestValidation
		}
	}
	if (command.Input.SourceSheetName == "") != (command.Input.HeaderRowNumber == 0) {
		return ErrParseRunRequestValidation
	}
	if command.Input.SourceSheetName != "" {
		if command.Input.SourceSheetName != strings.TrimSpace(command.Input.SourceSheetName) || len(command.Input.SourceSheetName) > 200 || command.Input.HeaderRowNumber > 25 {
			return ErrParseRunRequestValidation
		}
	}
	return nil
}

func parseTableSelection(input ParseRunCreateInput, format SourceFormat) *ParseTableSelection {
	if input.SourceSheetName == "" || input.HeaderRowNumber == 0 {
		return nil
	}
	sheet := input.SourceSheetName
	if format == SourceFormatCSV {
		sheet = csvSourceSheet
	}
	return &ParseTableSelection{SourceSheetName: sheet, HeaderRowNumber: input.HeaderRowNumber}
}

type parseRunCreateEnvelope struct {
	Data ParseRunCreateResult `json:"data"`
	Meta api.ResponseMeta     `json:"meta"`
}

func encodeParseRunResponse(result ParseRunCreateResult, requestID string, servedAt time.Time) ([]byte, error) {
	var body bytes.Buffer
	err := json.NewEncoder(&body).Encode(parseRunCreateEnvelope{
		Data: result,
		Meta: api.ResponseMeta{RequestID: requestID, ServedAt: servedAt.Format(time.RFC3339Nano), APIVersion: "v1", SchemaVersion: "1.0.0"},
	})
	return body.Bytes(), err
}

func parseRunCreatedAudit(request uploads.UploadRequestContext, record ParseRunRecord, idempotencyKey string, createdAt time.Time) audit.Entry {
	return audit.Entry{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID, TraceID: request.TraceID,
		ActorType: request.ActorType, ActorID: request.ActorID,
		Capability: authz.CapabilityImportParserParseStart, Action: ParseRunCreatedAuditEvent,
		TargetType: parseRunTargetType, TargetID: record.ParseRunID, Decision: "allow", Reason: string(RunStateCreated),
		IdempotencyScope: ParseRunCreateIdempotencyScope, IdempotencyKey: audit.SafeIdempotencyReference(idempotencyKey),
		SafeNew:        map[string]any{"state": string(record.State), "source_format": string(record.SourceFormat), "import_kind": string(record.ImportKind), "parser_version": record.ParserVersion},
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: createdAt,
		OperationID: parseRunCreateOperationID, HighRiskAbortable: true,
	}
}
