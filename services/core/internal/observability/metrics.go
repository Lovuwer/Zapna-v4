package observability

import (
	"fmt"
	"slices"
	"strings"
)

type MetricDescriptor struct {
	Name        string
	Type        string
	Description string
	Labels      []string
	Owner       string
}

var requiredMetrics = []MetricDescriptor{
	{Name: "storefront_api_http_requests_total", Type: "counter", Description: "Storefront API request count by route, method, status class, stable error code, and audience.", Labels: []string{"route", "method", "status_class", "error_code", "audience"}, Owner: "SRE"},
	{Name: "storefront_api_http_request_duration_seconds_bucket", Type: "histogram", Description: "Storefront API request duration histogram.", Labels: []string{"route", "method", "audience"}, Owner: "SRE"},
	{Name: "storefront_api_idempotency_replays_total", Type: "counter", Description: "Idempotency replay outcomes by scope.", Labels: []string{"scope", "outcome"}, Owner: "Commerce Platform"},
	{Name: "storefront_api_idempotency_conflicts_total", Type: "counter", Description: "Idempotency conflicts by scope and reason.", Labels: []string{"scope", "reason"}, Owner: "Commerce Platform"},
	{Name: "storefront_api_catalog_snapshot_total", Type: "counter", Description: "V2-024 checkout snapshot outcomes by bounded outcome and reason code.", Labels: []string{"outcome", "reason_code"}, Owner: "Commerce Platform"},
	{Name: "storefront_api_catalog_visibility_total", Type: "counter", Description: "V2-024 operator visibility outcomes by bounded action, outcome, and reason code.", Labels: []string{"outcome", "action", "reason_code"}, Owner: "Commerce Platform"},
	{Name: "catalog_checkout_snapshot_rejections_total", Type: "counter", Description: "V2-024 checkout snapshot rejections by bounded reason code.", Labels: []string{"reason_code"}, Owner: "Commerce Platform"},
	{Name: "catalog_import_apply_failures_total", Type: "counter", Description: "V2-024 approved catalog publish failures by bounded reason code.", Labels: []string{"reason_code"}, Owner: "Commerce Platform"},
	{Name: "catalog_mrp_violation_total", Type: "counter", Description: "V2-024 MRP validation rejections by bounded reason code.", Labels: []string{"reason_code"}, Owner: "Commerce Platform"},
	{Name: "catalog_quantity_precision_rejections_total", Type: "counter", Description: "V2-024 fixed-scale quantity rejections by bounded reason code.", Labels: []string{"reason_code"}, Owner: "Commerce Platform"},
	{Name: "catalog_rls_denied_total", Type: "counter", Description: "V2-024 tenant-context and RLS denials by bounded reason code.", Labels: []string{"reason_code"}, Owner: "Security"},
	{Name: "catalog_visibility_actions_total", Type: "counter", Description: "V2-024 visibility actions by bounded action, outcome, and reason code.", Labels: []string{"action", "outcome", "reason_code"}, Owner: "Commerce Platform"},
	{Name: "catalog_visibility_audit_failures_total", Type: "counter", Description: "V2-024 visibility audit failures by bounded reason code.", Labels: []string{"reason_code"}, Owner: "Security"},
	{Name: "storefront_api_rls_denials_total", Type: "counter", Description: "Postgres RLS denial count by controlled table and operation.", Labels: []string{"table", "operation"}, Owner: "Security"},
	{Name: "storefront_api_authz_denials_total", Type: "counter", Description: "Authorization denials by route capability and stable reason.", Labels: []string{"route", "capability", "reason"}, Owner: "Security"},
	{Name: "storefront_api_rate_limited_total", Type: "counter", Description: "Rate-limit rejections by route and policy key.", Labels: []string{"route", "policy"}, Owner: "SRE"},
	{Name: "storefront_api_webhook_receipts_total", Type: "counter", Description: "Webhook receipts by provider and state.", Labels: []string{"provider", "state"}, Owner: "SRE"},
	{Name: "storefront_api_webhook_tenant_resolution_seconds_bucket", Type: "histogram", Description: "Webhook tenant mapping latency by provider.", Labels: []string{"provider"}, Owner: "SRE"},
	{Name: "storefront_api_audit_write_failures_total", Type: "counter", Description: "Audit write failures by high-level event class.", Labels: []string{"event_class"}, Owner: "Security"},
	{Name: "storefront_api_generated_client_contract_drift_total", Type: "counter", Description: "Generated-client contract drift by client package.", Labels: []string{"client"}, Owner: "Client Platform"},
	{Name: "storefront_api_rate_limit_policy_sync_total", Type: "counter", Description: "Runtime rate-limit policy sync by version and outcome.", Labels: []string{"policy_version", "outcome"}, Owner: "SRE"},
	{Name: "storefront_api_openapi_access_total", Type: "counter", Description: "OpenAPI access attempts by environment, listener, and outcome.", Labels: []string{"environment", "listener", "outcome"}, Owner: "Client Platform"},
	{Name: "storefront_api_rls_force_enabled", Type: "gauge", Description: "Tenant-scoped table RLS force-enabled status, 1 when forced and 0 when disabled or unknown.", Labels: []string{"table"}, Owner: "Security"},
	{Name: "storefront_api_webhook_receipt_age_seconds", Type: "gauge", Description: "Current age of unresolved or dead-lettered webhook receipts by bounded state.", Labels: []string{"provider", "state", "error_code", "resolution_state", "duplicate", "route_class"}, Owner: "SRE"},
	{Name: "storefront_api_idempotency_in_progress_age_seconds", Type: "gauge", Description: "Current age of in-progress idempotency records by scope.", Labels: []string{"scope"}, Owner: "Commerce Platform"},
	{Name: "storefront_api_rate_limit_dependency_up", Type: "gauge", Description: "Rate-limit dependency health by bounded traffic class.", Labels: []string{"traffic_class"}, Owner: "SRE"},
	{Name: "storefront_api_audit_write_duration_seconds_bucket", Type: "histogram", Description: "Audit write duration histogram by high-level event class.", Labels: []string{"event_class"}, Owner: "Security"},
	{Name: "storefront_api_audit_events_total", Type: "counter", Description: "Audit event volume by high-level event class and risk tier.", Labels: []string{"event_class", "risk"}, Owner: "Security"},
	{Name: "source_truth_guardrail_check_total", Type: "counter", Description: "V2-032 source-truth guardrail assertions evaluated by bounded guardrail, result, source spec, and environment labels.", Labels: []string{"guardrail_code", "result", "source_spec", "env"}, Owner: "Security"},
	{Name: "source_truth_guardrail_block_total", Type: "counter", Description: "V2-032 source-truth guardrail assertions blocked by bounded guardrail, result, source spec, and environment labels.", Labels: []string{"guardrail_code", "result", "source_spec", "env"}, Owner: "Security"},
	{Name: "source_truth_import_pause_active", Type: "gauge", Description: "V2-032 source-truth import emergency pause state as a bounded environment gauge.", Labels: []string{"env"}, Owner: "Security"},
	{Name: "source_truth_diagnostics_read_total", Type: "counter", Description: "V2-032 case-bound source-truth diagnostics reads by bounded result and environment labels.", Labels: []string{"result", "env"}, Owner: "Support/Security"},
	{Name: "upload_requests_total", Type: "counter", Description: "V2-029 upload request outcomes by bounded kind, result, problem code, and environment.", Labels: []string{"kind", "result", "problem_code", "env"}, Owner: "Backend/SRE"},
	{Name: "upload_finalize_rejections_total", Type: "counter", Description: "V2-029 finalize rejections by bounded kind, problem code, and environment.", Labels: []string{"kind", "problem_code", "env"}, Owner: "Backend/SRE"},
	{Name: "upload_scan_transitions_total", Type: "counter", Description: "V2-029 scanner transitions by bounded kind, state, result, and environment.", Labels: []string{"kind", "state", "result", "env"}, Owner: "Backend/SRE"},
	{Name: "upload_processing_failures_total", Type: "counter", Description: "V2-029 processing failures by bounded kind, state, problem code, and environment.", Labels: []string{"kind", "state", "problem_code", "env"}, Owner: "Backend/SRE"},
	{Name: "upload_ready_checks_total", Type: "counter", Description: "V2-029 readiness checks by bounded kind, result, problem code, and environment.", Labels: []string{"kind", "result", "problem_code", "env"}, Owner: "Backend/SRE"},
	{Name: "upload_emergency_pause_active", Type: "gauge", Description: "V2-029 upload-domain emergency-pause state by environment.", Labels: []string{"env"}, Owner: "SRE"},
	{Name: "upload_storage_operations_total", Type: "counter", Description: "V2-029 object-storage operations by bounded kind, result, problem code, and environment.", Labels: []string{"kind", "result", "problem_code", "env"}, Owner: "Backend/SRE"},
	{Name: "upload_scan_queue_oldest_age_seconds", Type: "gauge", Description: "V2-029 oldest queued scan age by bounded kind and environment.", Labels: []string{"kind", "env"}, Owner: "SRE"},
	{Name: "upload_scanner_up", Type: "gauge", Description: "V2-029 private scanner availability by environment.", Labels: []string{"env"}, Owner: "SRE"},
	{Name: "upload_scanner_signature_age_seconds", Type: "gauge", Description: "V2-029 scanner signature age in seconds by environment without raw version strings.", Labels: []string{"env"}, Owner: "Security/SRE"},
	{Name: "upload_scanner_signatures_fresh", Type: "gauge", Description: "V2-029 scanner signature freshness state by environment.", Labels: []string{"env"}, Owner: "Security/SRE"},
	{Name: "upload_worker_lease_reclaims_total", Type: "counter", Description: "V2-029 expired worker lease reclaim outcomes by bounded kind, result, and environment.", Labels: []string{"kind", "result", "env"}, Owner: "Backend/SRE"},
	{Name: "import_parser_runs_total", Type: "counter", Description: "V2-033 parser run outcomes by bounded import kind, format, state, stable code, and result.", Labels: []string{"import_kind", "format", "state", "code", "result"}, Owner: "Backend/SRE"},
	{Name: "import_parser_duration_seconds_bucket", Type: "histogram", Description: "V2-033 parser run duration by bounded import kind, format, and result.", Labels: []string{"import_kind", "format", "result"}, Owner: "Backend/SRE"},
	{Name: "import_parser_rows_total", Type: "counter", Description: "V2-033 physical, staged, and error row counts by bounded import kind.", Labels: []string{"import_kind", "result"}, Owner: "Backend/SRE"},
	{Name: "import_parser_security_events_total", Type: "counter", Description: "V2-033 parser security events by stable code and bounded result.", Labels: []string{"code", "result"}, Owner: "Security/SRE"},
	{Name: "import_parser_idempotency_total", Type: "counter", Description: "V2-033 parser idempotency outcomes by stable code and bounded result.", Labels: []string{"code", "result"}, Owner: "Backend/SRE"},
	{Name: "import_parser_emergency_cancellations_total", Type: "counter", Description: "V2-033 emergency cancellations by stable code and bounded result.", Labels: []string{"code", "result"}, Owner: "SRE"},
	{Name: "import_parser_sample_scrubs_total", Type: "counter", Description: "V2-033 sample scrub outcomes by stable code and bounded result.", Labels: []string{"code", "result"}, Owner: "Security/SRE"},
	{Name: "import_parser_handoff_denials_total", Type: "counter", Description: "V2-033 handoff denials by stable code and bounded result.", Labels: []string{"code", "result"}, Owner: "Security/SRE"},
	{Name: "mapping_provider_jobs_total", Type: "counter", Description: "V2-035 provider-job outcomes by bounded provider, model, schema, rules, outcome, and retry labels.", Labels: []string{"provider", "model", "schema", "rules", "outcome", "retry"}, Owner: "Backend/SRE"},
	{Name: "mapping_provider_duration_seconds", Type: "histogram", Description: "V2-035 provider-job latency by bounded provider, model, schema, rules, outcome, and retry labels.", Labels: []string{"provider", "model", "schema", "rules", "outcome", "retry"}, Owner: "Backend/SRE"},
	{Name: "api_version_route_requests_total", Type: "counter", Description: "V2-050 route traffic by lifecycle state, client surface, and outcome.", Labels: []string{"route_pattern", "method", "api_major", "route_status", "client_surface", "outcome"}, Owner: "SRE/API Platform"},
	{Name: "api_version_deprecation_headers_total", Type: "counter", Description: "Deprecated route responses where V2-050 deprecation headers were attached.", Labels: []string{"route_pattern", "method", "api_major"}, Owner: "SRE/API Platform"},
	{Name: "api_version_sunset_responses_total", Type: "counter", Description: "V2-050 410 sunset responses by route and client surface.", Labels: []string{"route_pattern", "method", "client_surface"}, Owner: "SRE/API Platform"},
	{Name: "api_version_unsupported_route_requests_total", Type: "counter", Description: "Unsupported mobile route requests used by sunset gates.", Labels: []string{"route_pattern", "method", "app", "platform", "native_version_bucket", "api_client_version_bucket"}, Owner: "SRE/API Platform"},
	{Name: "api_version_sunset_gate_pass", Type: "gauge", Description: "Latest complete UTC-day sunset gate pass state.", Labels: []string{"route_pattern", "method", "app", "platform", "gate_type"}, Owner: "SRE/API Platform"},
	{Name: "api_version_sunset_gate_query_window_start_timestamp_seconds", Type: "gauge", Description: "Restricted sunset gate evidence query window start timestamp.", Labels: []string{"route_pattern", "method", "app", "platform", "gate_type"}, Owner: "SRE/API Platform"},
	{Name: "api_version_sunset_gate_query_window_end_timestamp_seconds", Type: "gauge", Description: "Restricted sunset gate evidence query window end timestamp.", Labels: []string{"route_pattern", "method", "app", "platform", "gate_type"}, Owner: "SRE/API Platform"},
	{Name: "api_version_sunset_gate_rounded_active_installs", Type: "gauge", Description: "Privacy-rounded active install count used by the restricted sunset gate.", Labels: []string{"route_pattern", "method", "app", "platform", "gate_type"}, Owner: "SRE/API Platform"},
	{Name: "api_version_registry_mismatch_total", Type: "counter", Description: "V2-050 startup route registry reconciliation mismatches by environment and mismatch type.", Labels: []string{"environment", "mismatch_type"}, Owner: "SRE/API Platform"},
	{Name: "api_contract_breaking_change_detected_total", Type: "counter", Description: "V2-050 CI contract breaking change detections.", Labels: []string{"change_type"}, Owner: "API Platform"},
	{Name: "api_client_compatibility_decisions_total", Type: "counter", Description: "Mobile compatibility decisions by bounded client and native buckets.", Labels: []string{"app", "platform", "decision", "api_client_major", "native_version_bucket"}, Owner: "Mobile Platform"},
	{Name: "mobile_active_installs", Type: "gauge", Description: "Aggregated active mobile installs by bounded version buckets.", Labels: []string{"app", "platform", "native_version_bucket", "runtime_version_bucket", "api_client_version_bucket", "channel"}, Owner: "Mobile Platform"},
	{Name: "api_version_active_mobile_telemetry_present", Type: "gauge", Description: "Whether active mobile telemetry arrived within the last 30 minutes by bounded app/platform/environment.", Labels: []string{"app", "platform", "environment"}, Owner: "Mobile Platform/SRE"},
	{Name: "mobile_force_upgrade_responses_total", Type: "counter", Description: "Force-upgrade responses by app, platform, and reason code.", Labels: []string{"app", "platform", "reason_code"}, Owner: "Mobile Platform"},
	{Name: "api_version_blocked_client_support_requests_total", Type: "counter", Description: "Blocked-client support-route usage by coarse support code.", Labels: []string{"app", "platform", "decision", "support_code"}, Owner: "Support/SRE"},
	{Name: "api_version_eas_rollout_decisions_total", Type: "counter", Description: "Persisted EAS rollout decisions by bounded rollout labels.", Labels: []string{"app", "platform", "channel", "runtime_version", "decision", "to_state"}, Owner: "Release Platform"},
	{Name: "eas_update_rollout_error_rate", Type: "gauge", Description: "EAS update rollout error rate by rollout identity.", Labels: []string{"app", "platform", "channel", "runtime_version", "rollout_id"}, Owner: "Release Platform"},
	{Name: "version_policy_latency_ms", Type: "histogram", Description: "Version-policy decision latency in milliseconds.", Labels: []string{"decision", "app", "platform"}, Owner: "SRE/API Platform"},
	{Name: "api_version_route_inventory_latency_ms", Type: "histogram", Description: "Public API route and namespace inventory latency in milliseconds.", Labels: []string{"endpoint"}, Owner: "SRE/API Platform"},
	{Name: "auth_step_up_challenge_create_latency_ms", Type: "histogram", Description: "Step-up challenge creation latency in milliseconds, excluding proof delivery provider latency.", Labels: []string{}, Owner: "Security/SRE"},
	{Name: "auth_proof_send_total", Type: "counter", Description: "V2-026 proof send attempts by purpose, channel, outcome, and bounded risk decision.", Labels: []string{"purpose", "channel", "outcome", "risk_decision"}, Owner: "Security/SRE"},
	{Name: "auth_proof_handoff_total", Type: "counter", Description: "V2-026 proof handoff outcomes by purpose and assurance level.", Labels: []string{"purpose", "outcome", "assurance_level"}, Owner: "Security/SRE"},
	{Name: "auth_proof_provider_latency_seconds", Type: "histogram", Description: "V2-026 proof provider latency by provider, operation, and outcome.", Labels: []string{"provider", "operation", "outcome"}, Owner: "Security/SRE"},
	{Name: "auth_number_intelligence_check_total", Type: "counter", Description: "V2-026 number-intelligence outcomes by provider and bounded risk state.", Labels: []string{"provider", "outcome", "risk_state"}, Owner: "Security/SRE"},
	{Name: "auth_rate_limit_denied_total", Type: "counter", Description: "V2-026 auth rate-limit denials by bucket and purpose.", Labels: []string{"bucket", "purpose"}, Owner: "Security/SRE"},
	{Name: "auth_rate_limit_postgres_fallback_active", Type: "gauge", Description: "V2-026 Postgres fallback-active state for Redis-backed auth rate-limit buckets.", Labels: []string{"bucket", "purpose"}, Owner: "Security/SRE"},
	{Name: "auth_identity_adapter_context_total", Type: "counter", Description: "V2-026 identity-adapter context outcomes by actor type and stable reason.", Labels: []string{"actor_type", "outcome", "reason_code"}, Owner: "Security/SRE"},
	{Name: "auth_identity_adapter_latency_seconds", Type: "histogram", Description: "V2-026 identity-adapter latency by outcome.", Labels: []string{"outcome"}, Owner: "Security/SRE"},
	{Name: "auth_kratos_session_evidence_total", Type: "counter", Description: "V2-026 Kratos session-evidence outcomes by assurance level.", Labels: []string{"outcome", "assurance_level"}, Owner: "Security/SRE"},
	{Name: "auth_step_up_challenge_total", Type: "counter", Description: "V2-026 step-up challenge outcomes by action and proof policy.", Labels: []string{"action_key", "outcome", "proof_policy"}, Owner: "Security/SRE"},
	{Name: "auth_step_up_token_consume_total", Type: "counter", Description: "V2-026 step-up token consume outcomes by action.", Labels: []string{"action_key", "outcome"}, Owner: "Security/SRE"},
	{Name: "auth_step_up_denied_total", Type: "counter", Description: "V2-026 step-up denials by action and stable reason.", Labels: []string{"action_key", "reason_code"}, Owner: "Security/SRE"},
	{Name: "auth_step_up_unregistered_route_consume_success_total", Type: "counter", Description: "V2-026 invariant violations where a step-up token consume succeeds for a route not present in the protected-action registry.", Labels: []string{"action_key"}, Owner: "Security/SRE"},
	{Name: "auth_device_risk_decision_total", Type: "counter", Description: "V2-026 device-risk decisions by client surface and bounded risk level.", Labels: []string{"client_surface", "risk_level", "decision"}, Owner: "Security/SRE"},
	{Name: "auth_audit_write_failure_total", Type: "counter", Description: "V2-026 audit write failures by operation.", Labels: []string{"operation"}, Owner: "Security/SRE"},
	{Name: "auth_two_person_approval_total", Type: "counter", Description: "V2-026 two-person approval outcomes by action and stable reason.", Labels: []string{"action_key", "outcome", "reason_code"}, Owner: "Security/SRE"},
	{Name: "auth_support_recovery_total", Type: "counter", Description: "V2-026 support recovery outcomes by stable reason.", Labels: []string{"outcome", "reason_code"}, Owner: "Security/SRE"},
	{Name: "auth_support_recovery_two_person_violation_total", Type: "counter", Description: "V2-026 support recovery executions or attempts that violate distinct approved two-person proof invariants.", Labels: []string{"reason_code"}, Owner: "Security/SRE"},
	{Name: "auth_raw_phone_access_total", Type: "counter", Description: "V2-026 controlled raw-phone access counts by purpose and producer.", Labels: []string{"purpose", "producer"}, Owner: "Security/SRE"},
}

