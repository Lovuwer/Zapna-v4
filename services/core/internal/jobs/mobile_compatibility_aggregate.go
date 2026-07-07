package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zapna/core/internal/apiversioning"
)

type CompatibilityAggregateWindow struct {
	Start time.Time
	End   time.Time
}

func (w CompatibilityAggregateWindow) IdempotencyKey(policyOrRouteID string) string {
	return fmt.Sprintf("mobile_compatibility_aggregate/%s/%s", w.Start.UTC().Format(time.RFC3339), policyOrRouteID)
}

type MobileCompatibilityAggregateJob struct {
	Store          MobileCompatibilityAggregateStore
	Environment    string
	ActiveSurfaces []ActiveMobileSurface
	Now            func() time.Time
}

type ActiveMobileSurface struct {
	App      string
	Platform string
}

type CompatibilityAggregatePersistence struct {
	IdempotencyKey string
	WindowStart    time.Time
	WindowEnd      time.Time
	Buckets        []apiversioning.CompatibilityObservationBucket
}

type CompatibilityAggregateRunResult struct {
	WindowStart      time.Time
	WindowEnd        time.Time
	IdempotencyKey   string
	PersistedBuckets int
	NoTelemetryAlert bool
}

type MobileCompatibilityAggregateStore interface {
	ReadRawCompatibilityObservations(context.Context, CompatibilityAggregateWindow) ([]apiversioning.RawCompatibilityObservation, error)
	PersistCompatibilityAggregate(context.Context, CompatibilityAggregatePersistence) error
	CountActiveMobileTelemetrySince(context.Context, time.Time) (map[string]int, error)
	DeleteRawCompatibilityObservationsBefore(context.Context, time.Time) error
	RecordCompatibilityAggregateAudit(context.Context, string, CompatibilityAggregateRunResult) error
}

func DefaultActiveMobileSurfaces() []ActiveMobileSurface {
	return []ActiveMobileSurface{
		{App: apiversioning.MobileAppCustomer, Platform: apiversioning.MobilePlatformAndroid},
		{App: apiversioning.MobileAppCustomer, Platform: apiversioning.MobilePlatformIOS},
		{App: apiversioning.MobileAppPicker, Platform: apiversioning.MobilePlatformAndroid},
		{App: apiversioning.MobileAppPicker, Platform: apiversioning.MobilePlatformIOS},
		{App: apiversioning.MobileAppRider, Platform: apiversioning.MobilePlatformAndroid},
		{App: apiversioning.MobileAppRider, Platform: apiversioning.MobilePlatformIOS},
	}
}

func (j MobileCompatibilityAggregateJob) NextWindow() CompatibilityAggregateWindow {
	now := time.Now().UTC()
	if j.Now != nil {
		now = j.Now().UTC()
	}
	windowEnd := now.Truncate(15 * time.Minute)
	return CompatibilityAggregateWindow{
		Start: windowEnd.Add(-15 * time.Minute),
		End:   windowEnd,
	}
}

