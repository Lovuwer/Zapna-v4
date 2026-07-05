package apiversioning

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestEASRolloutDecisionValidatesStateEvidenceAndApproval(t *testing.T) {
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000501",
		App:               "rider",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "1.2.3",
		NativeVersion:     "4.5.6",
		CurrentState:      EASRolloutStateStagingPublished,
		CurrentPercentage: 0,
		ExpectedVersion:   7,
	}
	decision := validEASRolloutDecision()

	if err := ValidateEASRolloutDecision(record, decision); err != nil {
		t.Fatalf("ValidateEASRolloutDecision valid start = %v", err)
	}

	mismatchedRuntime := decision
	mismatchedRuntime.Evidence.ProductionRuntimeVersion = "1.2.4"
	if err := ValidateEASRolloutDecision(record, mismatchedRuntime); !errors.Is(err, ErrEASRolloutMissingEvidence) {
		t.Fatalf("runtime mismatch error = %v, want ErrEASRolloutMissingEvidence", err)
	}

	missingApproval := decision
	missingApproval.ApprovedByActorID = ""
	if err := ValidateEASRolloutDecision(record, missingApproval); !errors.Is(err, ErrEASRolloutMissingApproval) {
		t.Fatalf("missing approval error = %v, want ErrEASRolloutMissingApproval", err)
	}
}

func TestEASRolloutDecisionRejectsInvalidTransitionRollbackAndUngatedIncrease(t *testing.T) {
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000502",
		App:               "customer",
		Platform:          "ios",
		Channel:           "production",
		RuntimeVersion:    "2.0.0",
		NativeVersion:     "5.0.0",
		CurrentState:      EASRolloutStateProductionStarted,
		CurrentPercentage: 10,
		ExpectedVersion:   3,
	}

	invalidTransition := validEASRolloutDecision()
	invalidTransition.RolloutID = record.RolloutID
	invalidTransition.Decision = EASRolloutDecisionPublishStaging
	invalidTransition.FromState = EASRolloutStateProductionStarted
	invalidTransition.ToState = EASRolloutStateStagingPublished
	invalidTransition.FromPercentage = nil
	invalidTransition.ToPercentage = nil
	if err := ValidateEASRolloutDecision(record, invalidTransition); !errors.Is(err, ErrInvalidEASRolloutTransition) {
		t.Fatalf("invalid transition error = %v, want ErrInvalidEASRolloutTransition", err)
	}

	increaseWithoutMonitor := validEASRolloutDecision()
	increaseWithoutMonitor.RolloutID = record.RolloutID
	increaseWithoutMonitor.Decision = EASRolloutDecisionIncreaseRollout
	increaseWithoutMonitor.FromState = EASRolloutStateProductionStarted
	increaseWithoutMonitor.ToState = EASRolloutStateProductionIncreased
	increaseWithoutMonitor.FromPercentage = intPtr(10)
	increaseWithoutMonitor.ToPercentage = intPtr(25)
	increaseWithoutMonitor.Evidence = EASRolloutEvidence{
		MetricsWindowStart: time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC),
		MetricsWindowEnd:   time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC),
		SupportNote:        "No spike observed.",
		EASArtifactURL:     "https://expo.dev/accounts/zapna/projects/customer/updates/easupd_123",
	}
	if err := ValidateEASRolloutDecision(record, increaseWithoutMonitor); !errors.Is(err, ErrEASRolloutMissingEvidence) {
		t.Fatalf("increase without monitor evidence error = %v, want ErrEASRolloutMissingEvidence", err)
	}

	increaseWithFailingMetrics := validEASRolloutDecision()
	increaseWithFailingMetrics.RolloutID = record.RolloutID
	increaseWithFailingMetrics.Decision = EASRolloutDecisionIncreaseRollout
	increaseWithFailingMetrics.FromState = EASRolloutStateProductionStarted
	increaseWithFailingMetrics.ToState = EASRolloutStateProductionIncreased
	increaseWithFailingMetrics.FromPercentage = intPtr(10)
	increaseWithFailingMetrics.ToPercentage = intPtr(25)
	increaseWithFailingMetrics.Evidence = validEASRolloutEvidence()
	increaseWithFailingMetrics.Evidence.CrashFreeSessionsPercent = 99.7
	if err := ValidateEASRolloutDecision(record, increaseWithFailingMetrics); !errors.Is(err, ErrEASRolloutMissingEvidence) {
		t.Fatalf("increase with failing metrics error = %v, want ErrEASRolloutMissingEvidence", err)
	}

	rollbackWithoutArtifact := validEASRolloutDecision()
	rollbackWithoutArtifact.RolloutID = record.RolloutID
	rollbackWithoutArtifact.Decision = EASRolloutDecisionRevertUpdate
	rollbackWithoutArtifact.FromState = EASRolloutStateProductionStarted
	rollbackWithoutArtifact.ToState = EASRolloutStateReverted
	rollbackWithoutArtifact.FromPercentage = intPtr(10)
	rollbackWithoutArtifact.ToPercentage = intPtr(10)
	rollbackWithoutArtifact.RollbackArtifactID = ""
	rollbackWithoutArtifact.Evidence.RollbackArtifactURL = ""
	if err := ValidateEASRolloutDecision(record, rollbackWithoutArtifact); !errors.Is(err, ErrEASRolloutMissingEvidence) {
		t.Fatalf("rollback without artifact error = %v, want ErrEASRolloutMissingEvidence", err)
	}
}

