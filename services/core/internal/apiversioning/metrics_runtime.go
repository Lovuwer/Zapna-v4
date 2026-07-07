package apiversioning

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type RouteRequestMetric struct {
	RoutePattern  string
	Method        string
	APIMajor      int
	RouteStatus   string
	ClientSurface string
	Outcome       string
	Count         uint64
}

type SunsetResponseMetric struct {
	RoutePattern  string
	Method        string
	ClientSurface string
	Count         uint64
}

type UnsupportedRouteRequestMetric struct {
	RoutePattern           string
	Method                 string
	App                    string
	Platform               string
	NativeVersionBucket    string
	APIClientVersionBucket string
	Count                  uint64
}

type CompatibilityDecisionMetric struct {
	App                 string
	Platform            string
	Decision            string
	APIClientMajor      string
	NativeVersionBucket string
	Count               uint64
}

type ForceUpgradeResponseMetric struct {
	App        string
	Platform   string
	ReasonCode string
	Count      uint64
}

type MobileActiveInstallMetric struct {
	App                    string
	Platform               string
	NativeVersionBucket    string
	RuntimeVersionBucket   string
	APIClientVersionBucket string
	Channel                string
	Value                  int64
}

type ActiveMobileTelemetryMetric struct {
	App         string
	Platform    string
	Environment string
	Present     bool
}

type SunsetGatePassMetric struct {
	RoutePattern string
	Method       string
	App          string
	Platform     string
	GateType     string
	Value        int64
}

type SunsetGateEvidenceMetric struct {
	RoutePattern          string
	Method                string
	App                   string
	Platform              string
	GateType              string
	QueryWindowStart      time.Time
	QueryWindowEnd        time.Time
	RoundedActiveInstalls int64
}

type EASRolloutDecisionMetric struct {
	App            string
	Platform       string
	Channel        string
	RuntimeVersion string
	Decision       string
	ToState        string
	Count          uint64
}

type EASRolloutErrorRateMetric struct {
	App            string
	Platform       string
	Channel        string
	RuntimeVersion string
	RolloutID      string
	Value          float64
}

type VersionPolicyLatencyBucketMetric struct {
	Decision string
	App      string
	Platform string
	LE       string
	Count    uint64
}

type RouteInventoryLatencyBucketMetric struct {
	Endpoint string
	LE       string
	Count    uint64
}

type StepUpChallengeLatencyBucketMetric struct {
	LE    string
	Count uint64
}

type StepUpTokenConsumeLatencyBucketMetric struct {
	LE    string
	Count uint64
}

type APIVersionSimpleMetric struct {
	Label string
	Count uint64
}

var (
	routeRequestCounters               sync.Map
	sunsetResponseCounters             sync.Map
	unsupportedRouteRequestCounters    sync.Map
	compatibilityDecisionCounters      sync.Map
	forceUpgradeResponseCounters       sync.Map
	mobileActiveInstallGauges          sync.Map
	activeMobileTelemetryPresentGauges sync.Map
	sunsetGatePassGauges               sync.Map
	sunsetGateEvidenceGauges           sync.Map
	easRolloutDecisionCounters         sync.Map
	easRolloutErrorRateGauges          sync.Map
	versionPolicyLatencyBuckets        sync.Map
	routeInventoryLatencyBuckets       sync.Map
	stepUpChallengeLatencyBuckets      sync.Map
	stepUpTokenConsumeLatencyBuckets   sync.Map
	deprecationHeaderAuditMissing      atomic.Uint64
	apiContractBreakingChangeCounters  sync.Map
	compatibilityDecisionServiceUp     atomic.Int64
)

var versionPolicyLatencyBounds = []float64{50, 100, 150, 250, 500, 1000, 2500}
var routeInventoryLatencyBounds = []float64{50, 100, 150, 300, 500, 1000, 2500}
var stepUpChallengeLatencyBounds = []float64{50, 100, 150, 300, 500, 1000}
var stepUpTokenConsumeLatencyBounds = []float64{25, 50, 80, 150, 300, 500, 1000}

func init() {
	compatibilityDecisionServiceUp.Store(1)
}

