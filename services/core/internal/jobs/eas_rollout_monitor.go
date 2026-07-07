package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zapna/core/internal/apiversioning"
)

var ErrEASRolloutMonitorDuplicateWindow = errors.New("eas rollout monitor evidence already exists for rollout window")

type EASRolloutMonitorInput struct {
	RolloutID   string
	App         string
	Platform    string
	Channel     string
	Runtime     string
	WindowStart time.Time
	WindowEnd   time.Time
}

type EASRolloutMetrics struct {
	CrashFreeSessionsPercent      float64
	APIErrorRatePercent           float64
	VersionPolicyErrorRatePercent float64
	UpdateFailureRatePercent      float64
	SupportSpikeCount             int
}

type EASRolloutThresholds struct {
	MinimumCrashFreeSessionsPercent float64
	MaximumAPIErrorRatePercent      float64
	MaximumVersionPolicyErrorRate   float64
	MaximumUpdateFailureRatePercent float64
	MaximumSupportSpikeCount        int
}

func DefaultEASRolloutThresholds() EASRolloutThresholds {
	return EASRolloutThresholds{
		MinimumCrashFreeSessionsPercent: 99.8,
		MaximumAPIErrorRatePercent:      0.10,
		MaximumVersionPolicyErrorRate:   0.05,
		MaximumUpdateFailureRatePercent: 0.05,
		MaximumSupportSpikeCount:        5,
	}
}

type EASRolloutMonitorEvidence struct {
	RolloutID                     string
	App                           string
	Platform                      string
	Channel                       string
	Runtime                       string
	WindowStart                   time.Time
	WindowEnd                     time.Time
	Metrics                       EASRolloutMetrics
	Thresholds                    EASRolloutThresholds
	CanIncrease                   bool
	BlockReasons                  []string
	ConsecutiveBreachDuration     time.Duration
	AlertReleaseThresholdExceeded bool
	IdempotencyScope              string
	IdempotencyKey                string
}

type EASRolloutMonitorResult struct {
	CanIncrease                   bool
	BlockReasons                  []string
	AlertReleaseThresholdExceeded bool
	Duplicate                     bool
	EvidenceID                    string
}

type ActiveEASRolloutMonitorTarget struct {
	RolloutID string
	App       string
	Platform  string
	Channel   string
	Runtime   string
}

type EASRolloutMonitorScheduleResult struct {
	WindowStart time.Time
	WindowEnd   time.Time
	Monitored   int
	Duplicates  int
	Blocked     int
	Alerts      int
	EvidenceIDs []string
}

type EASRolloutMonitorStore interface {
	ReadEASRolloutMetrics(context.Context, EASRolloutMonitorInput) (EASRolloutMetrics, error)
	ReadEASRolloutConsecutiveBreachDuration(context.Context, EASRolloutMonitorInput, []string) (time.Duration, error)
	AppendEASRolloutMonitorEvidence(context.Context, EASRolloutMonitorEvidence) error
}

type EASRolloutMonitorScheduleStore interface {
	EASRolloutMonitorStore
	ListActiveEASRollouts(context.Context) ([]ActiveEASRolloutMonitorTarget, error)
}

type EASRolloutMonitorJob struct {
	Store      EASRolloutMonitorStore
	Thresholds EASRolloutThresholds
}

type EASRolloutMonitorScheduleJob struct {
	Store      EASRolloutMonitorScheduleStore
	Thresholds EASRolloutThresholds
	Now        func() time.Time
	Window     time.Duration
}

