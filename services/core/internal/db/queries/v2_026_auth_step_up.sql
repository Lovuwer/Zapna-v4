-- name: GetAuthActorIdentityByKratosHash :one
SELECT actor_id, actor_type, status, created_at, updated_at
FROM auth_actor_identity
WHERE kratos_identity_id_hash = @kratos_identity_id_hash;

-- name: ListActiveActorCapabilities :many
SELECT actor_id, tenant_id, capability, source, status, case_id, granted_at, expires_at, revoked_at
FROM auth_actor_capability
WHERE actor_id = @actor_id
  AND status = 'active'
  AND (expires_at IS NULL OR expires_at > @now_at)
  AND (
    (@tenant_id::uuid IS NOT NULL AND tenant_id = @tenant_id::uuid AND case_id IS NULL)
    OR (@tenant_id::uuid IS NULL AND tenant_id IS NULL AND case_id IS NULL)
  )
ORDER BY capability, granted_at DESC;

-- name: HasExactActiveCapability :one
SELECT EXISTS (
  SELECT 1
  FROM auth_actor_capability
  WHERE actor_id = @actor_id
    AND tenant_id = @tenant_id::uuid
    AND case_id IS NULL
    AND capability = @capability
    AND status = 'active'
    AND (expires_at IS NULL OR expires_at > @now_at)
)::bool;

-- name: HasCaseActiveCapability :one
SELECT EXISTS (
  SELECT 1
  FROM auth_actor_capability
  WHERE actor_id = @actor_id
    AND tenant_id IS NULL
    AND case_id = @case_id::uuid
    AND source = 'support_case'
    AND capability = @capability
    AND status = 'active'
    AND (expires_at IS NULL OR expires_at > @now_at)
)::bool;

-- name: GetActiveDeviceBinding :one
SELECT id, actor_id, client_surface, binding_secret_hash, public_key_thumbprint,
       attestation_status, app_version, runtime_version, status, last_seen_ip_hash, last_seen_at
FROM auth_device_binding
WHERE id = @id
  AND auth_device_binding.actor_id = @actor_id
  AND status = 'active'
  AND attestation_status IN ('verified', 'unsupported')
  AND (
    @tenant_id::uuid IS NULL
    OR EXISTS (
      SELECT 1
      FROM auth_actor_capability
      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
        AND auth_actor_capability.tenant_id = @tenant_id::uuid
        AND auth_actor_capability.case_id IS NULL
        AND auth_actor_capability.status = 'active'
        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
    )
  );

-- name: UpdateDeviceBindingStatus :execrows
UPDATE auth_device_binding
SET status = @status,
    last_seen_at = COALESCE(@last_seen_at, last_seen_at)
WHERE id = @id
  AND auth_device_binding.actor_id = @actor_id
  AND status = 'active'
  AND @status IN ('rotated', 'lost', 'revoked', 'risk_locked')
  AND (
    @tenant_id::uuid IS NULL
    OR EXISTS (
      SELECT 1
      FROM auth_actor_capability
      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
        AND auth_actor_capability.tenant_id = @tenant_id::uuid
        AND auth_actor_capability.case_id IS NULL
        AND auth_actor_capability.status = 'active'
        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
    )
  );

-- name: CreateProofSendDecision :exec
INSERT INTO auth_proof_send_decision (
  id,
  kratos_flow_ref_hash,
  tenant_id,
  actor_id,
  phone_hmac,
  purpose,
  channel,
  status,
  provider_message_ref_hash,
  risk_decision_id,
  created_at,
  expires_at
)
VALUES (
  @id,
  @kratos_flow_ref_hash,
  @tenant_id::uuid,
  @actor_id::uuid,
  @phone_hmac,
  @purpose,
  @channel,
  @status,
  @provider_message_ref_hash,
  @risk_decision_id,
  @created_at,
  @expires_at
);