func RecordRouteRequest(metric RouteRequestMetric) {
	key := metric.RoutePattern + "\x00" + strings.ToUpper(metric.Method) + "\x00" + strconv.Itoa(metric.APIMajor) + "\x00" + metric.RouteStatus + "\x00" + metric.ClientSurface + "\x00" + metric.Outcome
	incrementCounter(&routeRequestCounters, key, 1)
}

func RecordSunsetResponse(metric SunsetResponseMetric) {
	key := metric.RoutePattern + "\x00" + strings.ToUpper(metric.Method) + "\x00" + metric.ClientSurface
	incrementCounter(&sunsetResponseCounters, key, 1)
}

func RecordCompatibilityDecisionMetric(decision CompatibilityDecision, route RouteContext) {
	RecordCompatibilityDecisionServiceUp(true)
	mobile := decision.Mobile
	app := valueOrUnknown(mobile.App)
	platform := valueOrUnknown(mobile.Platform)
	apiClientMajor := "unknown"
	if mobile.APIClientVersion.Major > 0 {
		apiClientMajor = strconv.Itoa(mobile.APIClientVersion.Major)
	}
	kind := string(decision.Decision)
	if kind == "" {
		kind = string(DecisionAllow)
	}
	key := strings.Join([]string{
		app,
		platform,
		kind,
		apiClientMajor,
		valueOrUnknown(BucketSemVer(mobile.NativeVersion)),
	}, "\x00")
	incrementCounter(&compatibilityDecisionCounters, key, 1)
	if isUnsupportedMobileDecision(decision.Decision) && route.Pattern != "" {
		RecordUnsupportedRouteRequest(UnsupportedRouteRequestMetric{
			RoutePattern:           route.Pattern,
			Method:                 route.Method,
			App:                    app,
			Platform:               platform,
			NativeVersionBucket:    valueOrUnknown(BucketSemVer(mobile.NativeVersion)),
			APIClientVersionBucket: valueOrUnknown(BucketSemVer(mobile.APIClientVersion)),
		})
	}
	if decision.Decision == DecisionForceUpgrade {
		RecordForceUpgradeResponse(ForceUpgradeResponseMetric{App: app, Platform: platform, ReasonCode: valueOrUnknown(decision.ReasonCode)})
	}
}

func RecordCompatibilityDecisionServiceUp(up bool) {
	if up {
		compatibilityDecisionServiceUp.Store(1)
		return
	}
	compatibilityDecisionServiceUp.Store(0)
}

func CompatibilityDecisionServiceUp() int64 {
	return compatibilityDecisionServiceUp.Load()
}

func RecordUnsupportedRouteRequest(metric UnsupportedRouteRequestMetric) {
	key := strings.Join([]string{
		metric.RoutePattern,
		strings.ToUpper(metric.Method),
		metric.App,
		metric.Platform,
		metric.NativeVersionBucket,
		metric.APIClientVersionBucket,
	}, "\x00")
	incrementCounter(&unsupportedRouteRequestCounters, key, 1)
}

func RecordForceUpgradeResponse(metric ForceUpgradeResponseMetric) {
	key := strings.Join([]string{metric.App, metric.Platform, metric.ReasonCode}, "\x00")
	incrementCounter(&forceUpgradeResponseCounters, key, 1)
}

func RecordMobileActiveInstall(bucket CompatibilityObservationBucket) {
	if bucket.CohortType != CompatibilityCohortActiveInstall || !bucket.PrivacyThresholdMet {
		return
	}
	key := strings.Join([]string{
		bucket.App,
		bucket.Platform,
		bucket.NativeVersionBucket,
		bucket.RuntimeVersionBucket,
		bucket.APIClientVersionBucket,
		bucket.Channel,
	}, "\x00")
	storeGauge(&mobileActiveInstallGauges, key, bucket.DistinctInstallCountRounded)
}

func RecordActiveMobileTelemetry(metric ActiveMobileTelemetryMetric) {
	value := int64(0)
	if metric.Present {
		value = 1
	}
	key := strings.Join([]string{
		valueOrUnknown(metric.App),
		valueOrUnknown(metric.Platform),
		valueOrUnknown(metric.Environment),
	}, "\x00")
	storeGauge(&activeMobileTelemetryPresentGauges, key, value)
}

