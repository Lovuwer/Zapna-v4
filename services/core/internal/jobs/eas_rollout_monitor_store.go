package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

type EASRolloutMetricsReader interface {
	ReadEASRolloutMetrics(context.Context, EASRolloutMonitorInput) (EASRolloutMetrics, error)
}

type EASRolloutMonitorPostgresStore struct {
	DB            coredb.Beginner
	MetricsReader EASRolloutMetricsReader
}

func NewEASRolloutMonitorPostgresStore(database coredb.Beginner, metricsReader EASRolloutMetricsReader) *EASRolloutMonitorPostgresStore {
	return &EASRolloutMonitorPostgresStore{DB: database, MetricsReader: metricsReader}
}

func (store *EASRolloutMonitorPostgresStore) ListActiveEASRollouts(ctx context.Context) ([]ActiveEASRolloutMonitorTarget, error) {
	if store == nil || store.DB == nil {
		return nil, errors.New("eas rollout monitor postgres store requires database")
	}
	targets, err := coredb.New(store.DB).ListActiveEASRolloutMonitorTargets(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]ActiveEASRolloutMonitorTarget, 0, len(targets))
	for _, target := range targets {
		result = append(result, ActiveEASRolloutMonitorTarget{
			RolloutID: target.RolloutID,
			App:       target.App,
			Platform:  target.Platform,
			Channel:   target.Channel,
			Runtime:   target.RuntimeVersion,
		})
	}
	return result, nil
}

func (store *EASRolloutMonitorPostgresStore) ReadEASRolloutMetrics(ctx context.Context, input EASRolloutMonitorInput) (EASRolloutMetrics, error) {
	if store == nil || store.MetricsReader == nil {
		return EASRolloutMetrics{}, errors.New("eas rollout monitor postgres store requires metrics reader")
	}
	return store.MetricsReader.ReadEASRolloutMetrics(ctx, input)
}

func (store *EASRolloutMonitorPostgresStore) ReadEASRolloutConsecutiveBreachDuration(ctx context.Context, input EASRolloutMonitorInput, blockReasons []string) (time.Duration, error) {
	if store == nil || store.DB == nil {
		return 0, errors.New("eas rollout monitor postgres store requires database")
	}
	durationMilliseconds, err := coredb.New(store.DB).GetEASRolloutPreviousBreachDuration(ctx, coredb.GetEASRolloutPreviousBreachDurationParams{
		RolloutID:   input.RolloutID,
		WindowStart: input.WindowStart,
	})
	if err != nil {
		return 0, err
	}
	return time.Duration(durationMilliseconds) * time.Millisecond, nil
}

func (store *EASRolloutMonitorPostgresStore) AppendEASRolloutMonitorEvidence(ctx context.Context, evidence EASRolloutMonitorEvidence) error {
	if store == nil || store.DB == nil {
		return errors.New("eas rollout monitor postgres store requires database")
	}
	supportSpikeCount, err := easRolloutMonitorCountInt32(evidence.Metrics.SupportSpikeCount)
	if err != nil {
		return err
	}
	maximumSupportSpikeCount, err := easRolloutMonitorCountInt32(evidence.Thresholds.MaximumSupportSpikeCount)
	if err != nil {
		return err
	}
	err = coredb.New(store.DB).InsertEASRolloutMonitorEvidence(ctx, coredb.InsertEASRolloutMonitorEvidenceParams{
		IdempotencyKey:                        evidence.IdempotencyKey,
		RolloutID:                             evidence.RolloutID,
		App:                                   evidence.App,
		Platform:                              evidence.Platform,
		Channel:                               evidence.Channel,
		RuntimeVersion:                        evidence.Runtime,
		WindowStart:                           evidence.WindowStart,
		WindowEnd:                             evidence.WindowEnd,
		CrashFreeSessionsPercent:              evidence.Metrics.CrashFreeSessionsPercent,
		APIErrorRatePercent:                   evidence.Metrics.APIErrorRatePercent,
		VersionPolicyErrorRatePercent:         evidence.Metrics.VersionPolicyErrorRatePercent,
		UpdateFailureRatePercent:              evidence.Metrics.UpdateFailureRatePercent,
		SupportSpikeCount:                     supportSpikeCount,
		MinimumCrashFreeSessionsPercent:       evidence.Thresholds.MinimumCrashFreeSessionsPercent,
		MaximumAPIErrorRatePercent:            evidence.Thresholds.MaximumAPIErrorRatePercent,
		MaximumVersionPolicyErrorRatePercent:  evidence.Thresholds.MaximumVersionPolicyErrorRate,
		MaximumUpdateFailureRatePercent:       evidence.Thresholds.MaximumUpdateFailureRatePercent,
		MaximumSupportSpikeCount:              maximumSupportSpikeCount,
		CanIncrease:                           evidence.CanIncrease,
		BlockReasons:                          evidence.BlockReasons,
		ConsecutiveBreachDurationMilliseconds: evidence.ConsecutiveBreachDuration.Milliseconds(),
		AlertReleaseThresholdExceeded:         evidence.AlertReleaseThresholdExceeded,
		IdempotencyScope:                      evidence.IdempotencyScope,
	})
	if isUniqueViolation(err) {
		return ErrEASRolloutMonitorDuplicateWindow
	}
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

const maxEASRolloutMonitorInt32 = int(^uint32(0) >> 1)

func easRolloutMonitorCountInt32(value int) (int32, error) {
	if value < 0 || value > maxEASRolloutMonitorInt32 {
		return 0, errors.New("eas rollout monitor count out of range")
	}
	return int32(value), nil // #nosec G115 -- value is explicitly bounded to int32 range above.
}

var _ EASRolloutMonitorScheduleStore = (*EASRolloutMonitorPostgresStore)(nil)