var forbiddenMetricLabels = map[string]struct{}{
	"tenant_id":       {},
	"tenant_name":     {},
	"phone":           {},
	"phone_number":    {},
	"order_id":        {},
	"object_id":       {},
	"actor_id":        {},
	"idempotency_key": {},
	"raw_body":        {},
	"address":         {},
	"bearer_token":    {},
	"token":           {},
	"payment_id":      {},
	"upload_id":       {},
	"store_id":        {},
	"outlet_id":       {},
	"filename":        {},
	"checksum":        {},
	"variant_ref":     {},
	"storage_ref":     {},
	"object_key":      {},
	"url":             {},
	"request_id":      {},
	"parse_run_id":    {},
	"row_id":          {},
	"header":          {},
	"raw_header":      {},
	"raw_headers":     {},
	"value":           {},
	"raw_value":       {},
	"raw_values":      {},
	"item_name":       {},
	"product_text":    {},
	"sheet_name":      {},
	"cursor":          {},
	"path":            {},
	"file_path":       {},
	"formula":         {},
	"signed_url":      {},
}

var authMetricNames = map[string]struct{}{
	"auth_proof_send_total":                                 {},
	"auth_proof_handoff_total":                              {},
	"auth_proof_provider_latency_seconds":                   {},
	"auth_number_intelligence_check_total":                  {},
	"auth_rate_limit_denied_total":                          {},
	"auth_rate_limit_postgres_fallback_active":              {},
	"auth_identity_adapter_context_total":                   {},
	"auth_identity_adapter_latency_seconds":                 {},
	"auth_kratos_session_evidence_total":                    {},
	"auth_step_up_challenge_total":                          {},
	"auth_step_up_token_consume_total":                      {},
	"auth_step_up_denied_total":                             {},
	"auth_step_up_unregistered_route_consume_success_total": {},
	"auth_device_risk_decision_total":                       {},
	"auth_audit_write_failure_total":                        {},
	"auth_two_person_approval_total":                        {},
	"auth_support_recovery_total":                           {},
	"auth_support_recovery_two_person_violation_total":      {},
	"auth_raw_phone_access_total":                           {},
}

