package mapping

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
)

func TestMappingRuntimeConfigDefaultsProviderOffAndRejectsOpenValues(t *testing.T) {
	valid := MappingRuntimeConfig{
		CursorSecret: []byte(strings.Repeat("c", 32)),
	}
	if err := ValidateMappingRuntimeConfig(valid); err != nil {
		t.Fatalf("default-off config error = %v", err)
	}

	invalid := []MappingRuntimeConfig{
		{CursorSecret: []byte("short")},
		{CursorSecret: []byte(strings.Repeat("c", 32)), Provider: MappingProviderConfig{Key: ProviderKey("open-ended")}},
		{CursorSecret: []byte(strings.Repeat("c", 32)), Provider: MappingProviderConfig{Key: ProviderNone, ModelID: "must-stay-off"}},
		{CursorSecret: []byte(strings.Repeat("c", 32)), Provider: MappingProviderConfig{Key: ProviderFake, ModelID: "fake-v1"}},
		{CursorSecret: []byte(strings.Repeat("c", 32)), Provider: MappingProviderConfig{
			Key: ProviderGemini, ModelID: "gemini-test", AllowedModels: []string{"gemini-test"},
			APIKey: "secret", Timeout: 31 * time.Second,
		}},
	}
	for index, config := range invalid {
		if err := ValidateMappingRuntimeConfig(config); !errors.Is(err, ErrMappingConfiguration) {
			t.Errorf("invalid config %d error = %v", index, err)
		}
	}
}

func TestMappingConstructorBuildsTypedProductRuntimeWithoutRegistration(t *testing.T) {
	runtime, err := NewMappingRuntime(
		MappingRuntimeConfig{CursorSecret: []byte(strings.Repeat("r", 32))},
		MappingRuntimeDependencies{Database: struct{}{}},
	)
	if err != nil {
		t.Fatalf("NewMappingRuntime() error = %v", err)
	}
	if runtime.Store == nil || runtime.Runs == nil || runtime.Reads == nil ||
		runtime.Reviews == nil || runtime.Profiles == nil {
		t.Fatalf("runtime services = %#v", runtime)
	}
	if runtime.Provider != nil || runtime.Worker != nil || runtime.JobHandler != nil {
		t.Fatalf("default-off provider runtime was constructed: %#v", runtime)
	}
	if runtime.Handlers != nil {
		t.Fatal("product constructor must not register or invent HTTP integration dependencies")
	}
}

func TestMappingConstructorBuildsEnabledWorkerWithoutRegisteringIt(t *testing.T) {
	recorder := &mappingEventRecorder{}
	runtime, err := NewMappingRuntime(
		MappingRuntimeConfig{
			CursorSecret: []byte(strings.Repeat("r", 32)),
			Provider: MappingProviderConfig{
				Key: ProviderGemini, ModelID: "gemini-test",
				AllowedModels: []string{"gemini-test"},
				APIKey:        "backend-secret", Timeout: 5 * time.Second,
			},
		},
		MappingRuntimeDependencies{
			Database: struct{}{}, Enqueuer: mappingEnqueuerFunc(func(context.Context, coredb.Tx, MappingProviderJob) error {
				return nil
			}),
			Recorder: recorder,
		},
	)
	if err != nil {
		t.Fatalf("NewMappingRuntime() error = %v", err)
	}
	if runtime.Provider == nil || runtime.Worker == nil || runtime.JobHandler == nil {
		t.Fatalf("enabled runtime = %#v", runtime)
	}
	if runtime.Handlers != nil {
		t.Fatal("enabled product constructor must still leave HTTP registration to the combined lane")
	}
}

