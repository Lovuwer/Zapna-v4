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
		Runner: mappingJobRunnerFunc(func(ctx context.Context, _ MappingProviderJob) error {
			<-ctx.Done()
			cancelled = true
			return ctx.Err()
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

func TestMappingEventAndObservabilityTypesRejectUnsafeOrUnboundedValues(t *testing.T) {
	event := MappingRuntimeEvent{
		Name: MappingEventProviderJob, ProviderKey: ProviderGemini,
		ModelID: "gemini-test", MappingRunRef: "mapping_run:00000000-0000-4000-8000-000000000035",
		DeterministicRulesVersion: DeterministicRulesVersionV1,
		ResponseSchemaVersion:     ResponseSchemaVersionV1,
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
	if internalProfile.HandlerMethod != "InternalActiveProfile" ||
		!slices.Equal(internalProfile.PathParameters, []string{"mapping_profile_id"}) {
		t.Fatalf("internal profile adapter = %#v", internalProfile)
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
		result.Duration < 0 || result.Duration > time.Second {
		t.Fatalf("smoke result = %#v", result)
	}
}

type mappingJobRunnerFunc func(context.Context, MappingProviderJob) error

func (runner mappingJobRunnerFunc) Execute(ctx context.Context, job MappingProviderJob) error {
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