var authOutcomeValues = setOf(
	"accepted",
	"suppressed",
	"queued",
	"sent",
	"verified",
	"failed",
	"denied",
	"expired",
	"rate_limited",
	"provider_unavailable",
	"reauth_required",
	"ambiguous",
	"downgraded",
	"issued",
	"consumed",
	"revoked",
	"approved",
	"executed",
	"rolled_back",
)

var authRiskStateValues = setOf(
	"clear",
	"manual_monitoring",
	"recent_port",
	"recycled_suspected",
	"blocklisted",
	"dpdp_phone_lock",
	"provider_unknown",
	"support_review",
	"denied",
)

var authActionKeyValues = setOf(
	"unknown",
	"account_delete",
	"address_delete",
	"compliance_query_run",
	"csam_evidence_view",
	"customer_data_export_download",
	"customer_data_export_on_behalf",
	"gstn_credential_update",
	"legal_hold_write",
	"network_policy_change",
	"payment_method_remove",
	"payout_config_change",
	"phone_number_change_commit",
	"platform_config_pricing_write",
	"risk_list_write",
	"session_logout_all",
	"session_read_any",
	"session_revoke_any",
	"support_recovery_risk_unlock",
	"team_member_suspend",
	"tenant_data_export_download",
	"two_person_approve",
)

