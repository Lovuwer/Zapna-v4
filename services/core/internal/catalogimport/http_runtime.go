package catalogimport

// This file is the transport adapter for the catalog-import product seam. It
// intentionally owns request decoding, trusted-scope projection, protected
// route authorization, and safe problem mapping only. Persistence and
// transaction ownership remain in Service.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
)

const (
	catalogImportHTTPBodyLimit = int64(8 << 20)
	catalogImportDefaultLimit  = uint32(100)
)

// HTTPRequest is the trusted request projection supplied by the route-security
// middleware. Scope, actor, and request ID are never decoded from JSON.
type HTTPRequest struct {
	Scope          Scope
	Actor          authz.Actor
	AuthContext    authstepup.AuthContext
	ActorTenantIDs []string
	RequestID      string
}

type HTTPRequestResolver func(*http.Request) (HTTPRequest, error)

type HTTPHandlerConfig struct {
	Service        Service
	Guard          *authstepup.ProtectedRouteGuard
	ResolveRequest HTTPRequestResolver
	Now            func() time.Time
}

type HTTPHandlers struct {
	config HTTPHandlerConfig
}

func NewHTTPHandlers(config HTTPHandlerConfig) *HTTPHandlers {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &HTTPHandlers{config: config}
}

type catalogImportEnvelope[T any] struct {
	Data T                `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type importRunWire struct {
	ImportRunID             string                          `json:"import_run_id"`
	ParseRunID              string                          `json:"parse_run_id,omitempty"`
	ParseRunVersion         uint64                          `json:"parse_run_version,omitempty"`
	MappingProfile          *MappingProfileBinding          `json:"mapping_profile,omitempty"`
	StockMutationMode       StockMutationMode               `json:"stock_mutation_mode,omitempty"`
	State                   ImportRunState                  `json:"state"`
	Version                 uint64                          `json:"version"`
	PreviewHash             string                          `json:"preview_hash,omitempty"`
	ApprovedDecisionSetHash string                          `json:"approved_decision_set_hash,omitempty"`
	IdentityBindingSetHash  string                          `json:"identity_binding_set_hash,omitempty"`
	Summary                 *PreviewSummary                 `json:"summary,omitempty"`
	ActionCoordinates       *CatalogImportActionCoordinates `json:"action_coordinates,omitempty"`
}

type rowActionCoordinateWire struct {
	DecisionID      string `json:"decision_id"`
	ImportRunID     string `json:"import_run_id"`
	StagedRowID     string `json:"staged_row_id"`
	RunVersion      uint64 `json:"run_version"`
	DecisionVersion uint64 `json:"decision_version"`
}

type previewPageWire struct {
	ImportRunID             string           `json:"import_run_id"`
	RunVersion              uint64           `json:"run_version"`
	Rows                    []PreviewRow     `json:"rows"`
	Summary                 PreviewSummary   `json:"summary"`
	PreviewHash             string           `json:"preview_hash"`
	ApprovedDecisionSetHash string           `json:"approved_decision_set_hash"`
	Page                    api.PageMetadata `json:"page"`
}

type decisionWire struct {
	Decision                RowDecision `json:"decision"`
	RowVersion              uint64      `json:"row_version"`
	RunVersion              uint64      `json:"run_version"`
	ApprovedDecisionSetHash string      `json:"approved_decision_set_hash"`
}

type approvalWire struct {
	ImportRunID   string         `json:"import_run_id"`
	ApplyLedgerID string         `json:"apply_ledger_id"`
	State         ImportRunState `json:"state"`
	RunVersion    uint64         `json:"run_version"`
}

type createRunBody struct {
	ImportRunID       string                 `json:"import_run_id"`
	ParseRunID        string                 `json:"parse_run_id"`
	ParseRunVersion   uint64                 `json:"parse_run_version"`
	MappingProfile    *MappingProfileBinding `json:"mapping_profile,omitempty"`
	StockMutationMode StockMutationMode      `json:"stock_mutation_mode"`
}

type validateBody struct {
	ExpectedRunVersion uint64                 `json:"expected_run_version"`
	ParseRunID         string                 `json:"parse_run_id"`
	ParseRunVersion    uint64                 `json:"parse_run_version"`
	MappingProfile     *MappingProfileBinding `json:"mapping_profile,omitempty"`
	StockMutationMode  StockMutationMode      `json:"stock_mutation_mode"`
	Rows               []PreviewRow           `json:"rows"`
}

type previewCursor struct {
	SourceSheetName string `json:"source_sheet_name"`
	SourceRowNumber uint64 `json:"source_row_number"`
	StagedRowID     string `json:"staged_row_id"`
	RowSHA256       string `json:"row_sha256"`
}

type decisionObservationBody struct {
	Kind            ObservationProvenanceKind `json:"kind"`
	SourceReference string                    `json:"source_reference"`
	OriginalValue   string                    `json:"original_value"`
	Timezone        string                    `json:"timezone"`
	Precision       ObservationPrecision      `json:"precision"`
	EvidenceHash    string                    `json:"evidence_hash"`
}

type decisionBody struct {
	ImportRunID           string                   `json:"import_run_id"`
	StagedRowID           string                   `json:"staged_row_id"`
	ExpectedRunVersion    uint64                   `json:"expected_run_version"`
	ExpectedRowVersion    uint64                   `json:"expected_row_version"`
	Decision              RowDecision              `json:"decision"`
	ApprovedCandidate     *NormalizedCandidate     `json:"approved_candidate,omitempty"`
	Observation           *decisionObservationBody `json:"observation,omitempty"`
	ReopenRevokedApproval bool                     `json:"reopen_revoked_approval,omitempty"`
}

type reviewBatchAcceptedRowBody struct {
	StagedRowID        string                   `json:"staged_row_id"`
	ExpectedRowVersion uint64                   `json:"expected_row_version"`
	ApprovedCandidate  NormalizedCandidate      `json:"approved_candidate"`
	Observation        *decisionObservationBody `json:"observation,omitempty"`
	IdentitySelection  identitySelectionsBody   `json:"identity_selection"`
}

type reviewBatchBody struct {
	ExpectedRunVersion  uint64                       `json:"expected_run_version"`
	ExpectedPreviewHash string                       `json:"expected_preview_hash"`
	AcceptedRows        []reviewBatchAcceptedRowBody `json:"accepted_rows"`
	RejectUnlisted      bool                         `json:"reject_unlisted"`
}

type approvalBody struct {
	ExpectedRunVersion  uint64 `json:"expected_run_version"`
	ExpectedPreviewHash string `json:"expected_preview_hash"`
	ApprovalEvidenceRef string `json:"approval_evidence_ref"`
}

type applyBody struct {
	ApplyLedgerID              string `json:"apply_ledger_id"`
	ExpectedRunVersion         uint64 `json:"expected_run_version"`
	ExpectedApplyVersion       uint64 `json:"expected_apply_version"`
	ExpectedAttemptFenceDigest string `json:"expected_attempt_fence_digest,omitempty"`
	PreviewHash                string `json:"preview_hash"`
	ApprovedRowsHash           string `json:"approved_rows_hash"`
	ApprovedDecisionSetHash    string `json:"approved_decision_set_hash"`
	CatalogPublishRowsHash     string `json:"catalog_publish_rows_hash"`
	ApprovalEvidenceHash       string `json:"approval_evidence_hash"`
	ProvenanceHash             string `json:"provenance_hash"`
	IdentityBindingSetHash     string `json:"identity_binding_set_hash"`
}

type repairBody struct {
	ApplyLedgerID          string                       `json:"apply_ledger_id"`
	ExpectedRunVersion     uint64                       `json:"expected_run_version"`
	ExpectedApplyVersion   uint64                       `json:"expected_apply_version"`
	RecoveryEvidenceID     string                       `json:"recovery_evidence_id"`
	RecoveryFactDigest     string                       `json:"recovery_fact_digest"`
	Classification         string                       `json:"classification"`
	Agreement              ApplyLedgerIdentityAgreement `json:"agreement"`
	CatalogPublishRowsHash string                       `json:"catalog_publish_rows_hash"`
	BeforeHash             string                       `json:"before_hash"`
	AfterHash              string                       `json:"after_hash"`
}

type identityBindingBody struct {
	ImportRunID        string                 `json:"import_run_id"`
	ExpectedRunVersion uint64                 `json:"expected_run_version"`
	ExpectedRowVersion uint64                 `json:"expected_row_version"`
	Selections         identitySelectionsBody `json:"selections"`
}

type identitySelectionsBody struct {
	BindingRowID string                   `json:"binding_row_id"`
	Category     catalogEntityRequestBody `json:"category"`
	Product      catalogEntityRequestBody `json:"product"`
	Listing      catalogEntityRequestBody `json:"listing"`
	Stock        catalogEntityRequestBody `json:"stock"`
}

type catalogEntityRequestBody struct {
	Disposition     catalog.CatalogIdentityDisposition `json:"disposition"`
	SelectedID      string                             `json:"selected_id"`
	ExpectedVersion uint64                             `json:"expected_version"`
	RenameIntent    catalog.CatalogRenameIntent        `json:"rename_intent"`
	ApprovedName    string                             `json:"approved_name"`
}

func (handlers *HTTPHandlers) CreateRun(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityRunCreate))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body createRunBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	if !canonicalCatalogUUID(body.ImportRunID) || !canonicalCatalogUUID(body.ParseRunID) ||
		body.ParseRunVersion == 0 || !body.StockMutationMode.Valid() ||
		!validMappingProfileBinding(body.MappingProfile) {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayCreate, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.Create(serviceCtx, request.scope(), CreateCommand{
		ImportRunID: body.ImportRunID, ParseRunID: body.ParseRunID, ParseRunVersion: body.ParseRunVersion,
		MappingProfile: body.MappingProfile, StockMutationMode: body.StockMutationMode, IdempotencyKey: key,
	})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if result.ImportRunID == "" {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	if result.Version == 0 {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	if body := catalogImportReplayBody(serviceCtx); len(body) != 0 {
		writeCatalogImportStoredJSON(w, http.StatusCreated, body)
		return
	}
	writeCatalogImportJSON(w, http.StatusCreated, catalogImportEnvelope[importRunWire]{Data: importRunWireFromCreate(result), Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) ReadRun(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityRunRead))
	if !ok {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, map[bool]string{true: "system.dependency_unready", false: "request.validation_failed"}[handlers.config.Service == nil])
		return
	}
	result, err := handlers.config.Service.ReadRun(r.Context(), request.scope(), ReadRunQuery{ImportRunID: runID})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[importRunWire]{Data: importRunFromDetail(result), Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) ReadRowActionCoordinate(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityDecisionWrite))
	if !ok {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	stagedRowID := strings.TrimSpace(chi.URLParam(r, "staged_row_id"))
	if !canonicalCatalogUUID(runID) || !canonicalCatalogUUID(stagedRowID) || handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, map[bool]string{true: "system.dependency_unready", false: "request.validation_failed"}[handlers.config.Service == nil])
		return
	}
	result, err := handlers.config.Service.ReadRowActionCoordinate(r.Context(), request.scope(), RowActionCoordinateQuery{
		ImportRunID: runID, StagedRowID: stagedRowID,
	})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if !canonicalCatalogUUID(result.DecisionID) || result.ImportRunID != runID || result.StagedRowID != stagedRowID || result.RunVersion == 0 || result.DecisionVersion == 0 {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[rowActionCoordinateWire]{Data: rowActionCoordinateWire{
		DecisionID: result.DecisionID, ImportRunID: result.ImportRunID, StagedRowID: result.StagedRowID,
		RunVersion: result.RunVersion, DecisionVersion: result.DecisionVersion,
	}, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) ValidateRun(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityValidate))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body validateBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || body.ExpectedRunVersion == 0 || !canonicalCatalogUUID(body.ParseRunID) || body.ParseRunVersion == 0 ||
		!body.StockMutationMode.Valid() || !validMappingProfileBinding(body.MappingProfile) {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	for index := range body.Rows {
		row := &body.Rows[index]
		if !canonicalCatalogUUID(row.Coordinate.StagedRowID) || row.DecisionVersion == 0 || !row.Decision.Valid() {
			writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
			return
		}
		if row.Observation != nil {
			if row.Observation.AttestedByActorID != "" {
				writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
				return
			}
			if row.Observation.Kind == ObservationKindOperatorAttested {
				row.Observation.AttestedByActorID = request.Actor.ID
			}
		}
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayValidate, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.Validate(serviceCtx, request.scope(), ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: body.ExpectedRunVersion,
		IdempotencyKey: key, Input: PreviewInput{
			TenantID: request.Scope.TenantID, StoreID: request.Scope.StoreID, OutletID: request.Scope.OutletID,
			ParseRunID: body.ParseRunID, ParseRunVersion: body.ParseRunVersion, MappingProfile: body.MappingProfile,
			StockMutationMode: body.StockMutationMode, Rows: body.Rows,
		},
	})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	if body := catalogImportReplayBody(serviceCtx); len(body) != 0 {
		writeCatalogImportStoredJSON(w, http.StatusOK, body)
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[importRunWire]{Data: importRunWireFromCreate(result), Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) PreviewRun(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityRunRead))
	if !ok {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, map[bool]string{true: "system.dependency_unready", false: "request.validation_failed"}[handlers.config.Service == nil])
		return
	}
	limit := catalogImportDefaultLimit
	if value := strings.TrimSpace(r.URL.Query().Get("limit")); value != "" {
		var parsed uint64
		if err := json.Unmarshal([]byte(value), &parsed); err != nil || parsed == 0 || parsed > 200 {
			writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
			return
		}
		limit = uint32(parsed)
	}
	var after *RowCoordinate
	if value := strings.TrimSpace(r.URL.Query().Get("cursor")); value != "" {
		cursor, err := decodePreviewCursor(value)
		if err != nil {
			writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
			return
		}
		after = &cursor
	}
	result, err := handlers.config.Service.Preview(r.Context(), request.scope(), PreviewQuery{ImportRunID: runID, After: after, Limit: limit})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	next := ""
	if result.Next != nil {
		next = encodePreviewCursor(*result.Next)
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[previewPageWire]{Data: previewPageWire{
		ImportRunID: result.ImportRunID, RunVersion: result.RunVersion, Rows: result.Rows, Summary: result.Summary,
		PreviewHash: result.PreviewHash, ApprovedDecisionSetHash: result.ApprovedDecisionSetHash,
		Page: api.PageMetadata{Limit: int(limit), NextCursor: next, HasMore: next != "", Sort: "source_sheet_name,source_row_number,staged_row_id,row_sha256"},
	}, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) Decide(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityDecisionWrite))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body decisionBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	decisionID := strings.TrimSpace(chi.URLParam(r, "decision_id"))
	if !canonicalCatalogUUID(decisionID) || !canonicalCatalogUUID(body.ImportRunID) || !canonicalCatalogUUID(body.StagedRowID) ||
		body.ExpectedRunVersion == 0 || body.ExpectedRowVersion == 0 || !body.Decision.Valid() {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	coordinate, err := handlers.resolveDecisionCoordinate(r, request, decisionID)
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if coordinate.DecisionID != decisionID || coordinate.ImportRunID != body.ImportRunID || coordinate.StagedRowID != body.StagedRowID {
		writeCatalogImportProblem(w, request.RequestID, "object.not_found")
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	command := DecisionCommand{DecisionID: decisionID, ImportRunID: body.ImportRunID, StagedRowID: body.StagedRowID,
		ExpectedRunVersion: body.ExpectedRunVersion, ExpectedRowVersion: body.ExpectedRowVersion, Decision: body.Decision,
		ApprovedCandidate: body.ApprovedCandidate, ReopenRevokedApproval: body.ReopenRevokedApproval, IdempotencyKey: key}
	if body.Observation != nil {
		command.Observation = &DecisionObservation{Kind: body.Observation.Kind, SourceReference: body.Observation.SourceReference,
			OriginalValue: body.Observation.OriginalValue, Timezone: body.Observation.Timezone, Precision: body.Observation.Precision,
			EvidenceHash: body.Observation.EvidenceHash}
		if body.Observation.Kind == ObservationKindOperatorAttested {
			command.Observation.AttestedByActorID = request.Actor.ID
		}
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayDecision, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.Decide(serviceCtx, request.scope(), command)
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	if body := catalogImportReplayBody(serviceCtx); len(body) != 0 {
		writeCatalogImportStoredJSON(w, http.StatusOK, body)
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[decisionWire]{Data: decisionWire{Decision: result.Decision, RowVersion: result.RowVersion, RunVersion: result.RunVersion, ApprovedDecisionSetHash: result.ApprovedDecisionSetHash}, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) ReviewBatch(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityDecisionWrite))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body reviewBatchBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || body.ExpectedRunVersion == 0 || !validSHA256Digest(body.ExpectedPreviewHash) ||
		!body.RejectUnlisted || len(body.AcceptedRows) > MaxReviewBatchRows {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	command := ReviewBatchCommand{
		ImportRunID: runID, ExpectedRunVersion: body.ExpectedRunVersion,
		ExpectedPreviewHash: body.ExpectedPreviewHash, RejectUnlisted: body.RejectUnlisted,
		IdempotencyKey: key, AcceptedRows: make([]ReviewBatchAcceptedRow, 0, len(body.AcceptedRows)),
	}
	for _, accepted := range body.AcceptedRows {
		row := ReviewBatchAcceptedRow{
			StagedRowID: accepted.StagedRowID, ExpectedRowVersion: accepted.ExpectedRowVersion,
			ApprovedCandidate: accepted.ApprovedCandidate, IdentitySelection: accepted.IdentitySelection.product(),
		}
		if accepted.Observation != nil {
			row.Observation = &DecisionObservation{
				Kind: accepted.Observation.Kind, SourceReference: accepted.Observation.SourceReference,
				OriginalValue: accepted.Observation.OriginalValue, Timezone: accepted.Observation.Timezone,
				Precision: accepted.Observation.Precision, EvidenceHash: accepted.Observation.EvidenceHash,
			}
			if row.Observation.Kind == ObservationKindOperatorAttested {
				row.Observation.AttestedByActorID = request.Actor.ID
			}
		}
		command.AcceptedRows = append(command.AcceptedRows, row)
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayReviewBatch, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.ReviewBatch(serviceCtx, request.scope(), command)
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	if stored := catalogImportReplayBody(serviceCtx); len(stored) != 0 {
		writeCatalogImportStoredJSON(w, http.StatusOK, stored)
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[ReviewBatchResult]{Data: result, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) BindIdentity(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityDecisionWrite))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body identityBindingBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	decisionID := strings.TrimSpace(chi.URLParam(r, "decision_id"))
	if !canonicalCatalogUUID(decisionID) || !canonicalCatalogUUID(body.ImportRunID) || body.ExpectedRunVersion == 0 || body.ExpectedRowVersion == 0 {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	coordinate, err := handlers.resolveDecisionCoordinate(r, request, decisionID)
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if coordinate.DecisionID != decisionID || coordinate.ImportRunID != body.ImportRunID || coordinate.StagedRowID != body.Selections.BindingRowID {
		writeCatalogImportProblem(w, request.RequestID, "object.not_found")
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayIdentityBinding, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.BindCatalogIdentity(serviceCtx, request.scope(), BindCatalogIdentityCommand{
		ImportRunID: body.ImportRunID, DecisionID: decisionID, ExpectedRunVersion: body.ExpectedRunVersion, ExpectedRowVersion: body.ExpectedRowVersion,
		IdempotencyKey: key, Selections: body.Selections.product(),
	})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	if body := catalogImportReplayBody(serviceCtx); len(body) != 0 {
		writeCatalogImportStoredJSON(w, http.StatusOK, body)
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[CatalogIdentityBindingResult]{Data: result, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) Approve(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityApprove))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body approvalBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || body.ExpectedRunVersion == 0 {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	authorization, ok := handlers.authorizeProtected(w, r, request, authstepup.StepUpActionCatalogImportApprove, string(CapabilityApprove), "/v1/catalog-import/runs/{import_run_id}/approve", runID, body.ExpectedRunVersion)
	if !ok {
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayApprove, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.Approve(serviceCtx, request.scope(), ApprovalCommand{ImportRunID: runID, ExpectedRunVersion: body.ExpectedRunVersion, ExpectedPreviewHash: body.ExpectedPreviewHash, ApprovalEvidenceRef: body.ApprovalEvidenceRef, IdempotencyKey: key, Authorization: authorization})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	if body := catalogImportReplayBody(serviceCtx); len(body) != 0 {
		writeCatalogImportStoredJSON(w, http.StatusOK, body)
		return
	}
	writeCatalogImportJSON(w, http.StatusOK, catalogImportEnvelope[approvalWire]{Data: approvalWire{ImportRunID: result.ImportRunID, ApplyLedgerID: result.ApplyLedgerID, State: result.State, RunVersion: result.RunVersion}, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) Apply(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityApply))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body applyBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || body.ExpectedRunVersion == 0 || body.ExpectedApplyVersion == 0 || !canonicalCatalogUUID(body.ApplyLedgerID) {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	authorization, ok := handlers.authorizeProtected(w, r, request, authstepup.StepUpActionCatalogImportApply, string(CapabilityApply), "/v1/catalog-import/runs/{import_run_id}/apply", runID, body.ExpectedRunVersion)
	if !ok {
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayApply, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.ApplyApprovedImport(serviceCtx, request.scope(), ApprovedImportCommand{ImportRunID: runID, ApplyLedgerID: body.ApplyLedgerID, ExpectedRunVersion: body.ExpectedRunVersion, ExpectedApplyVersion: body.ExpectedApplyVersion, ExpectedAttemptFenceDigest: body.ExpectedAttemptFenceDigest, PreviewHash: body.PreviewHash, ApprovedRowsHash: body.ApprovedRowsHash, ApprovedDecisionSetHash: body.ApprovedDecisionSetHash, CatalogPublishRowsHash: body.CatalogPublishRowsHash, ApprovalEvidenceHash: body.ApprovalEvidenceHash, ProvenanceHash: body.ProvenanceHash, IdentityBindingSetHash: body.IdentityBindingSetHash, IdempotencyKey: key, Authorization: authorization})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	writeSealedCatalogImportResult(w, request.RequestID, result, catalogImportReplayApply, handlers.meta(request.RequestID))
}

func (handlers *HTTPHandlers) Repair(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, string(CapabilityRepair))
	if !ok {
		return
	}
	if handlers.config.Service == nil {
		writeCatalogImportProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body repairBody
	if !decodeCatalogImportBody(w, request.RequestID, r, &body) {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if !canonicalCatalogUUID(runID) || body.ExpectedRunVersion == 0 || body.ExpectedApplyVersion == 0 || !canonicalCatalogUUID(body.ApplyLedgerID) || !canonicalCatalogUUID(body.RecoveryEvidenceID) {
		writeCatalogImportProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	authorization, ok := handlers.authorizeProtected(w, r, request, authstepup.StepUpActionCatalogImportRepair, string(CapabilityRepair), "/v1/catalog-import/runs/{import_run_id}/repair", runID, body.ExpectedRunVersion)
	if !ok {
		return
	}
	key, ok := catalogImportIdempotencyKey(w, request.RequestID, r)
	if !ok {
		return
	}
	serviceCtx, replayState := withCatalogImportReplayState(r.Context(), catalogImportReplayRepair, handlers.meta(request.RequestID))
	result, err := handlers.config.Service.RepairApply(serviceCtx, request.scope(), RepairApplyCommand{ImportRunID: runID, ApplyLedgerID: body.ApplyLedgerID, ExpectedRunVersion: body.ExpectedRunVersion, ExpectedApplyVersion: body.ExpectedApplyVersion, RecoveryEvidenceID: body.RecoveryEvidenceID, RecoveryFactDigest: body.RecoveryFactDigest, Classification: body.Classification, Agreement: body.Agreement, CatalogPublishRowsHash: body.CatalogPublishRowsHash, BeforeHash: body.BeforeHash, AfterHash: body.AfterHash, IdempotencyKey: key, Authorization: authorization})
	if err != nil {
		writeCatalogImportError(w, request.RequestID, err)
		return
	}
	if replayState.replayed {
		catalogImportReplayHeaders(w)
	}
	writeSealedCatalogImportResult(w, request.RequestID, result, catalogImportReplayRepair, handlers.meta(request.RequestID))
}

func (handlers *HTTPHandlers) resolveDecisionCoordinate(r *http.Request, request HTTPRequest, decisionID string) (ScopedDecisionCoordinate, error) {
	if handlers.config.Service == nil {
		return ScopedDecisionCoordinate{}, idempotency.ErrStoreUnavailable
	}
	return handlers.config.Service.ResolveScopedDecisionCoordinate(r.Context(), request.scope(), decisionID)
}

func (handlers *HTTPHandlers) authorizeProtected(w http.ResponseWriter, r *http.Request, request HTTPRequest, action, capability, routePattern, targetID string, expectedVersion uint64) (authstepup.ProtectedResourceRouteAuthorization, bool) {
	if handlers.config.Guard == nil {
		writeCatalogImportProblem(w, request.RequestID, authstepup.CodeStepUpUnavailable)
		return authstepup.ProtectedResourceRouteAuthorization{}, false
	}
	authorization, decision, err := handlers.config.Guard.AuthorizeProtectedResourceRoute(r.Context(), authstepup.ProtectedRouteGuardRequest{
		AuthContext: request.AuthContext, RouteMethod: http.MethodPost, RoutePattern: routePattern, ActionKey: action,
		Capability: capability, TargetType: "catalog_import_run", TargetID: targetID, ExpectedVersion: &expectedVersion,
		ActorTenantIDs: append([]string(nil), request.ActorTenantIDs...), StepUpToken: strings.TrimSpace(r.Header.Get(authstepup.StepUpTokenHeader)), RequestID: request.RequestID,
	})
	if err != nil || !decision.Allowed {
		code := decision.Code
		if code == "" {
			code = authstepup.CodeStepUpUnavailable
		}
		writeCatalogImportProblem(w, request.RequestID, code)
		return authstepup.ProtectedResourceRouteAuthorization{}, false
	}
	return authorization, true
}

func (handlers *HTTPHandlers) authorized(w http.ResponseWriter, r *http.Request, capability string) (HTTPRequest, bool) {
	requestID := requestIDFromCatalogImportRequest(r)
	if handlers == nil || handlers.config.ResolveRequest == nil {
		writeCatalogImportProblem(w, requestID, "system.dependency_unready")
		return HTTPRequest{}, false
	}
	request, err := handlers.config.ResolveRequest(r)
	request.RequestID = strings.TrimSpace(request.RequestID)
	if request.RequestID == "" {
		request.RequestID = requestID
	}
	if err != nil || !validCatalogImportScope(request.Scope) || request.Actor.ID == "" || request.Actor.ID != request.AuthContext.ActorID || !request.Actor.HasTenantMembership(request.Scope.TenantID) {
		writeCatalogImportProblem(w, requestID, "object.not_found")
		return HTTPRequest{}, false
	}
	if err := authz.RequireCapability(request.Actor, capability); err != nil {
		writeCatalogImportProblem(w, request.RequestID, "auth.capability_denied")
		return HTTPRequest{}, false
	}
	return request, true
}

func (request HTTPRequest) scope() Scope {
	scope := request.Scope
	scope.RequestID = strings.TrimSpace(request.RequestID)
	scope.ActorID = strings.TrimSpace(request.Actor.ID)
	return scope
}

func validMappingProfileBinding(binding *MappingProfileBinding) bool {
	return binding == nil || (canonicalCatalogUUID(binding.ProfileID) && binding.Version > 0)
}

func (body identitySelectionsBody) product() catalog.CatalogRowIdentityRequest {
	return catalog.CatalogRowIdentityRequest{BindingRowID: body.BindingRowID, Category: body.Category.product(), Product: body.Product.product(), Listing: body.Listing.product(), Stock: body.Stock.product()}
}

func (body catalogEntityRequestBody) product() catalog.CatalogEntityIdentityRequest {
	return catalog.CatalogEntityIdentityRequest{Disposition: body.Disposition, SelectedID: body.SelectedID, ExpectedVersion: body.ExpectedVersion, RenameIntent: body.RenameIntent, ApprovedName: body.ApprovedName}
}

func importRunWireFromCreate(value ImportRun) importRunWire {
	return importRunWire{ImportRunID: value.ImportRunID, State: value.State, Version: value.Version, PreviewHash: value.PreviewHash, ApprovedDecisionSetHash: value.ApprovedDecisionSetHash, IdentityBindingSetHash: value.IdentityBindingSetHash}
}

func importRunFromDetail(value ImportRunDetail) importRunWire {
	return importRunWire{ImportRunID: value.ImportRunID, ParseRunID: value.ParseRunID, ParseRunVersion: value.ParseRunVersion, MappingProfile: value.MappingProfile, StockMutationMode: value.StockMutationMode, State: value.State, Version: value.Version, PreviewHash: value.PreviewHash, ApprovedDecisionSetHash: value.ApprovedDecisionSetHash, IdentityBindingSetHash: value.IdentityBindingSetHash, Summary: value.Summary, ActionCoordinates: value.ActionCoordinates}
}

func encodePreviewCursor(value RowCoordinate) string {
	body, _ := json.Marshal(previewCursor{SourceSheetName: value.SourceSheetName, SourceRowNumber: value.SourceRowNumber, StagedRowID: value.StagedRowID, RowSHA256: value.RowSHA256})
	return base64.RawURLEncoding.EncodeToString(body)
}

func decodePreviewCursor(value string) (RowCoordinate, error) {
	body, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return RowCoordinate{}, err
	}
	var cursor previewCursor
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cursor); err != nil || !canonicalCatalogUUID(cursor.StagedRowID) || cursor.SourceSheetName == "" || cursor.RowSHA256 == "" {
		return RowCoordinate{}, errors.New("invalid preview cursor")
	}
	return RowCoordinate{SourceSheetName: cursor.SourceSheetName, SourceRowNumber: cursor.SourceRowNumber, StagedRowID: cursor.StagedRowID, RowSHA256: cursor.RowSHA256}, nil
}

func canonicalCatalogUUID(value string) bool {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	return err == nil && parsed.String() == strings.TrimSpace(value)
}

func validCatalogImportScope(scope Scope) bool {
	return canonicalCatalogUUID(scope.TenantID) && canonicalCatalogUUID(scope.StoreID) && canonicalCatalogUUID(scope.OutletID) && scope.RequestID != "" && scope.ActorID != ""
}

func catalogImportIdempotencyKey(w http.ResponseWriter, requestID string, r *http.Request) (string, bool) {
	key := strings.TrimSpace(r.Header.Get(idempotency.Header))
	if err := idempotency.ValidateKey(key); err != nil {
		code := "idempotency.key_missing"
		if errors.Is(err, idempotency.ErrKeyInvalid) {
			code = "idempotency.key_invalid"
		}
		writeCatalogImportProblem(w, requestID, code)
		return "", false
	}
	return key, true
}

func decodeCatalogImportBody(w http.ResponseWriter, requestID string, r *http.Request, target any) bool {
	if r == nil || r.Body == nil {
		writeCatalogImportProblem(w, requestID, "request.validation_failed")
		return false
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, catalogImportHTTPBodyLimit+1))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeCatalogImportProblem(w, requestID, "request.validation_failed")
		return false
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeCatalogImportProblem(w, requestID, "request.validation_failed")
		return false
	}
	return true
}

func writeSealedCatalogImportResult(w http.ResponseWriter, requestID string, result SealedApplyResult, kind catalogImportReplayKind, meta api.ResponseMeta) {
	if err := result.validate(); err != nil {
		writeCatalogImportProblem(w, requestID, "system.dependency_unready")
		return
	}
	body := result.BodyBytes()
	if !catalogImportEnvelopeBody(body) {
		wrapped, err := encodeCatalogImportStoredResponse(
			context.WithValue(context.Background(), catalogImportReplayContextKey{}, &catalogImportReplayState{kind: kind, meta: meta}),
			json.RawMessage(body),
		)
		if err != nil {
			writeCatalogImportProblem(w, requestID, "system.dependency_unready")
			return
		}
		body = wrapped
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{APIVersion: "v1", SchemaVersion: "1.0.0"})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(result.StatusCode())
	_, _ = w.Write(body)
}

func catalogImportEnvelopeBody(body []byte) bool {
	var envelope struct {
		Data json.RawMessage  `json:"data"`
		Meta api.ResponseMeta `json:"meta"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&envelope); err != nil || len(envelope.Data) == 0 || envelope.Meta.APIVersion == "" {
		return false
	}
	var trailing struct{}
	return errors.Is(decoder.Decode(&trailing), io.EOF)
}

