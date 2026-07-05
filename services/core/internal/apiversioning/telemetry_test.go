package apiversioning

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestTelemetryAggregationBucketsVersionsSuppressesSmallCohortsAndDropsRawInstallIDs(t *testing.T) {
	windowStart := time.Date(2026, 6, 28, 0, 0, 0, 0, time.UTC)
	now := windowStart.Add(24 * time.Hour)
	raw := []RawCompatibilityObservation{}
	for i := 0; i < 49; i++ {
		raw = append(raw, RawCompatibilityObservation{
			ObservedAt:        windowStart.Add(time.Duration(i) * time.Minute),
			InstallID:         fmt.Sprintf("inst_small_cohort_%s_%02d", strings.Repeat("a", 12), i),
			App:               MobileAppCustomer,
			Platform:          MobilePlatformAndroid,
			NativeVersion:     mustParseSemVerValue("2.7.1"),
			RuntimeVersion:    mustParseSemVerValue("2.7.0"),
			APIClientVersion:  mustParseSemVerValue("1.14.2"),
			UpdateChannel:     MobileChannelProduction,
			RoutePattern:      "/v1/customer/orders",
			Method:            "GET",
			Decision:          string(DecisionAllow),
			CohortType:        CompatibilityCohortActiveInstall,
			RequestCount:      1,
			UnsupportedClient: false,
		})
	}
	for i := 0; i < 55; i++ {
		raw = append(raw, RawCompatibilityObservation{
			ObservedAt:        windowStart.Add(time.Duration(i) * time.Minute),
			InstallID:         fmt.Sprintf("inst_large_cohort_%s_%02d", strings.Repeat("b", 12), i),
			App:               MobileAppCustomer,
			Platform:          MobilePlatformIOS,
			NativeVersion:     mustParseSemVerValue("2.7.1"),
			RuntimeVersion:    mustParseSemVerValue("2.7.0"),
			APIClientVersion:  mustParseSemVerValue("1.14.2"),
			UpdateChannel:     MobileChannelProduction,
			RoutePattern:      "/v1/customer/orders",
			Method:            "GET",
			Decision:          string(DecisionAllow),
			CohortType:        CompatibilityCohortActiveInstall,
			RequestCount:      1,
			UnsupportedClient: false,
		})
	}

	result, err := BuildCompatibilityAggregateWindow(CompatibilityAggregateInput{
		Now:                now,
		WindowStart:        windowStart,
		WindowEnd:          windowStart.Add(24 * time.Hour),
		BucketDuration:     24 * time.Hour,
		RawTTL:             24 * time.Hour,
		RawObservations:    raw,
		PolicyOrRouteID:    "route-v1-customer-orders",
		IdempotencyJobName: "mobile_compatibility_aggregate",
	})
	if err != nil {
		t.Fatalf("BuildCompatibilityAggregateWindow returned error: %v", err)
	}
	if result.IdempotencyKey != "mobile_compatibility_aggregate/2026-06-28T00:00:00Z/route-v1-customer-orders" {
		t.Fatalf("idempotency key = %q", result.IdempotencyKey)
	}
	if len(result.Buckets) != 2 {
		t.Fatalf("bucket count = %d, want 2: %#v", len(result.Buckets), result.Buckets)
	}
	for _, bucket := range result.Buckets {
		if bucket.NativeVersionBucket != "2.7.x" || bucket.RuntimeVersionBucket != "2.7.x" || bucket.APIClientVersionBucket != "1.14.x" {
			t.Fatalf("version buckets not bounded: %#v", bucket)
		}
		if bucket.Platform == MobilePlatformAndroid && (bucket.PrivacyThresholdMet || bucket.DistinctInstallCountRounded != 0) {
			t.Fatalf("small cohort must be suppressed: %#v", bucket)
		}
		if bucket.Platform == MobilePlatformIOS && (!bucket.PrivacyThresholdMet || bucket.DistinctInstallCountRounded != 60) {
			t.Fatalf("large cohort rounded count = %#v, want threshold met and rounded 60", bucket)
		}
		encoded, _ := json.Marshal(bucket)
		if strings.Contains(string(encoded), "inst_") {
			t.Fatalf("aggregate bucket leaked raw install id: %s", encoded)
		}
	}
}

