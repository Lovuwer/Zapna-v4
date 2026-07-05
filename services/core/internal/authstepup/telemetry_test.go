package authstepup

import (
	"context"
	"strings"
	"testing"

	"github.com/zapna/core/internal/observability"
)

func TestTelemetryBuildsSafeAuthStepUpLogFields(t *testing.T) {
	fields, err := AuthTelemetryLogFields(AuthTelemetryEvent{
		Timestamp:  "2026-07-01T00:00:00Z",
		Level:      "info",
		EventName:  "auth.step_up.denied",
		RequestID:  "11111111-1111-4111-8111-111111111111",
		Outcome:    "denied",
		ReasonCode: "target_mismatch",
		LatencyMS:  42,
		TenantID:   "tenant:sha256:aaaaaaaa",
		ActorID:    "actor:sha256:bbbbbbbb",
		ActionKey:  StepUpActionAccountDelete,
		TargetHash: "v1:pepper:hash-prefix",
		RiskState:  "manual_monitoring",
		Provider:   "kratos",
	})
	if err != nil {
		t.Fatalf("safe auth telemetry event returned error: %v", err)
	}
	if fields["schema_version"] != "auth-step-up-telemetry-v1" {
		t.Fatalf("schema_version = %q", fields["schema_version"])
	}
	if fields["reason_code"] != "target_mismatch" || fields["outcome"] != "denied" {
		t.Fatalf("unexpected log fields: %#v", fields)
	}
}

func TestTelemetryRejectsUnsafeAuthStepUpFields(t *testing.T) {
	_, err := AuthTelemetryLogFields(AuthTelemetryEvent{
		Timestamp:  "2026-07-01T00:00:00Z",
		Level:      "info",
		EventName:  "auth.otp.requested",
		RequestID:  "11111111-1111-4111-8111-111111111111",
		Outcome:    "denied",
		ReasonCode: "invalid_phone",
		LatencyMS:  42,
		Provider:   "+919876543210",
	})
	if err == nil {
		t.Fatalf("raw phone value in auth telemetry must be rejected")
	}
}

func TestStepUpProofVerifierTelemetryUsesSafeTargetReference(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()
	targetHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), Target{
		ActionKey:    StepUpActionAccountDelete,
		ActorID:      challengeTestActorID,
		TargetType:   "actor",
		TargetID:     challengeTestActorID,
		OwnerActorID: challengeTestActorID,
		Binding:      TargetBindingActor,
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash returned error: %v", err)
	}

	ctx := observability.ContextWithTraceparent(context.Background(), "00-11111111111111111111111111111111-1111111111111111-01")
	decision, err := (&PostgresStepUpProofVerifier{}).VerifyStepUpProof(ctx, StepUpProofRequest{
		ActionKey:       StepUpActionAccountDelete,
		ActorID:         challengeTestActorID,
		SessionID:       challengeTestSession,
		DeviceBindingID: challengeTestDeviceID,
		TenantID:        challengeTestTenantID,
		TargetHash:      targetHash.Value,
		RequestID:       challengeTestRequest,
	})
	if err != nil {
		t.Fatalf("VerifyStepUpProof returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpRequired {
		t.Fatalf("decision = %#v, want denied %s", decision, CodeStepUpRequired)
	}
	logs := observability.RuntimeAuthLogFields()
	if len(logs) != 1 {
		t.Fatalf("runtime auth logs = %#v", logs)
	}
	if got := logs[0]["target_hash"]; !strings.HasPrefix(got, "target:sha256:") || got == "target:"+targetHash.Value {
		t.Fatalf("target_hash log field = %q, want safe target reference", got)
	}
	spans := observability.RuntimeTraceSpans()
	if len(spans) != 1 || !strings.HasPrefix(spans[0].Attributes["target_hash"], "target:sha256:") {
		t.Fatalf("runtime spans = %#v, want safe target reference", spans)
	}
}

