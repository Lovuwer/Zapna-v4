package authstepup

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/zapna/core/internal/observability"
)

type AuthTelemetryEvent struct {
	Timestamp string
	Level     string
	EventName string
	RequestID string

	Outcome    string
	ReasonCode string
	LatencyMS  int

	TenantID        string
	ActorID         string
	SessionID       string
	DeviceBindingID string
	PhoneHMACPrefix string
	IPHashPrefix    string
	ActionKey       string
	TargetHash      string
	RiskState       string
	Provider        string
	Traceparent     string
}

type AuthTelemetryMetric struct {
	Name   string
	Labels map[string]string
}

type AuthTelemetrySpan struct {
	Traceparent string
	Name        string
	Attributes  map[string]string
}

func AuthTelemetryLogFields(event AuthTelemetryEvent) (map[string]string, error) {
	fields := map[string]string{
		"timestamp":      event.Timestamp,
		"schema_version": "auth-step-up-telemetry-v1",
		"level":          event.Level,
		"event_name":     event.EventName,
		"request_id":     event.RequestID,
		"outcome":        event.Outcome,
		"reason_code":    event.ReasonCode,
		"latency_ms":     strconv.Itoa(event.LatencyMS),
	}
	addIfPresent(fields, "tenant_id", event.TenantID)
	addIfPresent(fields, "actor_id", event.ActorID)
	addIfPresent(fields, "session_id", event.SessionID)
	addIfPresent(fields, "device_binding_id", event.DeviceBindingID)
	addIfPresent(fields, "phone_hmac_prefix", event.PhoneHMACPrefix)
	addIfPresent(fields, "ip_hash_prefix", event.IPHashPrefix)
	addIfPresent(fields, "action_key", event.ActionKey)
	addIfPresent(fields, "target_hash", event.TargetHash)
	addIfPresent(fields, "risk_state", event.RiskState)
	addIfPresent(fields, "provider", event.Provider)
	addIfPresent(fields, "traceparent", event.Traceparent)

	if err := observability.ValidateAuthStepUpLogFields(fields); err != nil {
		return nil, fmt.Errorf("auth telemetry log fields are unsafe: %w", err)
	}
	return fields, nil
}

func RecordAuthTelemetryEvent(event AuthTelemetryEvent, metric AuthTelemetryMetric, span AuthTelemetrySpan) error {
	if strings.TrimSpace(event.Traceparent) == "" {
		event.Traceparent = strings.TrimSpace(span.Traceparent)
	}
	normalizeAuthTelemetryEvent(&event)
	if metric.Name != "" {
		metric.Labels = normalizeAuthMetricLabels(metric.Labels)
		if err := observability.ValidateAuthMetricLabelValues(metric.Name, metric.Labels); err != nil {
			return fmt.Errorf("auth telemetry metric is unsafe: %w", err)
		}
	}
	fields, err := AuthTelemetryLogFields(event)
	if err != nil {
		return err
	}
	if err := observability.RecordAuthLogFields(fields); err != nil {
		return fmt.Errorf("auth telemetry log fields are unsafe: %w", err)
	}
	if metric.Name != "" {
		if err := observability.RecordAuthMetric(metric.Name, metric.Labels); err != nil {
			return fmt.Errorf("auth telemetry metric is unsafe: %w", err)
		}
	}
	if span.Name != "" {
		attributes := map[string]string{}
		for key, value := range span.Attributes {
			attributes[key] = value
		}
		attributes = normalizeAuthSpanAttributes(attributes)
		if attributes["request_id"] == "" {
			attributes["request_id"] = event.RequestID
		}
		observability.RecordRuntimeTraceSpan(event.Traceparent, span.Name, attributes)
	}
	return nil
}

func emitAuthOperationalTelemetry(event AuthTelemetryEvent, metric AuthTelemetryMetric, span AuthTelemetrySpan) {
	normalizeAuthTelemetryEvent(&event)
	_ = RecordAuthTelemetryEvent(event, metric, span)
}

