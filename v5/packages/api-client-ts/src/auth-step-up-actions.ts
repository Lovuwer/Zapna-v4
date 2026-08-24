export type ZapnaStepUpActorType = "customer" | "tenant_member" | "platform_member";
export type ZapnaStepUpProofPolicy =
  | "customer_otp_device"
  | "customer_old_and_new_phone_device"
  | "staff_totp_or_webauthn"
  | "staff_strong_plus_two_person"
  | "customer_or_staff_strong";
export type ZapnaStepUpTargetBinding = "none" | "actor" | "tenant" | "resource" | "case";
export type ZapnaStepUpTwoPersonPolicy = "not_required" | "required" | "conditional_by_payload";
export type ZapnaStepUpRegistryAuditEvent =
  | "auth.step_up.challenge_created"
  | "auth.step_up.proof_verified"
  | "auth.step_up.denied"
  | "auth.step_up.consumed";

type ZapnaStepUpActionMetadataShape = {
  action_key: string;
  owner_spec_id: string;
  capability: string;
  allowed_actor_types: readonly ZapnaStepUpActorType[];
  proof_policy: ZapnaStepUpProofPolicy;
  ttl_seconds: number;
  target_binding: ZapnaStepUpTargetBinding;
  two_person_policy: ZapnaStepUpTwoPersonPolicy;
  route_patterns: readonly string[];
  audit_event: ZapnaStepUpRegistryAuditEvent;
  registry_version: 1;
};

const apiV1PathPrefix = ["", "v1"].join("/");

function zapnaRoutePattern(method: string, path: string): string {
  return `${method} ${apiV1PathPrefix}${path}`;
}