func TestEASRolloutDecisionAcceptsRollbackRepublishAndBinaryRollbackEvidence(t *testing.T) {
	republishRecord := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000503",
		App:               "picker",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "3.0.0",
		NativeVersion:     "6.0.0",
		CurrentState:      EASRolloutStateReverted,
		CurrentPercentage: 10,
		ExpectedVersion:   4,
	}
	republish := validEASRolloutDecision()
	republish.RolloutID = republishRecord.RolloutID
	republish.Decision = EASRolloutDecisionRepublishPrevious
	republish.FromState = EASRolloutStateReverted
	republish.ToState = EASRolloutStateProductionStarted
	republish.FromPercentage = intPtr(10)
	republish.ToPercentage = intPtr(10)
	republish.RollbackArtifactID = "easrollback_previous_123"
	republish.Evidence = validEASRolloutEvidence()
	republish.Evidence.RollbackArtifactURL = "https://expo.dev/accounts/zapna/projects/picker/updates/easrollback_previous_123"
	if err := ValidateEASRolloutDecision(republishRecord, republish); err != nil {
		t.Fatalf("republish previous evidence error = %v", err)
	}

	binaryRecord := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000504",
		App:               "customer",
		Platform:          "ios",
		Channel:           "production",
		RuntimeVersion:    "4.0.0",
		NativeVersion:     "7.0.0",
		CurrentState:      EASRolloutStateProductionActive,
		CurrentPercentage: 100,
		ExpectedVersion:   5,
	}
	binaryRollback := validEASRolloutDecision()
	binaryRollback.RolloutID = binaryRecord.RolloutID
	binaryRollback.Decision = EASRolloutDecisionRollbackBinary
	binaryRollback.FromState = EASRolloutStateProductionActive
	binaryRollback.ToState = EASRolloutStateRolledBack
	binaryRollback.FromPercentage = intPtr(100)
	binaryRollback.ToPercentage = intPtr(0)
	binaryRollback.EASUpdateGroupID = "easupd_current_customer_ios"
	binaryRollback.RollbackArtifactID = "storehalt_customer_ios_700"
	binaryRollback.Evidence = validEASRolloutEvidence()
	binaryRollback.Evidence.RollbackArtifactURL = "https://expo.dev/accounts/zapna/projects/customer/builds/storehalt_customer_ios_700"
	if err := ValidateEASRolloutDecision(binaryRecord, binaryRollback); err != nil {
		t.Fatalf("binary rollback evidence error = %v", err)
	}
}

