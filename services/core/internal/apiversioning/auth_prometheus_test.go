package apiversioning

import (
	"strings"
	"testing"

	"github.com/zapna/core/internal/observability"
)

func TestPrometheusMetricTextExportsRecordedV2026AuthMetrics(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	if err := observability.RecordAuthMetric("auth_step_up_denied_total", map[string]string{
		"action_key":  "account_delete",
		"reason_code": "target_mismatch",
	}); err != nil {
		t.Fatalf("RecordAuthMetric returned error: %v", err)
	}
	if err := observability.RecordAuthHistogram("auth_proof_provider_latency_seconds", map[string]string{
		"provider":  "kratos",
		"operation": "send",
		"outcome":   "sent",
	}, 0.12); err != nil {
		t.Fatalf("RecordAuthHistogram returned error: %v", err)
	}
	if err := observability.RecordAuthGauge("auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  "auth.otp_send.phone_purpose.10m.v1",
		"purpose": "login",
	}, 1); err != nil {
		t.Fatalf("RecordAuthGauge returned error: %v", err)
	}

	text := PrometheusMetricText()
	if !strings.Contains(text, `auth_step_up_denied_total{action_key="account_delete",reason_code="target_mismatch"} 1`) {
		t.Fatalf("PrometheusMetricText missing auth metric sample:\n%s", text)
	}
	if !strings.Contains(text, `auth_proof_provider_latency_seconds_bucket{provider="kratos",operation="send",outcome="sent",le="0.25"} 1`) {
		t.Fatalf("PrometheusMetricText missing auth histogram bucket:\n%s", text)
	}
	if !strings.Contains(text, `auth_proof_provider_latency_seconds_count{provider="kratos",operation="send",outcome="sent"} 1`) {
		t.Fatalf("PrometheusMetricText missing auth histogram count:\n%s", text)
	}
	if !strings.Contains(text, `auth_rate_limit_postgres_fallback_active{bucket="auth.otp_send.phone_purpose.10m.v1",purpose="login"} 1`) {
		t.Fatalf("PrometheusMetricText missing auth gauge:\n%s", text)
	}
}