-- name: CreateAuthSecurityEvent :exec
INSERT INTO auth_security_event (
  event_id,
  schema_version,
  event_name,
  tenant_id,
  actor_id,
  session_id,
  device_binding_id,
  phone_hmac,
  ip_hash,
  action_key,
  target_hash,
  case_id,
  request_id,
  idempotency_record_ref_hash,
  result,
  reason_code,
  risk_level,
  safe_payload,
  created_at
)
VALUES (
  @event_id,
  @schema_version,
  @event_name,
  @tenant_id::uuid,
  @actor_id::uuid,
  @session_id,
  @device_binding_id::uuid,
  @phone_hmac,
  @ip_hash,
  @action_key,
  @target_hash,
  @case_id::uuid,
  @request_id,
  @idempotency_record_ref_hash,
  @result,
  @reason_code,
  @risk_level,
  @safe_payload::jsonb,
  @created_at
);

-- name: GetPhoneRiskByHMAC :one
SELECT phone_hmac, risk_state, risk_reasons, source, effective_until, last_checked_at
FROM auth_phone_risk
WHERE phone_hmac = @phone_hmac;

-- name: GetLatestActorProofPhoneHMAC :one
SELECT phone_hmac
FROM auth_proof_send_decision
WHERE actor_id = @actor_id::uuid
  AND status IN ('created', 'queued', 'sent', 'flow_completed')
  AND expires_at > @now_at
ORDER BY created_at DESC
LIMIT 1;

-- name: GetAuthStepUpResourceAuthority :one
SELECT target_type, target_id, tenant_id, owner_actor_id, status, soft_deleted_at
FROM auth_step_up_resource_authority
WHERE target_type = @target_type
  AND target_id = @target_id;

-- name: ListAuthStepUpActions :many
SELECT action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
       ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
       enabled, enforcement_mode, registry_version, disabled_at, disabled_reason,
       disabled_by_actor_id
FROM auth_step_up_action
ORDER BY action_key;

-- name: GetAuthStepUpAction :one
SELECT action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
       ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
       enabled, enforcement_mode, registry_version, disabled_at, disabled_reason,
       disabled_by_actor_id
FROM auth_step_up_action
WHERE action_key = @action_key;

-- name: ListAuthStepUpActionsByRoutePattern :many
SELECT action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
       ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
       enabled, enforcement_mode, registry_version, disabled_at, disabled_reason,
       disabled_by_actor_id
FROM auth_step_up_action
WHERE @route_pattern = ANY(route_patterns)
ORDER BY action_key;

-- name: GetAuthStepUpRegistryVersion :one
SELECT COALESCE(MAX(registry_version), 0)::int
FROM auth_step_up_action;

-- name: CreateAuthStepUpChallenge :exec
INSERT INTO auth_step_up_challenge (
  id,
  action_key,
  capability,
  registry_version,
  tenant_id,
  actor_id,
  session_id,
  device_binding_id,
  target_type,
  target_id,
  target_hash,
  case_id,
  risk_decision_id,
  challenge_nonce_hash,
  nonce_version,
  proof_method,
  status,
  created_at,
  expires_at,
  proof_verified_at,
  proof_attempt_count
)
VALUES (
  @id,
  @action_key,
  @capability,
  @registry_version,
  @tenant_id::uuid,
  @actor_id,
  @session_id,
  @device_binding_id::uuid,
  @target_type,
  @target_id,
  @target_hash,
  @case_id::uuid,
  @risk_decision_id,
  @challenge_nonce_hash,
  @nonce_version,
  @proof_method,
  @status,
  @created_at,
  @expires_at,
  @proof_verified_at,
  @proof_attempt_count
);

-- name: GetAuthStepUpChallengeForVerify :one
SELECT id, action_key, capability, registry_version, tenant_id, actor_id,
       session_id, device_binding_id, target_type, target_id, target_hash,
       case_id, risk_decision_id, challenge_nonce_hash, nonce_version,
       proof_method, status, created_at, expires_at, proof_verified_at,
       proof_attempt_count