func TestEASRolloutDecisionAcceptsFreezeAndActivationEvidence(t *testing.T) {
	freezeRecord := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000505",
		App:               "rider",
		Platform:          "ios",
		Channel:           "production",
		RuntimeVersion:    "5.0.0",
		NativeVersion:     "8.0.0",
		CurrentState:      EASRolloutStateProductionIncreased,
		CurrentPercentage: 25,
		ExpectedVersion:   6,
	}
	freeze := validEASRolloutDecision()
	freeze.RolloutID = freezeRecord.RolloutID
	freeze.Decision = EASRolloutDecisionFreezeRollout
	freeze.FromState = EASRolloutStateProductionIncreased
	freeze.ToState = EASRolloutStateFrozen
	freeze.FromPercentage = intPtr(25)
	freeze.ToPercentage = intPtr(25)
	freeze.Evidence = validEASRolloutEvidence()
	if err := ValidateEASRolloutDecision(freezeRecord, freeze); err != nil {
		t.Fatalf("freeze rollout evidence error = %v", err)
	}

	activeRecord := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000506",
		App:               "customer",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "6.0.0",
		NativeVersion:     "9.0.0",
		CurrentState:      EASRolloutStateProductionIncreased,
		CurrentPercentage: 100,
		ExpectedVersion:   7,
	}
	activate := validEASRolloutDecision()
	activate.RolloutID = activeRecord.RolloutID
	activate.Decision = EASRolloutDecisionMarkActive
	activate.FromState = EASRolloutStateProductionIncreased
	activate.ToState = EASRolloutStateProductionActive
	activate.FromPercentage = intPtr(100)
	activate.ToPercentage = intPtr(100)
	activate.Evidence = validEASRolloutEvidence()
	if err := ValidateEASRolloutDecision(activeRecord, activate); err != nil {
		t.Fatalf("activation evidence error = %v", err)
	}
}

func TestEASUpdateChangeSetRequiresNativeBuildForNativeChanges(t *testing.T) {
	jsOnly := EASUpdateChangeSet{JavaScriptChanged: true, AssetsChanged: true}
	if jsOnly.RequiresNativeBuild() {
		t.Fatalf("JS/assets-only update requires native build")
	}

	nativeChanges := []EASUpdateChangeSet{
		{NativeDependencyChanged: true},
		{NativeConfigChanged: true},
		{PermissionChanged: true},
		{EntitlementChanged: true},
		{ConfigPluginChanged: true},
		{CustomNativeModuleChanged: true},
		{ExpoSDKChanged: true},
	}
	for _, change := range nativeChanges {
		if !change.RequiresNativeBuild() {
			t.Fatalf("native change %#v did not require native build", change)
		}
	}
}

func TestEASRolloutEvidenceJSONUsesSpecFieldNames(t *testing.T) {
	body := string(easRolloutEvidenceJSON(validEASRolloutEvidence()))
	if !strings.Contains(body, "staging_smoke_id") || strings.Contains(body, "StagingSmokeID") {
		t.Fatalf("rollout evidence JSON uses wrong field names: %s", body)
	}
}

func TestEASRolloutDecisionServicePersistsDecisionAndUpdatesRollout(t *testing.T) {
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000501",
		App:               "rider",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "1.2.3",
		NativeVersion:     "4.5.6",
		CurrentState:      EASRolloutStateStagingPublished,
		CurrentPercentage: 0,
		ExpectedVersion:   7,
	}
	store := &recordingEASRolloutDecisionStore{record: record}
	service := EASRolloutDecisionService{Store: store}

	result, err := service.RecordDecision(context.Background(), 7, validEASRolloutDecision())
	if err != nil {
		t.Fatalf("RecordDecision returned error: %v", err)
	}
	if result.Rollout.CurrentState != EASRolloutStateProductionStarted || result.Rollout.CurrentPercentage != 10 || result.Rollout.ExpectedVersion != 8 {
		t.Fatalf("updated rollout = %#v", result.Rollout)
	}
	if len(store.recorded) != 1 || store.recorded[0].DecisionID != "00000000-0000-0000-0000-000000000601" {
		t.Fatalf("atomic store recorded = %#v", store.recorded)
	}
}

func TestEASRolloutDecisionServiceRejectsRequestSuppliedMonitorMetricsWithoutPersistedEvidence(t *testing.T) {
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000507",
		App:               "customer",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "1.2.3",
		NativeVersion:     "4.5.6",
		EASUpdateGroupID:  "easupd_current_customer_android",
		CurrentState:      EASRolloutStateProductionStarted,
		CurrentPercentage: 10,
		ExpectedVersion:   4,
	}
	store := &recordingEASRolloutDecisionStore{record: record}
	service := EASRolloutDecisionService{Store: store}
	decision := validEASRolloutDecision()
	decision.DecisionID = "00000000-0000-0000-0000-000000000607"
	decision.RolloutID = record.RolloutID
	decision.Decision = EASRolloutDecisionIncreaseRollout
	decision.FromState = EASRolloutStateProductionStarted
	decision.ToState = EASRolloutStateProductionIncreased
	decision.FromPercentage = intPtr(10)
	decision.ToPercentage = intPtr(25)
	decision.Evidence = validEASRolloutEvidence()
	decision.Evidence.MonitorEvidenceID = "missing-persisted-monitor-evidence"

	if _, err := service.RecordDecision(context.Background(), 4, decision); !errors.Is(err, ErrEASRolloutMissingEvidence) {
		t.Fatalf("RecordDecision error = %v, want ErrEASRolloutMissingEvidence", err)
	}
	if len(store.recorded) != 0 {
		t.Fatalf("request-supplied monitor metrics were trusted and recorded: %#v", store.recorded)
	}
}

