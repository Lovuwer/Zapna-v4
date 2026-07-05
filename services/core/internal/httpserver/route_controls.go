package httpserver

import (
	"fmt"
	"strings"

	"github.com/zapna/core/internal/api"
)

type runtimeControl string

const (
	runtimeControlTenant      runtimeControl = "tenant"
	runtimeControlRateLimit   runtimeControl = "rate_limit"
	runtimeControlIdempotency runtimeControl = "idempotency"
	runtimeControlObject      runtimeControl = "object"
	runtimeControlAudit       runtimeControl = "audit"
)

type runtimeRouteControlPlan map[string]map[runtimeControl]string

type runtimeRouteControlEvidence struct {
	control  runtimeControl
	evidence string
}

func runtimeControlEvidence(control runtimeControl, evidence string) runtimeRouteControlEvidence {
	return runtimeRouteControlEvidence{control: control, evidence: evidence}
}

func newRuntimeRouteControlPlan(records []api.RouteRecord) runtimeRouteControlPlan {
	plan := runtimeRouteControlPlan{}
	for _, record := range records {
		plan[routeKey(record.Method, record.Path)] = map[runtimeControl]string{}
	}
	return plan
}

func registerRuntimeRouteControls(plan runtimeRouteControlPlan, record api.RouteRecord, evidence ...runtimeRouteControlEvidence) {
	key := routeKey(record.Method, record.Path)
	controls, ok := plan[key]
	if !ok {
		controls = map[runtimeControl]string{}
		plan[key] = controls
	}
	for _, item := range evidence {
		if strings.TrimSpace(item.evidence) == "" {
			continue
		}
		controls[item.control] = item.evidence
	}
}

func validateRuntimeRouteControlPlan(records []api.RouteRecord, plan runtimeRouteControlPlan) error {
	for _, record := range records {
		key := routeKey(record.Method, record.Path)
		controls, ok := plan[key]
		if !ok {
			return fmt.Errorf("runtime route %s missing control plan", key)
		}
		if runtimeRouteRequiresTenant(record) && strings.TrimSpace(controls[runtimeControlTenant]) == "" {
			return fmt.Errorf("runtime route %s missing tenant control", key)
		}
		if runtimeRouteRequiresRateLimit(record) && strings.TrimSpace(controls[runtimeControlRateLimit]) == "" {
			return fmt.Errorf("runtime route %s missing rate-limit control", key)
		}
		if runtimeRouteRequiresRateLimit(record) {
			if _, ok := routeRateLimitPolicy(record, Options{}); !ok {
				return fmt.Errorf("runtime route %s missing rate-limit policy %q", key, record.RateLimitPolicyKey)
			}
		}
		if runtimeRouteRequiresIdempotency(record) && strings.TrimSpace(controls[runtimeControlIdempotency]) == "" {
			return fmt.Errorf("runtime route %s missing idempotency control", key)
		}
		if runtimeRouteRequiresObjectAuthorization(record) && strings.TrimSpace(controls[runtimeControlObject]) == "" {
			return fmt.Errorf("runtime route %s missing object authorization control", key)
		}
		if runtimeRouteRequiresAudit(record) && strings.TrimSpace(controls[runtimeControlAudit]) == "" {
			return fmt.Errorf("runtime route %s missing audit control", key)
		}
	}
	return nil
}

func mustValidateRuntimeRouteControlPlan(records []api.RouteRecord, plan runtimeRouteControlPlan) {
	if err := validateRuntimeRouteControlPlan(records, plan); err != nil {
		panic(err)
	}
}

func cloneRuntimeRouteControlPlan(plan runtimeRouteControlPlan) runtimeRouteControlPlan {
	cloned := runtimeRouteControlPlan{}
	for route, controls := range plan {
		copied := map[runtimeControl]string{}
		for control, evidence := range controls {
			copied[control] = evidence
		}
		cloned[route] = copied
	}
	return cloned
}

func runtimeRouteRequiresTenant(record api.RouteRecord) bool {
	return strings.TrimSpace(record.TenantSource) != "" && record.TenantSource != api.TenantSourceNone
}

func runtimeRouteRequiresRateLimit(record api.RouteRecord) bool {
	if strings.TrimSpace(record.RateLimitPolicyKey) == "" {
		return false
	}
	switch record.Path {
	case "/health", "/readiness", "/metrics":
		return false
	default:
		return true
	}
}

func runtimeRouteRequiresIdempotency(record api.RouteRecord) bool {
	return strings.TrimSpace(record.IdempotencyScope) != ""
}

func runtimeRouteRequiresObjectAuthorization(record api.RouteRecord) bool {
	predicate := strings.TrimSpace(record.ObjectPredicate)
	return predicate != "" && predicate != "none"
}

func runtimeRouteRequiresAudit(record api.RouteRecord) bool {
	return strings.TrimSpace(record.AuditEvent) != ""
}
