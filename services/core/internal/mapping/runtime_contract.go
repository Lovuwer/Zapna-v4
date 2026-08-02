package mapping

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/importparser"
)

const (
	MappingProviderJobKind        = "mapping_provider_suggest"
	MappingProviderQueue          = "mapping_provider"
	MappingExpectedVersionBody    = "body.expected_version"

	defaultMappingWorkerLease  = 5 * time.Minute
	defaultMappingEventTimeout = 2 * time.Second
	maxMappingWorkerLease      = 15 * time.Minute
	maxMappingEventTimeout     = 5 * time.Second
	maxMappingRuntimeSecret    = 4096
	maxMappingAllowedModels    = 16
)

type MappingProviderConfig struct {
	Key           ProviderKey
	ModelID       string
	AllowedModels []string
	APIKey        string
	Timeout       time.Duration
}

type MappingRuntimeConfig struct {
	CursorSecret []byte
	Provider     MappingProviderConfig
	WorkerLease  time.Duration
}

func ValidateMappingRuntimeConfig(config MappingRuntimeConfig) error {
	if len(config.CursorSecret) < 32 || len(config.CursorSecret) > maxMappingRuntimeSecret {
		return ErrMappingConfiguration
	}
	if config.WorkerLease < 0 || config.WorkerLease > maxMappingWorkerLease {
		return ErrMappingConfiguration
	}
	return validateMappingProviderConfig(config.Provider)
}

func validateMappingProviderConfig(config MappingProviderConfig) error {
	key := config.Key
	if key == "" {
		key = ProviderNone
	}
	switch key {
	case ProviderNone:
		if config.ModelID != "" || len(config.AllowedModels) != 0 ||
			config.APIKey != "" || config.Timeout != 0 {
			return ErrMappingConfiguration
		}
		return nil
	case ProviderGemini:
		if !validMappingModel(config.ModelID) ||
			len(config.AllowedModels) == 0 ||
			len(config.AllowedModels) > maxMappingAllowedModels ||
			!slices.Contains(config.AllowedModels, config.ModelID) ||
			strings.TrimSpace(config.APIKey) == "" ||
			len(config.APIKey) > maxMappingRuntimeSecret ||
			config.Timeout <= 0 || config.Timeout > 30*time.Second {
			return ErrMappingConfiguration
		}
		for _, model := range config.AllowedModels {
			if !validMappingModel(model) {
				return ErrMappingConfiguration
			}
		}
		return nil
	default:
		// Fake is a test/smoke dependency, never a production runtime setting.
		return ErrMappingConfiguration
	}
}

func NewConfiguredMappingProvider(config MappingProviderConfig) (Provider, error) {
	if err := validateMappingProviderConfig(config); err != nil {
		return nil, err
	}
	if config.Key == "" || config.Key == ProviderNone {
		return nil, nil
	}
	return NewGeminiProvider(GeminiConfig{
		Model:         config.ModelID,
		AllowedModels: append([]string(nil), config.AllowedModels...),
		APIKey:        config.APIKey,
		Timeout:       config.Timeout,
	})
}

type MappingRuntimeDependencies struct {
	Database coredb.Beginner
	Enqueuer MappingProviderEnqueuer
	Recorder MappingEventRecorder
	NewID    func() string
	Now      func() time.Time
}

// MappingRuntime is a product-owned object graph. It deliberately has no
// listener, route, River client, secret source, or shared registry dependency.
type MappingRuntime struct {
	Store      *PostgresMappingStore
	Runs       *RunService
	Reads      *MappingReadService
	Reviews    *ReviewService
	Profiles   *ProfileService
	Provider   Provider
	Worker     *MappingWorker
	JobHandler *MappingJobHandler
	Handlers   *HTTPHandlers
}