func writeCatalogImportStoredJSON(w http.ResponseWriter, status int, body []byte) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{APIVersion: "v1", SchemaVersion: "1.0.0"})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func catalogImportReplayHeaders(w http.ResponseWriter) {
	w.Header().Set("Idempotency-Replayed", "true")
	w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
}

func writeCatalogImportJSON(w http.ResponseWriter, status int, value any) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{APIVersion: "v1", SchemaVersion: "1.0.0"})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeCatalogImportProblem(w http.ResponseWriter, requestID, code string) {
	writeCatalogImportProblemMeta(w, requestID, code, nil)
}

func writeCatalogImportProblemMeta(w http.ResponseWriter, requestID, code string, meta map[string]any) {
	problem := api.NewProblem(code, requestID, nil, meta)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeCatalogImportError(w http.ResponseWriter, requestID string, err error) {
	if field, reason, ok := safeValidationDiagnostic(err); ok {
		writeCatalogImportProblemMeta(w, requestID, "request.validation_failed", map[string]any{
			"field": field, "reason_code": reason,
		})
		return
	}
	code := catalogImportProblemCode(err)
	if code == "system.dependency_unready" {
		sqlState := ""
		reason := ""
		var stateError interface{ SQLState() string }
		if errors.As(err, &stateError) {
			sqlState = stateError.SQLState()
		}
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) {
			reason = safeCatalogPostgresReason(postgresError)
		}
		log.Printf(
			"catalog import dependency failure request_id=%s error_type=%T sqlstate=%s reason=%s",
			requestID,
			err,
			sqlState,
			reason,
		)
	}
	writeCatalogImportProblem(w, requestID, code)
}

