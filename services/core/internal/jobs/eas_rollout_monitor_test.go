package jobs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEASRolloutMonitorBlocksPercentageIncreaseWhenThresholdFails(t *testing.T) {
	windowStart := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	store := newRecordingEASRolloutMonitorStore(EASRolloutMetrics{
		CrashFreeSessionsPercent:      99.7,
		APIErrorRatePercent:           0.35,
		VersionPolicyErrorRatePercent: 0.01,
		UpdateFailureRatePercent:      0.02,
		SupportSpikeCount:             1,
	})
	job := EASRolloutMonitorJob{
		Store: store,
		Thresholds: EASRolloutThresholds{
			MinimumCrashFreeSessionsPercent: 99.8,
			MaximumAPIErrorRatePercent:      0.10,
			MaximumVersionPolicyErrorRate:   0.05,
			MaximumUpdateFailureRatePercent: 0.05,
			MaximumSupportSpikeCount:        5,
		},
	}

	result, err := job.Run(context.Background(), EASRolloutMonitorInput{
		RolloutID:   "rollout_123",
		App:         "customer",
		Platform:    "android",
		Channel:     "production",
		Runtime:     "1.2.3",
		WindowStart: windowStart,
		WindowEnd:   windowStart.Add(10 * time.Minute),
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if result.CanIncrease {
		t.Fatalf("CanIncrease = true, want false when thresholds fail")
	}
	if !result.AlertReleaseThresholdExceeded {
		t.Fatalf("AlertReleaseThresholdExceeded = false, want true for 10 minute production error breach")
	}
	if len(store.appended) != 1 {
		t.Fatalf("appended evidence count = %d, want 1", len(store.appended))
	}
	if store.appended[0].IdempotencyKey != "api.eas_rollout_monitor/2026-06-29T10:00:00Z/rollout_123" {
		t.Fatalf("idempotency key = %q", store.appended[0].IdempotencyKey)
	}
}

func TestEASRolloutMonitorIsIdempotentByRolloutAndWindow(t *testing.T) {
	windowStart := time.Date(2026, 6, 29, 10, 5, 0, 0, time.UTC)
	store := newRecordingEASRolloutMonitorStore(EASRolloutMetrics{
		CrashFreeSessionsPercent:      99.95,
		APIErrorRatePercent:           0.01,
		VersionPolicyErrorRatePercent: 0,
		UpdateFailureRatePercent:      0,
	})
	job := EASRolloutMonitorJob{Store: store, Thresholds: DefaultEASRolloutThresholds()}
	input := EASRolloutMonitorInput{
		RolloutID:   "rollout_456",
		App:         "rider",
		Platform:    "ios",
		Channel:     "production",
		Runtime:     "2.3.4",
		WindowStart: windowStart,
		WindowEnd:   windowStart.Add(5 * time.Minute),
	}

	first, err := job.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("first Run returned error: %v", err)
	}
	second, err := job.Run(context.Background(), input)
	if !errors.Is(err, ErrEASRolloutMonitorDuplicateWindow) {
		t.Fatalf("second Run error = %v, want ErrEASRolloutMonitorDuplicateWindow", err)
	}
	if !first.CanIncrease || !second.Duplicate {
		t.Fatalf("first/second results = %#v %#v, want can-increase then duplicate", first, second)
	}
	if len(store.appended) != 1 {
		t.Fatalf("appended evidence count = %d, want one idempotent write", len(store.appended))
	}
}

func TestEASRolloutMonitorScheduleRunsForActiveRolloutsEveryFiveMinutes(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 12, 30, 0, time.UTC)
	store := newRecordingEASRolloutMonitorStore(EASRolloutMetrics{
		CrashFreeSessionsPercent:      99.95,
		APIErrorRatePercent:           0.01,
		VersionPolicyErrorRatePercent: 0,
		UpdateFailureRatePercent:      0,
	})
	store.targets = []ActiveEASRolloutMonitorTarget{
		{RolloutID: "rollout_customer_android", App: "customer", Platform: "android", Channel: "production", Runtime: "1.2.3"},
		{RolloutID: "rollout_rider_ios", App: "rider", Platform: "ios", Channel: "production", Runtime: "2.3.4"},
	}
	job := EASRolloutMonitorScheduleJob{
		Store: store,
		Now:   func() time.Time { return now },
	}

	result, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("schedule Run returned error: %v", err)
	}
	if result.WindowStart != time.Date(2026, 6, 29, 10, 5, 0, 0, time.UTC) ||
		result.WindowEnd != time.Date(2026, 6, 29, 10, 10, 0, 0, time.UTC) {
		t.Fatalf("window = %s -> %s", result.WindowStart, result.WindowEnd)
	}
	if result.Monitored != 2 || len(store.appended) != 2 || len(result.EvidenceIDs) != 2 {
		t.Fatalf("schedule result=%#v appended=%d", result, len(store.appended))
	}
	if store.appended[0].WindowStart != result.WindowStart || store.appended[1].WindowEnd != result.WindowEnd {
		t.Fatalf("appended windows = %#v", store.appended)
	}
}