func emitAuthOperationalTelemetryFromContext(ctx context.Context, event AuthTelemetryEvent, metric AuthTelemetryMetric, span AuthTelemetrySpan) {
	traceparent := observability.TraceparentFromContext(ctx)
	if strings.TrimSpace(event.Traceparent) == "" {
		event.Traceparent = traceparent
	}
	if strings.TrimSpace(span.Traceparent) == "" {
		span.Traceparent = traceparent
	}
	emitAuthOperationalTelemetry(event, metric, span)
}

func recordAuthMetric(name string, labels map[string]string) {
	_ = observability.RecordAuthMetric(name, normalizeAuthMetricLabels(labels))
}

func recordAuthGauge(name string, labels map[string]string, value float64) {
	_ = observability.RecordAuthGauge(name, normalizeAuthMetricLabels(labels), value)
}

func recordAuthHistogram(name string, labels map[string]string, value float64) {
	_ = observability.RecordAuthHistogram(name, normalizeAuthMetricLabels(labels), value)
}

func recordAuthTraceSpan(name string, requestID string, attributes map[string]string) {
	recordAuthTraceSpanFromContext(context.Background(), name, requestID, attributes)
}

func recordAuthTraceSpanFromContext(ctx context.Context, name string, requestID string, attributes map[string]string) {
	if attributes == nil {
		attributes = map[string]string{}
	}
	if strings.TrimSpace(attributes["request_id"]) == "" {
		attributes["request_id"] = firstNonEmpty(strings.TrimSpace(requestID), "unavailable")
	}
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), name, attributes)
}

func attachAuthTelemetryContext(event *AuthTelemetryEvent, context AuthContext) {
	if event == nil {
		return
	}
	event.TenantID = firstNonEmpty(event.TenantID, authTelemetryScopedRef("tenant", context.TenantID))
	event.ActorID = firstNonEmpty(event.ActorID, authTelemetryScopedRef("actor", context.ActorID))
	event.SessionID = firstNonEmpty(event.SessionID, authTelemetryScopedRef("session", context.SessionID))
	event.DeviceBindingID = firstNonEmpty(event.DeviceBindingID, authTelemetryScopedRef("device", context.DeviceBindingID))
}

func attachOTPAuthTelemetryContext(event *AuthTelemetryEvent, account OTPAccountLookupResult, phoneHMAC []byte, ipHash []byte) {
	if event == nil {
		return
	}
	event.TenantID = firstNonEmpty(event.TenantID, authTelemetryScopedRef("tenant", account.TenantID))
	event.ActorID = firstNonEmpty(event.ActorID, authTelemetryScopedRef("actor", account.ActorID))
	event.PhoneHMACPrefix = firstNonEmpty(event.PhoneHMACPrefix, authTelemetryHMACPrefix(phoneHMAC))
	event.IPHashPrefix = firstNonEmpty(event.IPHashPrefix, authTelemetryHMACPrefix(ipHash))
}

func authTelemetryContextAttributes(context AuthContext) map[string]string {
	attributes := map[string]string{}
	addIfPresent(attributes, "tenant_id", authTelemetryScopedRef("tenant", context.TenantID))
	addIfPresent(attributes, "actor_id", authTelemetryScopedRef("actor", context.ActorID))
	addIfPresent(attributes, "session_id", authTelemetryScopedRef("session", context.SessionID))
	addIfPresent(attributes, "device_binding_id", authTelemetryScopedRef("device", context.DeviceBindingID))
	return attributes
}

func authTelemetryProofRequestAttributes(request StepUpProofRequest) map[string]string {
	attributes := map[string]string{}
	addIfPresent(attributes, "tenant_id", authTelemetryScopedRef("tenant", request.TenantID))
	addIfPresent(attributes, "actor_id", authTelemetryScopedRef("actor", request.ActorID))
	addIfPresent(attributes, "session_id", authTelemetryScopedRef("session", request.SessionID))
	addIfPresent(attributes, "device_binding_id", authTelemetryScopedRef("device", request.DeviceBindingID))
	addIfPresent(attributes, "target_hash", authTelemetryTargetRef(request.TargetHash))
	return attributes
}