FROM auth_step_up_challenge
WHERE id = @id::uuid;

-- name: CreateAuthStepUpToken :exec
INSERT INTO auth_step_up_token (
  jti_hash,
  challenge_id,
  action_key,
  capability,
  registry_version,
  session_id,
  device_binding_id,
  tenant_id,
  target_hash,
  challenge_nonce_hash,
  status,
  issued_at,
  expires_at,
  consumed_at,
  consuming_request_id
)
VALUES (
  @jti_hash,
  @challenge_id::uuid,
  @action_key,
  @capability,
  @registry_version,
  @session_id,
  @device_binding_id::uuid,
  @tenant_id::uuid,
  @target_hash,
  @challenge_nonce_hash,
  @status,
  @issued_at,
  @expires_at,
  @consumed_at,
  @consuming_request_id::uuid
);

-- name: UpsertPhoneRisk :exec
INSERT INTO auth_phone_risk (
  phone_hmac,
  risk_state,
  risk_reasons,
  source,
  effective_until,
  last_checked_at
)
VALUES (
  @phone_hmac,
  @risk_state,
  @risk_reasons,
  @source,
  @effective_until,
  @last_checked_at
)
ON CONFLICT (phone_hmac) DO UPDATE
SET risk_state = EXCLUDED.risk_state,
    risk_reasons = EXCLUDED.risk_reasons,
    source = EXCLUDED.source,
    effective_until = EXCLUDED.effective_until,
    last_checked_at = EXCLUDED.last_checked_at
WHERE auth_phone_risk.risk_state NOT IN ('blocklisted', 'dpdp_phone_lock', 'denied')
   OR auth_phone_risk.risk_state = EXCLUDED.risk_state;

-- name: GetPhoneBlocklistByHMAC :one
SELECT phone_hmac, reason, blocked_by_actor_id, case_id, blocked_at, expires_at
FROM auth_phone_blocklist
WHERE phone_hmac = @phone_hmac;

-- name: CreateAuthTwoPersonApproval :exec
INSERT INTO auth_two_person_approval (
  request_id,
  action_key,
  target_hash,
  tenant_id,
  case_id,
  requester_actor_id,
  requester_session_id,
  requester_device_binding_id,
  requester_step_up_token_jti_hash,
  status,
  created_at,
  expires_at,
  reason_code
)
VALUES (
  @request_id::uuid,
  @action_key,
  @target_hash,
  @tenant_id::uuid,
  @case_id::uuid,
  @requester_actor_id::uuid,
  @requester_session_id,
  @requester_device_binding_id::uuid,
  @requester_step_up_token_jti_hash,
  @status,
  @created_at,
  @expires_at,
  @reason_code
);

-- name: GetAuthTwoPersonApprovalForUpdate :one
SELECT request_id, action_key, target_hash, tenant_id, case_id,
       requester_actor_id, requester_session_id, requester_device_binding_id,
       approver_actor_id, approver_session_id, approver_device_binding_id,
       requester_step_up_token_jti_hash, approver_step_up_token_jti_hash,
       status, created_at, expires_at, approved_at, executed_at, reason_code
FROM auth_two_person_approval
WHERE request_id = @request_id::uuid
FOR UPDATE;

-- name: GetActiveAuthTwoPersonApprovalForRequester :one
SELECT request_id, action_key, target_hash, tenant_id, case_id,
       requester_actor_id, requester_session_id, requester_device_binding_id,
       approver_actor_id, approver_session_id, approver_device_binding_id,
       requester_step_up_token_jti_hash, approver_step_up_token_jti_hash,
       status, created_at, expires_at, approved_at, executed_at, reason_code
FROM auth_two_person_approval
WHERE action_key = @action_key
  AND target_hash = @target_hash
  AND requester_actor_id = @requester_actor_id::uuid
  AND status IN ('requested', 'pending_approval', 'approved')
  AND expires_at > @now_at
ORDER BY created_at DESC
LIMIT 1
FOR UPDATE;