func TestTelemetryAggregationRejectsRawObservationsOlderThanTTL(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	_, err := BuildCompatibilityAggregateWindow(CompatibilityAggregateInput{
		Now:            now,
		WindowStart:    now.Add(-25 * time.Hour),
		WindowEnd:      now.Add(-24 * time.Hour),
		BucketDuration: 15 * time.Minute,
		RawTTL:         24 * time.Hour,
		RawObservations: []RawCompatibilityObservation{{
			ObservedAt:       now.Add(-25 * time.Hour),
			InstallID:        "inst_older_than_ttl_123",
			App:              MobileAppCustomer,
			Platform:         MobilePlatformAndroid,
			NativeVersion:    mustParseSemVerValue("2.7.1"),
			RuntimeVersion:   mustParseSemVerValue("2.7.0"),
			APIClientVersion: mustParseSemVerValue("1.14.2"),
			RoutePattern:     "/v1/customer/orders",
			Method:           "GET",
			Decision:         string(DecisionAllow),
			CohortType:       CompatibilityCohortRouteRequest,
			RequestCount:     1,
		}},
		PolicyOrRouteID:    "route-v1-customer-orders",
		IdempotencyJobName: "mobile_compatibility_aggregate",
	})
	if err == nil {
		t.Fatalf("raw telemetry older than max TTL must be rejected")
	}
}

func TestPostgresCompatibilityTelemetrySinkPersistsRawObservationsWithHashedInstallIDs(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	now := time.Date(2026, 6, 29, 10, 30, 0, 0, time.UTC)
	installID := fmt.Sprintf("inst_persistent_%012d", time.Now().UnixNano()%1_000_000_000_000)
	installIDHash := compatibilityTelemetryInstallIDHash(installID)
	sink := NewPostgresCompatibilityTelemetrySink(pool, func() time.Time { return now })
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM api_raw_compatibility_observation WHERE install_id_hash = $1`, installIDHash); err != nil {
			t.Fatalf("cleanup raw compatibility telemetry: %v", err)
		}
	})

	if err := sink.RecordRawCompatibilityObservation(ctx, RawCompatibilityObservation{
		ObservedAt:        now.Add(-5 * time.Minute),
		InstallID:         installID,
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		NativeVersion:     mustParseSemVerValue("2.7.1"),
		RuntimeVersion:    mustParseSemVerValue("2.7.0"),
		APIClientVersion:  mustParseSemVerValue("1.14.2"),
		UpdateChannel:     MobileChannelProduction,
		RoutePattern:      "/v1/_meta/version-policy",
		Method:            "get",
		Decision:          string(DecisionAllow),
		CohortType:        CompatibilityCohortActiveInstall,
		RequestCount:      1,
		UnsupportedClient: false,
	}); err != nil {
		t.Fatalf("RecordRawCompatibilityObservation: %v", err)
	}

	raw, err := sink.ReadRawCompatibilityObservations(context.Background(), now.Add(-15*time.Minute), now)
	if err != nil {
		t.Fatalf("ReadRawCompatibilityObservations: %v", err)
	}
	var found RawCompatibilityObservation
	for _, observation := range raw {
		if observation.InstallID == installIDHash {
			found = observation
			break
		}
	}
	if found.InstallID == "" {
		t.Fatalf("persisted raw observation not found in %#v", raw)
	}
	if found.InstallID == installID || strings.Contains(found.InstallID, "inst_persistent_") {
		t.Fatalf("persistent telemetry returned raw install identifier: %#v", found)
	}
	if found.Method != "GET" || found.NativeVersion.String() != "2.7.1" || found.APIClientVersion.String() != "1.14.2" {
		t.Fatalf("persisted raw observation was not round-tripped safely: %#v", found)
	}
	var rawInstallIDRows int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM api_raw_compatibility_observation
		WHERE install_id_hash = $1
	`, installID).Scan(&rawInstallIDRows); err != nil {
		t.Fatalf("query raw install id persistence: %v", err)
	}
	if rawInstallIDRows != 0 {
		t.Fatalf("raw install identifier persisted in compatibility telemetry table")
	}

	counts, err := sink.CountActiveMobileTelemetrySince(context.Background(), now.Add(-30*time.Minute))
	if err != nil {
		t.Fatalf("CountActiveMobileTelemetrySince: %v", err)
	}
	if counts[MobileAppCustomer+"/"+MobilePlatformAndroid] == 0 {
		t.Fatalf("active mobile telemetry count missing for customer/android: %#v", counts)
	}

	if err := sink.DeleteRawCompatibilityObservationsBefore(context.Background(), now); err != nil {
		t.Fatalf("DeleteRawCompatibilityObservationsBefore: %v", err)
	}
	raw, err = sink.ReadRawCompatibilityObservations(context.Background(), now.Add(-15*time.Minute), now)
	if err != nil {
		t.Fatalf("ReadRawCompatibilityObservations after delete: %v", err)
	}
	for _, observation := range raw {
		if observation.InstallID == installIDHash {
			t.Fatalf("raw observation survived retention delete: %#v", observation)
		}
	}
}