var authReasonCodeValues = setOf(
	"none",
	"rate_limit_phone",
	"rate_limit_ip",
	"rate_limit_device",
	"rate_limit_actor_action",
	"invalid_phone",
	"unsupported_client",
	"provider_timeout",
	"provider_5xx",
	"audit_write_failed",
	"otp_wrong",
	"otp_expired",
	"otp_max_attempts",
	"phone_blocklisted",
	"dpdp_phone_lock",
	"sim_swap_risk",
	"recycled_number_risk",
	"provider_unknown",
	"manual_monitoring",
	"device_binding_failed",
	"session_expired",
	"session_revoked",
	"kratos_unavailable",
	"identity_ambiguous",
	"assurance_downgraded",
	"reauth_required",
	"registry_missing",
	"registry_disabled",
	"capability_denied",
	"case_required",
	"target_not_owned",
	"target_mismatch",
	"nonce_mismatch",
	"token_consumed",
	"token_expired",
	"same_actor_denied",
	"two_person_required",
	"support_recovery_not_approved",
	"redis_unavailable",
	"kms_unavailable",
)

var authPurposeValues = setOf(
	"unknown",
	"login",
	"step_up",
	"phone_change",
	"account_recovery",
	"support_recovery",
)

func RequiredMetricDescriptors() []MetricDescriptor {
	descriptors := make([]MetricDescriptor, len(requiredMetrics))
	for i, descriptor := range requiredMetrics {
		descriptor.Labels = append([]string(nil), descriptor.Labels...)
		descriptors[i] = descriptor
	}
	return descriptors
}