export const ZAPNA_STEP_UP_ACTIONS = [
  {
    action_key: "account_delete",
    owner_spec_id: "V2-027",
    capability: "customer.account.delete",
    allowed_actor_types: ["customer"],
    proof_policy: "customer_otp_device",
    ttl_seconds: 180,
    target_binding: "actor",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("DELETE", "/users/me")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "payment_method_remove",
    owner_spec_id: "V2-012",
    capability: "customer.payment_method.delete",
    allowed_actor_types: ["customer"],
    proof_policy: "customer_otp_device",
    ttl_seconds: 180,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("DELETE", "/users/me/payment-methods/{token_id}")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "address_delete",
    owner_spec_id: "V2-010",
    capability: "customer.address.delete",
    allowed_actor_types: ["customer"],
    proof_policy: "customer_otp_device",
    ttl_seconds: 180,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("DELETE", "/users/me/addresses/{address_id}")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "phone_number_change_commit",
    owner_spec_id: "V2-055",
    capability: "customer.phone.change",
    allowed_actor_types: ["customer"],
    proof_policy: "customer_old_and_new_phone_device",
    ttl_seconds: 120,
    target_binding: "actor",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/users/me/phone-change/{request_id}/commit")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "support_recovery_risk_unlock",
    owner_spec_id: "V2-026/V2-055",
    capability: "support.auth_recovery.risk_unlock",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "case",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("POST", "/admin/auth-support-recovery/{case_id}/risk-unlock")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "payout_config_change",
    owner_spec_id: "V2-030",
    capability: "tenant.payout_config.write",
    allowed_actor_types: ["tenant_member", "platform_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "tenant",
    two_person_policy: "conditional_by_payload",
    route_patterns: [zapnaRoutePattern("PUT", "/tenants/{tenant_id}/payout-config")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "platform_config_pricing_write",
    owner_spec_id: "V2-030/V2-039",
    capability: "platform.config.pricing.write",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("PUT", "/platform/config/pricing/{key}")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "team_member_suspend",
    owner_spec_id: "V2-030",
    capability: "platform.team.suspend",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 180,
    target_binding: "resource",
    two_person_policy: "conditional_by_payload",
    route_patterns: [zapnaRoutePattern("POST", "/platform/team/{member_id}/suspend")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "two_person_approve",
    owner_spec_id: "V2-030",
    capability: "governance.approval.approve",
    allowed_actor_types: ["tenant_member", "platform_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/platform/admin-requests/{request_id}/approve")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "risk_list_write",
    owner_spec_id: "V2-043",
    capability: "risk.list.write",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "conditional_by_payload",
    route_patterns: [zapnaRoutePattern("POST", "/admin/risk/lists/{list_id}/entries")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "legal_hold_write",
    owner_spec_id: "V2-052",
    capability: "legal_hold.write",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "case",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("POST", "/admin/legal-holds")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "compliance_query_run",
    owner_spec_id: "V2-052",
    capability: "compliance.query.run",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "case",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("POST", "/admin/compliance/queries")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "customer_data_export_download",
    owner_spec_id: "V2-053",
    capability: "customer.data_export.download",
    allowed_actor_types: ["customer"],
    proof_policy: "customer_otp_device",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/users/me/data-exports/{export_id}/download-session")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "session_logout_all",
    owner_spec_id: "V2-026",
    capability: "auth.session.logout_all_own",
    allowed_actor_types: ["customer", "tenant_member", "platform_member"],
    proof_policy: "customer_or_staff_strong",
    ttl_seconds: 120,
    target_binding: "actor",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/auth/logout-all"), zapnaRoutePattern("DELETE", "/auth/sessions/{session_id}")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "session_read_any",
    owner_spec_id: "V2-026",
    capability: "auth.session.read_any",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "case",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("GET", "/auth/sessions")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "session_revoke_any",
    owner_spec_id: "V2-026",
    capability: "auth.session.revoke_any",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "case",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("DELETE", "/auth/sessions/{session_id}"), zapnaRoutePattern("POST", "/auth/logout-all")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "customer_data_export_on_behalf",
    owner_spec_id: "V2-053",
    capability: "dpo.customer_export.on_behalf",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "case",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("POST", "/admin/customer-data-exports/{request_id}/approve")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "tenant_data_export_download",
    owner_spec_id: "V2-061",
    capability: "tenant.data_export.download",
    allowed_actor_types: ["tenant_member", "platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("POST", "/operator/tenant-exports/{export_id}/download-session")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "csam_evidence_view",
    owner_spec_id: "V2-022",
    capability: "trust_safety.evidence.view",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 60,
    target_binding: "case",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("POST", "/admin/trust-safety/evidence/{case_id}/view-session")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "gstn_credential_update",
    owner_spec_id: "V2-040",
    capability: "tenant.gstn_credentials.write",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "tenant",
    two_person_policy: "conditional_by_payload",
    route_patterns: [zapnaRoutePattern("PUT", "/operator/gstn-credentials")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "network_policy_change",
    owner_spec_id: "V2-030",
    capability: "platform.network_policy.write",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: [zapnaRoutePattern("PUT", "/admin/network-policy/{policy_id}")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "v2_029_upload_disaster_restore",
    owner_spec_id: "V2-029",
    capability: "upload.backup",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: ["CLI upload-recovery restore apply"],
    audit_event: "auth.step_up.consumed",
    registry_version: 1
  },
  {
    action_key: "v2_029_upload_support_case_bind",
    owner_spec_id: "V2-029",
    capability: "upload.metadata_read",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: ["CLI upload-access-provision bind"],
    audit_event: "auth.step_up.consumed",
    registry_version: 1
  },
  {
    action_key: "catalog_import_apply",
    owner_spec_id: "V2-025",
    capability: "catalog.import.apply",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/catalog-import/runs/{import_run_id}/apply")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "catalog_import_approve",
    owner_spec_id: "V2-025",
    capability: "catalog.import.approve",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/catalog-import/runs/{import_run_id}/approve")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "catalog_import_repair",
    owner_spec_id: "V2-025",
    capability: "catalog.import.repair",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/catalog-import/runs/{import_run_id}/repair")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "commercial_configuration_activate",
    owner_spec_id: "V2-039",
    capability: "commercial.configuration.activate",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/operator/commercial-configuration/activations")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "mapping_profile_activate",
    owner_spec_id: "V2-035",
    capability: "mapping.profile.activate",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/mapping/profiles/{mapping_profile_id}/activate")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  },
  {
    action_key: "mapping_profile_revoke",
    owner_spec_id: "V2-035",
    capability: "mapping.profile.revoke",
    allowed_actor_types: ["tenant_member"],
    proof_policy: "staff_totp_or_webauthn",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "not_required",
    route_patterns: [zapnaRoutePattern("POST", "/mapping/profiles/{mapping_profile_id}/revoke")],
    audit_event: "auth.step_up.denied",
    registry_version: 1
  }
] as const satisfies readonly ZapnaStepUpActionMetadataShape[];

export type ZapnaStepUpActionMetadata = typeof ZAPNA_STEP_UP_ACTIONS[number];
export type ZapnaStepUpActionKey = typeof ZAPNA_STEP_UP_ACTIONS[number]["action_key"];
export type ZapnaStepUpActionByKey = {
  [Action in ZapnaStepUpActionMetadata as Action["action_key"]]: Action;
};

export const ZAPNA_STEP_UP_ACTION_KEYS = ZAPNA_STEP_UP_ACTIONS.map((action) => action.action_key) as ZapnaStepUpActionKey[];

export const ZAPNA_STEP_UP_ACTIONS_BY_KEY = Object.fromEntries(
  ZAPNA_STEP_UP_ACTIONS.map((action) => [action.action_key, action])
) as ZapnaStepUpActionByKey;

export const ZAPNA_AUTH_PROBLEM_CODES = [
  { code: "auth.rate_limited", http_status: 429, producer: "Rate limiter" },
  { code: "auth.provider_unavailable_fail_closed", http_status: 503, producer: "OTP/number-intelligence/provider gate" },
  { code: "auth.device_risk_locked", http_status: 403, producer: "Device/session risk gate" },
  { code: "auth.invalid_phone_format", http_status: 400, producer: "OTP send" },
  { code: "auth.unsupported_client_version", http_status: 426, producer: "Version gate" },
  { code: "auth.otp_invalid", http_status: 400, producer: "Kratos proof handoff" },
  { code: "auth.otp_expired", http_status: 400, producer: "Kratos proof handoff" },
  { code: "auth.otp_max_attempts", http_status: 429, producer: "Kratos proof handoff" },
  { code: "auth.otp_risk_denied", http_status: 403, producer: "Proof send-policy gate" },
  { code: "auth.device_binding_failed", http_status: 403, producer: "Adapter/device proof" },
  { code: "auth.audit_unavailable", http_status: 503, producer: "Audit writer" },
  { code: "idempotency.key_reuse", http_status: 409, producer: "V2-004 idempotency layer" },
  { code: "auth.identity_session_invalid", http_status: 401, producer: "ZapnaAuthAdapter" },
  { code: "auth.identity_adapter_unavailable", http_status: 503, producer: "ZapnaAuthAdapter" },
  { code: "auth.identity_reauthentication_required", http_status: 403, producer: "ZapnaAuthAdapter" },
  { code: "auth.step_up_required", http_status: 403, producer: "Protected route guard" },
  { code: "auth.step_up_action_not_registered", http_status: 403, producer: "Registry guard" },
  { code: "auth.step_up_action_disabled", http_status: 403, producer: "Registry guard" },
  { code: "auth.capability_denied", http_status: 403, producer: "Capability guard" },
  { code: "auth.step_up_target_not_owned", http_status: 403, producer: "Target guard" },
  { code: "auth.step_up_target_mismatch", http_status: 403, producer: "Target guard" },
  { code: "auth.step_up_fresh_proof_required", http_status: 403, producer: "Step-up verify" },
  { code: "auth.step_up_fresh_proof_unavailable", http_status: 503, producer: "Proof provider/risk gate" },
  { code: "auth.step_up_nonce_mismatch", http_status: 403, producer: "Step-up verify/consume" },
  { code: "auth.step_up_proof_invalid", http_status: 400, producer: "Step-up verify" },
  { code: "auth.step_up_token_consumed", http_status: 403, producer: "Protected route guard" },
  { code: "auth.step_up_token_expired", http_status: 403, producer: "Protected route guard" },
  { code: "auth.step_up_unavailable", http_status: 503, producer: "Registry/KMS/DB/audit guard" },
  { code: "auth.sim_swap_risk", http_status: 403, producer: "Phone risk gate" },
  { code: "auth.recycled_number_risk", http_status: 403, producer: "Phone risk gate" },
  { code: "auth.case_required", http_status: 403, producer: "Support/admin guard" },
  { code: "auth.two_person_required", http_status: 403, producer: "Approval guard" },
  { code: "auth.two_person_same_actor_denied", http_status: 403, producer: "Approval guard" },
  { code: "auth.support_recovery_not_approved", http_status: 403, producer: "Support recovery guard" }
] as const;

export type ZapnaAuthProblemCode = typeof ZAPNA_AUTH_PROBLEM_CODES[number]["code"];

export const ZAPNA_AUTH_PROBLEM_CODE_VALUES = ZAPNA_AUTH_PROBLEM_CODES.map((problem) => problem.code) as ZapnaAuthProblemCode[];

const zapnaAuthProblemCodeSet: ReadonlySet<string> = new Set(ZAPNA_AUTH_PROBLEM_CODE_VALUES);

export function isZapnaAuthProblemCode(value: unknown): value is ZapnaAuthProblemCode {
  return typeof value === "string" && zapnaAuthProblemCodeSet.has(value);
}

export type ZapnaAuthProblemEnvelope = {
  code: ZapnaAuthProblemCode;
  status: number;
  title: string;
  detail: string;
  request_id: string;
  retryable: boolean;
  fields: readonly unknown[];
  meta: Record<string, unknown>;
};