func NewMappingRuntime(
	config MappingRuntimeConfig,
	dependencies MappingRuntimeDependencies,
) (*MappingRuntime, error) {
	if err := ValidateMappingRuntimeConfig(config); err != nil ||
		dependencies.Database == nil {
		return nil, ErrMappingConfiguration
	}
	provider, err := NewConfiguredMappingProvider(config.Provider)
	if err != nil {
		return nil, err
	}
	store := NewPostgresMappingStore(dependencies.Database, dependencies.Enqueuer)
	runtime := &MappingRuntime{
		Store: store,
		Runs: NewRunService(RunServiceConfig{
			Persistence: store,
			ProviderKey: configuredProviderKey(config.Provider),
			ModelID:     config.Provider.ModelID,
			NewID:       dependencies.NewID,
			Now:         dependencies.Now,
		}),
		Reads: NewMappingReadService(MappingReadServiceConfig{
			Store: store, CursorSecret: config.CursorSecret, Now: dependencies.Now,
		}),
		Reviews:  NewReviewService(ReviewServiceConfig{Store: store, Now: dependencies.Now}),
		Profiles: NewProfileService(ProfileServiceConfig{Store: store, NewID: dependencies.NewID, Now: dependencies.Now}),
		Provider: provider,
	}
	if provider == nil {
		return runtime, nil
	}
	if dependencies.Enqueuer == nil || dependencies.Recorder == nil {
		return nil, ErrMappingConfiguration
	}
	lease := config.WorkerLease
	if lease == 0 {
		lease = defaultMappingWorkerLease
	}
	runtime.Worker = NewMappingWorker(MappingWorkerConfig{
		Persistence: store, Provider: provider, Now: dependencies.Now, Lease: lease,
	})
	runtime.JobHandler, err = NewMappingJobHandler(MappingJobHandlerConfig{
		Runner: runtime.Worker, ProviderKey: provider.Key(),
		ModelID: config.Provider.ModelID, Recorder: dependencies.Recorder,
		Now: dependencies.Now,
	})
	if err != nil {
		return nil, err
	}
	return runtime, nil
}

func configuredProviderKey(config MappingProviderConfig) ProviderKey {
	if config.Key == "" {
		return ProviderNone
	}
	return config.Key
}

type MappingJobRunner interface {
	ExecuteResult(context.Context, MappingProviderJob) (MappingJobExecution, error)
}

type MappingEventRecorder interface {
	RecordMappingEvent(context.Context, MappingRuntimeEvent)
}

type MappingJobHandlerConfig struct {
	Runner       MappingJobRunner
	ProviderKey  ProviderKey
	ModelID      string
	Recorder     MappingEventRecorder
	EventTimeout time.Duration
	Now          func() time.Time
}

type MappingJobHandler struct {
	config MappingJobHandlerConfig
}

func NewMappingJobHandler(config MappingJobHandlerConfig) (*MappingJobHandler, error) {
	if config.Runner == nil || config.Recorder == nil ||
		(config.ProviderKey != ProviderFake && config.ProviderKey != ProviderGemini) ||
		!validMappingModel(config.ModelID) ||
		config.EventTimeout < 0 || config.EventTimeout > maxMappingEventTimeout {
		return nil, ErrMappingConfiguration
	}
	if config.EventTimeout == 0 {
		config.EventTimeout = defaultMappingEventTimeout
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &MappingJobHandler{config: config}, nil
}

func (handler *MappingJobHandler) Handle(ctx context.Context, job MappingProviderJob) error {
	if handler == nil || ctx == nil || !job.valid() {
		return ErrMappingConfiguration
	}
	startedAt := handler.config.Now().UTC()
	if startedAt.IsZero() {
		return ErrMappingConfiguration
	}
	execution, err := handler.config.Runner.ExecuteResult(ctx, job)
	if !mappingRuntimeProviderOutcomeValid(execution.ProviderOutcome) {
		execution.ProviderOutcome = ProviderOutcomeSuggested
		if err != nil {
			_, execution.ProviderOutcome = providerFailureState(err)
		}
	}
	finishedAt := handler.config.Now().UTC()
	duration := finishedAt.Sub(startedAt)
	if duration < 0 {
		duration = 0
	}
	outcome, retryClass := mappingJobEventOutcome(err)
	event := MappingRuntimeEvent{
		Name: MappingEventProviderJob, ProviderKey: handler.config.ProviderKey,
		ModelID: handler.config.ModelID, MappingRunRef: job.RequestRef,
		DeterministicRulesVersion: DeterministicRulesVersionV1,
		ResponseSchemaVersion:     ResponseSchemaVersionV1,
		ProviderOutcome:           execution.ProviderOutcome,
		Outcome:                   outcome, RetryClass: retryClass, Duration: duration,
	}
	if event.Validate() == nil {
		eventContext, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			handler.config.EventTimeout,
		)
		defer cancel()
		handler.config.Recorder.RecordMappingEvent(eventContext, event)
	}
	return err
}

