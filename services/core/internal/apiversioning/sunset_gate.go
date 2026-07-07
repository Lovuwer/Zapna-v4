package apiversioning

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
)

type SunsetGateSurface struct {
	App                           string
	Platform                      string
	MinCompatibleNativeVersion    SemVer
	MinCompatibleAPIClientVersion SemVer
}

type SunsetGateObservation struct {
	SourceWindowStart               time.Time
	SourceWindowEnd                 time.Time
	App                             string
	Platform                        string
	RoutePattern                    string
	Method                          string
	CohortType                      string
	NativeVersion                   string
	APIClientVersion                string
	RequestCount                    int64
	UnsupportedRequestCount         int64
	DistinctInstallCountRounded     int64
	ActiveInstallHLLCardinality     int64
	CompatibleInstallHLLCardinality int64
	PrivacyThresholdMet             bool
	DashboardCellRestrictedPassID   string
}

type SunsetGateInput struct {
	Now                   time.Time
	RoutePattern          string
	Method                string
	AffectedSurfaces      []SunsetGateSurface
	Observations          []SunsetGateObservation
	ReleaseOwnerApproved  bool
	APIPlatformApproved   bool
	MobileImpactMatrixSet bool
	DashboardQueryIDs     []string
	EvidenceIDs           []string
}

type SunsetGateEvidence struct {
	Pass                       bool      `json:"pass"`
	ConsecutiveCompleteUTCDays int       `json:"consecutive_complete_utc_days"`
	QueryWindowStart           time.Time `json:"query_window_start"`
	QueryWindowEnd             time.Time `json:"query_window_end"`
	PrivacyThresholdMet        bool      `json:"privacy_threshold_met"`
	RoundedCountsOnly          bool      `json:"rounded_counts_only"`
	DashboardQueryIDs          []string  `json:"dashboard_query_ids"`
	EvidenceIDs                []string  `json:"evidence_ids"`
}

type CompatibilityObservationWindow struct {
	RoutePattern                  string
	Method                        string
	App                           string
	Platform                      string
	NativeVersionBucket           string
	APIClientVersionBucket        string
	CohortType                    string
	SourceWindowStart             time.Time
	SourceWindowEnd               time.Time
	RequestCount                  int64
	UnsupportedRequestCount       int64
	DistinctInstallHLL            []byte
	DistinctInstallHLLCardinality int64
	DistinctInstallCountRounded   int64
	PrivacyThresholdMet           bool
}

type SunsetGateObservationBuildInput struct {
	Now              time.Time
	RoutePattern     string
	Method           string
	AffectedSurfaces []SunsetGateSurface
	Windows          []CompatibilityObservationWindow
}

type SunsetGateResult struct {
	Pass                       bool      `json:"pass"`
	BlockReasons               []string  `json:"block_reasons,omitempty"`
	ConsecutiveCompleteUTCDays int       `json:"consecutive_complete_utc_days"`
	QueryWindowStart           time.Time `json:"query_window_start"`
	QueryWindowEnd             time.Time `json:"query_window_end"`
	DashboardQueryIDs          []string  `json:"dashboard_query_ids"`
	EvidenceIDs                []string  `json:"evidence_ids"`
	ReleaseOwnerApproved       bool      `json:"release_owner_approved"`
	APIPlatformOwnerApproved   bool      `json:"api_platform_owner_approved"`
}

