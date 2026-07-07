# Auth Support Recovery Runbook

## Scope

Use this runbook only for V2-026 support recovery risk unlocks through `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock`.

The workflow may move a case phone risk from `support_review`, `recent_port`, or `recycled_suspected` to `clear` or `manual_monitoring`. It must not unlock `blocklisted`, `dpdp_phone_lock`, or `denied`.

## Before Unlock

- Confirm the platform case is assigned to the requesting staff member.
- Confirm evidence is stored as opaque case evidence references.
- Confirm the requester and approver are different platform members.
- Confirm the requester has a fresh staff step-up proof for `support_recovery_risk_unlock`.
- Confirm the case is approved and not expired.

Do not request or paste raw phone numbers, raw documents, OTPs, bearer tokens, session cookies, full IP addresses, or previous account details into tickets, chat, logs, or evidence refs.

## Unlock

- Use the case ID from the support case system.
- Set `risk_state_after` only to `clear` or `manual_monitoring`.
- Set `reason_code` to the approved support reason.
- Send only opaque `evidence_refs`.
- Use a unique `Idempotency-Key` for each execution attempt.

Expected success is status `executed`, an audit event `auth.support_recovery.executed`, a consumed two-person approval, updated phone risk, and revocation of recovery-created sessions.

## Rollback

Rollback is required when the unlock was approved with wrong evidence, wrong case binding, wrong target, or operational error.

Owner: Platform Support on-call. Escalate to Security on-call for wrong target, suspected account takeover, raw-data exposure, or repeated rollback failures. Escalate to Data on-call if the case, phone-risk row, or audit event cannot be read.

Entry point: rollback is internal-only for this slice. Do not call a public HTTP rollback route or edit database rows manually. Use the controlled internal support-recovery rollback operation for the same `case_id` only after the support tool verifies the operator's current case assignment, capability, and fresh staff proof. Record the case ID, `reason_code`, `rollback_reason`, `X-Request-ID`, and change ticket in the support timeline. A routed rollback API with `Idempotency-Key` enforcement remains deferred and must stay fail-closed until implemented.

Rollback restores `risk_state_before` only when support recovery still owns the current risk state or the state is still the value this recovery applied. It must not overwrite `blocklisted`, `dpdp_phone_lock`, `denied`, or a newer externally owned stricter state.

Rollback also revokes sessions created after the original execution and emits `auth.support_recovery.rolled_back`.

After rollback, verify the case status is `rolled_back`, the phone risk is restored or explicitly marked as not restored because a stricter state owns it, the `auth.support_recovery.rolled_back` event exists, and sessions created after the original execution are revoked.

For a false positive, open a follow-up case, keep the restored risk state until Security confirms no abuse signal remains, then repeat the normal unlock flow with new evidence refs and a new two-person approval. Do not reuse the rolled-back approval or idempotency key.

## Failure Handling

- `auth.support_recovery_not_approved`: stop and re-check case status, expiry, two-person approval, case assignment, requested transition, and requester identity.
- `auth.step_up_required` or `auth.step_up_proof_invalid`: create a fresh staff proof for this exact case and action.
- `auth.capability_denied`: verify case assignment and capability source before retry.
- `auth.rate_limited`: stop automated retries for this case until `Retry-After` passes; page Platform Support on-call if the user is blocked by an urgent support SLA.
- `auth.audit_unavailable`: treat as not executed unless the audit store confirms an executed event and matching case state.
- `idempotency.key_reuse`: retry only with a new key after verifying the previous response and case state.

## Monitoring

Check for:

- support recovery executions without a matching two-person approval,
- audit write failures,
- repeated case-level rate limits,
- rollback volume spikes,
- unlock attempts against forbidden risk states,
- executed cases that remain past rollback review SLA.

Use case IDs, actor IDs, event IDs, and opaque evidence refs only.