func RecordSunsetGatePass(routePattern, method string, surface SunsetGateSurface, gateType string, pass bool) {
	value := int64(0)
	if pass {
		value = 1
	}
	key := strings.Join([]string{routePattern, strings.ToUpper(method), surface.App, surface.Platform, gateType}, "\x00")
	storeGauge(&sunsetGatePassGauges, key, value)
}

func RecordSunsetGateEvidence(routePattern, method string, surface SunsetGateSurface, gateType string, windowStart time.Time, windowEnd time.Time, roundedActiveInstalls int64) {
	key := strings.Join([]string{routePattern, strings.ToUpper(method), surface.App, surface.Platform, gateType}, "\x00")
	sunsetGateEvidenceGauges.Store(key, SunsetGateEvidenceMetric{
		RoutePattern:          routePattern,
		Method:                strings.ToUpper(method),
		App:                   surface.App,
		Platform:              surface.Platform,
		GateType:              gateType,
		QueryWindowStart:      windowStart.UTC(),
		QueryWindowEnd:        windowEnd.UTC(),
		RoundedActiveInstalls: roundedActiveInstalls,
	})
}

func RecordEASRolloutDecision(metric EASRolloutDecisionMetric) {
	key := strings.Join([]string{metric.App, metric.Platform, metric.Channel, metric.RuntimeVersion, metric.Decision, metric.ToState}, "\x00")
	incrementCounter(&easRolloutDecisionCounters, key, 1)
}

func RecordEASRolloutErrorRate(metric EASRolloutErrorRateMetric) {
	key := strings.Join([]string{metric.App, metric.Platform, metric.Channel, metric.RuntimeVersion, metric.RolloutID}, "\x00")
	storeFloatGauge(&easRolloutErrorRateGauges, key, metric.Value)
}

func RecordVersionPolicyLatency(decision CompatibilityDecision, elapsed time.Duration) {
	mobile := decision.Mobile
	kind := string(decision.Decision)
	if kind == "" {
		kind = string(DecisionAllow)
	}
	latencyMS := float64(elapsed) / float64(time.Millisecond)
	for _, bound := range versionPolicyLatencyBounds {
		if latencyMS <= bound {
			key := strings.Join([]string{kind, valueOrUnknown(mobile.App), valueOrUnknown(mobile.Platform), strconv.FormatFloat(bound, 'f', -1, 64)}, "\x00")
			incrementCounter(&versionPolicyLatencyBuckets, key, 1)
		}
	}
	key := strings.Join([]string{kind, valueOrUnknown(mobile.App), valueOrUnknown(mobile.Platform), "+Inf"}, "\x00")
	incrementCounter(&versionPolicyLatencyBuckets, key, 1)
}

func RecordRouteInventoryLatency(endpoint string, elapsed time.Duration) {
	latencyMS := float64(elapsed) / float64(time.Millisecond)
	normalizedEndpoint := valueOrUnknown(endpoint)
	for _, bound := range routeInventoryLatencyBounds {
		if latencyMS <= bound {
			key := strings.Join([]string{normalizedEndpoint, strconv.FormatFloat(bound, 'f', -1, 64)}, "\x00")
			incrementCounter(&routeInventoryLatencyBuckets, key, 1)
		}
	}
	key := strings.Join([]string{normalizedEndpoint, "+Inf"}, "\x00")
	incrementCounter(&routeInventoryLatencyBuckets, key, 1)
}

func RecordStepUpChallengeCreateLatency(elapsed time.Duration) {
	latencyMS := float64(elapsed) / float64(time.Millisecond)
	for _, bound := range stepUpChallengeLatencyBounds {
		if latencyMS <= bound {
			incrementCounter(&stepUpChallengeLatencyBuckets, strconv.FormatFloat(bound, 'f', -1, 64), 1)
		}
	}
	incrementCounter(&stepUpChallengeLatencyBuckets, "+Inf", 1)
}