func EvaluateSunsetGate(input SunsetGateInput) SunsetGateResult {
	now := input.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	windowEnd := now.UTC().Truncate(24 * time.Hour)
	windowStart := windowEnd.AddDate(0, 0, -14)
	result := SunsetGateResult{
		QueryWindowStart:         windowStart,
		QueryWindowEnd:           windowEnd,
		DashboardQueryIDs:        append([]string(nil), input.DashboardQueryIDs...),
		EvidenceIDs:              append([]string(nil), input.EvidenceIDs...),
		ReleaseOwnerApproved:     input.ReleaseOwnerApproved,
		APIPlatformOwnerApproved: input.APIPlatformApproved,
	}
	addBlock := func(reason string) {
		if !contains(result.BlockReasons, reason) {
			result.BlockReasons = append(result.BlockReasons, reason)
		}
	}
	if !input.MobileImpactMatrixSet {
		addBlock("mobile_impact_matrix_missing")
	}
	if !input.ReleaseOwnerApproved {
		addBlock("release_owner_approval_missing")
	}
	if !input.APIPlatformApproved {
		addBlock("api_platform_owner_approval_missing")
	}
	if len(input.DashboardQueryIDs) == 0 {
		addBlock("dashboard_query_evidence_missing")
	}
	if len(input.EvidenceIDs) == 0 {
		addBlock("sunset_gate_evidence_id_missing")
	}
	for day := windowStart; day.Before(windowEnd); day = day.AddDate(0, 0, 1) {
		if evaluateSunsetGateDay(input, day, addBlock) {
			result.ConsecutiveCompleteUTCDays++
			continue
		}
		result.ConsecutiveCompleteUTCDays = 0
	}
	if result.ConsecutiveCompleteUTCDays < 14 {
		addBlock("fourteen_complete_utc_days_missing")
	}
	sort.Strings(result.BlockReasons)
	result.Pass = len(result.BlockReasons) == 0
	for _, surface := range input.AffectedSurfaces {
		const gateType = "fourteen_day_compatibility"
		RecordSunsetGatePass(input.RoutePattern, input.Method, surface, gateType, result.Pass)
		RecordSunsetGateEvidence(input.RoutePattern, input.Method, surface, gateType, result.QueryWindowStart, result.QueryWindowEnd, roundedActiveInstallsForSunsetSurface(input, surface, result.QueryWindowStart, result.QueryWindowEnd))
	}
	return result
}

func BuildSunsetGateObservationsFromCompatibilityWindows(input SunsetGateObservationBuildInput) []SunsetGateObservation {
	now := input.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	method := strings.ToUpper(input.Method)
	windowEnd := now.UTC().Truncate(24 * time.Hour)
	windowStart := windowEnd.AddDate(0, 0, -14)
	observations := []SunsetGateObservation{}
	for day := windowStart; day.Before(windowEnd); day = day.AddDate(0, 0, 1) {
		activeStart := day.AddDate(0, 0, -14)
		for _, surface := range input.AffectedSurfaces {
			activeSketches := [][]byte{}
			compatibleSketches := [][]byte{}
			for _, window := range input.Windows {
				if window.CohortType != CompatibilityCohortActiveInstall ||
					window.App != surface.App ||
					window.Platform != surface.Platform ||
					!strings.EqualFold(window.Method, method) ||
					!activeInstallObservationAppliesToRoute(window.RoutePattern, input.RoutePattern) ||
					window.SourceWindowStart.Before(activeStart) ||
					window.SourceWindowEnd.After(day) {
					continue
				}
				activeSketches = append(activeSketches, window.DistinctInstallHLL)
				if bucketSemVerCompatible(window.NativeVersionBucket, surface.MinCompatibleNativeVersion) ||
					bucketSemVerCompatible(window.APIClientVersionBucket, surface.MinCompatibleAPIClientVersion) {
					compatibleSketches = append(compatibleSketches, window.DistinctInstallHLL)
				}
			}
			if len(activeSketches) > 0 {
				_, activeCardinality := MergeCompatibilityHLLSketches(activeSketches...)
				_, compatibleCardinality := MergeCompatibilityHLLSketches(compatibleSketches...)
				observations = append(observations, SunsetGateObservation{
					SourceWindowStart:               activeStart,
					SourceWindowEnd:                 day,
					App:                             surface.App,
					Platform:                        surface.Platform,
					RoutePattern:                    input.RoutePattern,
					Method:                          method,
					CohortType:                      CompatibilityCohortActiveInstall,
					DistinctInstallCountRounded:     roundInstallCount(activeCardinality),
					ActiveInstallHLLCardinality:     activeCardinality,
					CompatibleInstallHLLCardinality: compatibleCardinality,
					PrivacyThresholdMet:             activeCardinality >= 50,
					DashboardCellRestrictedPassID:   "restricted-hll:" + input.RoutePattern + ":" + surface.App + ":" + surface.Platform + ":" + day.Format("2006-01-02"),
				})
			}
			routeRequest := SunsetGateObservation{
				SourceWindowStart: day,
				SourceWindowEnd:   day.Add(24 * time.Hour),
				App:               surface.App,
				Platform:          surface.Platform,
				RoutePattern:      input.RoutePattern,
				Method:            method,
				CohortType:        CompatibilityCohortRouteRequest,
			}
			routeSketches := [][]byte{}
			routePrivacyMet := true
			for _, window := range input.Windows {
				if window.CohortType != CompatibilityCohortRouteRequest ||
					window.RoutePattern != input.RoutePattern ||
					window.App != surface.App ||
					window.Platform != surface.Platform ||
					!strings.EqualFold(window.Method, method) ||
					window.SourceWindowStart.Before(day) ||
					window.SourceWindowEnd.After(day.Add(24*time.Hour)) {
					continue
				}
				routeRequest.RequestCount += window.RequestCount
				routeRequest.UnsupportedRequestCount += window.UnsupportedRequestCount
				routeSketches = append(routeSketches, window.DistinctInstallHLL)
				if !window.PrivacyThresholdMet {
					routePrivacyMet = false
				}
			}
			if routeRequest.RequestCount > 0 {
				_, routeCardinality := MergeCompatibilityHLLSketches(routeSketches...)
				routeRequest.DistinctInstallCountRounded = roundInstallCount(routeCardinality)
				routeRequest.PrivacyThresholdMet = routePrivacyMet && routeCardinality >= 50
				observations = append(observations, routeRequest)
			}
		}
	}
	return observations
}