func mappingJobEventOutcome(err error) (MappingEventOutcome, MappingRetryClass) {
	switch {
	case err == nil:
		return MappingEventOutcomeCompleted, MappingRetryClassNone
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return MappingEventOutcomeCancelled, MappingRetryClassCancelled
	case terminalMappingProviderError(err), errors.Is(err, ErrMappingConfiguration):
		return MappingEventOutcomeRejected, MappingRetryClassPermanent
	default:
		return MappingEventOutcomeRetry, MappingRetryClassTransient
	}
}

type MappingEventName string
type MappingEventOutcome string
type MappingRetryClass string
type MappingMetricName string

const (
	MappingEventProviderJob MappingEventName = "mapping.provider_job"

	MappingEventOutcomeCompleted MappingEventOutcome = "completed"
	MappingEventOutcomeRetry     MappingEventOutcome = "retry"
	MappingEventOutcomeCancelled MappingEventOutcome = "cancelled"
	MappingEventOutcomeRejected  MappingEventOutcome = "rejected"

	MappingRetryClassNone      MappingRetryClass = "none"
	MappingRetryClassTransient MappingRetryClass = "transient"
	MappingRetryClassPermanent MappingRetryClass = "permanent"
	MappingRetryClassCancelled MappingRetryClass = "cancelled"

	MappingMetricProviderJobs    MappingMetricName = "mapping_provider_jobs_total"
	MappingMetricProviderLatency MappingMetricName = "mapping_provider_duration_seconds"
)

// MappingRuntimeEvent contains only bounded, backend-derived identifiers.
// Raw rows, prompts, responses, credentials, tenant/actor IDs, and URLs have no
// representable field.
type MappingRuntimeEvent struct {
	Name                      MappingEventName
	ProviderKey               ProviderKey
	ModelID                   string
	MappingRunRef             string
	DeterministicRulesVersion string
	ResponseSchemaVersion     string
	ProviderOutcome           ProviderOutcome
	Outcome                   MappingEventOutcome
	RetryClass                MappingRetryClass
	Duration                  time.Duration
}

func (event MappingRuntimeEvent) Validate() error {
	runID, ok := strings.CutPrefix(event.MappingRunRef, "mapping_run:")
	if event.Name != MappingEventProviderJob ||
		(event.ProviderKey != ProviderFake && event.ProviderKey != ProviderGemini) ||
		!validMappingModel(event.ModelID) ||
		!ok || !canonicalMappingUUID(runID) ||
		event.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		event.ResponseSchemaVersion != ResponseSchemaVersionV1 ||
		!mappingRuntimeProviderOutcomeValid(event.ProviderOutcome) ||
		!validMappingEventOutcome(event.Outcome) ||
		!validMappingRetryClass(event.RetryClass) ||
		event.Duration < 0 || event.Duration > 30*time.Minute {
		return ErrMappingConfiguration
	}
	return nil
}

func mappingRuntimeProviderOutcomeValid(outcome ProviderOutcome) bool {
	return outcome == ProviderOutcomeSuggested ||
		outcome == ProviderOutcomeUnavailable ||
		outcome == ProviderOutcomeRejected ||
		outcome == ProviderOutcomeTimedOut
}

type MappingMetric struct {
	Name        MappingMetricName
	ProviderKey ProviderKey
	Outcome     MappingEventOutcome
	RetryClass  MappingRetryClass
}

func (metric MappingMetric) Validate() error {
	if (metric.Name != MappingMetricProviderJobs &&
		metric.Name != MappingMetricProviderLatency) ||
		(metric.ProviderKey != ProviderFake && metric.ProviderKey != ProviderGemini) ||
		!validMappingEventOutcome(metric.Outcome) ||
		!validMappingRetryClass(metric.RetryClass) {
		return ErrMappingConfiguration
	}
	return nil
}

func validMappingEventOutcome(value MappingEventOutcome) bool {
	return value == MappingEventOutcomeCompleted ||
		value == MappingEventOutcomeRetry ||
		value == MappingEventOutcomeCancelled ||
		value == MappingEventOutcomeRejected
}

func validMappingRetryClass(value MappingRetryClass) bool {
	return value == MappingRetryClassNone ||
		value == MappingRetryClassTransient ||
		value == MappingRetryClassPermanent ||
		value == MappingRetryClassCancelled
}

