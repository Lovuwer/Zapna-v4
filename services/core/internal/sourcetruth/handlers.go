package sourcetruth

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/observability"
)

type CheckEnvelope struct {
	Data CheckResponse    `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type CheckScopeValidator func(*http.Request, CheckRequest) error
type CheckActorResolver func(*http.Request) string

func NewCheckHTTPHandler(now func() time.Time) http.HandlerFunc {
	return NewScopedCheckHTTPHandler(now, nil)
}

func NewScopedCheckHTTPHandler(now func() time.Time, validateScope CheckScopeValidator) http.HandlerFunc {
	return newCheckHTTPHandler(now, validateScope, nil, nil, false, DefaultSourceTruthFlags())
}

func NewStoredCheckHTTPHandler(now func() time.Time, validateScope CheckScopeValidator, store GuardrailEventStore) http.HandlerFunc {
	return NewStoredCheckHTTPHandlerWithActor(now, validateScope, store, nil)
}

func NewStoredCheckHTTPHandlerWithActor(now func() time.Time, validateScope CheckScopeValidator, store GuardrailEventStore, actorResolver CheckActorResolver) http.HandlerFunc {
	return NewStoredCheckHTTPHandlerWithActorAndFlags(now, validateScope, store, actorResolver, DefaultSourceTruthFlags())
}

func NewStoredCheckHTTPHandlerWithActorAndFlags(now func() time.Time, validateScope CheckScopeValidator, store GuardrailEventStore, actorResolver CheckActorResolver, flags SourceTruthFlags) http.HandlerFunc {
	return newCheckHTTPHandler(now, validateScope, store, actorResolver, true, flags)
}

func newCheckHTTPHandler(now func() time.Time, validateScope CheckScopeValidator, store GuardrailEventStore, actorResolver CheckActorResolver, requireStore bool, flags SourceTruthFlags) http.HandlerFunc {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return func(w http.ResponseWriter, r *http.Request) {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		w.Header().Set(api.RequestIDHeader, requestID)

		var request CheckRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			writeCheckProblem(w, requestID, "request.invalid_json", nil)
			return
		}
		if validateScope != nil {
			if err := validateScope(r, request); err != nil {
				var validation ValidationError
				if errors.As(err, &validation) {
					fields := []api.ProblemField{{Name: validation.Field, Reason: validation.Message}}
					writeCheckProblem(w, requestID, "request.validation_failed", fields)
					return
				}
				writeCheckProblem(w, requestID, "system.internal", nil)
				return
			}
		}
		result, err := EvaluateCheckWithFlags(request, flags)
		if err != nil {
			var validation ValidationError
			if errors.As(err, &validation) {
				fields := []api.ProblemField{{Name: validation.Field, Reason: validation.Message}}
				writeCheckProblem(w, requestID, "request.validation_failed", fields)
				return
			}
			writeCheckProblem(w, requestID, "system.internal", nil)
			return
		}
		recordSourceTruthGuardrailMetrics(request, result, flags)
		if requireStore && store == nil {
			writeCheckProblem(w, requestID, "audit.write_unavailable", nil)
			return
		}
		if store != nil {
			actorID := ""
			if actorResolver != nil {
				actorID = actorResolver(r)
			}
			event, err := store.RecordCheck(r.Context(), GuardrailCheckEventInput{
				RequestID: requestID,
				ActorID:   actorID,
				Request:   request,
				Response:  result,
				CreatedAt: now().UTC(),
			})
			if err != nil {
				writeCheckProblem(w, requestID, "audit.write_unavailable", nil)
				return
			}
			result.EvidenceRef = event.EventID
		}

		apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
			RequestID:     requestID,
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		})
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(CheckEnvelope{
			Data: result,
			Meta: api.ResponseMeta{
				RequestID:     requestID,
				ServedAt:      now().UTC().Format("2006-01-02T15:04:05.000Z"),
				APIVersion:    apiversioning.DefaultAPIVersion,
				SchemaVersion: apiversioning.DefaultSchemaVersion,
			},
		})
	}
}

func writeCheckProblem(w http.ResponseWriter, requestID string, code string, fields []api.ProblemField) {
	problem := api.NewProblem(code, requestID, fields, nil)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func recordSourceTruthGuardrailMetrics(request CheckRequest, result CheckResponse, flags SourceTruthFlags) {
	labels := map[string]string{
		"guardrail_code": string(result.GuardrailCode),
		"result":         string(result.Result),
		"source_spec":    string(request.SourceSpec),
		"env":            sourceTruthMetricEnvironment(),
	}
	_ = observability.RecordStorefrontMetric("source_truth_guardrail_check_total", labels)
	if result.Result == CheckResultBlocked {
		_ = observability.RecordStorefrontMetric("source_truth_guardrail_block_total", labels)
	}
	recordSourceTruthImportPauseMetric(flags)
}

func recordSourceTruthDiagnosticsMetrics(result string, flags SourceTruthFlags) {
	result = strings.TrimSpace(result)
	if result == "" {
		result = "unknown"
	}
	_ = observability.RecordStorefrontMetric("source_truth_diagnostics_read_total", map[string]string{
		"result": result,
		"env":    sourceTruthMetricEnvironment(),
	})
	recordSourceTruthImportPauseMetric(flags)
}

func recordSourceTruthImportPauseMetric(flags SourceTruthFlags) {
	value := float64(0)
	if flags.ImportEmergencyPause {
		value = 1
	}
	_ = observability.RecordStorefrontGauge("source_truth_import_pause_active", map[string]string{
		"env": sourceTruthMetricEnvironment(),
	}, value)
}

func sourceTruthMetricEnvironment() string {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("ZAPNA_CORE_ENVIRONMENT")))
	if env == "" {
		env = strings.ToLower(strings.TrimSpace(os.Getenv("ZAPNA_ENV")))
	}
	if env == "" {
		return "local"
	}
	for _, r := range env {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return "unknown"
	}
	return env
}