func evaluateSunsetGateDay(input SunsetGateInput, day time.Time, addBlock func(string)) bool {
	dayPass := true
	totalRouteRequests := int64(0)
	totalUnsupportedRequests := int64(0)
	activeWindowStart := day.AddDate(0, 0, -14)
	for _, surface := range input.AffectedSurfaces {
		denominator := int64(0)
		numerator := int64(0)
		hasActiveInstallTelemetry := false
		for _, observation := range input.Observations {
			if !strings.EqualFold(observation.Method, input.Method) ||
				observation.App != surface.App ||
				observation.Platform != surface.Platform {
				continue
			}
			switch observation.CohortType {
			case CompatibilityCohortActiveInstall:
				if !observation.SourceWindowStart.Equal(activeWindowStart) || !observation.SourceWindowEnd.Equal(day) ||
					!activeInstallObservationAppliesToRoute(observation.RoutePattern, input.RoutePattern) {
					continue
				}
				if !observation.PrivacyThresholdMet || observation.DistinctInstallCountRounded < 50 {
					addBlock("privacy_threshold_missing")
					dayPass = false
				}
				if observation.ActiveInstallHLLCardinality <= 0 {
					addBlock("restricted_hll_cardinality_missing")
					dayPass = false
					continue
				}
				hasActiveInstallTelemetry = true
				if observation.ActiveInstallHLLCardinality > denominator {
					denominator = observation.ActiveInstallHLLCardinality
				}
				if observation.CompatibleInstallHLLCardinality > numerator {
					numerator = observation.CompatibleInstallHLLCardinality
				}
			case CompatibilityCohortRouteRequest:
				if observation.RoutePattern != input.RoutePattern || !sameSunsetDay(observation, day) {
					continue
				}
				if !observation.PrivacyThresholdMet {
					addBlock("privacy_threshold_missing")
					dayPass = false
				}
				totalRouteRequests += observation.RequestCount
				totalUnsupportedRequests += observation.UnsupportedRequestCount
			}
		}
		if !hasActiveInstallTelemetry || denominator == 0 {
			addBlock("active_install_telemetry_missing")
			dayPass = false
			continue
		}
		if float64(numerator)/float64(denominator) < 0.95 {
			addBlock("compatible_install_share_below_threshold")
			dayPass = false
		}
	}
	if totalRouteRequests == 0 {
		return dayPass
	}
	if float64(totalUnsupportedRequests)/float64(totalRouteRequests) >= 0.001 {
		addBlock("unsupported_client_request_share_above_threshold")
		dayPass = false
	}
	return dayPass
}

