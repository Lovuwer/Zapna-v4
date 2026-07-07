package apiversioning

import (
	"testing"
	"time"
)

func TestAuditPayloadValidatesEveryAPIVersionEvent(t *testing.T) {
	events := map[string]map[string]any{
		"api_version.namespace_created": {
			"namespace_id":  "00000000-0000-4000-8000-000000050101",
			"path_prefix":   "/v1/admin",
			"api_major":     1,
			"owner_spec_id": "V2-050",
			"surface":       "admin",
		},
		"api_version.route_registered": {
			"route_version_id":     "00000000-0000-4000-8000-000000050201",
			"route_pattern":        "/v1/admin/api-versioning/routes",
			"method":               "POST",
			"api_major":            1,
			"namespace_id":         "00000000-0000-4000-8000-000000050101",
			"auth_class":           "bearer",
			"idempotency_required": true,
		},
		"api_version.route_deprecated": {
			"route_version_id":     "00000000-0000-4000-8000-000000050201",
			"deprecated_at":        "2026-06-01T00:00:00Z",
			"sunset_at":            "2026-12-01T00:00:00Z",
			"replacement_route":    "/v2/admin/api-versioning/routes",
			"migration_doc_url":    "https://docs.zapna.invalid/api-versioning/routes",
			"mobile_impact_matrix": map[string]any{"customer": "not_used"},
		},
		"api_version.route_sunset": {
			"route_version_id":     "00000000-0000-4000-8000-000000050201",
			"sunset_at":            "2026-12-01T00:00:00Z",
			"sunset_gate_evidence": map[string]any{"evidence_id": "sunset-gate-001"},
			"approver_actor_ids":   []string{"00000000-0000-4000-8000-000000050001", "00000000-0000-4000-8000-000000050002"},
		},
		"api_version.route_emergency_sunset": {
			"route_version_id":            "00000000-0000-4000-8000-000000050201",
			"emergency_exception_id":      "00000000-0000-4000-8000-000000050301",
			"incident_id":                 "INC-V2050-001",
			"fallback_plan":               "Keep support and logout routes available.",
			"post_incident_review_due_at": "2026-06-19T09:00:00Z",
		},
		"api_version.mobile_policy_created": {
			"policy_id":                        "00000000-0000-4000-8000-000000050401",
			"app":                              "customer",
			"platform":                         "android",
			"environment":                      "production",
			"min_supported_native_version":     "1.0.0",
			"recommended_native_version":       "1.1.0",
			"min_supported_runtime_version":    "1.0.0",
			"min_supported_api_client_version": "1.0.0",
			"decision_mode":                    "enforce",
			"grace_period_days":                30,
		},
		"api_version.mobile_policy_activated": {
			"policy_id":                 "00000000-0000-4000-8000-000000050401",
			"app":                       "customer",
			"platform":                  "android",
			"environment":               "production",
			"decision_mode":             "enforce",
			"staging_smoke_evidence_id": "smoke-001",
			"rollback_plan":             "Restore previous active policy.",
		},
		"api_version.eas_rollout_decision": {
			"rollout_id":           "00000000-0000-4000-8000-000000050501",
			"decision_id":          "00000000-0000-4000-8000-000000050502",
			"decision":             "increase_rollout",
			"from_state":           "production_rollout_started",
			"to_state":             "production_rollout_increased",
			"from_percentage":      10,
			"to_percentage":        25,
			"eas_update_group_id":  "easupd_001",
			"metrics_window_start": "2026-06-15T06:00:00Z",
			"metrics_window_end":   "2026-06-15T07:00:00Z",
		},
		"api_version.client_published": {
			"package_name":    "@zapna/api-client-ts",
			"package_version": "1.0.0",
			"api_major":       1,
			"openapi_sha256":  "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			"git_sha":         "abcdef1",
			"ci_run_id":       "ci-001",
		},
		"api_version.emergency_exception_created": {
			"emergency_exception_id": "00000000-0000-4000-8000-000000050301",
			"incident_id":            "INC-V2050-001",
			"scope":                  "route",
			"approvals":              []string{"api_platform_owner", "security_sre"},
			"support_note":           "Use static support metadata.",
			"review_due_at":          "2026-06-19T09:00:00Z",
		},
	}

	for eventName, details := range events {
		t.Run(eventName, func(t *testing.T) {
			payload := testAuditPayload(eventName, details)
			if eventName == "api_version.client_published" {
				payload.Capability = ""
				payload.IdempotencyRecordScope = ""
				payload.IdempotencyRecordRefHash = ""
				payload.ExpectedVersion = nil
				payload.NewVersion = nil
				payload.Reason = ""
			}
			if err := ValidateAPIVersionAuditPayload(payload); err != nil {
				t.Fatalf("ValidateAPIVersionAuditPayload(%s): %v", eventName, err)
			}
		})
	}
}

func TestAuditPayloadRejectsPIISecretsRawBodiesAndRawIdempotency(t *testing.T) {
	payload := testAuditPayload("api_version.namespace_created", map[string]any{
		"namespace_id":  "00000000-0000-4000-8000-000000050101",
		"path_prefix":   "/v1/admin",
		"api_major":     1,
		"owner_spec_id": "V2-050",
		"surface":       "admin",
		"phone":         "9876543210",
	})
	if err := ValidateAPIVersionAuditPayload(payload); err == nil {
		t.Fatalf("payload with phone field was accepted")
	}

	payload = testAuditPayload("api_version.namespace_created", map[string]any{
		"namespace_id":  "00000000-0000-4000-8000-000000050101",
		"path_prefix":   "/v1/admin",
		"api_major":     1,
		"owner_spec_id": "V2-050",
		"surface":       "admin",
	})
	payload.IdempotencyRecordRefHash = "namespace-create-raw-key"
	if err := ValidateAPIVersionAuditPayload(payload); err == nil {
		t.Fatalf("payload with raw idempotency reference was accepted")
	}
}

func testAuditPayload(eventName string, details map[string]any) APIVersionAuditPayload {
	expected, next := int64(1), int64(2)
	return APIVersionAuditPayload{
		EventName:                eventName,
		SchemaVersion:            DefaultAuditPayloadSchemaVersion,
		EventID:                  "00000000-0000-4000-8000-000000050999",
		OccurredAt:               time.Date(2026, 6, 15, 7, 5, 0, 0, time.UTC),
		ActorType:                ActorTypeHuman,
		ActorID:                  "00000000-0000-4000-8000-000000050001",
		Capability:               CapabilityAPIVersioningRouteWrite,
		RequestID:                "00000000-0000-4000-8000-000000050998",
		IdempotencyRecordScope:   "api.versioning.admin",
		IdempotencyRecordRefHash: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		EntityType:               "route",
		EntityID:                 "00000000-0000-4000-8000-000000050201",
		ExpectedVersion:          &expected,
		NewVersion:               &next,
		Reason:                   "V2-050 audit validation",
		EvidenceIDs:              []string{"evidence-001"},
		PrivacyClass:             PrivacyClassOperationalAudit,
		Details:                  details,
	}
}
