package apiversioning

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type RouteLifecycleDecision struct {
	RoutePattern     string
	Method           string
	APIMajor         int
	SchemaVersion    string
	Status           RouteLifecycleStatus
	DeprecatedAt     time.Time
	SunsetAt         time.Time
	ReplacementRoute string
	MigrationDocURL  string
}

var deprecationHeadersAttachedTotal atomic.Uint64
var deprecationHeaderCounters sync.Map

type DeprecationHeaderMetric struct {
	RoutePattern string
	Method       string
	APIMajor     int
	Count        uint64
}

func LifecycleMiddleware(route RouteLifecycleDecision, requestID func() string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headerContext := DeprecationHeaderContext{
				DeprecatedAt:     route.DeprecatedAt,
				SunsetAt:         route.SunsetAt,
				ReplacementRoute: route.ReplacementRoute,
				MigrationDocURL:  route.MigrationDocURL,
			}
			switch route.Status {
			case RouteStatusDeprecated:
				ApplyDeprecationHeaders(w.Header(), headerContext)
				RecordDeprecationHeadersAttachedFor(route)
				next.ServeHTTP(w, r)
			case RouteStatusSunset:
				ApplySunsetHeaders(w.Header(), headerContext)
				writeVersioningProblem(w, http.StatusGone, "api.route_sunset", requestID(), map[string]any{
					"successor":      route.ReplacementRoute,
					"migration_doc":  route.MigrationDocURL,
					"api_major":      route.APIMajor,
					"schema_version": valueOrDefault(route.SchemaVersion, DefaultSchemaVersion),
					"route_pattern":  route.RoutePattern,
				})
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

func DeprecationHeadersAttachedTotal() uint64 {
	return deprecationHeadersAttachedTotal.Load()
}

func RecordDeprecationHeadersAttached() {
	deprecationHeadersAttachedTotal.Add(1)
}

func RecordDeprecationHeadersAttachedFor(route RouteLifecycleDecision) {
	RecordDeprecationHeadersAttached()
	if strings.TrimSpace(route.RoutePattern) == "" || strings.TrimSpace(route.Method) == "" || route.APIMajor <= 0 {
		return
	}
	key := strings.TrimSpace(route.RoutePattern) + "\x00" + strings.ToUpper(strings.TrimSpace(route.Method)) + "\x00" + strconv.Itoa(route.APIMajor)
	counter, _ := deprecationHeaderCounters.LoadOrStore(key, &atomic.Uint64{})
	counter.(*atomic.Uint64).Add(1)
}

func DeprecationHeaderMetrics() []DeprecationHeaderMetric {
	metrics := []DeprecationHeaderMetric{}
	deprecationHeaderCounters.Range(func(key, value any) bool {
		parts := strings.SplitN(key.(string), "\x00", 3)
		if len(parts) != 3 {
			return true
		}
		apiMajor, err := strconv.Atoi(parts[2])
		if err != nil {
			return true
		}
		metrics = append(metrics, DeprecationHeaderMetric{
			RoutePattern: parts[0],
			Method:       parts[1],
			APIMajor:     apiMajor,
			Count:        value.(*atomic.Uint64).Load(),
		})
		return true
	})
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].RoutePattern == metrics[j].RoutePattern {
			return metrics[i].Method < metrics[j].Method
		}
		return metrics[i].RoutePattern < metrics[j].RoutePattern
	})
	return metrics
}