func RequiredStorefrontMetricDescriptors() []MetricDescriptor {
	descriptors := []MetricDescriptor{}
	for _, descriptor := range requiredMetrics {
		if !strings.HasPrefix(descriptor.Name, "storefront_api_") && !strings.HasPrefix(descriptor.Name, "catalog_") {
			continue
		}
		descriptor.Labels = append([]string(nil), descriptor.Labels...)
		descriptors = append(descriptors, descriptor)
	}
	return descriptors
}

func ValidateMetricDescriptors(descriptors []MetricDescriptor) error {
	byName := map[string]MetricDescriptor{}
	for _, descriptor := range descriptors {
		if strings.TrimSpace(descriptor.Name) == "" {
			return fmt.Errorf("metric descriptor name is required")
		}
		byName[descriptor.Name] = descriptor
		for _, label := range descriptor.Labels {
			if _, forbidden := forbiddenMetricLabels[label]; forbidden {
				return fmt.Errorf("metric %s uses high-cardinality or unsafe label %s", descriptor.Name, label)
			}
			if strings.Contains(label, "tenant") && !strings.Contains(label, "bucket") {
				return fmt.Errorf("metric %s uses uncapped tenant label %s", descriptor.Name, label)
			}
		}
	}
	for _, required := range requiredMetrics {
		descriptor, ok := byName[required.Name]
		if !ok {
			return fmt.Errorf("missing required metric %s", required.Name)
		}
		if !sameStringSet(descriptor.Labels, required.Labels) {
			return fmt.Errorf("metric %s labels = %v, want %v", required.Name, descriptor.Labels, required.Labels)
		}
	}
	return nil
}