func TestEASRolloutMonitorScheduleAlertsAfterTwoConsecutiveFailedFiveMinuteWindows(t *testing.T) {
	store := newRecordingEASRolloutMonitorStore(EASRolloutMetrics{
		CrashFreeSessionsPercent:      99.7,
		APIErrorRatePercent:           0.35,
		VersionPolicyErrorRatePercent: 0.01,
		UpdateFailureRatePercent:      0.02,
	})
	store.targets = []ActiveEASRolloutMonitorTarget{
		{RolloutID: "rollout_customer_android", App: "customer", Platform: "android", Channel: "production", Runtime: "1.2.3"},
	}
	job := EASRolloutMonitorScheduleJob{
		Store: store,
		Now:   func() time.Time { return time.Date(2026, 6, 29, 10, 12, 30, 0, time.UTC) },
	}

	first, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("first schedule Run returned error: %v", err)
	}
	if first.Alerts != 0 || first.Blocked != 1 {
		t.Fatalf("first schedule result = %#v, want blocked without alert", first)
	}

	job.Now = func() time.Time { return time.Date(2026, 6, 29, 10, 17, 30, 0, time.UTC) }
	second, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("second schedule Run returned error: %v", err)
	}
	if second.Alerts != 1 || len(store.appended) != 2 {
		t.Fatalf("second schedule result = %#v appended=%#v, want alert on second failed window", second, store.appended)
	}
	if store.appended[1].ConsecutiveBreachDuration != 10*time.Minute {
		t.Fatalf("second consecutive breach duration = %s, want 10m", store.appended[1].ConsecutiveBreachDuration)
	}
}

type recordingEASRolloutMonitorStore struct {
	metrics  EASRolloutMetrics
	appended []EASRolloutMonitorEvidence
	seen     map[string]struct{}
	targets  []ActiveEASRolloutMonitorTarget
}

func newRecordingEASRolloutMonitorStore(metrics EASRolloutMetrics) *recordingEASRolloutMonitorStore {
	return &recordingEASRolloutMonitorStore{metrics: metrics, seen: map[string]struct{}{}}
}

func (s *recordingEASRolloutMonitorStore) ReadEASRolloutMetrics(context.Context, EASRolloutMonitorInput) (EASRolloutMetrics, error) {
	return s.metrics, nil
}

func (s *recordingEASRolloutMonitorStore) ReadEASRolloutConsecutiveBreachDuration(ctx context.Context, input EASRolloutMonitorInput, blockReasons []string) (time.Duration, error) {
	for index := len(s.appended) - 1; index >= 0; index-- {
		evidence := s.appended[index]
		if evidence.RolloutID == input.RolloutID && evidence.WindowEnd.Equal(input.WindowStart) && !evidence.CanIncrease {
			return evidence.ConsecutiveBreachDuration, nil
		}
	}
	return 0, nil
}

func (s *recordingEASRolloutMonitorStore) AppendEASRolloutMonitorEvidence(ctx context.Context, evidence EASRolloutMonitorEvidence) error {
	if _, exists := s.seen[evidence.IdempotencyKey]; exists {
		return ErrEASRolloutMonitorDuplicateWindow
	}
	s.seen[evidence.IdempotencyKey] = struct{}{}
	s.appended = append(s.appended, evidence)
	return nil
}

func (s *recordingEASRolloutMonitorStore) ListActiveEASRollouts(context.Context) ([]ActiveEASRolloutMonitorTarget, error) {
	return s.targets, nil
}