func RecordStepUpTokenConsumeLatency(elapsed time.Duration) {
	latencyMS := float64(elapsed) / float64(time.Millisecond)
	for _, bound := range stepUpTokenConsumeLatencyBounds {
		if latencyMS <= bound {
			incrementCounter(&stepUpTokenConsumeLatencyBuckets, strconv.FormatFloat(bound, 'f', -1, 64), 1)
		}
	}
	incrementCounter(&stepUpTokenConsumeLatencyBuckets, "+Inf", 1)
}

func RecordDeprecationHeaderAuditMissing(count int) {
	if count > 0 {
		deprecationHeaderAuditMissing.Add(uint64(count))
	}
}

func RecordAPIContractBreakingChange(changeType string) {
	incrementCounter(&apiContractBreakingChangeCounters, valueOrUnknown(changeType), 1)
}

func RouteRequestMetrics() []RouteRequestMetric {
	result := []RouteRequestMetric{}
	collectCounters(&routeRequestCounters, func(parts []string, count uint64) {
		if len(parts) != 6 {
			return
		}
		apiMajor, _ := strconv.Atoi(parts[2])
		result = append(result, RouteRequestMetric{RoutePattern: parts[0], Method: parts[1], APIMajor: apiMajor, RouteStatus: parts[3], ClientSurface: parts[4], Outcome: parts[5], Count: count})
	})
	sort.Slice(result, func(i, j int) bool { return routeRequestMetricKey(result[i]) < routeRequestMetricKey(result[j]) })
	return result
}

func SunsetResponseMetrics() []SunsetResponseMetric {
	result := []SunsetResponseMetric{}
	collectCounters(&sunsetResponseCounters, func(parts []string, count uint64) {
		if len(parts) == 3 {
			result = append(result, SunsetResponseMetric{RoutePattern: parts[0], Method: parts[1], ClientSurface: parts[2], Count: count})
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].RoutePattern < result[j].RoutePattern })
	return result
}

func UnsupportedRouteRequestMetrics() []UnsupportedRouteRequestMetric {
	result := []UnsupportedRouteRequestMetric{}
	collectCounters(&unsupportedRouteRequestCounters, func(parts []string, count uint64) {
		if len(parts) == 6 {
			result = append(result, UnsupportedRouteRequestMetric{RoutePattern: parts[0], Method: parts[1], App: parts[2], Platform: parts[3], NativeVersionBucket: parts[4], APIClientVersionBucket: parts[5], Count: count})
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].RoutePattern < result[j].RoutePattern })
	return result
}

func CompatibilityDecisionMetrics() []CompatibilityDecisionMetric {
	result := []CompatibilityDecisionMetric{}
	collectCounters(&compatibilityDecisionCounters, func(parts []string, count uint64) {
		if len(parts) == 5 {
			result = append(result, CompatibilityDecisionMetric{App: parts[0], Platform: parts[1], Decision: parts[2], APIClientMajor: parts[3], NativeVersionBucket: parts[4], Count: count})
		}
	})
	sort.Slice(result, func(i, j int) bool {
		return strings.Join([]string{result[i].App, result[i].Decision}, "\x00") < strings.Join([]string{result[j].App, result[j].Decision}, "\x00")
	})
	return result
}

func ForceUpgradeResponseMetrics() []ForceUpgradeResponseMetric {
	result := []ForceUpgradeResponseMetric{}
	collectCounters(&forceUpgradeResponseCounters, func(parts []string, count uint64) {
		if len(parts) == 3 {
			result = append(result, ForceUpgradeResponseMetric{App: parts[0], Platform: parts[1], ReasonCode: parts[2], Count: count})
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].App < result[j].App })
	return result
}

func MobileActiveInstallMetrics() []MobileActiveInstallMetric {
	result := []MobileActiveInstallMetric{}
	collectGauges(&mobileActiveInstallGauges, func(parts []string, value int64) {
		if len(parts) == 6 {
			result = append(result, MobileActiveInstallMetric{App: parts[0], Platform: parts[1], NativeVersionBucket: parts[2], RuntimeVersionBucket: parts[3], APIClientVersionBucket: parts[4], Channel: parts[5], Value: value})
		}
	})
	return result
}