func ValidateAuthMetricLabelValues(metricName string, labels map[string]string) error {
	descriptor, ok := requiredMetricDescriptor(metricName)
	if !ok {
		return fmt.Errorf("unknown metric %s", metricName)
	}
	if _, ok := authMetricNames[metricName]; !ok {
		return fmt.Errorf("metric %s is not a V2-026 auth metric", metricName)
	}
	for key, value := range labels {
		if _, forbidden := forbiddenMetricLabels[key]; forbidden {
			return fmt.Errorf("metric %s uses high-cardinality or unsafe label %s", metricName, key)
		}
		if !slices.Contains(descriptor.Labels, key) {
			return fmt.Errorf("metric %s does not declare label %s", metricName, key)
		}
		if strings.TrimSpace(value) == "" || ContainsUnsafeTelemetryValue(value) {
			return fmt.Errorf("metric %s label %s contains unsafe telemetry", metricName, key)
		}
		switch key {
		case "outcome":
			if !IsAllowedAuthOutcome(value) {
				return fmt.Errorf("metric %s has unknown outcome %s", metricName, value)
			}
		case "risk_state":
			if !IsAllowedAuthRiskState(value) {
				return fmt.Errorf("metric %s has unknown risk_state %s", metricName, value)
			}
		case "reason_code":
			if !IsAllowedAuthReasonCode(value) {
				return fmt.Errorf("metric %s has unknown reason_code %s", metricName, value)
			}
		case "action_key":
			if !IsAllowedAuthActionKey(value) {
				return fmt.Errorf("metric %s has unknown action_key %s", metricName, value)
			}
		case "purpose":
			if !IsAllowedAuthPurpose(value) {
				return fmt.Errorf("metric %s has unknown purpose %s", metricName, value)
			}
		}
	}
	for _, label := range descriptor.Labels {
		if strings.TrimSpace(labels[label]) == "" {
			return fmt.Errorf("metric %s missing required label %s", metricName, label)
		}
	}
	return nil
}

func IsAllowedAuthOutcome(value string) bool {
	_, ok := authOutcomeValues[value]
	return ok
}

func IsAllowedAuthRiskState(value string) bool {
	_, ok := authRiskStateValues[value]
	return ok
}

func IsAllowedAuthActionKey(value string) bool {
	_, ok := authActionKeyValues[value]
	return ok
}

func IsAllowedAuthReasonCode(value string) bool {
	_, ok := authReasonCodeValues[value]
	return ok
}

func IsAllowedAuthPurpose(value string) bool {
	_, ok := authPurposeValues[value]
	return ok
}

func requiredMetricDescriptor(name string) (MetricDescriptor, bool) {
	for _, descriptor := range requiredMetrics {
		if descriptor.Name == name {
			return descriptor, true
		}
	}
	return MetricDescriptor{}, false
}

func sameStringSet(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for _, value := range left {
		if !slices.Contains(right, value) {
			return false
		}
	}
	return true
}

func setOf(values ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}