func TestEASRolloutDecisionServiceUsesFreshMatchingPersistedMonitorEvidence(t *testing.T) {
	windowStart := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000508",
		App:               "rider",
		Platform:          "ios",
		Channel:           "production",
		RuntimeVersion:    "2.3.4",
		NativeVersion:     "5.6.7",
		EASUpdateGroupID:  "easupd_current_rider_ios",
		CurrentState:      EASRolloutStateProductionStarted,
		CurrentPercentage: 10,
		ExpectedVersion:   8,
	}
	fresh := validPersistedEASRolloutMonitorEvidence(record, "monitor-fresh", windowStart)
	store := &recordingEASRolloutDecisionStore{
		record: record,
		monitorEvidence: map[string]PersistedEASRolloutMonitorEvidence{
			fresh.EvidenceID: fresh,
		},
	}
	service := EASRolloutDecisionService{
		Store: store,
		Now:   func() time.Time { return windowStart.Add(10 * time.Minute) },
	}
	decision := validIncreaseEASRolloutDecision(record, fresh.EvidenceID)
	decision.Evidence.CrashFreeSessionsPercent = 1
	decision.Evidence.APIErrorRatePercent = 100

	result, err := service.RecordDecision(context.Background(), record.ExpectedVersion, decision)
	if err != nil {
		t.Fatalf("RecordDecision with persisted monitor evidence returned error: %v", err)
	}
	if result.Rollout.CurrentPercentage != 25 || len(store.recorded) != 1 {
		t.Fatalf("rollout result=%#v recorded=%#v", result.Rollout, store.recorded)
	}
	recordedEvidence := store.recorded[0].Evidence
	if recordedEvidence.CrashFreeSessionsPercent != fresh.Metrics.CrashFreeSessionsPercent ||
		recordedEvidence.APIErrorRatePercent != fresh.Metrics.APIErrorRatePercent ||
		!recordedEvidence.CanIncrease {
		t.Fatalf("recorded evidence did not use trusted monitor row: %#v", recordedEvidence)
	}
}

func TestEASRolloutDecisionServiceRejectsStaleMismatchedOrBlockingPersistedMonitorEvidence(t *testing.T) {
	windowStart := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000509",
		App:               "picker",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "3.4.5",
		NativeVersion:     "6.7.8",
		EASUpdateGroupID:  "easupd_current_picker_android",
		CurrentState:      EASRolloutStateProductionStarted,
		CurrentPercentage: 10,
		ExpectedVersion:   9,
	}
	cases := []struct {
		name     string
		now      time.Time
		evidence PersistedEASRolloutMonitorEvidence
	}{
		{
			name:     "stale",
			now:      windowStart.Add(25 * time.Minute),
			evidence: validPersistedEASRolloutMonitorEvidence(record, "monitor-stale", windowStart),
		},
		{
			name: "mismatched channel",
			now:  windowStart.Add(10 * time.Minute),
			evidence: func() PersistedEASRolloutMonitorEvidence {
				evidence := validPersistedEASRolloutMonitorEvidence(record, "monitor-channel", windowStart)
				evidence.Channel = "staging"
				return evidence
			}(),
		},
		{
			name: "wrong update group",
			now:  windowStart.Add(10 * time.Minute),
			evidence: func() PersistedEASRolloutMonitorEvidence {
				evidence := validPersistedEASRolloutMonitorEvidence(record, "monitor-update", windowStart)
				evidence.EASUpdateGroupID = "easupd_other_picker_android"
				return evidence
			}(),
		},
		{
			name: "can increase false",
			now:  windowStart.Add(10 * time.Minute),
			evidence: func() PersistedEASRolloutMonitorEvidence {
				evidence := validPersistedEASRolloutMonitorEvidence(record, "monitor-blocked", windowStart)
				evidence.CanIncrease = false
				return evidence
			}(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &recordingEASRolloutDecisionStore{
				record: record,
				monitorEvidence: map[string]PersistedEASRolloutMonitorEvidence{
					tc.evidence.EvidenceID: tc.evidence,
				},
			}
			service := EASRolloutDecisionService{
				Store: store,
				Now:   func() time.Time { return tc.now },
			}
			decision := validIncreaseEASRolloutDecision(record, tc.evidence.EvidenceID)

			if _, err := service.RecordDecision(context.Background(), record.ExpectedVersion, decision); !errors.Is(err, ErrEASRolloutMissingEvidence) {
				t.Fatalf("RecordDecision error = %v, want ErrEASRolloutMissingEvidence", err)
			}
			if len(store.recorded) != 0 {
				t.Fatalf("invalid persisted monitor evidence was recorded: %#v", store.recorded)
			}
		})
	}
}