func roundedActiveInstallsForSunsetSurface(input SunsetGateInput, surface SunsetGateSurface, windowStart time.Time, windowEnd time.Time) int64 {
	var rounded int64
	for _, observation := range input.Observations {
		if observation.CohortType != CompatibilityCohortActiveInstall ||
			observation.App != surface.App ||
			observation.Platform != surface.Platform ||
			!strings.EqualFold(observation.Method, input.Method) ||
			!activeInstallObservationAppliesToRoute(observation.RoutePattern, input.RoutePattern) ||
			observation.SourceWindowStart.Before(windowStart) ||
			observation.SourceWindowEnd.After(windowEnd) ||
			!observation.PrivacyThresholdMet ||
			observation.DistinctInstallCountRounded < 50 {
			continue
		}
		if rounded == 0 || observation.DistinctInstallCountRounded < rounded {
			rounded = observation.DistinctInstallCountRounded
		}
	}
	return rounded
}

func activeInstallObservationAppliesToRoute(observationRoute, routePattern string) bool {
	return observationRoute == "" || observationRoute == routePattern || observationRoute == "/v1/_meta/version-policy"
}

func sameSunsetDay(observation SunsetGateObservation, day time.Time) bool {
	return observation.SourceWindowStart.Equal(day) && observation.SourceWindowEnd.Equal(day.Add(24*time.Hour))
}

func sunsetObservationCompatible(observation SunsetGateObservation, surface SunsetGateSurface) bool {
	native, nativeErr := ParseSemVer(observation.NativeVersion)
	client, clientErr := ParseSemVer(observation.APIClientVersion)
	return (nativeErr == nil && CompareSemVer(native, surface.MinCompatibleNativeVersion) >= 0) ||
		(clientErr == nil && CompareSemVer(client, surface.MinCompatibleAPIClientVersion) >= 0)
}

func bucketSemVerCompatible(bucket string, minimum SemVer) bool {
	parts := strings.Split(bucket, ".")
	if len(parts) < 2 {
		return false
	}
	major, majorOK := parsePositiveInt(parts[0])
	minor, minorOK := parsePositiveInt(parts[1])
	if !majorOK || !minorOK {
		return false
	}
	if major != minimum.Major {
		return major > minimum.Major
	}
	if minor != minimum.Minor {
		return minor > minimum.Minor
	}
	return minimum.Patch == 0
}