func TestMappingProviderConstructorIsClosedAndBackendOwned(t *testing.T) {
	if provider, err := NewConfiguredMappingProvider(MappingProviderConfig{}); err != nil || provider != nil {
		t.Fatalf("default provider = %#v, %v", provider, err)
	}
	provider, err := NewConfiguredMappingProvider(MappingProviderConfig{
		Key: ProviderGemini, ModelID: "gemini-test", AllowedModels: []string{"gemini-test"},
		APIKey: "backend-secret", Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("gemini constructor error = %v", err)
	}
	if provider == nil || provider.Key() != ProviderGemini {
		t.Fatalf("provider = %#v", provider)
	}
}

func TestMappingJobHandlerPropagatesCancellationAndRecordsSafeEvent(t *testing.T) {
	cancelled := false
	recorder := &mappingEventRecorder{}
	handler, err := NewMappingJobHandler(MappingJobHandlerConfig{
		Runner: mappingJobRunnerFunc(func(ctx context.Context, _ MappingProviderJob) (MappingJobExecution, error) {
			<-ctx.Done()
			cancelled = true
			return MappingJobExecution{}, ctx.Err()
		}),
		ProviderKey: ProviderGemini,
		ModelID:     "gemini-test",
		Recorder:    recorder,
		Now:         monotonicMappingClock(),
	})
	if err != nil {
		t.Fatalf("NewMappingJobHandler() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = handler.Handle(ctx, validMappingProviderJob())
	if !errors.Is(err, context.Canceled) || !cancelled {
		t.Fatalf("Handle() error/cancellation = %v/%v", err, cancelled)
	}
	if len(recorder.events) != 1 {
		t.Fatalf("events = %#v", recorder.events)
	}
	if recorder.contextErrors[0] != nil {
		t.Fatalf("event context error = %v", recorder.contextErrors[0])
	}
	event := recorder.events[0]
	if event.Outcome != MappingEventOutcomeCancelled ||
		event.RetryClass != MappingRetryClassCancelled ||
		event.ProviderOutcome != ProviderOutcomeUnavailable ||
		event.MappingRunRef != "mapping_run:00000000-0000-4000-8000-000000000035" ||
		event.ProviderKey != ProviderGemini ||
		event.ModelID != "gemini-test" ||
		event.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		event.ResponseSchemaVersion != ResponseSchemaVersionV1 {
		t.Fatalf("safe event = %#v", event)
	}
	if err := event.Validate(); err != nil {
		t.Fatalf("event validation error = %v", err)
	}
}

func TestMappingEventRecordingUsesUncancelledBoundedContext(t *testing.T) {
	recorder := &blockingMappingEventRecorder{}
	handler, err := NewMappingJobHandler(MappingJobHandlerConfig{
		Runner: mappingJobRunnerFunc(func(context.Context, MappingProviderJob) (MappingJobExecution, error) {
			return MappingJobExecution{ProviderOutcome: ProviderOutcomeSuggested}, nil
		}),
		ProviderKey: ProviderGemini, ModelID: "gemini-test",
		Recorder: recorder, EventTimeout: 10 * time.Millisecond,
		Now: monotonicMappingClock(),
	})
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	if err := handler.Handle(context.Background(), validMappingProviderJob()); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed < 10*time.Millisecond || elapsed > time.Second {
		t.Fatalf("bounded recorder elapsed = %v", elapsed)
	}
	if !errors.Is(recorder.contextError, context.DeadlineExceeded) {
		t.Fatalf("recorder context error = %v", recorder.contextError)
	}
}

func TestMappingJobEventRecordsDurableTerminalProviderOutcomeWithoutRetry(t *testing.T) {
	for _, outcome := range []ProviderOutcome{
		ProviderOutcomeRejected,
		ProviderOutcomeTimedOut,
		ProviderOutcomeUnavailable,
	} {
		t.Run(string(outcome), func(t *testing.T) {
			recorder := &mappingEventRecorder{}
			handler, err := NewMappingJobHandler(MappingJobHandlerConfig{
				Runner: mappingJobRunnerFunc(func(context.Context, MappingProviderJob) (MappingJobExecution, error) {
					return MappingJobExecution{ProviderOutcome: outcome}, nil
				}),
				ProviderKey: ProviderGemini, ModelID: "gemini-test",
				Recorder: recorder, Now: monotonicMappingClock(),
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := handler.Handle(context.Background(), validMappingProviderJob()); err != nil {
				t.Fatalf("durably persisted terminal outcome retried: %v", err)
			}
			event := recorder.events[0]
			if event.ProviderOutcome != outcome ||
				event.Outcome != MappingEventOutcomeCompleted ||
				event.RetryClass != MappingRetryClassNone {
				t.Fatalf("terminal event = %#v", event)
			}
		})
	}
}

func TestMappingEventAndObservabilityTypesRejectUnsafeOrUnboundedValues(t *testing.T) {
	event := MappingRuntimeEvent{
		Name: MappingEventProviderJob, ProviderKey: ProviderGemini,
		ModelID: "gemini-test", MappingRunRef: "mapping_run:00000000-0000-4000-8000-000000000035",
		DeterministicRulesVersion: DeterministicRulesVersionV1,
		ResponseSchemaVersion:     ResponseSchemaVersionV1,
		ProviderOutcome:           ProviderOutcomeSuggested,
		Outcome:                   MappingEventOutcomeCompleted,
		RetryClass:                MappingRetryClassNone,
		Duration:                  time.Second,
	}
	if err := event.Validate(); err != nil {
		t.Fatalf("valid event error = %v", err)
	}
	event.MappingRunRef = "mapping_run:customer@example.com"
	if err := event.Validate(); !errors.Is(err, ErrMappingConfiguration) {
		t.Fatalf("unsafe event error = %v", err)
	}
	event.MappingRunRef = "mapping_run:00000000-0000-4000-8000-000000000035"
	event.ProviderOutcome = ProviderOutcomeNotRequested
	if err := event.Validate(); !errors.Is(err, ErrMappingConfiguration) {
		t.Fatalf("non-execution provider outcome error = %v", err)
	}

	metric := MappingMetric{
		Name: MappingMetricProviderJobs, ProviderKey: ProviderGemini,
		Outcome: MappingEventOutcomeCompleted, RetryClass: MappingRetryClassNone,
	}
	if err := metric.Validate(); err != nil {
		t.Fatalf("valid metric error = %v", err)
	}
	metric.Name = MappingMetricName("mapping_free_form")
	if err := metric.Validate(); !errors.Is(err, ErrMappingConfiguration) {
		t.Fatalf("open metric error = %v", err)
	}
}

func TestMappingConfigHandoffCarriesClosedIntegrationMetadata(t *testing.T) {
	contract := MappingProductHandoff()
	if contract.Job.Kind != MappingProviderJobKind ||
		contract.Job.Queue != MappingProviderQueue ||
		contract.Job.ServiceActor != MappingWorkerActor {
		t.Fatalf("job metadata = %#v", contract.Job)
	}
	for _, guard := range []GuardKey{
		GuardSuggestionsEnabled, GuardGeminiEnabled,
		GuardProfileActivation, GuardEmergencyStop,
	} {
		if !slices.Contains(contract.Guards, guard) {
			t.Errorf("missing guard %q", guard)
		}
	}
	assertMappingOperation := func(path, capability, predicate string, listener MappingListener) MappingOperationHandoff {
		t.Helper()
		for _, operation := range contract.Operations {
			if operation.Path == path {
				if operation.Capability != capability ||
					operation.ObjectPredicate != predicate ||
					operation.Listener != listener {
					t.Fatalf("%s metadata = %#v", path, operation)
				}
				return operation
			}
		}
		t.Fatalf("missing operation %s", path)
		return MappingOperationHandoff{}
	}
	assertMappingOperation(
		"/v1/mapping/runs/{mapping_run_id}/suggestions",
		authz.CapabilityMappingRunRead,
		authz.PredicateOperatorTenantMembership,
		MappingListenerPublic,
	)
	activate := assertMappingOperation(
		"/v1/mapping/profiles/{mapping_profile_id}/activate",
		authz.CapabilityMappingProfileActivate,
		authz.PredicateOperatorTenantMembership,
		MappingListenerPublic,
	)
	if activate.ProtectedAction != authstepup.StepUpActionMappingProfileActivate {
		t.Fatalf("activate action = %q", activate.ProtectedAction)
	}
	createProfile := assertMappingOperation(
		"/v1/mapping/runs/{mapping_run_id}/profiles",
		authz.CapabilityMappingProfileCreate,
		authz.PredicateOperatorTenantMembership,
		MappingListenerPublic,
	)
	if createProfile.HandlerMethod != "CreateProfile" ||
		!slices.Equal(createProfile.PathParameters, []string{"mapping_run_id"}) {
		t.Fatalf("create profile adapter = %#v", createProfile)
	}
	internalProfile := assertMappingOperation(
		"/v1/internal/mapping/profiles/{mapping_profile_id}",
		authz.CapabilityMappingProfileRead,
		authz.PredicateServiceTenantScope,
		MappingListenerInternal,
	)
	if internalProfile.HandlerMethod != "InternalProfile" ||
		!slices.Equal(internalProfile.PathParameters, []string{"mapping_profile_id"}) {
		t.Fatalf("internal profile adapter = %#v", internalProfile)
	}
	publicProfile := assertMappingOperation(
		"/v1/mapping/profiles/{mapping_profile_id}",
		authz.CapabilityMappingProfileRead,
		authz.PredicateOperatorTenantMembership,
		MappingListenerPublic,
	)
	if publicProfile.OperationID != "getMappingProfile" ||
		publicProfile.HandlerMethod != "ReadProfile" ||
		!slices.Equal(publicProfile.PathParameters, []string{"mapping_profile_id"}) ||
		publicProfile.IdempotencyRequired || len(publicProfile.Guards) != 0 {
		t.Fatalf("public profile read adapter = %#v", publicProfile)
	}
	expectedHandlers := map[string]string{
		"createMappingRun":          "CreateRun",
		"getMappingRun":             "ReadRun",
		"listMappingSuggestions":    "ListSuggestions",
		"reviewMappingSuggestion":   "DecideSuggestion",
		"createMappingProfile":      "CreateProfile",
		"activateMappingProfile":    "ActivateProfile",
		"revokeMappingProfile":      "RevokeProfile",
		"getMappingProfile":         "ReadProfile",
		"internalGetMappingRun":     "InternalWorkerRun",
		"internalGetMappingProfile": "InternalProfile",
	}
	for _, operation := range contract.Operations {
		if operation.HandlerMethod != expectedHandlers[operation.OperationID] {
			t.Fatalf("%s handler = %q", operation.OperationID, operation.HandlerMethod)
		}
		delete(expectedHandlers, operation.OperationID)
	}
	if len(expectedHandlers) != 0 {
		t.Fatalf("missing handlers = %#v", expectedHandlers)
	}
	metadata := make(map[string]MappingOperationHandoff, len(contract.Operations))
	for _, operation := range contract.Operations {
		metadata[operation.OperationID] = operation
	}
	if metadata["createMappingRun"].IdempotencyScope != MappingCreateIdempotencyScope ||
		metadata["reviewMappingSuggestion"].IdempotencyScope != MappingDecisionIdempotencyScope ||
		metadata["createMappingProfile"].IdempotencyScope != MappingProfileCreateIdempotencyScope ||
		metadata["activateMappingProfile"].IdempotencyScope != MappingProfileActivateIdempotencyScope ||
		metadata["revokeMappingProfile"].IdempotencyScope != MappingProfileRevokeIdempotencyScope {
		t.Fatalf("idempotency metadata = %#v", metadata)
	}
	for _, operationID := range []string{
		"reviewMappingSuggestion", "activateMappingProfile", "revokeMappingProfile",
	} {
		if metadata[operationID].ExpectedVersion != MappingExpectedVersionBody {
			t.Fatalf("%s expected version = %q", operationID, metadata[operationID].ExpectedVersion)
		}
	}
	pagination := metadata["listMappingSuggestions"].Pagination
	if pagination == nil ||
		!slices.Equal(pagination.CursorFields, []string{
			"source_kind", "source_column_index", "staged_row_id", "suggestion_id",
		}) ||
		!slices.Equal(pagination.FilterFields, []string{
			"store_id", "outlet_id", "mapping_run_id", "run_version",
		}) ||
		!pagination.RunVersionBound ||
		pagination.DefaultLimit != 25 || pagination.MaxLimit != 100 {
		t.Fatalf("pagination metadata = %#v", pagination)
	}
	if len(metadata["revokeMappingProfile"].Guards) != 0 {
		t.Fatalf("revoke must remain available for recovery: %#v", metadata["revokeMappingProfile"].Guards)
	}
	for _, operation := range contract.Operations {
		if operation.Path == "/v1/mapping/profiles/active" ||
			operation.Path == "/internal/v1/mapping/profiles/active" {
			t.Fatalf("invented active-profile route = %#v", operation)
		}
	}
	if slices.Contains(contract.Problems, "provider.raw_response") ||
		!slices.Contains(contract.Problems, "mapping.feature_disabled") ||
		!slices.Contains(contract.Problems, "mapping.provider_disabled") ||
		!slices.Contains(contract.Problems, "mapping.provider_unavailable") ||
		!slices.Contains(contract.Problems, "mapping.structured_output_invalid") ||
		!slices.Contains(contract.Problems, "mapping.prompt_injection_detected") ||
		!slices.Contains(contract.Problems, "mapping.target_field_not_allowed") {
		t.Fatalf("closed problems = %#v", contract.Problems)
	}
}

func TestMappingSmokeHarnessUsesBoundedSyntheticFixture(t *testing.T) {
	harness, err := NewMappingSmokeHarness(MappingSmokeHarnessConfig{
		Provider: FakeProvider{Mode: FakeProviderSuccess, Raw: []byte(
			`{"schema_version":"v2-035-mapping-output-v1","suggestions":[` +
				`{"type":"column_mapping","source_ref":"column:1","target":"display_name","suggested_value":"","confidence":95,"reason_code":"provider_header_match_v1"}]}`,
		)},
		ModelID: "fake-v1",
		Timeout: 100 * time.Millisecond,
		Now:     monotonicMappingClock(),
	})
	if err != nil {
		t.Fatalf("NewMappingSmokeHarness() error = %v", err)
	}
	result, err := harness.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.ProviderKey != ProviderFake || result.ModelID != "fake-v1" ||
		result.SuggestionCount != 1 || result.Outcome != MappingEventOutcomeCompleted ||
		!strings.HasPrefix(result.SampleDigestPrefix, "sha256:") ||
		len(result.SampleDigestPrefix) != len("sha256:")+16 ||
		!strings.HasPrefix(result.InputDigestPrefix, "sha256:") ||
		len(result.InputDigestPrefix) != len("sha256:")+16 ||
		result.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		result.ResponseSchemaVersion != ResponseSchemaVersionV1 ||
		result.Duration < 0 || result.Duration > time.Second {
		t.Fatalf("smoke result = %#v", result)
	}
}

func TestMappingSmokeHarnessReportsClosedFailureOutcomes(t *testing.T) {
	tests := []struct {
		name     string
		provider Provider
		context  func() context.Context
		want     MappingEventOutcome
	}{
		{
			name: "unavailable", provider: FakeProvider{Mode: FakeProviderUnavailable},
			context: context.Background, want: MappingEventOutcomeRejected,
		},
		{
			name: "timeout", provider: FakeProvider{Mode: FakeProviderTimeout},
			context: context.Background, want: MappingEventOutcomeRejected,
		},
		{
			name: "cancelled", provider: mappingSmokeProviderFunc(
				func(ctx context.Context, _ ProviderInput) ([]Suggestion, error) {
					return nil, ctx.Err()
				},
			),
			context: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			want: MappingEventOutcomeCancelled,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			harness, err := NewMappingSmokeHarness(MappingSmokeHarnessConfig{
				Provider: test.provider, ModelID: "fake-v1",
				Timeout: 10 * time.Millisecond, Now: monotonicMappingClock(),
			})
			if err != nil {
				t.Fatal(err)
			}
			result, err := harness.Run(test.context())
			if err == nil || result.Outcome != test.want ||
				result.SampleDigestPrefix == "" || result.InputDigestPrefix == "" ||
				result.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
				result.ResponseSchemaVersion != ResponseSchemaVersionV1 {
				t.Fatalf("failure result=%#v err=%v", result, err)
			}
		})
	}
}

type mappingSmokeProviderFunc func(context.Context, ProviderInput) ([]Suggestion, error)

func (mappingSmokeProviderFunc) Key() ProviderKey {
	return ProviderFake
}

func (provider mappingSmokeProviderFunc) Suggest(
	ctx context.Context,
	input ProviderInput,
) ([]Suggestion, error) {
	return provider(ctx, input)
}

type mappingJobRunnerFunc func(context.Context, MappingProviderJob) (MappingJobExecution, error)

func (runner mappingJobRunnerFunc) ExecuteResult(ctx context.Context, job MappingProviderJob) (MappingJobExecution, error) {
	return runner(ctx, job)
}

type mappingEnqueuerFunc func(context.Context, coredb.Tx, MappingProviderJob) error

func (enqueue mappingEnqueuerFunc) EnqueueMappingProviderTx(
	ctx context.Context,
	tx coredb.Tx,
	job MappingProviderJob,
) error {
	return enqueue(ctx, tx, job)
}

type mappingEventRecorder struct {
	events        []MappingRuntimeEvent
	contextErrors []error
}

func (recorder *mappingEventRecorder) RecordMappingEvent(ctx context.Context, event MappingRuntimeEvent) {
	recorder.events = append(recorder.events, event)
	recorder.contextErrors = append(recorder.contextErrors, ctx.Err())
}

type blockingMappingEventRecorder struct {
	contextError error
}

func (recorder *blockingMappingEventRecorder) RecordMappingEvent(
	ctx context.Context,
	_ MappingRuntimeEvent,
) {
	<-ctx.Done()
	recorder.contextError = ctx.Err()
}

func validMappingProviderJob() MappingProviderJob {
	runID := "00000000-0000-4000-8000-000000000035"
	return MappingProviderJob{
		MappingRunID:   runID,
		RequestRef:     "mapping_run:" + runID,
		IdempotencyRef: mappingDigest("mapping-provider-job-v1", []byte(runID)),
	}
}

func monotonicMappingClock() func() time.Time {
	values := []time.Time{
		time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 8, 1, 0, 0, 0, int(time.Millisecond), time.UTC),
	}
	index := 0
	return func() time.Time {
		value := values[min(index, len(values)-1)]
		index++
		return value
	}
}