type MappingListener string

const (
	MappingListenerPublic   MappingListener = "public"
	MappingListenerInternal MappingListener = "internal"
)

type MappingOperationHandoff struct {
	OperationID         string
	HandlerMethod       string
	Method              string
	Path                string
	PathParameters      []string
	Capability          string
	ObjectPredicate     string
	Listener            MappingListener
	ProtectedAction     string
	IdempotencyRequired bool
	IdempotencyScope    string
	ExpectedVersion     string
	Pagination          *MappingPaginationHandoff
	Guards              []GuardKey
}

type MappingPaginationHandoff struct {
	CursorFields    []string
	FilterFields    []string
	RunVersionBound bool
	DefaultLimit    int
	MaxLimit        int
}

type MappingJobHandoff struct {
	Kind         string
	Queue        string
	ServiceActor string
	PayloadType  string
}

type MappingDependencyHandoff struct {
	OperationID     string
	Path            string
	Capability      string
	ObjectPredicate string
	Listener        MappingListener
}

type MappingHandoffContract struct {
	Operations           []MappingOperationHandoff
	InternalDependencies []MappingDependencyHandoff
	Guards               []GuardKey
	Problems             []string
	Job                  MappingJobHandoff
}

func MappingProductHandoff() MappingHandoffContract {
	operations := []MappingOperationHandoff{
		mappingOperation("createMappingRun", http.MethodPost, "/v1/mapping/runs", authz.CapabilityMappingRunCreate, true, GuardSuggestionsEnabled, GuardEmergencyStop),
		mappingOperation("getMappingRun", http.MethodGet, "/v1/mapping/runs/{mapping_run_id}", authz.CapabilityMappingRunRead, false),
		mappingOperation("listMappingSuggestions", http.MethodGet, "/v1/mapping/runs/{mapping_run_id}/suggestions", authz.CapabilityMappingRunRead, false),
		mappingOperation("reviewMappingSuggestion", http.MethodPost, "/v1/mapping/suggestions/{suggestion_id}/decision", authz.CapabilityMappingSuggestionReview, true),
		mappingOperation("createMappingProfile", http.MethodPost, "/v1/mapping/runs/{mapping_run_id}/profiles", authz.CapabilityMappingProfileCreate, true),
		mappingProtectedOperation("activateMappingProfile", "/v1/mapping/profiles/{mapping_profile_id}/activate", authz.CapabilityMappingProfileActivate, authstepup.StepUpActionMappingProfileActivate, GuardProfileActivation, GuardEmergencyStop),
		mappingProtectedOperation("revokeMappingProfile", "/v1/mapping/profiles/{mapping_profile_id}/revoke", authz.CapabilityMappingProfileRevoke, authstepup.StepUpActionMappingProfileRevoke),
		mappingOperation("getMappingProfile", http.MethodGet, "/v1/mapping/profiles/{mapping_profile_id}", authz.CapabilityMappingProfileRead, false),
		{
			OperationID: "internalGetMappingRun", HandlerMethod: "InternalWorkerRun",
			Method: http.MethodGet, Path: "/v1/internal/mapping/runs/{mapping_run_id}",
			PathParameters:  []string{"mapping_run_id"},
			Capability:      authz.CapabilityMappingRunRead,
			ObjectPredicate: authz.PredicateServiceTenantScope,
			Listener:        MappingListenerInternal,
		},
		{
			OperationID: "internalGetMappingProfile", HandlerMethod: "InternalProfile",
			Method: http.MethodGet, Path: "/v1/internal/mapping/profiles/{mapping_profile_id}",
			PathParameters:  []string{"mapping_profile_id"},
			Capability:      authz.CapabilityMappingProfileRead,
			ObjectPredicate: authz.PredicateServiceTenantScope,
			Listener:        MappingListenerInternal,
		},
	}
	for index := range operations {
		operations[index] = mappingOperationIntegrationMetadata(operations[index])
	}
	return MappingHandoffContract{
		Operations: operations,
		InternalDependencies: []MappingDependencyHandoff{{
			OperationID:     "getImportParseRunSample",
			Path:            "/v1/internal/imports/parse-runs/{parse_run_id}/sample",
			Capability:      authz.CapabilityImportParserMappingSampleRead,
			ObjectPredicate: authz.PredicateServiceTenantScope,
			Listener:        MappingListenerInternal,
		}},
		Guards: []GuardKey{
			GuardSuggestionsEnabled, GuardGeminiEnabled,
			GuardProfileActivation, GuardEmergencyStop,
		},
		Problems: []string{
			"mapping.parse_run_not_staged", "mapping.provider_disabled",
			"mapping.provider_unavailable", "mapping.structured_output_invalid",
			"mapping.prompt_injection_detected", "mapping.target_field_not_allowed",
			"mapping.required_field_missing", "mapping.approval_required",
			"mapping.feature_disabled",
			"request.validation_failed", "auth.capability_denied",
			"auth.step_up_proof_invalid", "object.not_found",
			"idempotency.key_missing", "idempotency.in_progress",
			"idempotency.key_reuse", "mapping.stale_version",
			"system.dependency_unready", "system.internal",
		},
		Job: MappingJobHandoff{
			Kind: MappingProviderJobKind, Queue: MappingProviderQueue,
			ServiceActor: MappingWorkerActor, PayloadType: "mapping.MappingProviderJob",
		},
	}
}