func normalizeAuthMetricLabels(labels map[string]string) map[string]string {
	if labels == nil {
		return nil
	}
	normalized := make(map[string]string, len(labels))
	for key, value := range labels {
		if key == "action_key" {
			value = authTelemetryActionKey(value)
		} else if key == "purpose" {
			value = authTelemetryPurpose(value)
		}
		normalized[key] = value
	}
	return normalized
}

func normalizeAuthSpanAttributes(attributes map[string]string) map[string]string {
	if attributes == nil {
		return nil
	}
	if value, ok := attributes["action_key"]; ok {
		attributes["action_key"] = authTelemetryActionKey(value)
	}
	if value, ok := attributes["target_hash"]; ok {
		attributes["target_hash"] = authTelemetryTargetRef(value)
	}
	if value, ok := attributes["purpose"]; ok {
		attributes["purpose"] = authTelemetryPurpose(value)
	}
	return attributes
}

func mergeAuthTelemetryAttributes(attributes map[string]string, extras map[string]string) map[string]string {
	if attributes == nil {
		attributes = map[string]string{}
	}
	for key, value := range extras {
		addIfPresent(attributes, key, value)
	}
	return attributes
}

func authTelemetryScopedRef(kind string, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	switch kind {
	case "tenant", "actor", "session", "device":
		return kind + ":" + observability.SafeHash(value)
	default:
		return ""
	}
}

func authTelemetryActionKey(value string) string {
	value = strings.TrimSpace(value)
	if observability.IsAllowedAuthActionKey(value) {
		return value
	}
	return "unknown"
}

func authTelemetryPurpose(value string) string {
	value = strings.TrimSpace(value)
	if observability.IsAllowedAuthPurpose(value) {
		return value
	}
	return "unknown"
}

func authTelemetryTargetRef(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "target:sha256:") {
		return value
	}
	return "target:" + observability.SafeHash(value)
}

func authTelemetryHMACPrefix(digest []byte) string {
	if len(digest) == 0 {
		return ""
	}
	encoded := hex.EncodeToString(digest)
	if len(encoded) > 64 {
		encoded = encoded[:64]
	}
	if len(encoded) < 8 {
		return ""
	}
	return "hmac-sha256:" + encoded
}

func recordAuthAuditWriteFailure(operation string) {
	recordAuthAuditWriteFailureFromContext(context.Background(), operation)
}

func recordAuthAuditWriteFailureFromContext(ctx context.Context, operation string) {
	recordAuthMetric("auth_audit_write_failure_total", map[string]string{
		"operation": firstNonEmpty(strings.TrimSpace(operation), "auth_security_event"),
	})
	recordAuthTraceSpanFromContext(ctx, "auth.audit.write", "unavailable", map[string]string{
		"operation":   firstNonEmpty(strings.TrimSpace(operation), "auth_security_event"),
		"outcome":     "failed",
		"reason_code": "audit_write_failed",
	})
}

func recordAuthRateLimitDenied(bucket string, purpose ProofPurpose, reason string) {
	recordAuthRateLimitDeniedBuckets([]RateLimitBucketID{RateLimitBucketID(bucket)}, nil, purpose, reason, bucket)
}

func recordAuthRateLimitDeniedBuckets(exceeded []RateLimitBucketID, failClosed []RateLimitBucketID, purpose ProofPurpose, reason string, fallbackBucket string) {
	purposeValue := authTelemetryPurpose(string(purpose))
	recorded := map[string]struct{}{}
	for _, bucket := range append(append([]RateLimitBucketID{}, exceeded...), failClosed...) {
		bucketValue := firstNonEmpty(strings.TrimSpace(string(bucket)), "unknown")
		if _, ok := recorded[bucketValue]; ok {
			continue
		}
		recorded[bucketValue] = struct{}{}
		recordAuthMetric("auth_rate_limit_denied_total", map[string]string{
			"bucket":  bucketValue,
			"purpose": purposeValue,
		})
	}
	if len(recorded) == 0 {
		recordAuthMetric("auth_rate_limit_denied_total", map[string]string{
			"bucket":  firstNonEmpty(strings.TrimSpace(fallbackBucket), "unknown"),
			"purpose": purposeValue,
		})
	}
	if strings.TrimSpace(reason) == "redis_unavailable" || len(failClosed) > 0 {
		recordAuthMetric("auth_rate_limit_denied_total", map[string]string{"bucket": "fail_closed", "purpose": purposeValue})
	}
}

