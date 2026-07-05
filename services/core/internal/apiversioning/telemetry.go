package apiversioning

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	CompatibilityCohortActiveInstall = "active_install"
	CompatibilityCohortRouteRequest  = "route_request"
	CompatibilityCohortSunsetGate    = "sunset_gate"
)

type RawCompatibilityObservation struct {
	ObservedAt        time.Time
	InstallID         string
	App               string
	Platform          string
	NativeVersion     SemVer
	RuntimeVersion    SemVer
	APIClientVersion  SemVer
	UpdateChannel     string
	RoutePattern      string
	Method            string
	Decision          string
	CohortType        string
	RequestCount      int64
	UnsupportedClient bool
}

type CompatibilityAggregateInput struct {
	Now                time.Time
	WindowStart        time.Time
	WindowEnd          time.Time
	BucketDuration     time.Duration
	RawTTL             time.Duration
	RawObservations    []RawCompatibilityObservation
	PolicyOrRouteID    string
	IdempotencyJobName string
}

type CompatibilityAggregateResult struct {
	WindowStart    time.Time
	WindowEnd      time.Time
	IdempotencyKey string
	Buckets        []CompatibilityObservationBucket
}

type CompatibilityObservationBucket struct {
	BucketStart                   time.Time `json:"bucket_start"`
	BucketDurationMinutes         int       `json:"bucket_duration_minutes"`
	App                           string    `json:"app,omitempty"`
	Platform                      string    `json:"platform,omitempty"`
	NativeVersionBucket           string    `json:"native_version_bucket,omitempty"`
	RuntimeVersionBucket          string    `json:"runtime_version_bucket,omitempty"`
	APIClientVersionBucket        string    `json:"api_client_version_bucket,omitempty"`
	Channel                       string    `json:"channel,omitempty"`
	RoutePattern                  string    `json:"route_pattern"`
	Method                        string    `json:"method"`
	Decision                      string    `json:"decision"`
	CohortType                    string    `json:"cohort_type"`
	RequestCount                  int64     `json:"request_count"`
	UnsupportedRequestCount       int64     `json:"unsupported_request_count"`
	DistinctInstallCountRounded   int64     `json:"distinct_install_count_rounded"`
	DistinctInstallHLLCardinality int64     `json:"distinct_install_hll_cardinality"`
	PrivacyThresholdMet           bool      `json:"privacy_threshold_met"`
	SourceWindowStart             time.Time `json:"source_window_start"`
	SourceWindowEnd               time.Time `json:"source_window_end"`
	DistinctInstallHLL            []byte    `json:"-"`
}

func BuildCompatibilityAggregateWindow(input CompatibilityAggregateInput) (CompatibilityAggregateResult, error) {
	if input.Now.IsZero() {
		input.Now = time.Now().UTC()
	}
	if input.RawTTL == 0 {
		input.RawTTL = 24 * time.Hour
	}
	if input.BucketDuration == 0 {
		input.BucketDuration = 15 * time.Minute
	}
	if !input.WindowEnd.After(input.WindowStart) || input.PolicyOrRouteID == "" || input.IdempotencyJobName == "" {
		return CompatibilityAggregateResult{}, errors.New("compatibility aggregate requires a valid window, policy_or_route_id, and job name")
	}
	type aggregate struct {
		bucket CompatibilityObservationBucket
		sketch *CompatibilityHLLSketch
		seen   map[string]struct{}
	}
	buckets := map[string]*aggregate{}
	for _, observation := range input.RawObservations {
		if input.Now.Sub(observation.ObservedAt) > input.RawTTL {
			return CompatibilityAggregateResult{}, fmt.Errorf("raw compatibility telemetry exceeds max ttl")
		}
		if observation.ObservedAt.Before(input.WindowStart) || !observation.ObservedAt.Before(input.WindowEnd) {
			continue
		}
		bucketStart := observation.ObservedAt.UTC().Truncate(input.BucketDuration)
		key := strings.Join([]string{
			bucketStart.Format(time.RFC3339),
			observation.App,
			observation.Platform,
			BucketSemVer(observation.NativeVersion),
			BucketSemVer(observation.RuntimeVersion),
			BucketSemVer(observation.APIClientVersion),
			observation.UpdateChannel,
			observation.RoutePattern,
			strings.ToUpper(observation.Method),
			observation.Decision,
			observation.CohortType,
		}, "\x00")
		entry := buckets[key]
		if entry == nil {
			entry = &aggregate{
				bucket: CompatibilityObservationBucket{
					BucketStart:            bucketStart,
					BucketDurationMinutes:  int(input.BucketDuration / time.Minute),
					App:                    observation.App,
					Platform:               observation.Platform,
					NativeVersionBucket:    BucketSemVer(observation.NativeVersion),
					RuntimeVersionBucket:   BucketSemVer(observation.RuntimeVersion),
					APIClientVersionBucket: BucketSemVer(observation.APIClientVersion),
					Channel:                observation.UpdateChannel,
					RoutePattern:           observation.RoutePattern,
					Method:                 strings.ToUpper(observation.Method),
					Decision:               observation.Decision,
					CohortType:             observation.CohortType,
					SourceWindowStart:      input.WindowStart.UTC(),
					SourceWindowEnd:        input.WindowEnd.UTC(),
				},
				sketch: NewCompatibilityHLLSketch(),
				seen:   map[string]struct{}{},
			}
			buckets[key] = entry
		}
		count := observation.RequestCount
		if count <= 0 {
			count = 1
		}
		entry.bucket.RequestCount += count
		if observation.UnsupportedClient {
			entry.bucket.UnsupportedRequestCount += count
		}
		if observation.InstallID != "" {
			entry.sketch.Add(observation.InstallID)
			entry.seen[observation.InstallID] = struct{}{}
		}
	}
	result := CompatibilityAggregateResult{
		WindowStart:    input.WindowStart.UTC(),
		WindowEnd:      input.WindowEnd.UTC(),
		IdempotencyKey: fmt.Sprintf("%s/%s/%s", input.IdempotencyJobName, input.WindowStart.UTC().Format(time.RFC3339), input.PolicyOrRouteID),
		Buckets:        []CompatibilityObservationBucket{},
	}
	for _, entry := range buckets {
		distinct := entry.sketch.Cardinality()
		entry.bucket.DistinctInstallHLL = entry.sketch.MarshalBinary()
		entry.bucket.DistinctInstallHLLCardinality = distinct
		exactDistinct := int64(len(entry.seen))
		if exactDistinct >= 50 && distinct >= 50 {
			entry.bucket.PrivacyThresholdMet = true
			entry.bucket.DistinctInstallCountRounded = roundInstallCount(exactDistinct)
		}
		RecordMobileActiveInstall(entry.bucket)
		result.Buckets = append(result.Buckets, entry.bucket)
	}
	sort.Slice(result.Buckets, func(i, j int) bool {
		left := result.Buckets[i]
		right := result.Buckets[j]
		if left.App != right.App {
			return left.App < right.App
		}
		if left.Platform != right.Platform {
			return left.Platform < right.Platform
		}
		return left.RoutePattern < right.RoutePattern
	})
	return result, nil
}

func roundInstallCount(value int64) int64 {
	return ((value + 5) / 10) * 10
}
