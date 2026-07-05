package apiversioning

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	coredb "github.com/zapna/core/internal/db"
)

type RawCompatibilityTelemetrySink interface {
	RecordRawCompatibilityObservation(context.Context, RawCompatibilityObservation) error
}

type CompatibilityTelemetrySink interface {
	RawCompatibilityTelemetrySink
	ReadRawCompatibilityObservations(context.Context, time.Time, time.Time) ([]RawCompatibilityObservation, error)
	CountActiveMobileTelemetrySince(context.Context, time.Time) (map[string]int, error)
	DeleteRawCompatibilityObservationsBefore(context.Context, time.Time) error
}

type TransientCompatibilityTelemetrySink struct {
	mu           sync.Mutex
	now          func() time.Time
	maxRetention time.Duration
	observations []RawCompatibilityObservation
}

func NewTransientCompatibilityTelemetrySink(now func() time.Time) *TransientCompatibilityTelemetrySink {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &TransientCompatibilityTelemetrySink{
		now:          now,
		maxRetention: 24 * time.Hour,
		observations: []RawCompatibilityObservation{},
	}
}

func (s *TransientCompatibilityTelemetrySink) RecordRawCompatibilityObservation(_ context.Context, observation RawCompatibilityObservation) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	if observation.ObservedAt.IsZero() {
		observation.ObservedAt = now
	}
	observation.ObservedAt = observation.ObservedAt.UTC()
	s.deleteBeforeLocked(now.Add(-s.maxRetention))
	if now.Sub(observation.ObservedAt) > s.maxRetention {
		return nil
	}
	s.observations = append(s.observations, observation)
	return nil
}

func (s *TransientCompatibilityTelemetrySink) ReadRawCompatibilityObservations(_ context.Context, windowStart, windowEnd time.Time) ([]RawCompatibilityObservation, error) {
	if s == nil {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleteBeforeLocked(s.now().UTC().Add(-s.maxRetention))
	result := []RawCompatibilityObservation{}
	for _, observation := range s.observations {
		if observation.ObservedAt.Before(windowStart) || !observation.ObservedAt.Before(windowEnd) {
			continue
		}
		result = append(result, observation)
	}
	return result, nil
}

func (s *TransientCompatibilityTelemetrySink) CountActiveMobileTelemetrySince(_ context.Context, since time.Time) (map[string]int, error) {
	if s == nil {
		return map[string]int{}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleteBeforeLocked(s.now().UTC().Add(-s.maxRetention))
	counts := map[string]int{}
	for _, observation := range s.observations {
		if observation.ObservedAt.Before(since) || observation.CohortType != CompatibilityCohortActiveInstall {
			continue
		}
		counts[observation.App+"/"+observation.Platform]++
	}
	return counts, nil
}

func (s *TransientCompatibilityTelemetrySink) DeleteRawCompatibilityObservationsBefore(_ context.Context, before time.Time) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleteBeforeLocked(before)
	return nil
}

func (s *TransientCompatibilityTelemetrySink) deleteBeforeLocked(before time.Time) {
	kept := s.observations[:0]
	for _, observation := range s.observations {
		if observation.ObservedAt.Before(before) {
			continue
		}
		kept = append(kept, observation)
	}
	s.observations = kept
}

type PostgresCompatibilityTelemetrySink struct {
	db           registryDB
	now          func() time.Time
	maxRetention time.Duration
}

func NewPostgresCompatibilityTelemetrySink(db registryDB, now func() time.Time) *PostgresCompatibilityTelemetrySink {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &PostgresCompatibilityTelemetrySink{db: db, now: now, maxRetention: 24 * time.Hour}
}

func (s *PostgresCompatibilityTelemetrySink) RecordRawCompatibilityObservation(ctx context.Context, observation RawCompatibilityObservation) error {
	if s == nil || s.db == nil {
		return errors.New("persistent compatibility telemetry database is unavailable")
	}
	if observation.ObservedAt.IsZero() {
		observation.ObservedAt = s.now().UTC()
	}
	observation.ObservedAt = observation.ObservedAt.UTC()
	if s.now().UTC().Sub(observation.ObservedAt) > s.maxRetention {
		return nil
	}
	if observation.RequestCount <= 0 {
		observation.RequestCount = 1
	}
	installIDHash := compatibilityTelemetryInstallIDHash(observation.InstallID)
	return coredb.WithPlatformGlobal(ctx, s.db, compatibilityTelemetryPlatformContext("record"), func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_raw_compatibility_observation (
			  observed_at, install_id_hash, app, platform, native_version, runtime_version,
			  api_client_version, update_channel, route_pattern, method, decision,
			  cohort_type, request_count, unsupported_client
			)
			VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7, $8, $9, upper($10), $11, $12, $13, $14)
		`, observation.ObservedAt, installIDHash, observation.App, observation.Platform,
			observation.NativeVersion.String(), observation.RuntimeVersion.String(), observation.APIClientVersion.String(),
			observation.UpdateChannel, observation.RoutePattern, observation.Method, observation.Decision,
			observation.CohortType, observation.RequestCount, observation.UnsupportedClient)
		return err
	})
}

func (s *PostgresCompatibilityTelemetrySink) ReadRawCompatibilityObservations(ctx context.Context, windowStart, windowEnd time.Time) ([]RawCompatibilityObservation, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("persistent compatibility telemetry database is unavailable")
	}
	result := []RawCompatibilityObservation{}
	err := coredb.WithPlatformGlobal(ctx, s.db, compatibilityTelemetryPlatformContext("read"), func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT observed_at, COALESCE(install_id_hash, ''), app, platform, native_version, runtime_version,
			       api_client_version, update_channel, route_pattern, method, decision, cohort_type,
			       request_count, unsupported_client
			FROM api_raw_compatibility_observation
			WHERE observed_at >= $1
			  AND observed_at < $2
			ORDER BY observed_at, route_pattern, method
		`, windowStart.UTC(), windowEnd.UTC())
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var observation RawCompatibilityObservation
			var nativeVersion string
			var runtimeVersion string
			var apiClientVersion string
			if err := rows.Scan(
				&observation.ObservedAt,
				&observation.InstallID,
				&observation.App,
				&observation.Platform,
				&nativeVersion,
				&runtimeVersion,
				&apiClientVersion,
				&observation.UpdateChannel,
				&observation.RoutePattern,
				&observation.Method,
				&observation.Decision,
				&observation.CohortType,
				&observation.RequestCount,
				&observation.UnsupportedClient,
			); err != nil {
				return err
			}
			parsedNative, err := ParseSemVer(nativeVersion)
			if err != nil {
				return err
			}
			parsedRuntime, err := ParseSemVer(runtimeVersion)
			if err != nil {
				return err
			}
			parsedClient, err := ParseSemVer(apiClientVersion)
			if err != nil {
				return err
			}
			observation.ObservedAt = observation.ObservedAt.UTC()
			observation.NativeVersion = parsedNative
			observation.RuntimeVersion = parsedRuntime
			observation.APIClientVersion = parsedClient
			result = append(result, observation)
		}
		return rows.Err()
	})
	return result, err
}