-- name: ExpireActiveAuthTwoPersonApprovals :exec
UPDATE auth_two_person_approval
SET status = 'expired',
    reason_code = 'two_person_required'
WHERE action_key = @action_key
  AND target_hash = @target_hash
  AND requester_actor_id = @requester_actor_id::uuid
  AND status IN ('requested', 'pending_approval', 'approved')
  AND expires_at <= @now_at;

-- name: ApproveAuthTwoPersonApproval :execrows
UPDATE auth_two_person_approval
SET status = 'approved',
    approver_actor_id = @approver_actor_id::uuid,
    approver_session_id = @approver_session_id,
    approver_device_binding_id = @approver_device_binding_id::uuid,
    approver_step_up_token_jti_hash = @approver_step_up_token_jti_hash,
    approved_at = @approved_at,
    reason_code = 'none'
WHERE request_id = @request_id::uuid
  AND action_key = @action_key
  AND target_hash = @target_hash
  AND requester_actor_id = @requester_actor_id::uuid
  AND COALESCE(tenant_id::text, '') = @tenant_id
  AND COALESCE(case_id::text, '') = @case_id
  AND status IN ('requested', 'pending_approval')
  AND expires_at > @approved_at
  AND requester_actor_id <> @approver_actor_id::uuid
  AND requester_session_id <> @approver_session_id
  AND requester_device_binding_id <> @approver_device_binding_id::uuid;

-- name: MarkAuthTwoPersonApprovalExecuted :execrows
UPDATE auth_two_person_approval
SET status = 'executed',
    executed_at = @executed_at,
    reason_code = 'none'
WHERE request_id = @request_id::uuid
  AND action_key = @action_key
  AND target_hash = @target_hash
  AND requester_actor_id = @requester_actor_id::uuid
  AND COALESCE(tenant_id::text, '') = @tenant_id
  AND COALESCE(case_id::text, '') = @case_id
  AND status = 'approved'
  AND expires_at > @executed_at;

-- Support recovery risk-unlock transactions intentionally use hand-written
-- FOR UPDATE SQL in authstepup so audit, phone-risk mutation, case mutation,
-- approval consumption, and session revocation stay inside one callback.
-- Keep these contract queries here so DB drift review covers the case table.

-- name: GetAuthSupportRecoveryCaseForUpdate :one
SELECT case_id, phone_hmac, target_actor_id, risk_state_before, risk_state_after,
       requester_actor_id, approver_actor_id, status, evidence_refs, created_at,
       expires_at, approved_at, executed_at, rolled_back_at, rollback_reason
FROM auth_support_recovery_case
WHERE case_id = @case_id::uuid
FOR UPDATE;

-- name: MarkAuthSupportRecoveryCaseExecuted :execrows
UPDATE auth_support_recovery_case
SET status = 'executed',
    risk_state_after = @risk_state_after,
    evidence_refs = @evidence_refs::text[],
    requester_actor_id = COALESCE(requester_actor_id, @requester_actor_id::uuid),
    approver_actor_id = COALESCE(approver_actor_id, @approver_actor_id::uuid),
    approved_at = COALESCE(approved_at, @approved_at),
    executed_at = @executed_at
WHERE case_id = @case_id::uuid
  AND status = 'approved'
  AND expires_at > @executed_at
  AND (requester_actor_id IS NULL OR requester_actor_id = @requester_actor_id::uuid)
  AND (approver_actor_id IS NULL OR approver_actor_id = @approver_actor_id::uuid)
  AND @requester_actor_id::uuid <> @approver_actor_id::uuid;

-- name: MarkAuthSupportRecoveryCaseRolledBack :execrows
UPDATE auth_support_recovery_case
SET status = 'rolled_back',
    rolled_back_at = @rolled_back_at,
    rollback_reason = @rollback_reason
WHERE case_id = @case_id::uuid
  AND status = 'executed'
  AND executed_at IS NOT NULL;