func (job EASRolloutMonitorJob) Run(ctx context.Context, input EASRolloutMonitorInput) (EASRolloutMonitorResult, error) {
	if job.Store == nil {
		return EASRolloutMonitorResult{}, errors.New("eas rollout monitor store is required")
	}
	if input.RolloutID == "" || !input.WindowEnd.After(input.WindowStart) {
		return EASRolloutMonitorResult{}, errors.New("eas rollout monitor requires rollout id and valid window")
	}
	thresholds := job.Thresholds
	if thresholds == (EASRolloutThresholds{}) {
		thresholds = DefaultEASRolloutThresholds()
	}
	metrics, err := job.Store.ReadEASRolloutMetrics(ctx, input)
	if err != nil {
		return EASRolloutMonitorResult{}, err
	}
	apiversioning.RecordEASRolloutErrorRate(apiversioning.EASRolloutErrorRateMetric{
		App:            input.App,
		Platform:       input.Platform,
		Channel:        input.Channel,
		RuntimeVersion: input.Runtime,
		RolloutID:      input.RolloutID,
		Value:          metrics.UpdateFailureRatePercent / 100,
	})
	canIncrease, reasons := evaluateEASRolloutMetrics(metrics, thresholds)
	consecutiveBreachDuration := time.Duration(0)
	if !canIncrease {
		previousDuration, err := job.Store.ReadEASRolloutConsecutiveBreachDuration(ctx, input, reasons)
		if err != nil {
			return EASRolloutMonitorResult{}, err
		}
		consecutiveBreachDuration = previousDuration + input.WindowEnd.Sub(input.WindowStart)
	}
	alert := !canIncrease && input.Channel == "production" && consecutiveBreachDuration >= 10*time.Minute
	idempotencyKey := fmt.Sprintf("api.eas_rollout_monitor/%s/%s", input.WindowStart.UTC().Format(time.RFC3339), input.RolloutID)
	evidence := EASRolloutMonitorEvidence{
		RolloutID:                     input.RolloutID,
		App:                           input.App,
		Platform:                      input.Platform,
		Channel:                       input.Channel,
		Runtime:                       input.Runtime,
		WindowStart:                   input.WindowStart,
		WindowEnd:                     input.WindowEnd,
		Metrics:                       metrics,
		Thresholds:                    thresholds,
		CanIncrease:                   canIncrease,
		BlockReasons:                  reasons,
		ConsecutiveBreachDuration:     consecutiveBreachDuration,
		AlertReleaseThresholdExceeded: alert,
		IdempotencyScope:              "api.eas_rollout_monitor",
		IdempotencyKey:                idempotencyKey,
	}
	if err := job.Store.AppendEASRolloutMonitorEvidence(ctx, evidence); err != nil {
		if errors.Is(err, ErrEASRolloutMonitorDuplicateWindow) {
			return EASRolloutMonitorResult{Duplicate: true, CanIncrease: canIncrease, BlockReasons: reasons, AlertReleaseThresholdExceeded: alert}, err
		}
		return EASRolloutMonitorResult{}, err
	}
	return EASRolloutMonitorResult{
		CanIncrease:                   canIncrease,
		BlockReasons:                  reasons,
		AlertReleaseThresholdExceeded: alert,
		EvidenceID:                    idempotencyKey,
	}, nil
}

func (job EASRolloutMonitorScheduleJob) Run(ctx context.Context) (EASRolloutMonitorScheduleResult, error) {
	if job.Store == nil {
		return EASRolloutMonitorScheduleResult{}, errors.New("eas rollout monitor schedule store is required")
	}
	window := job.Window
	if window == 0 {
		window = 5 * time.Minute
	}
	windowEnd := job.now().UTC().Truncate(window)
	windowStart := windowEnd.Add(-window)
	targets, err := job.Store.ListActiveEASRollouts(ctx)
	if err != nil {
		return EASRolloutMonitorScheduleResult{}, err
	}
	result := EASRolloutMonitorScheduleResult{WindowStart: windowStart, WindowEnd: windowEnd}
	monitor := EASRolloutMonitorJob{Store: job.Store, Thresholds: job.Thresholds}
	for _, target := range targets {
		monitorResult, err := monitor.Run(ctx, EASRolloutMonitorInput{
			RolloutID:   target.RolloutID,
			App:         target.App,
			Platform:    target.Platform,
			Channel:     target.Channel,
			Runtime:     target.Runtime,
			WindowStart: windowStart,
			WindowEnd:   windowEnd,
		})
		if errors.Is(err, ErrEASRolloutMonitorDuplicateWindow) {
			result.Duplicates++
			continue
		}
		if err != nil {
			return EASRolloutMonitorScheduleResult{}, err
		}
		result.Monitored++
		if !monitorResult.CanIncrease {
			result.Blocked++
		}
		if monitorResult.AlertReleaseThresholdExceeded {
			result.Alerts++
		}
		if monitorResult.EvidenceID != "" {
			result.EvidenceIDs = append(result.EvidenceIDs, monitorResult.EvidenceID)
		}
	}
	return result, nil
}

func (job EASRolloutMonitorScheduleJob) now() time.Time {
	if job.Now != nil {
		return job.Now()
	}
	return time.Now().UTC()
}

func evaluateEASRolloutMetrics(metrics EASRolloutMetrics, thresholds EASRolloutThresholds) (bool, []string) {
	reasons := []string{}
	if metrics.CrashFreeSessionsPercent < thresholds.MinimumCrashFreeSessionsPercent {
		reasons = append(reasons, "crash_free_sessions_below_threshold")
	}
	if metrics.APIErrorRatePercent > thresholds.MaximumAPIErrorRatePercent {
		reasons = append(reasons, "api_error_rate_above_threshold")
	}
	if metrics.VersionPolicyErrorRatePercent > thresholds.MaximumVersionPolicyErrorRate {
		reasons = append(reasons, "version_policy_error_rate_above_threshold")
	}
	if metrics.UpdateFailureRatePercent > thresholds.MaximumUpdateFailureRatePercent {
		reasons = append(reasons, "eas_update_failure_rate_above_threshold")
	}
	if metrics.SupportSpikeCount > thresholds.MaximumSupportSpikeCount {
		reasons = append(reasons, "support_spike_above_threshold")
	}
	return len(reasons) == 0, reasons
}