func (s *PostgresCompatibilityTelemetrySink) CountActiveMobileTelemetrySince(ctx context.Context, since time.Time) (map[string]int, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("persistent compatibility telemetry database is unavailable")
	}
	counts := map[string]int{}
	err := coredb.WithPlatformGlobal(ctx, s.db, compatibilityTelemetryPlatformContext("count_active_mobile"), func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT app, platform, COUNT(*)::int
			FROM api_raw_compatibility_observation
			WHERE observed_at >= $1
			  AND cohort_type = $2
			GROUP BY app, platform
		`, since.UTC(), CompatibilityCohortActiveInstall)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var app string
			var platform string
			var count int
			if err := rows.Scan(&app, &platform, &count); err != nil {
				return err
			}
			counts[app+"/"+platform] = count
		}
		return rows.Err()
	})
	return counts, err
}

func (s *PostgresCompatibilityTelemetrySink) DeleteRawCompatibilityObservationsBefore(ctx context.Context, before time.Time) error {
	if s == nil || s.db == nil {
		return errors.New("persistent compatibility telemetry database is unavailable")
	}
	return coredb.WithPlatformGlobal(ctx, s.db, compatibilityTelemetryPlatformContext("delete_before"), func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			DELETE FROM api_raw_compatibility_observation
			WHERE observed_at < $1
		`, before.UTC())
		return err
	})
}

func compatibilityTelemetryInstallIDHash(installID string) string {
	installID = strings.TrimSpace(installID)
	if installID == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(installID))
	return "sha256:" + hex.EncodeToString(digest[:])
}

func compatibilityTelemetryPlatformContext(action string) coredb.PlatformContext {
	return coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api.compatibility_telemetry." + action,
		RequestID: "system:api-compatibility-telemetry",
		ActorID:   "system:api-compatibility-telemetry",
	}
}
