package apiversioning

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultAuditPayloadSchemaVersion = "1.0.0"
	PrivacyClassOperationalAudit     = "operational_audit"
)

var (
	ErrInvalidAPIVersionAuditPayload = errors.New("invalid api version audit payload")
	auditUUIDPattern                 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	auditSemVerPattern               = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	auditSHA256Pattern               = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	auditPhonePattern                = regexp.MustCompile(`\b\d{10}\b`)
	auditEmailPattern                = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
)

type APIVersionAuditPayload struct {
	EventName                string         `json:"event_name"`
	SchemaVersion            string         `json:"schema_version"`
	EventID                  string         `json:"event_id"`
	OccurredAt               time.Time      `json:"occurred_at"`
	ActorType                string         `json:"actor_type"`
	ActorID                  string         `json:"actor_id,omitempty"`
	Capability               string         `json:"capability,omitempty"`
	RequestID                string         `json:"request_id"`
	IdempotencyRecordScope   string         `json:"idempotency_record_scope,omitempty"`
	IdempotencyRecordRefHash string         `json:"idempotency_record_ref_hash,omitempty"`
	EntityType               string         `json:"entity_type"`
	EntityID                 string         `json:"entity_id"`
	ExpectedVersion          *int64         `json:"expected_version,omitempty"`
	NewVersion               *int64         `json:"new_version,omitempty"`
	Reason                   string         `json:"reason,omitempty"`
	EvidenceIDs              []string       `json:"evidence_ids,omitempty"`
	PrivacyClass             string         `json:"privacy_class"`
	Details                  map[string]any `json:"details,omitempty"`
}

var apiVersionAuditRequiredDetails = map[string][]string{
	"api_version.namespace_created":           {"namespace_id", "path_prefix", "api_major", "owner_spec_id", "surface"},
	"api_version.route_registered":            {"route_version_id", "route_pattern", "method", "api_major", "namespace_id", "auth_class", "idempotency_required"},
	"api_version.route_deprecated":            {"route_version_id", "deprecated_at", "sunset_at", "replacement_route", "migration_doc_url", "mobile_impact_matrix"},
	"api_version.route_sunset":                {"route_version_id", "sunset_at", "sunset_gate_evidence", "approver_actor_ids"},
	"api_version.route_emergency_sunset":      {"route_version_id", "emergency_exception_id", "incident_id", "fallback_plan", "post_incident_review_due_at"},
	"api_version.mobile_policy_created":       {"policy_id", "app", "platform", "environment", "min_supported_native_version", "recommended_native_version", "min_supported_runtime_version", "min_supported_api_client_version", "decision_mode", "grace_period_days"},
	"api_version.mobile_policy_activated":     {"policy_id", "app", "platform", "environment", "decision_mode", "staging_smoke_evidence_id", "rollback_plan"},
	"api_version.eas_rollout_decision":        {"rollout_id", "decision_id", "decision", "from_state", "to_state", "eas_update_group_id", "metrics_window_start", "metrics_window_end"},
	"api_version.client_published":            {"package_name", "package_version", "api_major", "openapi_sha256", "git_sha", "ci_run_id"},
	"api_version.emergency_exception_created": {"emergency_exception_id", "incident_id", "scope", "approvals", "support_note", "review_due_at"},
}

func ValidateAPIVersionAuditPayload(payload APIVersionAuditPayload) error {
	required, ok := apiVersionAuditRequiredDetails[payload.EventName]
	if !ok {
		return fmt.Errorf("%w: unsupported event_name %q", ErrInvalidAPIVersionAuditPayload, payload.EventName)
	}
	if !auditSemVerPattern.MatchString(payload.SchemaVersion) || !auditUUIDPattern.MatchString(strings.ToLower(payload.EventID)) ||
		payload.OccurredAt.IsZero() || payload.RequestID == "" || payload.EntityType == "" || payload.EntityID == "" ||
		payload.PrivacyClass != PrivacyClassOperationalAudit {
		return fmt.Errorf("%w: missing common envelope fields", ErrInvalidAPIVersionAuditPayload)
	}
	if payload.ActorType != ActorTypeHuman && payload.ActorType != ActorTypeCIService && payload.ActorType != ActorTypeSystemJob {
		return fmt.Errorf("%w: invalid actor_type", ErrInvalidAPIVersionAuditPayload)
	}
	if (payload.ActorType == ActorTypeHuman || payload.ActorType == ActorTypeCIService) && payload.ActorID == "" {
		return fmt.Errorf("%w: actor_id required", ErrInvalidAPIVersionAuditPayload)
	}
	if payload.EventName != "api_version.client_published" {
		if payload.Capability == "" || payload.IdempotencyRecordScope == "" || !auditSHA256Pattern.MatchString(payload.IdempotencyRecordRefHash) ||
			payload.ExpectedVersion == nil || payload.NewVersion == nil || strings.TrimSpace(payload.Reason) == "" {
			return fmt.Errorf("%w: mutation audit fields required", ErrInvalidAPIVersionAuditPayload)
		}
	}
	for _, key := range required {
		if _, ok := payload.Details[key]; !ok {
			return fmt.Errorf("%w: missing detail %s", ErrInvalidAPIVersionAuditPayload, key)
		}
	}
	if err := validateAuditSafeValue("details", payload.Details); err != nil {
		return err
	}
	for _, value := range []string{payload.ActorID, payload.EntityID, payload.Reason, payload.IdempotencyRecordRefHash} {
		if auditUnsafeString(value) {
			return fmt.Errorf("%w: unsafe string value", ErrInvalidAPIVersionAuditPayload)
		}
	}
	return nil
}

func SafeIdempotencyReferenceHash(key string) string {
	sum := sha256.Sum256([]byte("idempotency-key:" + key))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func validateAuditSafeValue(key string, value any) error {
	if auditUnsafeKey(key) {
		return fmt.Errorf("%w: unsafe key %s", ErrInvalidAPIVersionAuditPayload, key)
	}
	switch typed := value.(type) {
	case map[string]any:
		for nestedKey, nestedValue := range typed {
			if err := validateAuditSafeValue(nestedKey, nestedValue); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range typed {
			if err := validateAuditSafeValue(key, item); err != nil {
				return err
			}
		}
	case []string:
		for _, item := range typed {
			if auditUnsafeString(item) {
				return fmt.Errorf("%w: unsafe string value", ErrInvalidAPIVersionAuditPayload)
			}
		}
	case string:
		if auditUnsafeString(typed) {
			return fmt.Errorf("%w: unsafe string value", ErrInvalidAPIVersionAuditPayload)
		}
	}
	return nil
}

func auditUnsafeKey(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	for _, forbidden := range []string{
		"phone", "email", "otp", "password", "secret", "access_token", "refresh_token", "token",
		"request_body", "response_body", "raw_body", "raw_install_id", "install_id", "device_id",
		"account_id", "tenant_id", "order_id",
	} {
		if normalized == forbidden || strings.Contains(normalized, forbidden) {
			return true
		}
	}
	return false
}

func auditUnsafeString(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	return auditPhonePattern.MatchString(value) ||
		auditEmailPattern.MatchString(value) ||
		strings.Contains(strings.ToLower(value), "bearer ") ||
		strings.Contains(strings.ToLower(value), "razorpay_secret")
}