func TestRecordAuthTelemetryEventRecordsSafeLogMetricAndTrace(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()

	err := RecordAuthTelemetryEvent(
		AuthTelemetryEvent{
			Timestamp:  "2026-07-01T00:00:00Z",
			Level:      "info",
			EventName:  "auth.step_up.denied",
			RequestID:  "11111111-1111-4111-8111-111111111111",
			Outcome:    "denied",
			ReasonCode: "target_mismatch",
			LatencyMS:  42,
			TenantID:   "tenant:sha256:aaaaaaaa",
			ActorID:    "actor:sha256:bbbbbbbb",
			ActionKey:  StepUpActionAccountDelete,
			TargetHash: "v1:pepper:hash-prefix",
			RiskState:  "manual_monitoring",
			Provider:   "kratos",
		},
		AuthTelemetryMetric{
			Name: "auth_step_up_denied_total",
			Labels: map[string]string{
				"action_key":  StepUpActionAccountDelete,
				"reason_code": "target_mismatch",
			},
		},
		AuthTelemetrySpan{
			Traceparent: "00-11111111111111111111111111111111-1111111111111111-01",
			Name:        "auth.step_up.challenge.create",
			Attributes: map[string]string{
				"request_id":   "11111111-1111-4111-8111-111111111111",
				"action_key":   StepUpActionAccountDelete,
				"outcome":      "denied",
				"proof_policy": "staff_strong",
				"reason_code":  "target_mismatch",
			},
		},
	)
	if err != nil {
		t.Fatalf("RecordAuthTelemetryEvent returned error: %v", err)
	}

	if samples := observability.AuthMetricSamples(); len(samples) != 1 || samples[0].Name != "auth_step_up_denied_total" || samples[0].Count != 1 {
		t.Fatalf("auth metric samples = %#v", samples)
	}
	if logs := observability.RuntimeAuthLogFields(); len(logs) != 1 || logs[0]["event_name"] != "auth.step_up.denied" {
		t.Fatalf("runtime auth logs = %#v", logs)
	}
	if spans := observability.RuntimeTraceSpans(); len(spans) != 1 || spans[0].Name != "auth.step_up.challenge.create" {
		t.Fatalf("runtime trace spans = %#v", spans)
	}
}

func TestRecordAuthTelemetryEventUsesEventTraceparentForSpan(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()
	traceparent := "00-11111111111111111111111111111111-2222222222222222-01"

	if err := RecordAuthTelemetryEvent(
		AuthTelemetryEvent{
			Timestamp:   "2026-07-01T00:00:00Z",
			Level:       "info",
			EventName:   "auth.step_up.consumed",
			RequestID:   "11111111-1111-4111-8111-111111111111",
			Outcome:     "consumed",
			ReasonCode:  "none",
			LatencyMS:   42,
			ActionKey:   StepUpActionAccountDelete,
			Traceparent: traceparent,
		},
		AuthTelemetryMetric{},
		AuthTelemetrySpan{
			Name: "auth.step_up.token.consume",
			Attributes: map[string]string{
				"request_id":        "11111111-1111-4111-8111-111111111111",
				"action_key":        StepUpActionAccountDelete,
				"outcome":           "consumed",
				"reason_code":       "none",
				"target_hash":       "target:sha256:eeeeeeee",
				"tenant_id":         "tenant:sha256:aaaaaaaa",
				"actor_id":          "actor:sha256:bbbbbbbb",
				"session_id":        "session:sha256:cccccccc",
				"device_binding_id": "device:sha256:dddddddd",
			},
		},
	); err != nil {
		t.Fatalf("RecordAuthTelemetryEvent returned error: %v", err)
	}
	spans := observability.RuntimeTraceSpans()
	if len(spans) != 1 || spans[0].Traceparent != traceparent {
		t.Fatalf("runtime trace spans = %#v, want traceparent %s", spans, traceparent)
	}
}

func TestRecordAuthAuditWriteFailureFromContextEmitsTraceSpan(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()
	traceparent := "00-11111111111111111111111111111111-3333333333333333-01"
	ctx := observability.ContextWithTraceparent(context.Background(), traceparent)

	recordAuthAuditWriteFailureFromContext(ctx, "auth.step_up.denied")

	spans := observability.RuntimeTraceSpans()
	if len(spans) != 1 || spans[0].Name != "auth.audit.write" || spans[0].Traceparent != traceparent {
		t.Fatalf("runtime trace spans = %#v, want auth.audit.write with traceparent", spans)
	}
	if spans[0].Attributes["operation"] != "auth.step_up.denied" || spans[0].Attributes["reason_code"] != "audit_write_failed" {
		t.Fatalf("auth.audit.write attributes = %#v", spans[0].Attributes)
	}
}
