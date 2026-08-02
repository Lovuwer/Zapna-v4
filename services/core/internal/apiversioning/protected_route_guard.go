package apiversioning

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	CompatibilityDecisionHeader = "X-Zapna-Compatibility-Decision"
	GraceDeadlineHeader         = "X-Zapna-Grace-Deadline"
	BlockedClientSupportRoute   = "/v1/_meta/support/blocked-client"
)

type CompatibilityDecisionProvider func(*http.Request, RouteContext) (CompatibilityDecision, error)

func ProtectedRouteGuard(route RouteContext, provider CompatibilityDecisionProvider, requestID func() string) func(http.Handler) http.Handler {
	return protectedRouteGuard(route, provider, requestID, func() time.Time { return time.Now().UTC() })
}

func protectedRouteGuard(route RouteContext, provider CompatibilityDecisionProvider, requestID func() string, now func() time.Time) func(http.Handler) http.Handler {
	cache := &protectedRouteAllowCache{entries: map[string]time.Time{}}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mobile, mobilePresent, err := ParseMobileHeaders(r.Header)
			if err != nil {
				writeVersioningProblem(w, http.StatusBadRequest, "api.invalid_version_policy_request", requestID(), map[string]any{
					"reason_code": "invalid_mobile_headers",
				})
				return
			}
			if !mobilePresent {
				if route.RequireMobileHeaders {
					writeVersioningProblem(w, http.StatusBadRequest, "api.invalid_version_policy_request", requestID(), map[string]any{
						"reason_code": "missing_mobile_headers",
					})
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			decision, err := provider(r, route)
			if err != nil {
				RecordCompatibilityDecisionServiceUp(false)
				if cache.allowCached(protectedRouteAllowCacheKey(route, mobile), now().UTC()) {
					w.Header().Set(CompatibilityDecisionHeader, string(DecisionAllow))
					next.ServeHTTP(w, r)
					return
				}
				writeVersioningProblem(w, http.StatusServiceUnavailable, "system.internal", requestID(), nil)
				return
			}
			RecordCompatibilityDecisionMetric(decision, route)
			if decision.Decision == "" || decision.Decision == DecisionAllow {
				cache.storeAllow(protectedRouteAllowCacheKey(route, mobile), now().UTC().Add(12*time.Hour))
				if decision.DeprecatedRoute {
					w.Header().Set(CompatibilityDecisionHeader, string(DecisionAllow))
				}
				next.ServeHTTP(w, r)
				return
			}
			switch decision.Decision {
			case DecisionSoftUpgrade:
				w.Header().Set(CompatibilityDecisionHeader, string(decision.Decision))
				next.ServeHTTP(w, r)
			case DecisionDeadlineUpgrade:
				w.Header().Set(CompatibilityDecisionHeader, string(decision.Decision))
				if decision.GraceDeadlineAt != nil {
					w.Header().Set(GraceDeadlineHeader, decision.GraceDeadlineAt.UTC().Format(time.RFC3339))
				}
				next.ServeHTTP(w, r)
			case DecisionForceUpgrade, DecisionRuntimeBlocked, DecisionUnsupportedAPIClient:
				if forceUpgradeRouteAllowed(route) {
					next.ServeHTTP(w, r)
					return
				}
				writeMobileBlockProblem(w, requestID(), decision)
			case DecisionKillSwitchBlocked:
				if killSwitchRouteAllowed(route) {
					next.ServeHTTP(w, r)
					return
				}
				writeMobileBlockProblem(w, requestID(), decision)
			case DecisionRouteSunset:
				writeMobileBlockProblem(w, requestID(), decision)
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

type protectedRouteAllowCache struct {
	sync.Mutex
	entries map[string]time.Time
}

func (cache *protectedRouteAllowCache) storeAllow(key string, expiresAt time.Time) {
	if key == "" {
		return
	}
	cache.Lock()
	cache.entries[key] = expiresAt
	cache.Unlock()
}

func (cache *protectedRouteAllowCache) allowCached(key string, now time.Time) bool {
	if key == "" {
		return false
	}
	cache.Lock()
	defer cache.Unlock()
	expiresAt, ok := cache.entries[key]
	if !ok {
		return false
	}
	if now.After(expiresAt) {
		delete(cache.entries, key)
		return false
	}
	return true
}

func protectedRouteAllowCacheKey(route RouteContext, mobile MobileHeaders) string {
	if strings.TrimSpace(mobile.InstallID) == "" {
		return ""
	}
	raw := strings.Join([]string{
		strings.ToUpper(route.Method),
		route.Pattern,
		mobile.App,
		mobile.Platform,
		mobile.InstallID,
		mobile.NativeVersion.String(),
		mobile.RuntimeVersion.String(),
		mobile.APIClientVersion.String(),
		mobile.UpdateChannel,
	}, "\x00")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func forceUpgradeRouteAllowed(route RouteContext) bool {
	return route.ForceUpgradeAllowed && IsForceUpgradeAllowedRoute(route.Pattern)
}

func killSwitchRouteAllowed(route RouteContext) bool {
	return route.ForceUpgradeAllowed &&
		route.KillSwitchAllowed &&
		IsKillSwitchAllowedRoute(route.Pattern)
}

func writeMobileBlockProblem(w http.ResponseWriter, requestID string, decision CompatibilityDecision) {
	w.Header().Set(CompatibilityDecisionHeader, string(decision.Decision))
	status, code := mobileProblemStatusAndCode(decision.Decision)
	meta := map[string]any{
		"schema_version":         DefaultSchemaVersion,
		"app":                    decision.Mobile.App,
		"platform":               decision.Mobile.Platform,
		"reason_code":            decision.ReasonCode,
		"eas_update_allowed":     decision.Decision != DecisionRuntimeBlocked,
		"native_build_required":  decision.NativeBuildNeeded,
		"compatibility_decision": string(decision.Decision),
		"support": map[string]any{
			"support_route": BlockedClientSupportRoute,
			"support_code":  mobileSupportCode(decision),
		},
	}
	if decision.Policy != nil {
		meta["min_supported_native_version"] = decision.Policy.MinSupportedNativeVersion.String()
		meta["recommended_native_version"] = decision.Policy.RecommendedNativeVersion.String()
		meta["min_supported_runtime_version"] = decision.Policy.MinSupportedRuntimeVersion.String()
		meta["min_supported_api_client_version"] = decision.Policy.MinSupportedAPIClientVersion.String()
		meta["store_url"] = decision.Policy.StoreURL
	}
	if decision.ReplacementRoute != "" {
		meta["successor"] = decision.ReplacementRoute
	}
	if decision.MigrationDocURL != "" {
		meta["migration_doc_url"] = decision.MigrationDocURL
	}
	body := map[string]any{
		"type":       "https://api.zapna.invalid/problems/" + code,
		"title":      titleForProblem(code),
		"status":     status,
		"code":       code,
		"detail":     detailForProblem(code),
		"request_id": requestID,
		"retryable":  false,
		"fields":     []any{},
		"meta":       meta,
	}
	ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func mobileProblemStatusAndCode(kind CompatibilityDecisionKind) (int, string) {
	switch kind {
	case DecisionRouteSunset:
		return http.StatusGone, "api.route_sunset"
	case DecisionKillSwitchBlocked:
		return http.StatusServiceUnavailable, "mobile.kill_switch_blocked"
	case DecisionRuntimeBlocked:
		return http.StatusUpgradeRequired, "mobile.runtime_blocked"
	case DecisionUnsupportedAPIClient:
		return http.StatusUpgradeRequired, "mobile.unsupported_api_client"
	default:
		return http.StatusUpgradeRequired, "mobile.force_upgrade_required"
	}
}

func mobileSupportCode(decision CompatibilityDecision) string {
	switch decision.Decision {
	case DecisionForceUpgrade:
		return "mobile.force_upgrade_required"
	case DecisionRuntimeBlocked:
		return "mobile.runtime_blocked"
	case DecisionUnsupportedAPIClient:
		return "mobile.unsupported_api_client"
	case DecisionKillSwitchBlocked:
		return "mobile.kill_switch_blocked"
	case DecisionRouteSunset:
		return "api.route_sunset"
	default:
		if decision.SupportCode != "" {
			return decision.SupportCode
		}
		return string(decision.Decision)
	}
}