func (j MobileCompatibilityAggregateJob) Run(ctx context.Context, policyOrRouteID string) (CompatibilityAggregateRunResult, error) {
	if j.Store == nil {
		return CompatibilityAggregateRunResult{}, errors.New("mobile compatibility aggregate store is required")
	}
	if policyOrRouteID == "" {
		return CompatibilityAggregateRunResult{}, errors.New("mobile compatibility aggregate requires policy_or_route_id")
	}
	window := j.NextWindow()
	raw, err := j.Store.ReadRawCompatibilityObservations(ctx, window)
	if err != nil {
		return CompatibilityAggregateRunResult{}, err
	}
	aggregate, err := apiversioning.BuildCompatibilityAggregateWindow(apiversioning.CompatibilityAggregateInput{
		Now:                j.now(),
		WindowStart:        window.Start,
		WindowEnd:          window.End,
		BucketDuration:     15 * time.Minute,
		RawTTL:             24 * time.Hour,
		RawObservations:    raw,
		PolicyOrRouteID:    policyOrRouteID,
		IdempotencyJobName: "mobile_compatibility_aggregate",
	})
	if err != nil {
		return CompatibilityAggregateRunResult{}, err
	}
	result := CompatibilityAggregateRunResult{
		WindowStart:      aggregate.WindowStart,
		WindowEnd:        aggregate.WindowEnd,
		IdempotencyKey:   aggregate.IdempotencyKey,
		PersistedBuckets: len(aggregate.Buckets),
	}
	if err := j.Store.PersistCompatibilityAggregate(ctx, CompatibilityAggregatePersistence{
		IdempotencyKey: aggregate.IdempotencyKey,
		WindowStart:    aggregate.WindowStart,
		WindowEnd:      aggregate.WindowEnd,
		Buckets:        aggregate.Buckets,
	}); err != nil {
		return CompatibilityAggregateRunResult{}, err
	}
	counts, err := j.Store.CountActiveMobileTelemetrySince(ctx, j.now().Add(-30*time.Minute))
	if err != nil {
		return CompatibilityAggregateRunResult{}, err
	}
	result.NoTelemetryAlert = j.recordActiveMobileTelemetry(counts)
	if err := j.Store.DeleteRawCompatibilityObservationsBefore(ctx, j.now().Add(-24*time.Hour)); err != nil {
		return CompatibilityAggregateRunResult{}, err
	}
	if err := j.Store.RecordCompatibilityAggregateAudit(ctx, "api.mobile_compatibility_aggregate", result); err != nil {
		return CompatibilityAggregateRunResult{}, err
	}
	return result, nil
}

func (j MobileCompatibilityAggregateJob) recordActiveMobileTelemetry(counts map[string]int) bool {
	environment := strings.TrimSpace(j.Environment)
	if environment == "" {
		environment = apiversioning.EnvironmentProduction
	}
	if len(j.ActiveSurfaces) > 0 {
		noTelemetry := false
		seen := map[string]struct{}{}
		for _, surface := range j.ActiveSurfaces {
			app := strings.TrimSpace(surface.App)
			platform := strings.TrimSpace(surface.Platform)
			if app == "" || platform == "" {
				continue
			}
			key := telemetrySurfaceKey(app, platform)
			seen[key] = struct{}{}
			present := counts[key] > 0
			apiversioning.RecordActiveMobileTelemetry(apiversioning.ActiveMobileTelemetryMetric{
				App:         app,
				Platform:    platform,
				Environment: environment,
				Present:     present,
			})
			if !present {
				noTelemetry = true
			}
		}
		for surface, count := range counts {
			if _, ok := seen[surface]; ok {
				continue
			}
			app, platform := splitTelemetrySurface(surface)
			apiversioning.RecordActiveMobileTelemetry(apiversioning.ActiveMobileTelemetryMetric{
				App:         app,
				Platform:    platform,
				Environment: environment,
				Present:     count > 0,
			})
		}
		return noTelemetry
	}
	if len(counts) == 0 {
		apiversioning.RecordActiveMobileTelemetry(apiversioning.ActiveMobileTelemetryMetric{
			App:         "unknown",
			Platform:    "unknown",
			Environment: environment,
			Present:     false,
		})
		return true
	}
	noTelemetry := false
	for surface, count := range counts {
		app, platform := splitTelemetrySurface(surface)
		present := count > 0
		apiversioning.RecordActiveMobileTelemetry(apiversioning.ActiveMobileTelemetryMetric{
			App:         app,
			Platform:    platform,
			Environment: environment,
			Present:     present,
		})
		if !present {
			noTelemetry = true
		}
	}
	return noTelemetry
}

func telemetrySurfaceKey(app, platform string) string {
	return strings.TrimSpace(app) + "/" + strings.TrimSpace(platform)
}

func splitTelemetrySurface(surface string) (string, string) {
	parts := strings.SplitN(surface, "/", 2)
	app := strings.TrimSpace(parts[0])
	platform := ""
	if len(parts) == 2 {
		platform = strings.TrimSpace(parts[1])
	}
	if app == "" {
		app = "unknown"
	}
	if platform == "" {
		platform = "unknown"
	}
	return app, platform
}

func (j MobileCompatibilityAggregateJob) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}