func ActiveMobileTelemetryMetrics() []ActiveMobileTelemetryMetric {
	result := []ActiveMobileTelemetryMetric{}
	collectGauges(&activeMobileTelemetryPresentGauges, func(parts []string, value int64) {
		if len(parts) == 3 {
			result = append(result, ActiveMobileTelemetryMetric{App: parts[0], Platform: parts[1], Environment: parts[2], Present: value > 0})
		}
	})
	sort.Slice(result, func(i, j int) bool {
		return strings.Join([]string{result[i].App, result[i].Platform, result[i].Environment}, "\x00") <
			strings.Join([]string{result[j].App, result[j].Platform, result[j].Environment}, "\x00")
	})
	return result
}

func SunsetGatePassMetrics() []SunsetGatePassMetric {
	result := []SunsetGatePassMetric{}
	collectGauges(&sunsetGatePassGauges, func(parts []string, value int64) {
		if len(parts) == 5 {
			result = append(result, SunsetGatePassMetric{RoutePattern: parts[0], Method: parts[1], App: parts[2], Platform: parts[3], GateType: parts[4], Value: value})
		}
	})
	return result
}

func SunsetGateEvidenceMetrics() []SunsetGateEvidenceMetric {
	result := []SunsetGateEvidenceMetric{}
	sunsetGateEvidenceGauges.Range(func(_, value any) bool {
		if metric, ok := value.(SunsetGateEvidenceMetric); ok {
			result = append(result, metric)
		}
		return true
	})
	sort.Slice(result, func(i, j int) bool {
		return strings.Join([]string{result[i].RoutePattern, result[i].App, result[i].Platform, result[i].GateType}, "\x00") <
			strings.Join([]string{result[j].RoutePattern, result[j].App, result[j].Platform, result[j].GateType}, "\x00")
	})
	return result
}

func EASRolloutDecisionMetrics() []EASRolloutDecisionMetric {
	result := []EASRolloutDecisionMetric{}
	collectCounters(&easRolloutDecisionCounters, func(parts []string, count uint64) {
		if len(parts) == 6 {
			result = append(result, EASRolloutDecisionMetric{App: parts[0], Platform: parts[1], Channel: parts[2], RuntimeVersion: parts[3], Decision: parts[4], ToState: parts[5], Count: count})
		}
	})
	return result
}

func EASRolloutErrorRateMetrics() []EASRolloutErrorRateMetric {
	result := []EASRolloutErrorRateMetric{}
	easRolloutErrorRateGauges.Range(func(key, value any) bool {
		parts := strings.Split(key.(string), "\x00")
		if len(parts) == 5 {
			result = append(result, EASRolloutErrorRateMetric{App: parts[0], Platform: parts[1], Channel: parts[2], RuntimeVersion: parts[3], RolloutID: parts[4], Value: math.Float64frombits(value.(*atomic.Uint64).Load())})
		}
		return true
	})
	return result
}

func VersionPolicyLatencyBucketMetrics() []VersionPolicyLatencyBucketMetric {
	result := []VersionPolicyLatencyBucketMetric{}
	collectCounters(&versionPolicyLatencyBuckets, func(parts []string, count uint64) {
		if len(parts) == 4 {
			result = append(result, VersionPolicyLatencyBucketMetric{Decision: parts[0], App: parts[1], Platform: parts[2], LE: parts[3], Count: count})
		}
	})
	sort.Slice(result, func(i, j int) bool {
		return strings.Join([]string{result[i].Decision, result[i].LE}, "\x00") < strings.Join([]string{result[j].Decision, result[j].LE}, "\x00")
	})
	return result
}

func RouteInventoryLatencyBucketMetrics() []RouteInventoryLatencyBucketMetric {
	result := []RouteInventoryLatencyBucketMetric{}
	collectCounters(&routeInventoryLatencyBuckets, func(parts []string, count uint64) {
		if len(parts) == 2 {
			result = append(result, RouteInventoryLatencyBucketMetric{Endpoint: parts[0], LE: parts[1], Count: count})
		}
	})
	sort.Slice(result, func(i, j int) bool {
		return strings.Join([]string{result[i].Endpoint, result[i].LE}, "\x00") < strings.Join([]string{result[j].Endpoint, result[j].LE}, "\x00")
	})
	return result
}