func recordAuthDeviceRiskDecision(clientSurface string, riskLevel string, decision string) {
	recordAuthMetric("auth_device_risk_decision_total", map[string]string{
		"client_surface": firstNonEmpty(strings.TrimSpace(clientSurface), "unknown"),
		"risk_level":     firstNonEmpty(strings.TrimSpace(riskLevel), "unknown"),
		"decision":       firstNonEmpty(strings.TrimSpace(decision), "unknown"),
	})
}

func recordNumberIntelligenceTrace(ctx context.Context, requestID string, outcome string, riskState string, reason string) {
	recordAuthTraceSpanFromContext(ctx, "auth.number_intelligence.check", requestID, map[string]string{
		"provider":    "number_intelligence",
		"outcome":     authTelemetryOutcome(outcome),
		"risk_state":  authTelemetryRiskState(riskState),
		"reason_code": authTelemetryReasonCode(reason),
	})
}

func authTelemetryRiskState(value string) string {
	value = strings.TrimSpace(value)
	if observability.IsAllowedAuthRiskState(value) {
		return value
	}
	if value == "" {
		return "provider_unknown"
	}
	return "provider_unknown"
}

func authPhoneRiskOutcome(state PhoneRiskState) string {
	switch state {
	case PhoneRiskStateClear, PhoneRiskStateManualMonitoring:
		return "accepted"
	case PhoneRiskStateProviderUnknown:
		return "provider_unavailable"
	default:
		return "denied"
	}
}

func authProofSendPolicyOutcome(policy ProofSendPolicyDecision) string {
	switch policy.Status {
	case ProofSendStatusQueued, ProofSendStatusSent:
		return string(policy.Status)
	case ProofSendStatusSuppressed:
		return "suppressed"
	case ProofSendStatusProviderUnavailable:
		return "provider_unavailable"
	case ProofSendStatusRiskDenied:
		return "denied"
	default:
		return "failed"
	}
}

func otpTelemetryOutcome(err error, success string) string {
	if err == nil {
		return authTelemetryOutcome(firstNonEmpty(success, "verified"))
	}
	switch OTPProblemFromError(err).Code {
	case "auth.rate_limited", "auth.otp_max_attempts":
		return "rate_limited"
	case "auth.provider_unavailable_fail_closed", "auth.identity_adapter_unavailable":
		return "provider_unavailable"
	case "auth.otp_expired":
		return "expired"
	case "auth.device_risk_locked":
		return "denied"
	default:
		return "failed"
	}
}

func otpTelemetryReason(err error, fallback string) string {
	if err == nil {
		return authTelemetryReasonCode(firstNonEmpty(fallback, "none"))
	}
	switch OTPProblemFromError(err).Code {
	case "auth.rate_limited":
		return "rate_limit_phone"
	case "auth.otp_max_attempts":
		return "otp_max_attempts"
	case "auth.otp_expired":
		return "otp_expired"
	case "auth.invalid_phone_format":
		return "invalid_phone"
	case "auth.unsupported_client_version":
		return "unsupported_client"
	case "auth.identity_session_invalid":
		return "session_expired"
	case "auth.device_risk_locked":
		return "device_binding_failed"
	case "auth.provider_unavailable_fail_closed", "auth.identity_adapter_unavailable":
		return "provider_unknown"
	default:
		return authTelemetryReasonCode(fallback)
	}
}