func safeCatalogPostgresReason(err *pgconn.PgError) string {
	if err == nil {
		return ""
	}
	switch err.Message {
	case "catalog identity canonical shape mismatch":
		return "identity_canonical_shape"
	case "catalog identity disposition shape mismatch":
		return "identity_disposition_shape"
	case "catalog identity binding hash mismatch":
		return "identity_binding_hash"
	case "catalog import identity hash forbidden for state":
		return "identity_hash_state"
	case "catalog import identity hash immutable after apply":
		return "identity_hash_immutable"
	case "catalog import identity binding set incomplete":
		return "identity_binding_set_incomplete"
	case "catalog import identity approval tuple mismatch":
		return "identity_approval_tuple"
	}
	if err.ConstraintName != "" {
		return "constraint:" + err.ConstraintName
	}
	return ""
}

func catalogImportProblemCode(err error) string {
	if err == nil {
		return "system.dependency_unready"
	}
	var problem Problem
	if errors.As(err, &problem) && problem.Code().Valid() {
		return string(problem.Code())
	}
	switch {
	case errors.Is(err, ErrCapabilityRequired):
		return "auth.capability_denied"
	case errors.Is(err, idempotency.ErrWrongRequestHash):
		return "idempotency.key_reuse"
	case errors.Is(err, idempotency.ErrRestartNotAllowed):
		return "idempotency.in_progress"
	case errors.Is(err, ErrImportRunNotFound), errors.Is(err, ErrDecisionCoordinateNotFound):
		return "object.not_found"
	case errors.Is(err, ErrInvalidDomainValue), errors.Is(err, ErrCatalogIdentityBindingInvalid), errors.Is(err, ErrObservationInvalid), errors.Is(err, ErrObservationHashMismatch), errors.Is(err, ErrInvalidSealedResult):
		return "request.validation_failed"
	case errors.Is(err, ErrImportRunStateCorrupt), errors.Is(err, idempotency.ErrStoreUnavailable):
		return "system.dependency_unready"
	default:
		return "system.dependency_unready"
	}
}

func requestIDFromCatalogImportRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
}

func (handlers *HTTPHandlers) meta(requestID string) api.ResponseMeta {
	return api.ResponseMeta{RequestID: requestID, ServedAt: handlers.config.Now().UTC().Format(time.RFC3339Nano), APIVersion: "v1", SchemaVersion: "1.0.0"}
}