func StepUpChallengeLatencyBucketMetrics() []StepUpChallengeLatencyBucketMetric {
	result := []StepUpChallengeLatencyBucketMetric{}
	stepUpChallengeLatencyBuckets.Range(func(key, value any) bool {
		le, ok := key.(string)
		if !ok {
			return true
		}
		result = append(result, StepUpChallengeLatencyBucketMetric{LE: le, Count: value.(*atomic.Uint64).Load()})
		return true
	})
	sort.Slice(result, func(i, j int) bool {
		return latencyBucketSortKey(result[i].LE) < latencyBucketSortKey(result[j].LE)
	})
	return result
}

func StepUpTokenConsumeLatencyBucketMetrics() []StepUpTokenConsumeLatencyBucketMetric {
	result := []StepUpTokenConsumeLatencyBucketMetric{}
	stepUpTokenConsumeLatencyBuckets.Range(func(key, value any) bool {
		le, ok := key.(string)
		if !ok {
			return true
		}
		result = append(result, StepUpTokenConsumeLatencyBucketMetric{LE: le, Count: value.(*atomic.Uint64).Load()})
		return true
	})
	sort.Slice(result, func(i, j int) bool {
		return latencyBucketSortKey(result[i].LE) < latencyBucketSortKey(result[j].LE)
	})
	return result
}

func DeprecationHeaderAuditMissingTotal() uint64 {
	return deprecationHeaderAuditMissing.Load()
}

func APIContractBreakingChangeMetrics() []APIVersionSimpleMetric {
	result := []APIVersionSimpleMetric{}
	collectCounters(&apiContractBreakingChangeCounters, func(parts []string, count uint64) {
		if len(parts) == 1 {
			result = append(result, APIVersionSimpleMetric{Label: parts[0], Count: count})
		}
	})
	return result
}

func isUnsupportedMobileDecision(kind CompatibilityDecisionKind) bool {
	switch kind {
	case DecisionForceUpgrade, DecisionRuntimeBlocked, DecisionUnsupportedAPIClient, DecisionRouteSunset, DecisionKillSwitchBlocked:
		return true
	default:
		return false
	}
}

func incrementCounter(counters *sync.Map, key string, delta uint64) {
	value, _ := counters.LoadOrStore(key, &atomic.Uint64{})
	value.(*atomic.Uint64).Add(delta)
}

func storeGauge(gauges *sync.Map, key string, value int64) {
	gauge, _ := gauges.LoadOrStore(key, &atomic.Int64{})
	gauge.(*atomic.Int64).Store(value)
}

func storeFloatGauge(gauges *sync.Map, key string, value float64) {
	gauge, _ := gauges.LoadOrStore(key, &atomic.Uint64{})
	gauge.(*atomic.Uint64).Store(math.Float64bits(value))
}

func collectCounters(counters *sync.Map, fn func([]string, uint64)) {
	counters.Range(func(key, value any) bool {
		fn(strings.Split(key.(string), "\x00"), value.(*atomic.Uint64).Load())
		return true
	})
}

func collectGauges(gauges *sync.Map, fn func([]string, int64)) {
	gauges.Range(func(key, value any) bool {
		fn(strings.Split(key.(string), "\x00"), value.(*atomic.Int64).Load())
		return true
	})
}

func routeRequestMetricKey(metric RouteRequestMetric) string {
	return strings.Join([]string{metric.RoutePattern, metric.Method, strconv.Itoa(metric.APIMajor), metric.RouteStatus, metric.ClientSurface, metric.Outcome}, "\x00")
}

func valueOrUnknown(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "0.0.x" {
		return "unknown"
	}
	return value
}

func latencyBucketSortKey(value string) float64 {
	if value == "+Inf" {
		return math.Inf(1)
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return math.Inf(1)
	}
	return parsed
}
