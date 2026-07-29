package importparser

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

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
	startedAt := time.Now()
	writer, err := service.validateDownstream(request, parseRunID, authz.CapabilityImportParserMappingSampleRead)
	if err != nil {
		return ParseRunSample{}, err
	}
	entry := service.auditEntry(request, parseRunID, parseRunSampleOperationID, authz.CapabilityImportParserMappingSampleRead, "import.parse_run.sample.read", map[string]any{"purpose": "mapping_suggestions"})
	sample, err := service.config.Store.SampleInput(ctx, request, parseRunID, DefaultParserLimits().MaxRows+1, writer, entry)
	if err != nil {
		recordParserSecurityError(err)
		if errors.Is(err, errParseRunScrubInput) {
			recordParserSecurityOutcome("scrubber_invariant", "failure")
		}
		return ParseRunSample{}, err
	}
	_ = recordParserSampleScrub("sample_scrubbed", "scrubbed")
	_ = recordParserTelemetry(parserTelemetry{
		EventName: "import_parser.sample_scrub", RequestID: request.RequestID,
		ParseRunRef: "parse_run:" + parseRunID, ParserVersion: sample.ParserVersion,
		ImportKind: sample.ImportKind,
		State:      RunStateStaged, Code: "sample_scrubbed", Result: "scrubbed",
		RowCountStaged: uint64(sample.RowCountStaged), // #nosec G115 -- parser row limits are non-negative and bounded
		Duration:       time.Since(startedAt), DigestPrefix: parserDigestPrefix(sample.UploadSHA256),
	})
	return sample, nil
}

func (service *ParseRunReadService) Handoff(ctx context.Context, request ParseRunReadRequest, parseRunID string) (ParseRunHandoff, error) {
	startedAt := time.Now()
	writer, err := service.validateDownstream(request, parseRunID, authz.CapabilityImportParserPublishHandoffRead)
	if err != nil {
		recordParserHandoffDenied(request, parseRunID, startedAt, err)
		return ParseRunHandoff{}, err
	}
	entry := service.auditEntry(request, parseRunID, parseRunHandoffOperationID, authz.CapabilityImportParserPublishHandoffRead, "import.parse_run.handoff.read", map[string]any{"purpose": "catalog_import_validation"})
	handoff, err := service.config.Store.HandoffInput(ctx, request, parseRunID, DefaultParserLimits().MaxRows+1, writer, entry)
	if err != nil {
		recordParserHandoffDenied(request, parseRunID, startedAt, err)
		return ParseRunHandoff{}, err
	}
	_ = recordParserTelemetry(parserTelemetry{
		EventName: "import_parser.handoff", RequestID: request.RequestID,
		ParseRunRef: "parse_run:" + parseRunID, ParserVersion: handoff.ParserVersion,
		ImportKind: handoff.ImportKind,
		State:      RunStateStaged, Code: "none", Result: "success",
		RowCountPhysical: uint64(handoff.RowCountTotal), RowCountStaged: uint64(handoff.RowCountStaged), RowCountError: uint64(handoff.RowCountError), // #nosec G115 -- parser row limits are non-negative and bounded
		Duration: time.Since(startedAt), DigestPrefix: parserDigestPrefix(handoff.UploadSHA256),
	})
	return handoff, nil
}

func recordParserHandoffDenied(request ParseRunReadRequest, parseRunID string, startedAt time.Time, err error) {
	_ = recordParserHandoffDenial("handoff_denied", "denied")
	recordParserSecurityError(err)
	if errors.Is(err, ErrParseRunHandoffIntegrity) {
		recordParserSecurityOutcome("scrubber_invariant", "failure")
	}
	_ = recordParserTelemetry(parserTelemetry{
		EventName: "import_parser.handoff", RequestID: request.RequestID,
		ParseRunRef: "parse_run:" + parseRunID, State: RunStateStaged,
		Code: "handoff_denied", Result: "denied", Duration: time.Since(startedAt),
	})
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
