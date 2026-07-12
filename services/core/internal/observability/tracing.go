package observability

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

type TraceDescriptor struct {
	Name                  string
	Attributes            []string
	PropagatesTraceparent bool
	Owner                 string
}

type RuntimeTraceSpan struct {
	Name        string
	Traceparent string
	Attributes  map[string]string
}

const runtimeTraceSpanLimit = 256

var runtimeTraceSpans struct {
	mu    sync.Mutex
	spans []RuntimeTraceSpan
}

type traceparentContextKey struct{}

var requiredTraceSpans = []TraceDescriptor{
	{Name: "api.ingress", Attributes: []string{"request_id", "route_pattern", "operation_id"}, PropagatesTraceparent: true, Owner: "SRE"},
	{Name: "api.schema_validate", Attributes: []string{"request_id", "operation_id"}, PropagatesTraceparent: true, Owner: "Backend"},
	{Name: "api.authn", Attributes: []string{"request_id", "auth_class"}, PropagatesTraceparent: true, Owner: "Security"},
	{Name: "api.tenant_context", Attributes: []string{"request_id", "tenant_source"}, PropagatesTraceparent: true, Owner: "Security"},
	{Name: "api.authz", Attributes: []string{"request_id", "capability"}, PropagatesTraceparent: true, Owner: "Security"},
	{Name: "api.idempotency", Attributes: []string{"request_id", "idempotency_scope"}, PropagatesTraceparent: true, Owner: "Commerce Platform"},
	{Name: "db.transaction", Attributes: []string{"request_id", "operation_id"}, PropagatesTraceparent: true, Owner: "Backend"},
	{Name: "db.rls_query", Attributes: []string{"request_id", "table", "operation"}, PropagatesTraceparent: true, Owner: "Security"},
	{Name: "api.audit_write", Attributes: []string{"request_id", "audit_event"}, PropagatesTraceparent: true, Owner: "Security"},
	{Name: "api.response", Attributes: []string{"request_id", "status_class"}, PropagatesTraceparent: true, Owner: "SRE"},
	{Name: "webhook.receipt", Attributes: []string{"request_id", "provider"}, PropagatesTraceparent: true, Owner: "SRE"},
	{Name: "webhook.tenant_map", Attributes: []string{"request_id", "provider"}, PropagatesTraceparent: true, Owner: "Commerce Platform"},
	{Name: "worker.unit", Attributes: []string{"request_id", "job"}, PropagatesTraceparent: true, Owner: "SRE"},
	{Name: "api.versioning.route.match", Attributes: []string{"request_id", "route_pattern", "method", "api_major"}, PropagatesTraceparent: true, Owner: "SRE/API Platform"},
	{Name: "api.versioning.compatibility.decision", Attributes: []string{"request_id", "route_pattern", "app", "platform", "native_version_bucket", "api_client_version_bucket", "decision"}, PropagatesTraceparent: true, Owner: "SRE/API Platform"},
	{Name: "api.versioning.deprecation.headers", Attributes: []string{"request_id", "route_pattern", "method", "api_major"}, PropagatesTraceparent: true, Owner: "SRE/API Platform"},
	{Name: "api.versioning.route.sunset", Attributes: []string{"request_id", "route_pattern", "method", "client_surface"}, PropagatesTraceparent: true, Owner: "SRE/API Platform"},
	{Name: "api.versioning.openapi.diff", Attributes: []string{"request_id", "route_pattern", "change_type", "openapi_sha"}, PropagatesTraceparent: true, Owner: "API Platform"},
	{Name: "api.versioning.ts_client.generate", Attributes: []string{"request_id", "client_package", "openapi_sha"}, PropagatesTraceparent: true, Owner: "Client Platform"},
	{Name: "api.versioning.eas.rollout.monitor", Attributes: []string{"request_id", "route_pattern", "app", "platform", "channel", "runtime_version", "rollout_id"}, PropagatesTraceparent: true, Owner: "Release Platform"},
	{Name: "auth.otp.send", Attributes: []string{"request_id", "purpose", "channel", "outcome", "reason_code"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.number_intelligence.check", Attributes: []string{"request_id", "provider", "outcome", "risk_state", "reason_code"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.otp.dispatch.enqueue", Attributes: []string{"request_id", "purpose", "channel", "outcome"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.otp.verify", Attributes: []string{"request_id", "purpose", "outcome", "reason_code"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.identity_adapter.validate", Attributes: []string{"request_id", "actor_type", "outcome", "reason_code", "tenant_id", "actor_id", "session_id", "device_binding_id"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.identity_adapter.context", Attributes: []string{"request_id", "actor_type", "outcome", "reason_code", "tenant_id", "actor_id", "session_id", "device_binding_id"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.step_up.challenge.create", Attributes: []string{"request_id", "action_key", "outcome", "proof_policy", "reason_code", "tenant_id", "actor_id", "session_id", "device_binding_id", "target_hash"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.step_up.proof.verify", Attributes: []string{"request_id", "action_key", "outcome", "assurance_level", "reason_code"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.step_up.token.issue", Attributes: []string{"request_id", "action_key", "outcome", "assurance_level"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.step_up.token.consume", Attributes: []string{"request_id", "action_key", "outcome", "reason_code", "tenant_id", "actor_id", "session_id", "device_binding_id", "target_hash"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "auth.audit.write", Attributes: []string{"request_id", "operation", "outcome", "reason_code"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
	{Name: "upload.create", Attributes: []string{"request_id", "kind", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Backend/SRE"},
	{Name: "upload.finalize", Attributes: []string{"request_id", "kind", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Backend/SRE"},
	{Name: "upload.readiness", Attributes: []string{"request_id", "kind", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Backend/SRE"},
	{Name: "upload.cancel", Attributes: []string{"request_id", "kind", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Backend/SRE"},
	{Name: "upload.scan", Attributes: []string{"request_id", "kind", "state", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Backend/SRE"},
	{Name: "upload.process", Attributes: []string{"request_id", "kind", "state", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Backend/SRE"},
	{Name: "upload.quarantine", Attributes: []string{"request_id", "kind", "state", "result", "problem_code"}, PropagatesTraceparent: true, Owner: "Security/SRE"},
}

func RequiredTraceDescriptors() []TraceDescriptor {
	descriptors := make([]TraceDescriptor, len(requiredTraceSpans))
	for i, descriptor := range requiredTraceSpans {
		descriptor.Attributes = append([]string(nil), descriptor.Attributes...)
		descriptors[i] = descriptor
	}
	return descriptors
}

func ValidateTraceDescriptors(descriptors []TraceDescriptor) error {
	byName := map[string]TraceDescriptor{}
	for _, descriptor := range descriptors {
		if strings.TrimSpace(descriptor.Name) == "" {
			return fmt.Errorf("trace span name is required")
		}
		byName[descriptor.Name] = descriptor
		if !slices.Contains(descriptor.Attributes, "request_id") {
			return fmt.Errorf("trace span %s must include request_id", descriptor.Name)
		}
		if !descriptor.PropagatesTraceparent {
			return fmt.Errorf("trace span %s must preserve traceparent propagation metadata", descriptor.Name)
		}
	}
	for _, required := range requiredTraceSpans {
		if _, ok := byName[required.Name]; !ok {
			return fmt.Errorf("missing required trace span %s", required.Name)
		}
	}
	return nil
}

func ContextWithTraceparent(ctx context.Context, traceparent string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	traceparent = strings.TrimSpace(traceparent)
	if !safeTraceparentPattern.MatchString(traceparent) {
		return ctx
	}
	return context.WithValue(ctx, traceparentContextKey{}, traceparent)
}

func TraceparentFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	traceparent, _ := ctx.Value(traceparentContextKey{}).(string)
	traceparent = strings.TrimSpace(traceparent)
	if !safeTraceparentPattern.MatchString(traceparent) {
		return ""
	}
	return traceparent
}

func RecordRuntimeTraceSpan(traceparent string, name string, attributes map[string]string) {
	if strings.TrimSpace(name) == "" {
		return
	}
	safeAttributes := map[string]string{}
	descriptor, ok := requiredTraceDescriptor(name)
	if !ok {
		return
	}
	traceparent = strings.TrimSpace(traceparent)
	if descriptor.PropagatesTraceparent && !safeTraceparentPattern.MatchString(traceparent) {
		return
	}
	for _, attribute := range descriptor.Attributes {
		value := strings.TrimSpace(attributes[attribute])
		if value == "" || !traceAttributeValueSafe(attribute, value) {
			continue
		}
		safeAttributes[attribute] = value
	}
	span := RuntimeTraceSpan{
		Name:        name,
		Traceparent: traceparent,
		Attributes:  safeAttributes,
	}
	runtimeTraceSpans.mu.Lock()
	runtimeTraceSpans.spans = append(runtimeTraceSpans.spans, span)
	if len(runtimeTraceSpans.spans) > runtimeTraceSpanLimit {
		runtimeTraceSpans.spans = append([]RuntimeTraceSpan(nil), runtimeTraceSpans.spans[len(runtimeTraceSpans.spans)-runtimeTraceSpanLimit:]...)
	}
	runtimeTraceSpans.mu.Unlock()
	exportAuthSpan(span)
}

func traceAttributeValueSafe(key string, value string) bool {
	if ContainsUnsafeTelemetryValue(value) {
		return false
	}
	switch key {
	case "tenant_id", "actor_id", "session_id", "device_binding_id":
		return safeScopedRefPattern.MatchString(value) || value == "unavailable"
	case "target_hash":
		return safeTargetPattern.MatchString(value)
	case "action_key":
		return IsAllowedAuthActionKey(value)
	case "outcome":
		return IsAllowedAuthOutcome(value)
	case "reason_code":
		return IsAllowedAuthReasonCode(value)
	case "risk_state":
		return IsAllowedAuthRiskState(value)
	case "purpose":
		return IsAllowedAuthPurpose(value)
	case "provider", "actor_type":
		return safeSymbolPattern.MatchString(value)
	case "kind":
		_, ok := uploadMetricKinds[value]
		return ok
	case "state":
		_, ok := uploadMetricStates[value]
		return ok
	case "result":
		_, ok := uploadMetricResults[value]
		return ok
	case "problem_code":
		_, ok := uploadMetricProblemCodes[value]
		return ok
	default:
		return true
	}
}

func RuntimeTraceSpans() []RuntimeTraceSpan {
	runtimeTraceSpans.mu.Lock()
	defer runtimeTraceSpans.mu.Unlock()
	result := make([]RuntimeTraceSpan, len(runtimeTraceSpans.spans))
	for i, span := range runtimeTraceSpans.spans {
		copied := RuntimeTraceSpan{
			Name:        span.Name,
			Traceparent: span.Traceparent,
			Attributes:  map[string]string{},
		}
		for key, value := range span.Attributes {
			copied.Attributes[key] = value
		}
		result[i] = copied
	}
	return result
}

func ResetRuntimeTraceSpansForTest() {
	runtimeTraceSpans.mu.Lock()
	defer runtimeTraceSpans.mu.Unlock()
	runtimeTraceSpans.spans = nil
}

func requiredTraceDescriptor(name string) (TraceDescriptor, bool) {
	for _, descriptor := range requiredTraceSpans {
		if descriptor.Name == name {
			return descriptor, true
		}
	}
	return TraceDescriptor{}, false
}