func TestEASRolloutDecisionServiceRejectsStaleExpectedVersionBeforeAppend(t *testing.T) {
	store := &recordingEASRolloutDecisionStore{record: EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000501",
		RuntimeVersion:    "1.2.3",
		CurrentState:      EASRolloutStateStagingPublished,
		CurrentPercentage: 0,
		ExpectedVersion:   9,
	}}
	service := EASRolloutDecisionService{Store: store}

	if _, err := service.RecordDecision(context.Background(), 7, validEASRolloutDecision()); !errors.Is(err, ErrExpectedVersionConflict) {
		t.Fatalf("stale expected version error = %v, want ErrExpectedVersionConflict", err)
	}
	if len(store.recorded) != 0 {
		t.Fatalf("stale decision recorded unexpectedly: %#v", store.recorded)
	}
}

func TestEASRolloutDecisionServiceDoesNotCommitPartialDecisionOnAtomicStoreFailure(t *testing.T) {
	record := EASRolloutRecord{
		RolloutID:         "00000000-0000-0000-0000-000000000501",
		App:               "rider",
		Platform:          "android",
		Channel:           "production",
		RuntimeVersion:    "1.2.3",
		NativeVersion:     "4.5.6",
		CurrentState:      EASRolloutStateStagingPublished,
		CurrentPercentage: 0,
		ExpectedVersion:   7,
	}
	store := &recordingEASRolloutDecisionStore{
		record:            record,
		recordDecisionErr: errors.New("audit write failed"),
	}
	service := EASRolloutDecisionService{Store: store}

	if _, err := service.RecordDecision(context.Background(), 7, validEASRolloutDecision()); err == nil {
		t.Fatalf("RecordDecision returned nil error for atomic store failure")
	}
	if len(store.recorded) != 0 || store.record.CurrentState != EASRolloutStateStagingPublished || store.record.ExpectedVersion != 7 {
		t.Fatalf("failed atomic call mutated store: recorded=%#v record=%#v", store.recorded, store.record)
	}
}

func validEASRolloutDecision() EASRolloutDecision {
	return EASRolloutDecision{
		DecisionID:               "00000000-0000-0000-0000-000000000601",
		RolloutID:                "00000000-0000-0000-0000-000000000501",
		Decision:                 EASRolloutDecisionStartProduction,
		FromState:                EASRolloutStateStagingPublished,
		ToState:                  EASRolloutStateProductionStarted,
		FromPercentage:           intPtr(0),
		ToPercentage:             intPtr(10),
		EASUpdateGroupID:         "easupd_123",
		Evidence:                 validEASRolloutEvidence(),
		Reason:                   "Staging smoke passed and rollout is approved.",
		IdempotencyRecordScope:   "eas-rollout",
		IdempotencyRecordRefHash: "sha256:123",
		ApprovedByActorID:        "00000000-0000-0000-0000-000000000701",
		AuditEventID:             "00000000-0000-0000-0000-000000000801",
	}
}

func validEASRolloutEvidence() EASRolloutEvidence {
	return EASRolloutEvidence{
		StagingSmokeID:                "smoke_2026_06_29_rider_android",
		StagingRuntimeVersion:         "1.2.3",
		ProductionRuntimeVersion:      "1.2.3",
		MetricsWindowStart:            time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC),
		MetricsWindowEnd:              time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC),
		CrashFreeSessionsPercent:      99.9,
		APIErrorRatePercent:           0.02,
		VersionPolicyErrorRatePercent: 0,
		CanIncrease:                   true,
		MonitorEvidenceID:             "monitor_2026_06_29_0900",
		EASArtifactURL:                "https://expo.dev/accounts/zapna/projects/rider/updates/easupd_123",
		SupportNote:                   "No support spike observed.",
	}
}