func stepUpProofTelemetryReason(decision AuthorizationDecision) string {
	if decision.SafeDiff != nil {
		if reason, ok := decision.SafeDiff["step_up_proof"].(string); ok && strings.TrimSpace(reason) != "" {
			return authTelemetryReasonCode(reason)
		}
	}
	return authTelemetryReasonCode(stepUpChallengeDenialReasonCode(decision.Code))
}

func recordTwoPersonApprovalMetric(actionKey string, outcome string, decision AuthorizationDecision) {
	reason := "none"
	if !decision.Allowed {
		reason = stepUpProofTelemetryReason(decision)
	}
	recordAuthMetric("auth_two_person_approval_total", map[string]string{
		"action_key":  firstNonEmpty(strings.TrimSpace(actionKey), "unknown"),
		"outcome":     authTelemetryOutcome(outcome),
		"reason_code": authTelemetryReasonCode(reason),
	})
}

func recordSupportRecoveryMetric(outcome string, reason string) {
	recordAuthMetric("auth_support_recovery_total", map[string]string{
		"outcome":     authTelemetryOutcome(outcome),
		"reason_code": authTelemetryReasonCode(reason),
	})
}

func recordSupportRecoveryTwoPersonViolation(reason string) {
	recordAuthMetric("auth_support_recovery_two_person_violation_total", map[string]string{
		"reason_code": authTelemetryReasonCode(reason),
	})
}

func authTelemetryEvent(eventName string, requestID string, outcome string, reasonCode string, started time.Time) AuthTelemetryEvent {
	return AuthTelemetryEvent{
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		Level:      "info",
		EventName:  firstNonEmpty(strings.TrimSpace(eventName), "auth.telemetry"),
		RequestID:  firstNonEmpty(strings.TrimSpace(requestID), "unavailable"),
		Outcome:    authTelemetryOutcome(outcome),
		ReasonCode: authTelemetryReasonCode(reasonCode),
		LatencyMS:  authTelemetryLatencyMS(started),
	}
}

func normalizeAuthTelemetryEvent(event *AuthTelemetryEvent) {
	if event == nil {
		return
	}
	if strings.TrimSpace(event.Timestamp) == "" {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if strings.TrimSpace(event.Level) == "" {
		event.Level = "info"
	}
	event.RequestID = firstNonEmpty(strings.TrimSpace(event.RequestID), "unavailable")
	event.Outcome = authTelemetryOutcome(event.Outcome)
	event.ReasonCode = authTelemetryReasonCode(event.ReasonCode)
	if strings.TrimSpace(event.ActionKey) != "" {
		event.ActionKey = authTelemetryActionKey(event.ActionKey)
	}
	if event.LatencyMS < 0 {
		event.LatencyMS = 0
	}
}

func authTelemetryOutcome(value string) string {
	value = strings.TrimSpace(value)
	if observability.IsAllowedAuthOutcome(value) {
		return value
	}
	switch value {
	case "created":
		return "issued"
	case "request_denied":
		return "denied"
	case "":
		return "failed"
	default:
		return "failed"
	}
}

func authTelemetryReasonCode(value string) string {
	value = strings.TrimSpace(value)
	if observability.IsAllowedAuthReasonCode(value) {
		return value
	}
	switch value {
	case "rate_limit_case":
		return "rate_limit_actor_action"
	case "session_missing", "request_context_missing":
		return "session_expired"
	case "token_decode_failed", "token_invalid", "challenge_missing", "challenge_id_invalid", "token_missing":
		return "reauth_required"
	case "approval_missing", "approval_expired", "approval_failed", "store_unavailable":
		return "two_person_required"
	case "proof_missing", "requester_proof_missing":
		return "reauth_required"
	case "adapter_context_store":
		return "kratos_unavailable"
	case "":
		return "none"
	default:
		return "provider_unknown"
	}
}

func authTelemetryLatencyMS(started time.Time) int {
	if started.IsZero() {
		return 0
	}
	elapsed := time.Since(started)
	if elapsed < 0 {
		return 0
	}
	return int(elapsed / time.Millisecond)
}

func addIfPresent(fields map[string]string, key string, value string) {
	if value != "" {
		fields[key] = value
	}
}