func parsePositiveInt(value string) (int, bool) {
	parsed := 0
	if value == "" {
		return 0, false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, false
		}
		parsed = parsed*10 + int(char-'0')
	}
	return parsed, true
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func SunsetGateEvidenceFromMap(value map[string]any) (SunsetGateEvidence, error) {
	if len(value) == 0 {
		return SunsetGateEvidence{}, json.Unmarshal([]byte(`{}`), &struct{}{})
	}
	body, err := json.Marshal(value)
	if err != nil {
		return SunsetGateEvidence{}, err
	}
	var raw struct {
		Pass                       bool     `json:"pass"`
		ConsecutiveCompleteUTCDays int      `json:"consecutive_complete_utc_days"`
		QueryWindowStart           string   `json:"query_window_start"`
		QueryWindowEnd             string   `json:"query_window_end"`
		PrivacyThresholdMet        bool     `json:"privacy_threshold_met"`
		RoundedCountsOnly          bool     `json:"rounded_counts_only"`
		DashboardQueryIDs          []string `json:"dashboard_query_ids"`
		EvidenceIDs                []string `json:"evidence_ids"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return SunsetGateEvidence{}, err
	}
	start, startErr := time.Parse(time.RFC3339, raw.QueryWindowStart)
	end, endErr := time.Parse(time.RFC3339, raw.QueryWindowEnd)
	if startErr != nil {
		return SunsetGateEvidence{}, startErr
	}
	if endErr != nil {
		return SunsetGateEvidence{}, endErr
	}
	return SunsetGateEvidence{
		Pass:                       raw.Pass,
		ConsecutiveCompleteUTCDays: raw.ConsecutiveCompleteUTCDays,
		QueryWindowStart:           start.UTC(),
		QueryWindowEnd:             end.UTC(),
		PrivacyThresholdMet:        raw.PrivacyThresholdMet,
		RoundedCountsOnly:          raw.RoundedCountsOnly,
		DashboardQueryIDs:          raw.DashboardQueryIDs,
		EvidenceIDs:                raw.EvidenceIDs,
	}, nil
}

func (e SunsetGateEvidence) Valid() bool {
	return e.Pass &&
		e.ConsecutiveCompleteUTCDays >= 14 &&
		e.PrivacyThresholdMet &&
		e.RoundedCountsOnly &&
		e.QueryWindowEnd.After(e.QueryWindowStart) &&
		e.QueryWindowStart.Equal(e.QueryWindowStart.UTC().Truncate(24*time.Hour)) &&
		e.QueryWindowEnd.Equal(e.QueryWindowEnd.UTC().Truncate(24*time.Hour)) &&
		len(e.DashboardQueryIDs) > 0 &&
		len(e.EvidenceIDs) > 0
}

func SunsetGateEvidenceFromResult(result SunsetGateResult, evidenceID string) SunsetGateEvidence {
	evidenceIDs := append([]string(nil), result.EvidenceIDs...)
	if strings.TrimSpace(evidenceID) != "" && !contains(evidenceIDs, evidenceID) {
		evidenceIDs = append(evidenceIDs, evidenceID)
	}
	return SunsetGateEvidence{
		Pass:                       result.Pass,
		ConsecutiveCompleteUTCDays: result.ConsecutiveCompleteUTCDays,
		QueryWindowStart:           result.QueryWindowStart,
		QueryWindowEnd:             result.QueryWindowEnd,
		PrivacyThresholdMet:        result.Pass,
		RoundedCountsOnly:          true,
		DashboardQueryIDs:          append([]string(nil), result.DashboardQueryIDs...),
		EvidenceIDs:                evidenceIDs,
	}
}

func SunsetGateEvidencePayload(evidenceID string, result SunsetGateResult) map[string]any {
	evidence := SunsetGateEvidenceFromResult(result, evidenceID)
	return map[string]any{
		"evidence_id":                   evidenceID,
		"pass":                          evidence.Pass,
		"consecutive_complete_utc_days": evidence.ConsecutiveCompleteUTCDays,
		"query_window_start":            evidence.QueryWindowStart.UTC().Format(time.RFC3339),
		"query_window_end":              evidence.QueryWindowEnd.UTC().Format(time.RFC3339),
		"privacy_threshold_met":         evidence.PrivacyThresholdMet,
		"rounded_counts_only":           evidence.RoundedCountsOnly,
		"dashboard_query_ids":           evidence.DashboardQueryIDs,
		"evidence_ids":                  evidence.EvidenceIDs,
		"restricted_evaluator_decision": boolToPassFail(evidence.Pass),
		"block_reasons":                 append([]string(nil), result.BlockReasons...),
		"release_owner_approved":        result.ReleaseOwnerApproved,
		"api_platform_owner_approved":   result.APIPlatformOwnerApproved,
	}
}

func boolToPassFail(pass bool) string {
	if pass {
		return "pass"
	}
	return "fail"
}