func validIncreaseEASRolloutDecision(record EASRolloutRecord, monitorEvidenceID string) EASRolloutDecision {
	decision := validEASRolloutDecision()
	decision.DecisionID = "00000000-0000-0000-0000-000000000602"
	decision.RolloutID = record.RolloutID
	decision.Decision = EASRolloutDecisionIncreaseRollout
	decision.FromState = record.CurrentState
	decision.ToState = EASRolloutStateProductionIncreased
	decision.FromPercentage = intPtr(record.CurrentPercentage)
	decision.ToPercentage = intPtr(25)
	decision.EASUpdateGroupID = record.EASUpdateGroupID
	decision.Evidence = validEASRolloutEvidence()
	decision.Evidence.MonitorEvidenceID = monitorEvidenceID
	return decision
}

func validPersistedEASRolloutMonitorEvidence(record EASRolloutRecord, evidenceID string, windowStart time.Time) PersistedEASRolloutMonitorEvidence {
	return PersistedEASRolloutMonitorEvidence{
		EvidenceID:       evidenceID,
		RolloutID:        record.RolloutID,
		App:              record.App,
		Platform:         record.Platform,
		Channel:          record.Channel,
		RuntimeVersion:   record.RuntimeVersion,
		EASUpdateGroupID: record.EASUpdateGroupID,
		WindowStart:      windowStart,
		WindowEnd:        windowStart.Add(5 * time.Minute),
		CanIncrease:      true,
		CreatedAt:        windowStart.Add(5 * time.Minute),
		Metrics: EASRolloutMonitorMetrics{
			CrashFreeSessionsPercent:      99.95,
			APIErrorRatePercent:           0.01,
			VersionPolicyErrorRatePercent: 0,
			UpdateFailureRatePercent:      0,
			SupportSpikeCount:             0,
		},
		Thresholds: EASRolloutMonitorThresholds{
			MinimumCrashFreeSessionsPercent: 99.8,
			MaximumAPIErrorRatePercent:      0.10,
			MaximumVersionPolicyErrorRate:   0.05,
			MaximumUpdateFailureRatePercent: 0.05,
			MaximumSupportSpikeCount:        5,
		},
	}
}

func intPtr(value int) *int {
	return &value
}

type recordingEASRolloutDecisionStore struct {
	record            EASRolloutRecord
	recorded          []EASRolloutDecision
	monitorEvidence   map[string]PersistedEASRolloutMonitorEvidence
	recordDecisionErr error
}

func (store *recordingEASRolloutDecisionStore) GetEASRolloutRecord(context.Context, string) (EASRolloutRecord, error) {
	return store.record, nil
}

func (store *recordingEASRolloutDecisionStore) GetEASRolloutMonitorEvidence(_ context.Context, rolloutID string, evidenceID string) (PersistedEASRolloutMonitorEvidence, error) {
	evidence, ok := store.monitorEvidence[evidenceID]
	if !ok || evidence.RolloutID != rolloutID {
		return PersistedEASRolloutMonitorEvidence{}, ErrEASRolloutMissingEvidence
	}
	return evidence, nil
}

func (store *recordingEASRolloutDecisionStore) RecordEASRolloutDecision(ctx context.Context, record EASRolloutRecord, expectedVersion int64, decision EASRolloutDecision) (EASRolloutDecisionResult, error) {
	if store.recordDecisionErr != nil {
		return EASRolloutDecisionResult{}, store.recordDecisionErr
	}
	store.recorded = append(store.recorded, decision)
	store.record.CurrentState = decision.ToState
	if decision.ToPercentage != nil {
		store.record.CurrentPercentage = *decision.ToPercentage
	}
	store.record.ExpectedVersion++
	return EASRolloutDecisionResult{
		Rollout: store.record,
		Decision: PersistedEASRolloutDecision{
			DecisionID:   decision.DecisionID,
			AuditEventID: decision.AuditEventID,
			CreatedAt:    time.Date(2026, 6, 29, 11, 0, 0, 0, time.UTC),
		},
	}, nil
}
