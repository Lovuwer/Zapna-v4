package importparser

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
)

const (
	parseRunSampleOperationID  = "getImportParseRunSample"
	parseRunHandoffOperationID = "getImportParseRunHandoff"
)

func (service *ParseRunReadService) Sample(ctx context.Context, request ParseRunReadRequest, parseRunID string) (ParseRunSample, error) {
	writer, err := service.validateDownstream(request, parseRunID, authz.CapabilityImportParserMappingSampleRead)
	if err != nil {
		return ParseRunSample{}, err
	}
	entry := service.auditEntry(request, parseRunID, parseRunSampleOperationID, authz.CapabilityImportParserMappingSampleRead, "import.parse_run.sample.read", map[string]any{"purpose": "mapping_suggestions"})
	return service.config.Store.SampleInput(ctx, request, parseRunID, DefaultParserLimits().MaxRows+1, writer, entry)
}

func (service *ParseRunReadService) Handoff(ctx context.Context, request ParseRunReadRequest, parseRunID string) (ParseRunHandoff, error) {
	writer, err := service.validateDownstream(request, parseRunID, authz.CapabilityImportParserPublishHandoffRead)
	if err != nil {
		return ParseRunHandoff{}, err
	}
	entry := service.auditEntry(request, parseRunID, parseRunHandoffOperationID, authz.CapabilityImportParserPublishHandoffRead, "import.parse_run.handoff.read", map[string]any{"purpose": "catalog_import_validation"})
	return service.config.Store.HandoffInput(ctx, request, parseRunID, DefaultParserLimits().MaxRows+1, writer, entry)
}

func (service *ParseRunReadService) validateDownstream(request ParseRunReadRequest, parseRunID, capability string) (audit.TxWriter, error) {
	if err := service.validateBase(request, parseRunID); err != nil {
		return nil, err
	}
	writer, ok := service.config.AuditWriter.(audit.TxWriter)
	if !ok {
		return nil, ErrParseRunReadConfiguration
	}
	if request.ActorType != "service" || len(request.Capabilities) != 1 || !slices.Contains(request.Capabilities, capability) {
		return nil, ErrParseRunReadCapability
	}
	return writer, nil
}

type ParseRunSampleEnvelope struct {
	Data ParseRunSample   `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type ParseRunHandoffEnvelope struct {
	Data ParseRunHandoff  `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

func (handlers *ParseRunReadHTTPHandlers) Sample(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.request(w, r)
	if !ok {
		return
	}
	result, err := handlers.config.Service.Sample(r.Context(), request, strings.TrimSpace(chi.URLParam(r, "parse_run_id")))
	if err != nil {
		writeParseRunReadError(w, request.RequestID, err)
		return
	}
	writeParseRunReadJSON(w, ParseRunSampleEnvelope{Data: result, Meta: parseRunReadMeta(request.RequestID, handlers.config.Service.config.Now())})
}

func (handlers *ParseRunReadHTTPHandlers) Handoff(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.request(w, r)
	if !ok {
		return
	}
	result, err := handlers.config.Service.Handoff(r.Context(), request, strings.TrimSpace(chi.URLParam(r, "parse_run_id")))
	if err != nil {
		writeParseRunReadError(w, request.RequestID, err)
		return
	}
	writeParseRunReadJSON(w, ParseRunHandoffEnvelope{Data: result, Meta: parseRunReadMeta(request.RequestID, handlers.config.Service.config.Now())})
}