func mappingOperation(
	operationID string,
	method string,
	path string,
	capability string,
	idempotencyRequired bool,
	guards ...GuardKey,
) MappingOperationHandoff {
	return MappingOperationHandoff{
		OperationID: operationID, HandlerMethod: mappingHandlerMethod(operationID),
		Method: method, Path: path, PathParameters: mappingPathParameters(path),
		Capability:          capability,
		ObjectPredicate:     authz.PredicateOperatorTenantMembership,
		Listener:            MappingListenerPublic,
		IdempotencyRequired: idempotencyRequired,
		Guards:              append([]GuardKey(nil), guards...),
	}
}

func mappingHandlerMethod(operationID string) string {
	switch operationID {
	case "createMappingRun":
		return "CreateRun"
	case "getMappingRun":
		return "ReadRun"
	case "listMappingSuggestions":
		return "ListSuggestions"
	case "reviewMappingSuggestion":
		return "DecideSuggestion"
	case "createMappingProfile":
		return "CreateProfile"
	case "activateMappingProfile":
		return "ActivateProfile"
	case "revokeMappingProfile":
		return "RevokeProfile"
	case "getMappingProfile":
		return "ReadProfile"
	default:
		return ""
	}
}

func mappingPathParameters(path string) []string {
	parameters := make([]string, 0, 1)
	for _, parameter := range []string{"mapping_run_id", "suggestion_id", "mapping_profile_id"} {
		if strings.Contains(path, "{"+parameter+"}") {
			parameters = append(parameters, parameter)
		}
	}
	return parameters
}

func mappingProtectedOperation(
	operationID string,
	path string,
	capability string,
	action string,
	guards ...GuardKey,
) MappingOperationHandoff {
	operation := mappingOperation(
		operationID, http.MethodPost, path, capability, true,
		guards...,
	)
	operation.ProtectedAction = action
	return operation
}

func mappingOperationIntegrationMetadata(
	operation MappingOperationHandoff,
) MappingOperationHandoff {
	switch operation.OperationID {
	case "createMappingRun":
		operation.IdempotencyScope = MappingCreateIdempotencyScope
	case "reviewMappingSuggestion":
		operation.IdempotencyScope = MappingDecisionIdempotencyScope
		operation.ExpectedVersion = MappingExpectedVersionBody
	case "createMappingProfile":
		operation.IdempotencyScope = MappingProfileCreateIdempotencyScope
	case "activateMappingProfile":
		operation.IdempotencyScope = MappingProfileActivateIdempotencyScope
		operation.ExpectedVersion = MappingExpectedVersionBody
	case "revokeMappingProfile":
		operation.IdempotencyScope = MappingProfileRevokeIdempotencyScope
		operation.ExpectedVersion = MappingExpectedVersionBody
	case "listMappingSuggestions":
		operation.Pagination = &MappingPaginationHandoff{
			CursorFields: []string{
				"source_kind", "source_column_index",
				"staged_row_id", "suggestion_id",
			},
			FilterFields: []string{
				"store_id", "outlet_id", "mapping_run_id", "run_version",
			},
			RunVersionBound: true,
			DefaultLimit:    MappingSuggestionDefaultPageSize,
			MaxLimit:        MappingSuggestionMaxPageSize,
		}
	}
	return operation
}

type MappingSmokeHarnessConfig struct {
	Provider Provider
	ModelID  string
	Timeout  time.Duration
	Now      func() time.Time
}

type MappingSmokeHarness struct {
	config MappingSmokeHarnessConfig
}

type MappingSmokeResult struct {
	ProviderKey               ProviderKey
	ModelID                   string
	SuggestionCount           int
	Outcome                   MappingEventOutcome
	SampleDigestPrefix        string
	InputDigestPrefix         string
	DeterministicRulesVersion string
	ResponseSchemaVersion     string
	Duration                  time.Duration
}

func NewMappingSmokeHarness(config MappingSmokeHarnessConfig) (*MappingSmokeHarness, error) {
	if config.Provider == nil ||
		(config.Provider.Key() != ProviderFake && config.Provider.Key() != ProviderGemini) ||
		!validMappingModel(config.ModelID) ||
		config.Timeout <= 0 || config.Timeout > 30*time.Second {
		return nil, ErrMappingConfiguration
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &MappingSmokeHarness{config: config}, nil
}

func (harness *MappingSmokeHarness) Run(ctx context.Context) (MappingSmokeResult, error) {
	if harness == nil || ctx == nil {
		return MappingSmokeResult{}, ErrMappingConfiguration
	}
	input, err := newProviderInput(mappingSyntheticSmokeSample(), TargetFields())
	if err != nil {
		return MappingSmokeResult{}, err
	}
	startedAt := harness.config.Now().UTC()
	runCtx, cancel := context.WithTimeout(ctx, harness.config.Timeout)
	defer cancel()
	suggestions, err := harness.config.Provider.Suggest(runCtx, input)
	duration := harness.config.Now().UTC().Sub(startedAt)
	if duration < 0 {
		duration = 0
	}
	result := MappingSmokeResult{
		ProviderKey: harness.config.Provider.Key(), ModelID: harness.config.ModelID,
		SuggestionCount: len(suggestions), Duration: duration,
		SampleDigestPrefix:        mappingDigestPrefix(input.sampleHash),
		InputDigestPrefix:         mappingDigestPrefix(input.inputSnapshotHash),
		DeterministicRulesVersion: DeterministicRulesVersionV1,
		ResponseSchemaVersion:     ResponseSchemaVersionV1,
	}
	if err != nil {
		result.Outcome, _ = mappingJobEventOutcome(err)
		return result, err
	}
	if _, err := providerResultHashForSample(mappingSyntheticSmokeSample(), suggestions); err != nil {
		result.Outcome = MappingEventOutcomeRejected
		return result, err
	}
	result.Outcome = MappingEventOutcomeCompleted
	return result, nil
}

func mappingSyntheticSmokeSample() importparser.ParseRunSample {
	return importparser.ParseRunSample{
		ParseRunID:        "00000000-0000-4000-8000-000000000035",
		ImportKind:        importparser.ImportKindStockSheet,
		SampleHash:        mappingDigest("mapping-smoke-sample-v1", []byte("synthetic")),
		InputSnapshotHash: mappingDigest("mapping-smoke-input-v1", []byte("synthetic")),
		Rows: []importparser.ScrubbedSampleRow{{
			StagedRowRef: "00000000-0000-4000-8000-000000000133",
			RowHash:      mappingDigest("mapping-smoke-row-v1", []byte("synthetic")),
			Headers: []importparser.SafeDownstreamValue{
				{Name: "source_header", Value: "Name"},
				{Name: "source_header", Value: "Rate"},
				{Name: "source_header", Value: "MRP"},
				{Name: "source_header", Value: "Pack"},
				{Name: "source_header", Value: "Unit"},
			},
			Candidates: []importparser.SafeDownstreamValue{
				{Name: string(importparser.CandidateDisplayName), Value: "Synthetic Tomato"},
				{Name: string(importparser.CandidateCategory), Value: "Synthetic Produce"},
				{Name: string(importparser.CandidatePackSize), Value: "1"},
				{Name: string(importparser.CandidateUnit), Value: "kg"},
			},
		}},
	}
}

func mappingDigestPrefix(value string) string {
	value = strings.TrimPrefix(value, "sha256:")
	if len(value) < 16 {
		return ""
	}
	return "sha256:" + value[:16]
}
