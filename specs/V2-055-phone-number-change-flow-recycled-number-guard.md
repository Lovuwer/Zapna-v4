spec_id: V2-055
title: Phone Number Change Flow and Recycled-Number Guard
contract_status: Implementation-Gated Behind Disabled Production Flags
production_enablement_status: Blocked Until Provider, Support, Privacy, Abuse-Monitoring, and Rollout Evidence Exists
source_v2_spec: specs_v2/V2-055-phone-number-change-flow-recycled-number-guard.md
worker_source: blocked_unblock_work/V2-055
generated_at: 2026-06-13

spec_id: V2-055
title: Phone Number Change Flow and Recycled-Number Guard
contract_status: implementation_gated_behind_disabled_flags
production_enablement_status: blocked_until_provider_support_privacy_abuse_monitoring_and_rollout_evidence_exists
source_v2_spec: specs_v2/V2-055-phone-number-change-flow-recycled-number-guard.md
worker_source: spec_hardening_work/V2-055/
autonomous_decisions:
  - Split implementation contract readiness from production enablement readiness.
  - Require proposed-new-phone normalization before fresh target-bound V2-026 step-up proof creation.
  - Verify the current phone when reachable and always verify the new phone by OTP.
  - Route unreachable-current-phone cases to support-assisted recovery only after audited identity evidence and linked V2-026 `auth_two_person_approval` approval consumed through the shared guard.
  - Apply cooldowns, OTP rate limits, and phone-change frequency caps.
  - Request Kratos session revocation/reauthentication through `ZapnaAuthAdapter` after successful phone change and lock local Zapna device/risk posture where required.
  - Retain old-phone evidence as privacy-minimized hashes and keep raw values out of general logs, metrics, audit, and support notes.
  - Reject high-risk phone reuse and prevent account merge by phone alone.
  - Keep support override, passive recycled-number sweeps, and production provider sends disabled until gates pass.
official_sources_used:
  - NIST SP 800-63B rev.4: https://pages.nist.gov/800-63-4/sp800-63b.html
  - Twilio Verify service rate limits: https://www.twilio.com/docs/verify/api/service-rate-limits
  - Twilio Lookup SIM Swap: https://www.twilio.com/docs/lookup/v2-api/sim-swap
  - MSG91 OTP documentation: https://docs.msg91.com/otp
  - TRAI Advice to Senders: https://trai.gov.in/advice-to-senders
  - FCC Reassigned Numbers Database: https://www.fcc.gov/reassigned-numbers-database
remaining_human_gates:
  - V2-011 provider credentials, templates, sender/DLT evidence where applicable, webhooks, DLQs, cost controls, and abuse monitoring.
  - V2-052 retention classes and TTLs for phone history, identity evidence, call snippets, and sealed full-phone reveal.
  - V2-030/V2-042 support case workflow, staffing, SLA, masked support UI, and evidence handling.
  - V2-026 `auth_two_person_approval`, `auth_support_recovery_case`, and shared protected-route guard runtime enforcement for support overrides and recovery.
  - V2-026/V2-043/V2-042 false-positive review before high-risk recycled guard enforcement.
  - Privacy, provider, and cost approval before passive recycled-number sweeps.
  - V2-004/V2-048/V2-050/V2-051 platform evidence before public rollout.
feature_flags:
  - phone_change_flow_enabled: default false
  - phone_change_sensitive_action_freeze_enabled: default true once code exists
  - phone_change_support_override_enabled: default false
  - phone_recycled_guard_shadow_mode: default true for staging/internal rollout
  - phone_recycled_guard_enforce_high: default false
  - phone_recycle_passive_sweep_enabled: default false
  - phone_change_force_expire_active_requests: default false, incident-only
implementation_order:
  - Accept V2-004, V2-026, V2-048, V2-050, and V2-051 foundation behavior.
  - Add schema, migrations, RLS, API contracts, and events with all external-facing flags disabled.
  - Implement self-service phone change with step-up, current-phone OTP, new-phone OTP, cooldowns, and adapter-mediated Kratos reauthentication.
  - Implement deterministic active-alias conflict guard and recycled-review restricted session.
  - Add notifications through V2-011 stubs and provider-gated production manifests.
  - Add support workflow only after V2-030/V2-042 and V2-052 gates pass.
  - Run shadow-mode recycled guard and staging evidence.
  - Enable production in phases: internal tenants, self-service, high-risk guard, support override, passive sweep only if approved.

# Summary

V2-055 defines the phone number change flow and recycled-number guard for customer accounts. The implementation contract is gated behind disabled production flags. Production enablement remains blocked until provider credentials and templates, support workflow readiness, retention approvals, abuse monitoring, and rollout evidence are written and approved.

The core security position is conservative: a phone number is a contact and recovery channel, not a stable identity key. A user must submit the proposed new phone for normalization first, then complete fresh V2-026 step-up bound to that normalized new-phone hash before a phone-change request can be created. The user must verify the new phone, must verify the current phone for self-service completion, and cannot recover or merge accounts by phone possession alone. High-risk recycled-number cases fail closed or enter restricted support review without exposing account data.

# MVP / Phase classification

Classification: MVP security and support hardening.

Phase:
- Implementation phase: implementation-gated behind disabled production flags.
- Rollout phase: Wave 5 after auth, API/RLS, flags, generated clients, events, notifications, support, and retention foundations.
- Production phase: gated by the production enablement gates in this spec.

MVP scope:
- Self-service phone change for reachable current phone.
- OTP verification of old and new phone.
- Adapter-mediated Kratos reauthentication after change.
- Deterministic active-alias conflict prevention.
- Recycled-number restricted review shell.
- Hash-only old-phone evidence and encrypted domain records.
- Notifications through V2-011 contract, disabled for production until provider gates pass.

Deferred production capabilities:
- Support-assisted recovery.
- Full-phone reveal.
- Identity evidence upload and call snippets.
- Provider-based passive recycled-number sweeps.
- Customer-impacting high-risk recycled guard enforcement beyond deterministic conflicts.

# Goals

1. Allow legitimate users to change their phone number safely.
2. Prevent account takeover through new phone possession alone.
3. Prevent recycled or reassigned numbers from granting access to prior owners' accounts.
4. Preserve privacy-minimized audit evidence for old and new phone changes.
5. Force Kratos-backed reauthentication after phone changes without creating a second session or refresh authority.
6. Provide support-assisted recovery only through audited identity evidence and V2-026 `auth_two_person_approval` consumed by the shared guard.
7. Keep provider and telecom-dependent behavior behind explicit production gates.

# Non-goals

1. Account merge by phone number.
2. Legal adjudication of phone-number ownership.
3. Passive provider sweeps without privacy, provider, and cost approval.
4. Direct Twilio, MSG91, WhatsApp, SMS, or email provider calls from V2-055.
5. Retention approval for identity evidence, call snippets, or sealed full-phone reveal.
6. Changing V2-026, V2-011, V2-030, V2-042, V2-048, V2-050, V2-051, or V2-052 ownership boundaries.

# Dependencies

## Hard dependencies

- V2-004: API baseline, RLS, durable idempotency, problem envelope, tenant isolation.
- Kratos behind `ZapnaAuthAdapter`: identity, proof flow, session, refresh, and reauthentication lifecycle.
- V2-026: `ZapnaAuthAdapter` safe context, phone-risk/send-policy, fresh protected step-up target binding and proof validation, local device/risk locks, restricted review context policy, `auth_two_person_approval`, `auth_support_recovery_case`, shared protected-route guard, and approved Kratos revocation request/observation path.
- V2-048: Feature flags and environment-scoped rollout controls.
- V2-050: OpenAPI and generated clients.
- V2-051: Event schemas and replay/idempotency behavior.

## Production enablement dependencies

- V2-011: OTP and notification provider credentials, templates, sender registration where applicable, webhooks, DLQs, cost controls, and abuse monitoring.
- V2-030/V2-042: Support case workflow, identity evidence review, support permissions, masked support UI.
- V2-052: Retention classes and TTLs for phone history, evidence, call snippets, and sealed full-phone reveal.
- V2-043: Risk signal normalization and thresholds for recycled-number guard enforcement.
- V2-038: Delivery lifecycle invalidation after phone change where delivery-sensitive phone use exists.

## Release-Cut Build-Start Patch - 2026-06-16

Phone change remains disabled in the first stable production release slice unless every production enablement dependency and gate in this spec is closed with dated evidence. Build-start work may keep schemas, disabled routes, fake/stub notification integration, audits, and tests behind `phone_change_flow_enabled=false`; it must not claim production enablement or customer availability.

QR and BYO guardrail: phone-change, login-recovery, and recycled-number flows must not inherit QR attribution, preferred-store suggestion, BYO import ownership, merchant campaign state, or campaign eligibility across an identity change. After any phone change, restricted recycled-number review, support recovery, session rebind, or suspected reassignment, QR/BYO-derived context must be cleared or treated as stale until the user completes explicit re-authentication, the server refetches eligibility and ownership, and the audit trail records the new identity-bound decision.

# Source of truth and ownership

V2-055 owns the phone-change domain write model: `user_phone_alias`, `phone_change_request`, `phone_history`, `recycled_number_review`, `phone_security_signal`, `phone_change_support_case_envelope`, and `phone_change_recovery_case`.

Kratos, hidden behind `ZapnaAuthAdapter`, owns identity, login, recovery, verification proof flow, sessions, refresh/session lifecycle, and reauthentication. V2-055 must not persist raw Kratos session, refresh, proof, or recovery material and must not define a local authority over session or refresh lifecycle.

V2-026 remains the canonical source of truth for `ZapnaAuthAdapter` safe context, phone-risk/send-policy, protected step-up challenge creation and proof validation, local device/risk lock semantics, restricted review context policy, `auth_two_person_approval`, `auth_support_recovery_case`, shared protected-route guard decisions, and the approved adapter/admin path that requests and observes Kratos revocation. V2-055 stores only challenge/proof references, linked V2-026 approval/recovery references, and derived verification timestamps; it must not store OTP secrets, raw Kratos identifiers, local step-up JTI authority, verify proof locally, or reimplement Kratos/V2-026 session, proof, recovery, or approval decisions.

Support override, high-risk recycled-number detach, and completed-change recovery may proceed only after V2-055 consumes a linked V2-026 `auth_two_person_approval` through the shared guard. If V2-026 two-person approval or support recovery runtime execution is deferred, unavailable, disabled, not in `enforce`, or cannot write its approval/proof/audit state transactionally, V2-055 must fail closed or leave the affected route disabled; it must not fall back to local approval fields.

V2-011 remains the canonical notification and provider-message dispatch boundary. V2-055 produces notification intents and consumes delivery status through V2-011-owned contracts only. V2-011 dispatch success is not proof truth; Kratos proof flow plus V2-026 policy remains the proof handoff/source of truth.

V2-052 remains the canonical retention, legal hold, sealed audit, export, deletion, and artifact-storage authority. Until V2-052 approves a retention class, V2-055 stores hash-only evidence and disables evidence upload, call snippets, and full-phone reveal.

V2-030/V2-042 remain the canonical support case, queue, staffing, and operator-permission surfaces. V2-055 exposes masked phone-security facts to those systems but does not own support staffing or SLA tools.

V2-043 remains the canonical normalized risk source for high-risk recycled-number enforcement. V2-055 may enforce deterministic active-alias conflicts without V2-043, but customer-impacting high-risk risk-score enforcement remains disabled until the V2-043 gate passes.

Read paths:
- Customer self-service APIs can read only the caller's active request, masked current phone, masked proposed phone, cooldown state, and generic next action.
- Restricted recycled-review APIs can read only generic review status and allowed next actions; they must not expose `related_user_id`, account metadata, risk reasons, or phone history.
- Support/admin APIs can read masked phone-security state through case-scoped permissions and can reveal full phone only through sealed audit gates.

Write paths:
- Customer write paths can create, verify, cancel, and dispute only their own phone-change request.
- Support write paths can request phone-change support envelopes, consume linked V2-026 `auth_two_person_approval` or `auth_support_recovery_case` results, decide recycled-number reviews, and perform completed-change recovery only through case-scoped V2-026 shared-guard workflows.
- System write paths can expire requests, request adapter-mediated Kratos revocation/reauthentication, lock local device/risk posture, prune retention, emit outbox events, and run passive sweep only when all flags and gates allow.

# Users / actors

- Customer: authenticated account owner changing a reachable phone number.
- Customer with unreachable old phone: authenticated or partially recovered user who cannot verify the current phone.
- New holder of a recycled number: person receiving OTP or login challenge for a number previously tied to another account.
- Support agent: reviews phone-security cases with masked data.
- Support approver: second distinct support actor who approves or rejects the linked V2-026 `auth_two_person_approval` through `two_person_approve`; V2-055 reads only safe linked approval state.
- System worker: expires requests, requests adapter-mediated Kratos revocation/reauthentication, emits events, and processes gated jobs.
- Notification provider adapter: V2-011-owned abstraction for provider dispatch of OTP and transactional notification messages.
- Risk engine: V2-043/V2-026 source of normalized phone risk signals.

# User/system journeys

## Journey J-055-001: Self-service phone change, current phone reachable

1. Customer opens phone change settings.
2. Customer submits the proposed new phone to the start endpoint with an idempotency key.
3. System parses and normalizes the proposed phone with a libphonenumber-compatible parser, computes `new_phone_hash` from the canonical value, validates no-op/policy/active-alias conflicts, and returns a V2-026 `step_up_required` target if no valid proof is supplied.
4. Customer completes fresh V2-026 step-up bound to `phone_change.start.v1`, `tenant_id`, `user_id`, `new_phone_hash`, the idempotency key, and the server-issued target nonce.
5. Customer retries the same start request with the same idempotency key and the single-use step-up proof.
6. System checks recent phone-change cooldowns, frequency caps, OTP rate limits, and high-risk signals.
7. System creates `phone_change_request` in `started` and requests current-phone and new-phone proof challenges through Kratos proof flow plus V2-026 phone-risk/send-policy, with V2-011 dispatching provider messages.
8. Customer verifies either OTP in any order; verifying the new phone before the current phone moves the request to `new_verified` but never activates the alias.
9. Customer verifies current phone for self-service completion.
10. System moves the request to `ready_to_commit`, commits the change atomically, moves the old phone to history, activates the new phone alias, emits events, requests Kratos session revocation/reauthentication through `ZapnaAuthAdapter`, and may lock local Zapna device/risk posture.
11. Customer must reauthenticate.

## Journey J-055-002: Current phone unreachable

1. Customer completes the same start sequence as J-055-001 through request creation.
2. Current-phone reachability is classified only for the active request by `current_phone_reachability_state`.
3. The request is `challengeable` when Kratos proof flow plus V2-026 send-policy accepts a current-phone challenge and V2-011 dispatch is allowed; it becomes `verified` only after Kratos/V2-026 reports proof success.
4. The request is `unreachable` only when the user explicitly declares no access, the provider returns a terminal non-deliverable outcome, the current-phone challenge exhausts all attempts, or the current-phone challenge expires without verification.
5. Self-service completion is denied unless `current_phone_verified_at` is present.
6. If support-assisted recovery is disabled, the request remains non-completable and the user receives a generic support-unavailable message with no sensitive account exposure.
7. If enabled, support opens a phone-security review case.
8. Customer provides approved identity evidence.
9. V2-055 requests a V2-026 `auth_two_person_approval`; distinct actor, Zapna-local session, device, proof, and approval-state checks are enforced by V2-026 `two_person_approve` and the shared guard.
10. New phone OTP remains mandatory before activation.
11. Kratos session revocation/reauthentication is requested through `ZapnaAuthAdapter` after any approved change, and local Zapna device/risk posture may be locked.

## Journey J-055-003: Recycled-number guard at login

1. A login attempt verifies phone possession for a number linked to an account.
2. Risk checks indicate active conflict, high recycled-number risk, or ambiguous ownership.
3. System denies normal session issuance.
4. System may issue a restricted `recycled_review` context with no normal account data access and no Kratos session/refresh capability.
5. User can view generic review status, verify current-phone proof if applicable, or submit support evidence if enabled.
6. Support decision can detach the phone, deny access, or leave the account unchanged.

## Journey J-055-004: Support full-phone reveal

1. Support user with read access sees masked phone values by default.
2. Full reveal requires `support.phone_security.full_reveal`, fresh step-up, a reason code, and an associated case.
3. System emits `phone_security.full_phone_revealed.v1` to sealed audit.
4. Reveal is denied if V2-052 retention and sealed audit gates are not enabled.

# Functional requirements

## Phone normalization and alias rules

FR-055-001: Phone numbers must be parsed and normalized with a standard libphonenumber-compatible parser/normalizer before storage, comparison, HMAC/hash derivation, provider dispatch, rate-limit key derivation, or risk checks. Store the canonical E.164 value where the parser can emit one; regex-only parsing is forbidden except for preliminary malformed-input rejection before library normalization.

FR-055-002: The domain store must keep a tenant-scoped phone hash for uniqueness and lookup. Hashing must use a keyed or salted strategy that is not usable as a raw phone-number dictionary without protected secret material.

FR-055-003: A phone number can have at most one active account alias per tenant unless a future separate spec defines shared-account behavior.

FR-055-004: The API must return conflict responses without revealing the account, user, or tenant that owns the conflicting phone.

## Start phone change

FR-055-010: Starting a phone change requires authenticated user context, a proposed new phone, an idempotency key, and a fresh single-use V2-026 step-up proof bound to the exact target material defined by `PhoneChangeStepUpTargetV1`.

FR-055-011: The first start call may omit `step_up_proof_id` only to request target material. That preflight response must not create a `phone_change_request`, send OTP, reserve an alias, mutate identity state, or emit customer-visible notifications.

FR-055-012: The start retry that creates the request must use the same idempotency key, the same normalized `new_phone_hash`, and the unexpired server-issued target nonce used for step-up. Any mismatch must return `step_up_target_mismatch`.

FR-055-013: The system must reject new phone values that are invalid, identical to the current active phone, blocked by policy, or already active for another account in the same tenant.

FR-055-014: The system must enforce exact phone-change throttles before creating a request: one active request per user, maximum 3 start attempts per user per 24 hours, maximum 5 start attempts per user per rolling 7 days, maximum 3 start attempts per `new_phone_hash` per tenant per 24 hours, and a completed-change cooldown of 24 hours per user. V2-043 may only make these limits stricter.

FR-055-015: The system must create a `phone_change_request` with status `started`, expiry 30 minutes after creation, hashed old phone, hashed new phone, encrypted new phone, step-up proof reference, target nonce, idempotency key hash, and non-sensitive audit metadata.

## OTP verification

FR-055-020: Current phone verification is required for self-service completion. "Reachable" means the current-phone proof challenge is accepted by Kratos proof flow plus V2-026 send-policy, V2-011 dispatch is allowed, and Kratos/V2-026 reports proof success before request expiry; any other outcome is non-self-service.

FR-055-021: New phone verification is always required before activation.

FR-055-021A: New phone OTP may be verified before current-phone proof or linked V2-026 support approval. In that case the request enters `new_verified`, keeps the old phone active, emits only redacted audit/event records, and cannot commit until current-phone proof or a linked V2-026 `auth_two_person_approval` has been consumed through the shared guard for the support override.

FR-055-022: The V2-026/Kratos proof challenge TTL defaults to 5 minutes for phone-change proof unless V2-026 policy tightens it; V2-055 consumes only the challenge reference and expiry outcome.

FR-055-023: V2-026 proof policy max verification attempts defaults to 5; V2-055 consumes `attempts_exhausted` and verification outcomes but does not count or verify OTP attempts locally.

FR-055-024: V2-026 send-policy enforces OTP send limits, defaulting to 3 sends per hour per phone hash and 6 sends per day per user. V2-055 may enforce stricter local phone-change start/cooldown caps but must not bypass V2-026 send-policy.

FR-055-025: OTP values must never be logged, stored in plain text, returned by API, emitted in events, or visible to support.

FR-055-026: V2-055 must use Kratos proof flow, V2-026 phone-risk/send-policy and proof-validation abstractions, and V2-011 provider-dispatch abstractions. It must not call OTP providers directly, store OTP/proof secrets, or treat V2-011 dispatch as proof verification.

FR-055-027: Current-phone reachability state must be stored as `challengeable`, `verified`, `user_declared_unreachable`, `provider_terminal_unreachable`, `attempts_exhausted`, `expired`, or `unknown`. `unknown` must fail closed and cannot complete self-service.

## Commit and cancellation

FR-055-030: A phone change can complete only when current-phone proof is satisfied or a linked V2-026 `auth_two_person_approval` for the support override has been consumed through the shared guard, and new-phone OTP proof is satisfied.

FR-055-031: Completion must be atomic: deactivate old alias, activate new alias, write history, emit events, enqueue the adapter-mediated Kratos revocation/reauthentication request, and apply any local Zapna device/risk locks in one transactional boundary or outbox-backed equivalent.

FR-055-032: After completion, V2-055 must request Kratos session revocation/reauthentication through `ZapnaAuthAdapter` or the approved Kratos admin path and may lock local Zapna device/risk posture until reauthentication succeeds. V2-055 must not revoke, mint, store, or define a second session/refresh authority.

FR-055-033: Users can cancel an active request before completion.

FR-055-034: Cancellation emits `phone_change.cancelled.v1` and invalidates pending phone-change OTP challenges.

FR-055-035: A completed phone change cannot be self-service reversed by possession of either phone number alone.

FR-055-036: A completed-change dispute applies the V2-026 local device/risk lock for high-risk account mutations immediately, emits `phone_change.recovery_case_opened.v1`, sends generic notifications to the old and current phone channels where allowed, and opens a support case only when V2-030/V2-042 and V2-052 gates are enabled.

FR-055-037: A support recovery action after a completed mistaken or unauthorized change requires case-scoped authorization, a linked V2-026 `auth_two_person_approval` approved by a distinct support actor through `two_person_approve`, V2-026 shared-guard consumption, approved evidence, reason code, sealed audit when full-phone data is used, and OTP verification of the phone alias being restored or newly activated. Support cannot activate a phone alias without OTP proof for that alias.

FR-055-038: If support gates are disabled or required recovery evidence is unavailable, recovery is limited to freezing sensitive actions through local Zapna device/risk locks, requesting Kratos revocation/reauthentication through the approved adapter/admin path, preserving hash-only audit evidence, and returning a generic escalation state. The spec must not claim the phone can be restored in that condition.

## Sensitive-action freeze

FR-055-040: When `phone_change_sensitive_action_freeze_enabled` is active, sensitive account actions are frozen while a phone-change request is active and during the post-change cooldown.

FR-055-041: Frozen actions include payout changes, password reset channel changes, recovery changes, account deletion, support escalation that exposes identity data, and other V2-026-registered high-risk mutations.

## Recycled-number guard

FR-055-050: The guard must run before normal session issuance when phone login or phone recovery is used.

FR-055-051: Deterministic active-alias conflict must be enforced.

FR-055-052: High-risk recycled-number signals must deny normal account session issuance.

FR-055-053: Restricted review context must not expose account data and must not grant normal Kratos session/refresh capability.

FR-055-054: Restricted review context TTL must be at most 15 minutes.

FR-055-055: Review APIs must return generic status text and must not confirm account ownership by another user.

FR-055-056: Support decision can detach a phone alias only after approved workflow gates pass and a linked V2-026 `auth_two_person_approval` for the detach decision is consumed through the shared guard.

## Support-assisted recovery

FR-055-060: Support override is disabled unless `phone_change_support_override_enabled=true`.

FR-055-061: Support override requires an approved support case, evidence reference, audited reason code, and a linked V2-026 `auth_two_person_approval` whose requester and approver proof records are enforced by V2-026.

FR-055-062: Same actor, same Zapna-local session, same device, missing proof, expired proof, disabled registry row, or non-enforcing V2-026 runtime must be denied by the V2-026 shared guard; missing evidence, missing reason, expired evidence, or target mismatch must also fail closed in V2-055 before any domain mutation.

FR-055-063: Support override cannot skip new-phone OTP.

FR-055-064: Support override cannot merge accounts.

FR-055-065: V2-055 must not define a local support approval authority. If V2-026 `auth_two_person_approval`, `auth_support_recovery_case`, or shared protected-route guard execution is deferred, unavailable, disabled, or not enforcing for the requested action, support override, high-risk recycled-number detach, and completed-change restoration routes must return a stable fail-closed denial or remain disabled.

## Notifications

FR-055-070: V2-055 emits notification intents for old-phone OTP, new-phone OTP, staged change, cancellation, completion, review required, and review update.

FR-055-071: Notifications must not include raw old and new phone numbers together.

FR-055-072: Notifications to disputed phones must use generic text and must not expose account data.

FR-055-073: Production notification sends are disabled until V2-011 provider and template gates pass.

# Data model

All tables are tenant-scoped where applicable and must enforce V2-004 RLS.

## `user_phone_alias`

Purpose: Active and historical phone aliases for account routing and uniqueness.

Fields:
- `id`
- `tenant_id`
- `user_id`
- `phone_e164_encrypted`
- `phone_hash`
- `status`: `active`, `pending_detach`, `detached`, `replaced`
- `verified_at`
- `created_at`
- `updated_at`
- `replaced_by_alias_id`
- `source`: `signup`, `phone_change`, `support_recovery`, `migration`

Constraints:
- Unique active `tenant_id`, `phone_hash`.
- Raw phone encrypted with managed key.
- Hash visible only to service code and not support UI.

## `phone_change_request`

Purpose: Tracks self-service and support-assisted phone changes.

Fields:
- `id`
- `tenant_id`
- `user_id`
- `old_phone_hash`
- `new_phone_hash`
- `old_alias_id`
- `new_phone_e164_encrypted`
- `status`: `started`, `old_verified`, `new_verified`, `ready_to_commit`, `completed`, `cancelled`, `expired`, `support_review_required`, `denied`
- `current_phone_reachability_state`: `challengeable`, `verified`, `user_declared_unreachable`, `provider_terminal_unreachable`, `attempts_exhausted`, `expired`, `unknown`
- `current_phone_reachability_reason`
- `current_phone_verified_at`
- `new_phone_verified_at`
- `step_up_proof_id`
- `step_up_target_nonce_hash`
- `idempotency_record_scope`
- `idempotency_record_ref_hash`
- `support_case_id`
- `support_case_envelope_id`
- `expires_at`
- `cooldown_until`
- `created_at`
- `updated_at`

Constraints:
- One active request per user unless support override explicitly cancels prior request.
- Requests expire automatically 30 minutes after creation.
- Creation replay and conflict detection are handled only by the V2-004 `idempotency_record (tenant_id, scope, key)` created from the `Idempotency-Key` header; this table stores only non-authoritative idempotency record references for support/audit.
- `step_up_target_nonce_hash`, `idempotency_record_scope`, and `idempotency_record_ref_hash` are service-only fields and must not be returned to customers or support UI.

## `phone_history`

Purpose: Minimal audit-safe history of previous phones.

Fields:
- `id`
- `tenant_id`
- `user_id`
- `phone_hash`
- `phone_e164_encrypted` where retention class allows
- `first_seen_at`
- `last_active_at`
- `replaced_at`
- `replacement_request_id`
- `retention_class`

Constraints:
- Raw encrypted value disabled or pruned according to V2-052 approval.
- Hash remains available for abuse and support review under approved retention.

## `recycled_number_review`

Purpose: Tracks suspected recycled-number or phone ownership conflict reviews.

Fields:
- `id`
- `tenant_id`
- `phone_hash`
- `related_user_id` nullable and masked from customer APIs
- `status`: `opened`, `needs_evidence`, `restricted_review`, `approved_detach`, `denied`, `closed_no_action`, `expired`
- `risk_level`: `low`, `medium`, `high`
- `risk_reasons`
- `restricted_session_id`
- `support_case_id`
- `decision_actor_id` nullable; safe Zapna actor reference for the support actor that requested the domain decision, not raw Kratos identity
- `auth_two_person_approval_id` nullable; required for detach or high-risk decisions
- `decision_reason`
- `opened_at`
- `decided_at`
- `expires_at`

Constraints:
- Customer-facing APIs must not expose `related_user_id`.
- Support decisions require V2-030/V2-042 gates.
- Detach or high-risk decisions require linked V2-026 `auth_two_person_approval` consumption through the shared guard; V2-055 cannot infer approval from local actor fields.

## `phone_security_signal`

Purpose: Normalized risk signals used by the guard.

Fields:
- `id`
- `tenant_id`
- `phone_hash`
- `source`: `internal`, `provider`, `support`, `migration`
- `signal_type`: `active_alias_conflict`, `recent_change`, `recent_failed_otp`, `sim_swap_suspected`, `provider_unknown`, `recycled_suspected`, `high_velocity_reuse`
- `risk_level`
- `observed_at`
- `expires_at`
- `metadata_redacted`

Constraints:
- Provider fields must not store raw provider payloads unless V2-052 class is approved.

## `phone_change_support_case_envelope`

Purpose: Phone-change support case, evidence, reason, and linked-auth envelope. This record is not an approval authority; V2-026 `auth_two_person_approval` and `auth_support_recovery_case` remain the approval and support-recovery sources of truth.

Fields:
- `id`
- `tenant_id`
- `phone_change_request_id` nullable
- `recycled_number_review_id` nullable
- `phone_change_recovery_case_id` nullable
- `support_case_id`
- `auth_two_person_approval_id` nullable; safe reference to V2-026 `auth_two_person_approval.request_id`
- `auth_support_recovery_case_id` nullable; safe reference to V2-026 `auth_support_recovery_case.case_id` for recovery risk unlocks
- `requester_auth_proof_ref` nullable; safe V2-026 proof or approval reference, never a raw Kratos id, raw token, or local JTI authority
- `approver_auth_proof_ref` nullable; safe V2-026 proof or approval reference, never a raw Kratos id, raw token, or local JTI authority
- `evidence_ref`
- `reason_code`
- `envelope_status`: `opened`, `awaiting_evidence`, `approval_requested`, `ready_for_domain_consume`, `closed`, `abandoned`
- `approval_state_mirror`: nullable mirror of V2-026 `auth_two_person_approval.status` values `requested`, `pending_approval`, `approved`, `rejected`, `expired`, `cancelled`, `executed`
- `created_at`
- `updated_at`
- `closed_at`

Constraints:
- `auth_two_person_approval_id` is required before support override, recycled detach, or recovery restore can mutate phone-change domain state.
- V2-026 shared guard enforces requester/approver actor, Zapna-local session, device, proof, registry, and route constraints; V2-055 must not duplicate those checks as authority.
- V2-055 may mirror V2-026 approval state for support display and audit correlation only. Domain mutation may proceed only when the shared guard consumes the linked V2-026 approval/result in the same request or transaction.
- If the V2-026 approval/runtime path is deferred, unavailable, disabled, or not enforcing, the envelope remains non-mutating and the route fails closed.
- Evidence class must be approved by V2-052 before evidence upload is enabled.

## `phone_change_recovery_case`

Purpose: Tracks disputes and support recovery after a completed phone change.

Fields:
- `id`
- `tenant_id`
- `user_id`
- `completed_request_id`
- `status`: `opened`, `frozen`, `evidence_required`, `approved_restore`, `denied`, `closed_no_action`, `expired`
- `reported_by`: `old_phone_notification`, `current_phone_notification`, `authenticated_user`, `support`
- `old_phone_hash`
- `current_phone_hash`
- `target_restore_phone_hash`
- `support_case_id`
- `support_case_envelope_id`
- `auth_two_person_approval_id` nullable
- `auth_support_recovery_case_id` nullable
- `evidence_ref`
- `restore_otp_verified_at`
- `reason_code`
- `opened_at`
- `decided_at`
- `expires_at`

Constraints:
- Opening a recovery case applies V2-026 local device/risk locks for high-risk mutations and schedules adapter-mediated Kratos revocation review.
- `approved_restore` requires linked V2-026 `auth_two_person_approval` consumption through the shared guard, V2-026 `auth_support_recovery_case` execution when risk unlock is required, approved evidence, reason code, and OTP verification of `target_restore_phone_hash`.
- V2-055 stores safe references to V2-026 approval/recovery records only; it must not store raw Kratos IDs, local step-up JTI authority, or local requester/approver proof truth.
- If V2-052 sealed audit is disabled, recovery decisions use hash-only evidence and full-phone reveal is denied.
- Customer-facing recovery status is generic and must not expose whether another user controls the phone.

# API contract

All routes use `/v1`, V2-004 problem envelope, tenant context, RLS, object authorization, rate limits, and durable idempotency on mutating calls. API owner: Identity/Security engineering. Privacy owner: Privacy engineering through V2-052. Generated client owner: V2-050.

Mutating request idempotency:
- Header: `Idempotency-Key`, string, 16 to 128 characters, allowed characters `[A-Za-z0-9._:-]`.
- Scope: stable operation scope per mutating route, stored in V2-004 `idempotency_record.scope`; the replay key is the `Idempotency-Key` header and the shared record key remains `(tenant_id, scope, key)`.
- Request hash: store the V2-004 server canonical `request_hash` in `idempotency_record.request_hash` for conflict detection. Any body-only digest is non-authoritative audit metadata and is not part of scope, key, replay, or conflict authority.
- TTL: 24 hours for start/verify/cancel/customer-dispute routes; 7 days for support/admin decisions.
- Replay with matching V2-004 canonical `request_hash` returns the original status code and body.
- Key reuse with a non-matching V2-004 canonical `request_hash` returns HTTP 409 `idempotency.key_reuse`.
- OTP code values are excluded from idempotency persistence after Kratos/V2-026 proof verification; V2-055 retains only challenge/proof references, derived verification timestamps, and V2-004 redacted request/idempotency metadata.

## OpenAPI component schemas

`MaskedPhoneV1`:
- `masked_value`: string, example `+91******1234`
- `country_code`: string nullable
- `last4`: string nullable
- `privacy_class`: `masked_contact`

`PhoneChangeStepUpTargetV1`:
- `version`: constant `phone_change.step_up_target.v1`
- `action`: constant `phone_change.start`
- `tenant_id`: UUID
- `user_id`: UUID
- `new_phone_hash`: string, service-only HMAC hash, never returned to clients or support UI
- `idempotency_record_scope`: string
- `idempotency_record_ref_hash`: string, safe hash reference to the V2-004 `Idempotency-Key` header
- `target_nonce`: opaque string, 128 bits minimum entropy
- `target_material_hash`: string, SHA-256 or stronger digest over the canonical target material
- `expires_at`: RFC3339 timestamp, maximum 10 minutes after issuance

`StartPhoneChangeRequestV1`:
- `proposed_phone`: string, user-entered phone value
- `locale`: BCP-47 string nullable
- `client_request_id`: UUID nullable, caller correlation only; ignored for replay, dedupe, and conflict authority
- `step_up_proof_id`: UUID nullable on preflight, required on create retry

`PhoneChangeRequestSummaryV1`:
- `request_id`: UUID
- `status`: `started`, `old_verified`, `new_verified`, `ready_to_commit`, `completed`, `cancelled`, `expired`, `support_review_required`, `denied`
- `masked_current_phone`: `MaskedPhoneV1`
- `masked_new_phone`: `MaskedPhoneV1`
- `current_phone_reachability_state`: `challengeable`, `verified`, `user_declared_unreachable`, `provider_terminal_unreachable`, `attempts_exhausted`, `expired`, `unknown`
- `next_required_step`: `complete_step_up`, `verify_current_phone`, `verify_new_phone`, `support_review`, `reauthenticate`, `none`
- `expires_at`: RFC3339 timestamp nullable
- `cooldown_until`: RFC3339 timestamp nullable
- `reauthentication_required`: boolean

`OtpVerificationRequestV1`:
- `otp_challenge_id`: UUID
- `otp_code`: string, 4 to 10 characters, write-only, never logged or echoed

`CurrentPhoneUnreachableRequestV1`:
- `reason_code`: `lost_device`, `number_disconnected`, `sim_unavailable`, `travelling`, `provider_terminal_failure`, `attempts_exhausted`, `other`
- `customer_note`: string nullable, max 500 characters, stored only when V2-052 support evidence retention allows it; otherwise discarded after redacted audit

`PhoneChangeRecoveryCaseRequestV1`:
- `completed_request_id`: UUID
- `reported_channel`: `old_phone_notification`, `current_phone_notification`, `authenticated_user`, `support`
- `reason_code`: `unauthorized_change`, `mistaken_change`, `lost_new_phone`, `support_initiated_review`
- `contact_phone`: string nullable, accepted only for contact-back and not activated

`SupportPhoneChangeOverrideRequestV1`:
- `phone_change_request_id`: UUID
- `support_case_id`: UUID
- `evidence_ref`: string
- `reason_code`: `current_phone_unreachable`, `provider_terminal_unreachable`, `accessibility_exception`, `security_review`
- V2-026 requester proof is carried through the protected route/shared guard; this payload must not contain raw Kratos IDs, raw tokens, or local step-up JTI authority.

`SupportDecisionRequestV1`:
- `support_case_id`: UUID
- `reason_code`: string from the route-specific allowlist
- `auth_two_person_approval_id`: UUID nullable; required for approve, detach, restore, and other high-risk support decisions
- `auth_support_recovery_case_id`: UUID nullable; required when a completed-change recovery needs V2-026 support recovery risk unlock
- `decision`: `approve`, `deny`, `detach`, `restore`, `close_no_action`
- `target_restore_phone_otp_challenge_id`: UUID nullable
- V2-026 approver proof is supplied through `two_person_approve` and consumed by the shared guard; this payload must not contain raw Kratos IDs, raw tokens, or local step-up JTI authority.

## Problem codes

| HTTP | Code | Applies to | Behavior |
| --- | --- | --- | --- |
| 400 | `invalid_phone` | start | No request is created; response includes only field name and generic validation text. |
| 400 | `unsupported_country_or_policy` | start | No request is created; no account or tenant ownership detail is exposed. |
| 401 | `authentication_required` | all customer routes | No phone-security state is returned. |
| 428 | `step_up_required` | start | Proof is missing; includes `target_material_hash`, `target_nonce`, `masked_new_phone`, and `expires_at`, but not `new_phone_hash`. |
| 403 | `step_up_target_mismatch` | start | Proof is rejected and single-use proof remains consumed according to V2-026 policy. |
| 403 | `support_gate_disabled` | support/recovery/evidence | Request fails closed; customer receives generic support-unavailable status. |
| 403 | `support_approval_runtime_unavailable` | support override/recycled detach/recovery restore | V2-026 `auth_two_person_approval`, `auth_support_recovery_case`, or shared guard runtime is deferred, unavailable, disabled, or not enforcing; no downstream mutation occurs. |
| 403 | `retention_gate_missing` | evidence/full reveal | Evidence upload or reveal is denied. |
| 404 | `request_not_found` | request routes | Used for missing, unauthorized, cross-tenant, or non-owner requests. |
| 409 | `phone_alias_conflict` | start/recovery | Generic conflict; never identifies the other account. |
| 409 | `invalid_state` | verify/cancel/admin | No transition occurs. |
| 409 | `current_phone_unverified` | commit path | New phone remains inactive; next step is current OTP or support review. |
| 409 | `idempotency.key_reuse` | mutating routes | Original operation is not replayed and handler logic is not reached. |
| 410 | `request_expired` | request routes | Pending OTP challenges are invalidated. |
| 422 | `otp_invalid` | OTP routes | Attempts increment in V2-026; code is not logged. |
| 423 | `cooldown_active` | start | Includes `cooldown_until`. |
| 423 | `otp_attempts_exhausted` | OTP routes | Current-phone path becomes non-self-service for this request. |
| 429 | `frequency_cap_exceeded` | start/OTP | Includes retry-after seconds and redacted rate-limit bucket. |
| 500 | `phone_security_privacy_violation` | all | Any raw-phone leak detector hit fails closed and pages SRE/security. |

## Customer phone-change routes

`POST /v1/users/me/phone-change-requests`

Purpose: Preflight or create a phone-change request.

Requires:
- authenticated user
- `StartPhoneChangeRequestV1`
- `Idempotency-Key`
- fresh V2-026 proof over `PhoneChangeStepUpTargetV1` for create retry

Response:
- 428 `step_up_required` with `target_material_hash`, `target_nonce`, `masked_new_phone`, and `expires_at` when proof is absent
- 201 `PhoneChangeRequestSummaryV1` when a request is created
- 200 original `PhoneChangeRequestSummaryV1` on idempotent replay

`POST /v1/users/me/phone-change-requests/{request_id}/verify-current`

Purpose: Verify current phone OTP for self-service proof.

Requires:
- owner authorization
- active request
- `OtpVerificationRequestV1`
- `Idempotency-Key`

Response:
- 200 `PhoneChangeRequestSummaryV1`
- Status becomes `old_verified` if new phone is not verified, or `ready_to_commit` then `completed` if new phone is already verified and commit succeeds.

`POST /v1/users/me/phone-change-requests/{request_id}/verify-new`

Purpose: Verify new phone OTP. This route may run before current-phone proof but cannot activate the alias by itself.

Requires:
- owner authorization
- active request
- `OtpVerificationRequestV1`
- `Idempotency-Key`

Response:
- 200 `PhoneChangeRequestSummaryV1`
- Status becomes `new_verified` when current proof or linked V2-026 support approval is absent.
- Status becomes `ready_to_commit` then `completed` when current proof or linked V2-026 support approval is present and commit succeeds.

`POST /v1/users/me/phone-change-requests/{request_id}/current-phone-unreachable`

Purpose: Deterministically leave self-service and route to support review when current phone cannot be verified.

Requires:
- owner authorization
- active request
- `CurrentPhoneUnreachableRequestV1`
- `Idempotency-Key`

Response:
- 200 `PhoneChangeRequestSummaryV1` with `support_review_required` when support gates are enabled and V2-026 support approval runtime is available for later guarded completion
- 403 `support_gate_disabled` with generic status when support gates or V2-026 support approval runtime are disabled or unavailable

`POST /v1/users/me/phone-change-requests/{request_id}/cancel`

Purpose: Cancel active request.

Requires:
- owner authorization
- `Idempotency-Key`

Response:
- 200 `PhoneChangeRequestSummaryV1` with `cancelled`

`GET /v1/users/me/phone-change-requests/current`

Purpose: Return current active request state, if any.

Response:
- 200 `PhoneChangeRequestSummaryV1` or 204 when none exists

`POST /v1/users/me/phone-change-recovery-cases`

Purpose: Open a dispute for a completed mistaken or unauthorized phone change.

Requires:
- authenticated user, restricted recovery context, or signed notification recovery token
- `PhoneChangeRecoveryCaseRequestV1`
- `Idempotency-Key`

Response:
- 202 generic recovery status; high-risk mutations are frozen immediately
- 403 `support_gate_disabled` when support recovery is disabled, while freeze/session-review still occurs

## Recycled-number review routes

`GET /v1/auth/recycled-number-review/status`

Purpose: Show generic restricted review status.

Requires:
- V2-026 restricted review context

Response:
- 200 object with `status`, `allowed_next_actions`, `expires_at`, and generic `message_key`
- Never returns account id, user id, phone history, risk reasons, or owner details.

`POST /v1/auth/recycled-number-review/verify-current-phone`

Purpose: Verify proof requested by review flow.

Requires:
- restricted review context
- `OtpVerificationRequestV1`
- `Idempotency-Key`

Response:
- 200 generic status update

`POST /v1/auth/recycled-number-review/evidence`

Purpose: Submit evidence only when support evidence gate is enabled.

Requires:
- restricted review context
- support evidence feature enabled
- V2-052 retention approval
- `Idempotency-Key`

Response:
- 202 accepted evidence reference or 403 `retention_gate_missing`

## Admin/support routes

`GET /v1/admin/users/{user_id}/phone-security`

Purpose: Show masked phone-security state.

Requires:
- `support.phone_security.read`
- case scope unless the route is used for a security incident queue

Response:
- 200 masked active phone, masked phone history, active requests, recovery cases, review state, and redacted risk summary

`POST /v1/admin/users/{user_id}/phone-change-overrides`

Purpose: Create a phone-change support case envelope for an active request and request the linked V2-026 `auth_two_person_approval`.

Requires:
- `support.phone_change.override.request`
- `SupportPhoneChangeOverrideRequestV1`
- V2-026 protected-route shared guard for requester proof and registry target binding
- V2-026 `auth_two_person_approval` runtime enabled and enforcing
- `Idempotency-Key`

Response:
- 202 support envelope with `auth_two_person_approval_id` and mirrored approval state `pending_approval`
- 403 `support_approval_runtime_unavailable` when V2-026 approval runtime is deferred, unavailable, disabled, or not enforcing

`POST /v1/admin/phone-change-overrides/{override_id}/approve`

Purpose: Consume the linked V2-026 approval result for a support override. This route does not approve locally; approval authority is V2-026 `auth_two_person_approval`.

Requires:
- `support.phone_change.override.approve`
- `SupportDecisionRequestV1`
- linked `auth_two_person_approval_id`
- V2-026 `two_person_approve` completed by the second actor
- V2-026 shared guard consumption; distinct actor, Zapna-local session, device, proof, target, registry, and capability checks are enforced by V2-026
- `Idempotency-Key`

Response:
- 200 support envelope `ready_for_domain_consume` or phone-change request status update
- 403 `support_approval_runtime_unavailable` when V2-026 approval runtime is deferred, unavailable, disabled, or not enforcing
- 409 `invalid_state` when the linked V2-026 approval is not approved/consumable for this target

`POST /v1/admin/phone-change-overrides/{override_id}/deny`

Purpose: Mirror a linked V2-026 rejected, cancelled, or expired approval and close the support envelope without mutating the phone alias.

Requires:
- `support.phone_change.override.approve`
- `SupportDecisionRequestV1`
- linked `auth_two_person_approval_id` when a V2-026 approval was requested
- reason code
- `Idempotency-Key`

Response:
- 200 support envelope `closed` with V2-026 approval state mirror; no phone-change completion occurs

`POST /v1/admin/recycled-number-reviews/{review_id}/decide`

Purpose: Decide recycled-number review.

Requires:
- `support.phone_recycle.decide`
- `SupportDecisionRequestV1`
- linked V2-026 `auth_two_person_approval_id` and shared guard consumption for detach or high-risk decisions
- V2-026 approval runtime enabled and enforcing for any phone-risk override that changes alias state
- `Idempotency-Key`

Response:
- 200 review status; customer-visible status remains generic
- 403 `support_approval_runtime_unavailable` when V2-026 approval runtime is deferred, unavailable, disabled, or not enforcing for a required decision

`POST /v1/admin/phone-change-recovery-cases/{case_id}/decide`

Purpose: Restore a previous phone alias, deny recovery, or keep the account frozen after a completed-change dispute.

Requires:
- `support.phone_change.recovery.decide`
- V2-030/V2-042 support gate
- V2-052 retention/sealed audit gate when evidence or full-phone data is used
- `SupportDecisionRequestV1`
- linked V2-026 `auth_two_person_approval_id` consumed through the shared guard for restore/high-risk decisions
- linked V2-026 `auth_support_recovery_case_id` executed when risk unlock is required before domain recovery
- OTP verification of the alias being restored before `approved_restore`
- `Idempotency-Key`

Response:
- 200 recovery case status; any restored phone activation emits recovery and phone-change events and revokes sessions
- 403 `support_approval_runtime_unavailable` when V2-026 approval or support-recovery runtime is deferred, unavailable, disabled, or not enforcing for the requested recovery

`POST /v1/admin/phone-security/{user_id}/full-reveal`

Purpose: Reveal full phone only when V2-052 sealed audit gate is enabled.

Requires:
- `support.phone_security.full_reveal`
- V2-026 staff proof for the registered full-reveal action
- case id
- reason code
- `Idempotency-Key`

Response:
- 200 sealed reveal token or 403 `retention_gate_missing`

# State machines

## Phone change request

States:
- `started`
- `old_verified`
- `new_verified`
- `ready_to_commit`
- `completed`
- `cancelled`
- `expired`
- `support_review_required`
- `denied`

Transitions:
- `started` to `old_verified` after current phone OTP succeeds before new phone OTP.
- `started` to `new_verified` after new phone OTP succeeds before current phone proof or linked V2-026 support approval. The old alias remains active and no session is revoked.
- `started` to `support_review_required` when `current_phone_reachability_state` is `user_declared_unreachable`, `provider_terminal_unreachable`, `attempts_exhausted`, or `expired`, and support path is enabled.
- `started` to `denied` when current phone is unreachable and support path is disabled.
- `support_review_required` to `new_verified` after new phone OTP succeeds before linked V2-026 support approval.
- `support_review_required` to `ready_to_commit` after linked V2-026 `auth_two_person_approval` is consumed through the shared guard when new phone OTP is already verified.
- `new_verified` to `ready_to_commit` after current phone OTP succeeds or after linked V2-026 `auth_two_person_approval` is consumed through the shared guard.
- `old_verified` to `ready_to_commit` after new phone OTP succeeds.
- `ready_to_commit` to `completed` after atomic alias replacement, phone history write, recovery-dispute notification intent creation, outbox write, and adapter-mediated Kratos revocation/reauthentication scheduling.
- Any nonterminal state to `cancelled` by owner before completion.
- Any nonterminal state to `expired` after expiry.
- Support can move `support_review_required` to `denied`.

Invalid transitions:
- `started` to `completed`.
- `new_verified` to `completed` without current phone proof or linked V2-026 support approval consumed through the shared guard.
- `support_review_required` to `completed` without new phone OTP.
- Any completed, cancelled, expired, or denied request to active.
- Any support-driven activation without OTP proof for the alias being activated.
- Any support-driven transition that uses a local approval/proof field instead of linked V2-026 `auth_two_person_approval` shared-guard consumption.

## Recycled-number review

States:
- `opened`
- `restricted_review`
- `needs_evidence`
- `approved_detach`
- `denied`
- `closed_no_action`
- `expired`

Transitions:
- `opened` to `restricted_review` when user receives restricted context.
- `restricted_review` to `needs_evidence` when support evidence is required and enabled.
- `needs_evidence` to `approved_detach` after linked V2-026 `auth_two_person_approval` is consumed through the shared guard for the detach decision.
- `opened` or `restricted_review` to `closed_no_action` if risk is cleared.
- Any nonterminal state to `denied` after support denial.
- Any nonterminal state to `expired` after review expiry.

Invalid transitions:
- Any state to normal login session without guard clearance.
- Any support decision without required capabilities and evidence.
- Any detach or high-risk decision while the linked V2-026 approval/runtime path is deferred, unavailable, disabled, or not enforcing.

## Completed-change recovery case

States:
- `opened`
- `frozen`
- `evidence_required`
- `approved_restore`
- `denied`
- `closed_no_action`
- `expired`

Transitions:
- `opened` to `frozen` immediately after a customer, restricted recovery context, signed notification token, or support actor opens a dispute.
- `frozen` to `evidence_required` when support recovery gates are enabled and evidence is needed.
- `evidence_required` to `approved_restore` after linked V2-026 `auth_two_person_approval` is consumed through the shared guard, V2-026 `auth_support_recovery_case` is executed when risk unlock is required, evidence is valid, reason code is present, and OTP proof for the alias being restored succeeds.
- `frozen` or `evidence_required` to `denied` after support denial.
- `frozen` or `evidence_required` to `closed_no_action` when the dispute is withdrawn or support determines no account change is required.
- Any nonterminal state to `expired` after the support SLA window or evidence TTL expires.

Invalid transitions:
- Any state to `approved_restore` without OTP proof for the restored alias.
- Any state to `approved_restore` while V2-030/V2-042 support gates are disabled.
- Any state to `approved_restore` using full-phone evidence while V2-052 sealed audit and retention gates are disabled.
- Any state to `approved_restore` while V2-026 `auth_two_person_approval`, `auth_support_recovery_case`, or shared guard runtime is deferred, unavailable, disabled, or not enforcing.

# Background jobs

## `phone_change_request_expirer`

Runs periodically to expire stale requests, invalidate related OTP challenges, and emit cancellation or expiry events.

## `phone_change_session_revoker`

Consumes completion and recovery events, requests Kratos session revocation/reauthentication through `ZapnaAuthAdapter` or the approved Kratos admin path, and records observed outcomes. Must be idempotent, must not implement local refresh/session authority, and must emit `auth.session_revoked_for_phone_change.v1`.

## `phone_change_notification_dispatch`

Creates V2-011 notification intents and monitors delivery state. It must not call providers directly.

## `recycled_review_expirer`

Expires restricted review contexts and stale reviews.

## `phone_change_recovery_case_expirer`

Expires stale recovery cases, keeps high-risk mutation freeze active only when an incident case remains open, emits `phone_change.recovery_case_expired.v1`, and sends a generic notification-intent update where V2-011 gates allow.

## `phone_recycle_passive_sweep`

Disabled by default. When disabled, it must not query providers, emit customer-impacting decisions, detach aliases, or open reviews. When approved, it requires dry-run, privacy approval, provider credentials, cost guard, and rollback. Runtime caps must default to zero provider lookups while disabled; after approval they must hard-stop at the lower of the approved artifact limit, 500 lookups per tenant per day, or 5,000 lookups globally per day. The job aborts and pages SRE at 80 percent of approved daily budget and hard-stops at 100 percent.

## `phone_history_retention_pruner`

Prunes or anonymizes phone history according to V2-052 retention classes and TTLs.

# Permissions matrix

| Actor | Action | Capability | Step-up | Notes |
| --- | --- | --- | --- | --- |
| Customer | Start phone change | `customer.phone_change.start` | Required | Target-bound to requested new phone hash. |
| Customer | Cancel phone change | `customer.phone_change.cancel` | Not required unless risk engine escalates | Owner only. |
| Customer | View current request | `customer.phone_change.start` or owner read | Not required | Masked values only. |
| Customer | Declare current phone unreachable | `customer.phone_change.start` | Not required after request creation unless risk escalates | Moves out of self-service; cannot complete the change. |
| Customer | Open completed-change recovery case | `customer.phone_change.recovery.open` | Restricted recovery token or authenticated context | Freezes high-risk mutations; generic status only. |
| Restricted user | View recycled review status | `customer.phone_recycle.review_status` | Restricted context | No account data. |
| Support | Read masked phone security | `support.phone_security.read` | Risk-based | Masked by default. |
| Support | Request override | `support.phone_change.override.request` | V2-026 shared guard requester proof | Creates envelope and linked `auth_two_person_approval`; requires case, evidence, reason. |
| Support approver | Consume override approval | `support.phone_change.override.approve` | V2-026 shared guard approval consume | V2-026 enforces distinct actor/session/device; V2-055 consumes linked approval only. |
| Support approver | Decide recovery case | `support.phone_change.recovery.decide` | V2-026 shared guard approval consume | Requires linked approval/recovery refs, evidence, reason, and OTP for restored alias. |
| Support | Decide recycled review | `support.phone_recycle.decide` | V2-026 shared guard for high-risk decisions | Detach requires linked `auth_two_person_approval`. |
| Support | Reveal full phone | `support.phone_security.full_reveal` | Required | Requires V2-052 sealed audit gate. |
| System | Migrate or detach aliases | `system.phone_change.migrate` | N/A | Worker identity only. |
| System | Passive sweep | `system.phone_recycle.passive_sweep` | N/A | Disabled until approved. |
| System | Expire recovery cases | `system.phone_change.recovery.expire` | N/A | Worker identity only. |

# Security/privacy

1. Phone possession alone is not identity proof.
2. Access-token-only phone change is denied.
3. New phone OTP is always required.
4. Current phone OTP is required for self-service where reachable.
5. Support override cannot skip new-phone OTP.
6. Kratos session revocation/reauthentication is requested through `ZapnaAuthAdapter` after successful change, with local Zapna device/risk locks applied when required.
7. Raw phone numbers are encrypted in domain storage and excluded from general logs, metrics, support notes, and general audit.
8. Old-phone evidence in general audit is hash-only.
9. Full-phone reveal requires separate capability, fresh step-up, case id, reason code, and sealed audit.
10. Recycled-number guard denies normal session issuance for high-risk cases.
11. Restricted review contexts expose no account data and grant no normal Kratos session/refresh capability.
12. No account merge by phone alone.
13. Provider payloads are redacted unless a V2-052 retention class explicitly allows storage.
14. Notifications to disputed or old phones use generic text.
15. Feature flags must be audited and environment-scoped.
16. Step-up proof target material for start is exactly `phone_change.start.v1`, `tenant_id`, `user_id`, `new_phone_hash`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `target_nonce`, and `expires_at`.
17. Step-up proof is single-use and must fail closed if V2-026 cannot validate target binding, freshness, device/session binding, or proof consumption.
18. Completed-change recovery cannot restore or activate a phone alias without OTP proof for the alias being restored.
19. Raw phone numbers are prohibited in analytics dimensions, event payloads, idempotency keys, feature-flag names, support notes, and problem responses.

# Audit logs, retention, and notifications

Audit producer: V2-055 service and V2-055 system workers. Audit consumers: V2-052 sealed audit, V2-030/V2-042 support case timeline, V2-043 risk engine, security monitoring, and privacy review exports where allowed.

General audit records must include `audit_id`, `tenant_id`, `actor_type`, `actor_id` where permitted, `subject_user_id`, `request_id` or `review_id`, `action`, `result`, `reason_code`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `step_up_proof_id` where applicable for customer phone-change proof, `auth_two_person_approval_id` where support approval is involved, `auth_support_recovery_case_id` where support recovery risk unlock is involved, `phone_hash_prefix` or full service-only phone hash according to V2-052 safe-field rules, `created_at`, and `privacy_class`. General audit must never include raw phone, OTP code, raw Kratos identifiers, raw tokens, or local step-up JTI values.

Sealed audit records are required for full-phone reveal, evidence access, V2-026-backed support override consumption, recovery restore, recycled-number detach, passive sweep approval, and any manual migration correction. Sealed audit access requires V2-052 gate evidence, case id, reason code, V2-026 proof/approval reference where applicable, and immutable append-only storage.

Retention defaults until V2-052 approval:
- `phone_change_request`: 180 days hash-only after terminal state; encrypted proposed phone pruned within 30 days of terminal state unless legal hold applies.
- `phone_history`: hash retained 400 days for abuse/recovery; encrypted raw phone disabled or pruned unless V2-052 approves retention.
- `phone_security_signal`: expires at source TTL, maximum 90 days for non-legal-hold internal signals.
- `phone_change_recovery_case`: hash-only case metadata retained 400 days; evidence references disabled until V2-052 approval.
- Proof challenge details: owned by Kratos proof flow plus V2-026 policy; V2-011 owns provider dispatch records. V2-055 stores only challenge/proof references and derived verification timestamps.

Notification producer: V2-055 creates `notification.phone_change_intent.v1`; V2-011 owns template rendering, consent/quiet-hours handling where applicable, provider dispatch, webhooks, DLQ, and delivery audit. Notification consumers: customer channels, support case timeline, analytics counters, and security monitoring.

Notification privacy rules:
- Old-phone OTP intent may include only purpose text and OTP channel metadata owned by V2-011.
- New-phone OTP intent may include only purpose text and OTP channel metadata owned by V2-011.
- Staged, completed, cancellation, recovery, and review notifications must not include raw old and new phone values together.
- Disputed-phone, recycled-review, and recovery notifications must use generic text and must not expose account id, user name, order history, merchant data, prior owner details, or risk reasons.
- Signed notification recovery tokens are single-use, expire after 24 hours, bind to `completed_request_id`, and open only a generic recovery case.

Abuse controls:
- OTP send limits are 3 sends per hour per phone hash and 6 sends per day per user.
- Phone-change start limits are 3 per user per 24 hours, 5 per user per rolling 7 days, and 3 per `new_phone_hash` per tenant per 24 hours.
- Completed-change cooldown is 24 hours per user.
- Sensitive-action freeze lasts while a request is active and for 24 hours after completion, cancellation due abuse, support denial, or recovery-case opening.
- Any detected raw-phone leak, unauthorized completed change, or support two-person bypass is a security incident and blocks rollout promotion.

# Failure modes

## OTP provider unavailable

Behavior:
- Do not bypass OTP.
- Show retryable generic error.
- Keep request active until expiry.
- Emit provider failure metric through V2-011.

## Current phone unreachable

Behavior:
- Classify the request as `user_declared_unreachable`, `provider_terminal_unreachable`, `attempts_exhausted`, or `expired`.
- Deny self-service completion unless `current_phone_verified_at` already exists.
- Move to `support_review_required` only if support gate is enabled; otherwise move to non-completable generic support-unavailable status.
- Do not reveal whether another user owns the proposed number.

## New phone OTP fails

Behavior:
- Increment attempt count.
- Lock challenge after max attempts.
- Keep old phone active.

## Alias conflict

Behavior:
- Return generic conflict response.
- Do not identify existing account.
- Open internal risk signal if appropriate.

## Kratos revocation worker delayed

Behavior:
- Completion event remains in outbox.
- Sensitive-action freeze remains active until `ZapnaAuthAdapter` observes Kratos revocation/reauthentication success or compensating local device/risk locks are applied.
- Alert if adapter-mediated revocation observation exceeds SLO.

## Support approval attempted by same actor

Behavior:
- Deny approval.
- Emit audit event.
- Keep request pending or denied according to case state.

## Retention gate missing

Behavior:
- Disable evidence upload and full reveal.
- Use hash-only audit path.

## Passive sweep accidentally enabled without provider gate

Behavior:
- Job must fail closed before provider call.
- Emit configuration violation alert.

## Completed phone change disputed

Behavior:
- Open `phone_change_recovery_case` and freeze high-risk mutations.
- Request Kratos revocation/reauthentication through `ZapnaAuthAdapter` or keep local device/risk locks active until security review decides.
- Send generic notification intents to old and current phone channels where V2-011 gates allow.
- If support and retention gates are enabled, route to two-person support review.
- If gates are disabled, preserve hash-only audit evidence and return generic escalation status without restoring a phone alias.

# Edge cases

1. User starts multiple requests: only one active request is allowed; idempotent retry returns the existing request.
2. User enters current phone as new phone: reject as no-op.
3. User changes phone during active delivery: V2-038 invalidates sensitive delivery OTP or contact flows.
4. Old phone receives completion notice after change: use generic content and do not include new phone.
5. New phone belongs to another active user: reject with generic conflict.
6. Phone number was recently detached: apply cooldown and risk check before reuse.
7. User tries login with recycled number: restricted review only, no account data.
8. OTP verified after request expiry: deny and require new request.
9. Support case evidence expires: deny or request new evidence.
10. Feature flag rollback during active request: existing requests pause or expire; no partial commit.
11. Tenant migration imports duplicate active phones: migration blocks duplicates and emits `phone_change.migration_blocked.v1`.
12. User requests account merge based on phone: deny and route to future account-merge policy if it exists.
13. New phone OTP is verified before current phone proof: request enters `new_verified`, old alias stays active, and completion remains blocked.
14. Recovery case tries to restore old phone without OTP proof: deny restore and keep recovery case open or denied by support decision.

# UI/UX contract if applicable

Customer UI:
- Show masked current phone.
- Ask for new phone in local-friendly input, normalize it through a libphonenumber-compatible parser, and store the canonical E.164 value where the parser can emit one.
- Explain that proposed phone submission is followed by step-up and that current phone verification is required for self-service completion.
- Show OTP entry for current phone and new phone as separate steps.
- Show cooldown and retry states without exposing risk scores.
- Provide "I cannot access this phone" only after request creation; selecting it must show generic support availability and must not imply approval.
- Show completed-change dispute entry point from the reauthentication screen and notification deep links using generic text.
- After completion, require sign-in again.

Restricted review UI:
- Show generic review status.
- Do not show prior account owner, account details, old phone history, or risk reasons.
- Provide support contact path only if support gate is enabled.

Support UI:
- Mask phone values by default.
- Show risk summary and evidence references without raw provider payloads.
- Require reason codes for override, denial, detach, and full reveal.
- Make second approval explicit.
- Disable approval controls when actor/session/device separation is not satisfied.
- Show recovery cases separately from active phone-change requests.
- Disable restore controls unless support gates, retention gates, two-person approval, and OTP proof for the restored alias are satisfied.

# Observability, analytics, and event contracts

Dashboard owner: Identity/Security engineering. Consumers: SRE, Security, Support Ops, Privacy, V2-043 risk, V2-011 notifications, V2-051 event registry, and product analytics. All dashboards must use privacy-safe aggregates and must not expose raw phone, OTP code, full phone hash, account owner details for conflicts, or support evidence content.

Metric dimensions allowed for every metric: `environment`, `tenant_id` or tenant cohort, `route_id`, `status`, `reason_code`, `risk_band`, `feature_flag_state`, `support_gate_state`, `provider_adapter` when owned by V2-011, and `privacy_class`. `user_id`, raw phone, OTP code, provider payload, and full phone hash are prohibited dimensions. Phone-hash bucketing for abuse monitoring is service-only and may not be exported to general analytics.

Metrics:

| Metric | Producer | Required dimensions | Privacy class | Promotion/alert use |
| --- | --- | --- | --- | --- |
| `phone_change_requests_started_total` | V2-055 API | `tenant_id`, `status`, `reason_code`, `feature_flag_state` | aggregate_safe | Drop-off and cap monitoring. |
| `phone_change_step_up_required_total` | V2-055 API | `tenant_id`, `status`, `reason_code` | aggregate_safe | Detect target-binding failures. |
| `phone_change_otp_verifications_total` | V2-055 API from V2-026 result | `tenant_id`, `otp_kind`, `status`, `reason_code` | aggregate_safe | OTP abuse and provider health. |
| `phone_change_requests_completed_total` | V2-055 API | `tenant_id`, `path`, `support_gate_state` | aggregate_safe | Rollout promotion. |
| `phone_change_requests_cancelled_total` | V2-055 API/worker | `tenant_id`, `reason_code` | aggregate_safe | UX and abuse monitoring. |
| `phone_change_recovery_cases_opened_total` | V2-055 API/support | `tenant_id`, `reported_channel`, `reason_code`, `support_gate_state` | aggregate_safe | Unauthorized/mistaken change monitoring. |
| `phone_change_session_revocation_lag_seconds` | V2-055 worker | `tenant_id`, `path`, `status` | aggregate_safe | SLO and incident alerting. |
| `phone_change_notification_intents_total` | V2-055 worker | `tenant_id`, `template_key`, `recipient_role`, `status` | aggregate_safe | V2-011 dispatch tracking. |
| `phone_recycle_guard_triggered_total` | V2-055 auth guard | `tenant_id`, `risk_band`, `reason_code`, `shadow_or_enforced` | aggregate_safe | False-positive and abuse monitoring. |
| `phone_recycle_reviews_decided_total` | V2-055 support API | `tenant_id`, `decision`, `risk_band`, `support_gate_state` | aggregate_safe | Support load and accuracy. |
| `phone_security_sensitive_action_blocks_total` | V2-055/V2-026 integration | `tenant_id`, `block_reason`, `path` | aggregate_safe | Freeze effectiveness. |
| `phone_change_migration_failures_total` | V2-055 migration | `tenant_id`, `reason_code` | aggregate_safe | Migration abort. |
| `phone_change_migration_duration_seconds` | V2-055 migration | `tenant_id`, `status` | aggregate_safe | Migration health. |
| `phone_recycle_passive_sweep_provider_lookups_total` | V2-055 worker | `tenant_id`, `provider_adapter`, `dry_run`, `approval_artifact_id` | restricted_ops | Cost guard and privacy audit. |

Logs:
- Structured, redacted, no raw phone numbers.
- Include request id, tenant id, user id where permitted, status, risk band, reason code, idempotency-key hash, step-up proof id, and event id.
- Logs must classify each record as `public_safe`, `internal_safe`, `restricted_ops`, or `sealed_audit`.
- Any raw phone pattern detected in general logs increments the raw-phone-leak alert and fails the request path closed.

Event envelope for every event:
- `event_id`: UUID
- `event_name`: string
- `event_version`: integer
- `producer`: constant `v2_055_phone_security`
- `occurred_at`: RFC3339 timestamp
- `tenant_id`: UUID
- `aggregate_type`: `phone_change_request`, `recycled_number_review`, `phone_change_recovery_case`, `user_phone_alias`, or `phone_change_support_case_envelope`
- `aggregate_id`: UUID
- `actor_type`: `customer`, `restricted_user`, `support`, `system`
- `actor_id`: UUID nullable and redacted where not permitted
- `correlation_id`: UUID
- `causation_id`: UUID nullable
- `idempotency_record_scope`: string nullable
- `idempotency_record_ref_hash`: string nullable
- `schema_version`: string
- `privacy_class`: `aggregate_safe`, `restricted_ops`, or `sealed_audit`
- `redaction_version`: string

Event replay behavior:
- V2-055 writes events through an outbox in the same transaction as state changes.
- V2-051 owns schema registration, replay, and dead-letter behavior.
- Consumers must treat events as at-least-once and idempotent on `event_id` plus `aggregate_id`.
- Events with unknown schema version must be rejected to DLQ without applying side effects.
- No event payload may contain raw phone, OTP code, provider raw payload, support evidence content, or both old and new masked values unless explicitly listed below.

Events:

| Event | Producer | Consumers | Payload fields | Privacy |
| --- | --- | --- | --- | --- |
| `phone_change.request_started.v1` | V2-055 API | audit, analytics, notification worker, risk | `request_id`, `old_alias_id`, `new_phone_hash`, `status`, `expires_at`, `cooldown_until`, `step_up_target_hash` | restricted_ops |
| `phone_change.old_otp_verified.v1` | V2-055 API | audit, analytics, commit worker | `request_id`, `otp_challenge_id`, `current_phone_reachability_state`, `verified_at` | restricted_ops |
| `phone_change.new_otp_verified.v1` | V2-055 API | audit, analytics, commit worker | `request_id`, `otp_challenge_id`, `status`, `verified_at` | restricted_ops |
| `phone_change.staged.v1` | V2-055 API | audit, session revoker, notification worker | `request_id`, `old_alias_id`, `status`, `ready_at` | restricted_ops |
| `phone_change.completed.v1` | V2-055 API | auth/session, audit, notifications, analytics, risk | `request_id`, `old_alias_id`, `new_alias_id`, `completed_at`, `cooldown_until`, `recovery_token_issued` | restricted_ops |
| `phone_change.cancelled.v1` | V2-055 API/worker | audit, notifications, analytics | `request_id`, `cancelled_by`, `reason_code`, `cancelled_at` | aggregate_safe |
| `phone_change.expired.v1` | V2-055 worker | audit, analytics | `request_id`, `expired_at`, `last_status` | aggregate_safe |
| `phone_change.recovery_case_opened.v1` | V2-055 API/support | audit, support, auth/session, notifications, security | `case_id`, `completed_request_id`, `reported_channel`, `reason_code`, `freeze_applied`, `opened_at` | restricted_ops |
| `phone_change.recovery_case_decided.v1` | V2-055 support API | audit, support, auth/session, notifications, analytics | `case_id`, `decision`, `reason_code`, `auth_two_person_approval_id`, `auth_support_recovery_case_id` nullable, `restore_alias_id` nullable, `decided_at` | restricted_ops |
| `phone_change.recovery_case_expired.v1` | V2-055 worker | audit, support, analytics | `case_id`, `expired_at`, `last_status` | aggregate_safe |
| `auth.session_revoked_for_phone_change.v1` | V2-055 worker/V2-026 | auth/session, audit, security | `request_id` or `case_id`, `revocation_batch_id`, `revoked_session_count`, `revocation_completed_at`, `lag_seconds` | restricted_ops |
| `phone_recycle.guard_triggered.v1` | V2-055 auth guard | auth/session, risk, audit, analytics | `review_id`, `phone_hash`, `risk_band`, `reason_codes`, `shadow_or_enforced`, `restricted_context_issued` | restricted_ops |
| `phone_recycle.review_opened.v1` | V2-055 auth guard/support | support, audit, analytics | `review_id`, `risk_band`, `opened_at`, `expires_at` | restricted_ops |
| `phone_recycle.review_decided.v1` | V2-055 support API | support, audit, risk, analytics | `review_id`, `decision`, `reason_code`, `auth_two_person_approval_id`, `decided_at` | restricted_ops |
| `phone_recycle.phone_detached.v1` | V2-055 support API/system | auth/session, audit, risk, notifications | `review_id`, `alias_id`, `detached_at`, `reason_code` | restricted_ops |
| `phone_security.full_phone_revealed.v1` | V2-055 support API | sealed audit only | `sealed_audit_id`, `support_case_id`, `reason_code`, `revealed_to_actor_id`, `revealed_at` | sealed_audit |
| `phone_change.override_requested.v1` | V2-055 support API | support, audit, analytics | `support_case_envelope_id`, `request_id`, `support_case_id`, `auth_two_person_approval_id`, `reason_code`, `requested_at` | restricted_ops |
| `phone_change.override_consumed.v1` | V2-055 support API | support, audit, analytics, commit worker | `support_case_envelope_id`, `request_id`, `support_case_id`, `auth_two_person_approval_id`, `approval_state_mirror`, `consumed_at` | restricted_ops |
| `notification.phone_change_intent.v1` | V2-055 worker | V2-011, audit, analytics | `intent_id`, `template_key`, `recipient_role`, `channel_type`, `request_id` or `case_id`, `locale`, `expires_at` | aggregate_safe |
| `fraud.phone_security_signal.v1` | V2-055 guard/worker | V2-043, audit, security | `signal_id`, `signal_type`, `risk_band`, `source`, `observed_at`, `expires_at` | restricted_ops |
| `phone_change.migration_blocked.v1` | V2-055 migration | audit, SRE, analytics | `migration_id`, `tenant_id`, `reason_code`, `duplicate_count`, `blocked_at` | aggregate_safe |

Alert thresholds:
- Kratos revocation/reauthentication lag: page SRE/security if p95 `phone_change_session_revocation_lag_seconds` exceeds 60 seconds for 10 minutes, or any single adapter-mediated revocation request remains unobserved for more than 5 minutes.
- OTP abuse: alert security if `frequency_cap_exceeded` exceeds 5 percent of phone-change start or OTP attempts for 15 minutes, or one tenant sees more than 50 capped OTP attempts in 1 hour.
- Provider delivery failure: alert V2-011 owner and SRE if V2-011 reports phone-change OTP delivery failure above 10 percent for 15 minutes or above 20 percent for 5 minutes.
- Recycled guard trigger rate: alert security if enforced triggers exceed 2 percent of phone login/recovery attempts for 15 minutes, or if shadow-mode false positives exceed 0.5 percent during any rollout phase.
- Support override anomaly: alert Support Ops/security if one actor requests more than 5 phone-change override envelopes in 1 hour, any V2-026 same actor/session/device approval denial is observed, any envelope mutates without linked V2-026 approval consumption, or rejection/approval ratio changes by more than 3x from the 7-day baseline.
- Passive sweep misconfiguration: page SRE/privacy on any provider lookup while `phone_recycle_passive_sweep_enabled=false`, any lookup without approval artifact id, or daily lookup count reaching 80 percent of approved budget.
- Raw phone leakage: page security/privacy on any raw-phone detector hit in logs, metrics, events, support notes, or problem responses; rollout promotion is blocked until remediated.
- Completed-change recovery: alert security if more than 1 recovery case per 1,000 completed phone changes is opened in 24 hours, or any recovery case reason is `unauthorized_change`.
- Support load: alert Support Ops if phone-security queue p95 time to first action exceeds 2 business hours or p95 time to decision exceeds 1 business day.

# Testing plan

Contract tests:
- OpenAPI request and response schemas.
- Problem envelope and error codes.
- Generated clients compile.
- `StartPhoneChangeRequestV1`, `PhoneChangeRequestSummaryV1`, `PhoneChangeStepUpTargetV1`, support decision, V2-026 approval/recovery references, and recovery case schemas validate required/nullable fields exactly.
- Idempotency replay returns the original response for matching V2-004 canonical `request_hash` and V2-004 409 `idempotency.key_reuse` for a non-matching canonical hash.

Security tests:
- Access-token-only start denied.
- Missing step-up denied.
- Step-up target is created only after proposed phone normalization, and the target material contains `phone_change.start.v1`, `tenant_id`, `user_id`, `new_phone_hash`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `target_nonce`, and `expires_at`.
- Step-up for wrong target, wrong new phone hash, wrong idempotency record reference, expired nonce, reused proof, or different user/tenant is denied.
- Current phone OTP required for self-service.
- New phone OTP always required.
- New phone OTP before current proof moves to `new_verified` and does not activate the alias.
- OTP cannot be reused.
- OTP expiry and max attempts enforced.
- Adapter-mediated Kratos revocation/reauthentication request and observation after completion.
- Restricted review context cannot access account routes.
- V2-026 shared guard denies same actor/session/device approval, and V2-055 cannot complete support override, recycled detach, or recovery restore from local envelope fields.
- V2-055 support approval/recovery routes return `support_approval_runtime_unavailable` or remain disabled when V2-026 `auth_two_person_approval`, `auth_support_recovery_case`, or shared guard runtime is deferred, unavailable, disabled, or not enforcing.
- Completed-change recovery cannot restore a phone alias without OTP proof for the restored alias.
- Support-disabled recovery freezes high-risk actions but does not restore or activate any phone alias.

Data and RLS tests:
- Cross-tenant phone request read denied.
- Cross-tenant alias conflict does not leak account details.
- Active alias uniqueness enforced.
- Phone hashes and encrypted values are handled by service only.
- Raw phones absent from logs, metrics, events, and general audit.
- `phone_change_recovery_case` is tenant-scoped and cannot expose old/current phone ownership through customer APIs.

State-machine tests:
- Valid phone-change transitions.
- Invalid direct completion denied.
- Expiry and cancellation idempotent.
- Support override cannot skip new-phone OTP.
- `started -> new_verified -> ready_to_commit -> completed` succeeds only after current-phone proof or linked V2-026 `auth_two_person_approval` shared-guard consumption.
- `support_review_required -> new_verified -> ready_to_commit` succeeds only with linked V2-026 approval consumption and new-phone OTP.
- `new_verified -> completed` without current proof or linked V2-026 approval consumption is rejected.
- Completed-change recovery transitions require freeze before evidence review and reject `approved_restore` without support gates, linked V2-026 approval/recovery refs consumed or executed as required, or restored-alias OTP.

Reachability tests:
- Kratos proof flow plus V2-026 policy success sets `verified`; V2-011 dispatch acceptance alone never verifies the phone.
- User declaration sets `user_declared_unreachable` and prevents self-service completion.
- Terminal provider non-deliverable outcome sets `provider_terminal_unreachable` and routes only to support when enabled.
- OTP max attempts sets `attempts_exhausted` and prevents self-service completion.
- Challenge expiry sets `expired` and prevents self-service completion.
- `unknown` reachability fails closed and cannot commit.

Event and analytics tests:
- Every event listed in this spec validates against V2-051 schema with the common envelope.
- Outbox replay is idempotent for duplicate event delivery.
- Unknown event schema version routes to DLQ without side effects.
- Event payloads exclude raw phone, OTP code, provider raw payload, support evidence content, and forbidden old/new phone combinations.
- Metric labels contain only allowed dimensions and include `privacy_class`.
- Alert fixtures trigger at the exact thresholds listed in this spec.

Notification content tests:
- Old-phone and new-phone OTP notifications never include both raw phone values.
- Completion, staged, cancellation, recovery, and review notifications use generic text for old/disputed phones.
- Signed notification recovery token opens only a generic recovery case and expires after 24 hours.
- V2-055 emits only notification intents and never renders templates or calls providers directly.

Provider boundary tests:
- V2-055 never calls Twilio, MSG91, or other providers directly.
- V2-011 disabled provider gate returns controlled failure.
- Provider webhook and DLQ behavior covered in V2-011 staging.

Operational tests:
- Migration dry-run, rollback, and duplicate detection.
- Outbox replay idempotency.
- Feature flag rollback with active requests.
- Shadow-mode recycled guard false-positive review.
- Passive sweep disabled state performs zero provider lookups.
- Passive sweep aborts at 80 percent and hard-stops at 100 percent of approved daily budget.
- Rollback runbook expires or pauses active requests according to the exact flag state in this spec.

# Rollout plan

Rollout owner: Identity/Security engineering. Rollback owner: SRE on-call with Identity/Security engineering approver. Promotion approval requires Product, Security, Privacy, Support Ops, SRE, and the owning dependency for any gate being enabled.

Phases:

1. Contract-only landing: schema, RLS, routes, OpenAPI components, event schemas, metrics, dashboards, migrations, and flags land with `phone_change_flow_enabled=false`, `phone_change_support_override_enabled=false`, `phone_recycled_guard_enforce_high=false`, and `phone_recycle_passive_sweep_enabled=false`.
2. Staging fake-provider validation: enable `phone_change_flow_enabled=true` only in staging with fake/stub OTP. Required evidence: all tests in this spec pass, event replay test passes, raw-phone leak scan is zero, and adapter-mediated Kratos revocation/reauthentication observation p95 is at most 60 seconds.
3. Staging V2-011-provider validation: enable staging provider sends only after V2-011 evidence exists. Required evidence: OTP delivery success at least 95 percent for 200 staged attempts, provider failure below 10 percent for 24 hours, and no raw-phone leak.
4. Internal production cohort: maximum 25 internal users or 1 internal tenant, whichever is smaller, for 7 days. Required promotion evidence: zero unauthorized completed changes, zero raw-phone leaks, zero adapter-mediated Kratos revocation failures, p95 revocation observation lag at most 60 seconds, and support first-action p95 at most 2 business hours for any recovery/review case.
5. Limited customer cohort: 1 percent of eligible customers or 500 customers, whichever is smaller, for 7 days. Required promotion evidence: completion success at least 90 percent for reachable-current-phone attempts, OTP provider failure below 10 percent, recovery cases at most 1 per 1,000 completed changes unless security explains them, and no P0/P1 incidents.
6. Expanded customer cohort: 5 percent of eligible customers or 5,000 customers, whichever is smaller, for 7 days, then 25 percent for 7 additional days if thresholds hold.
7. General self-service availability: 100 percent only after phases 1 through 6 pass and all production gates for self-service are approved.
8. High-risk recycled guard enforcement: enable `phone_recycled_guard_enforce_high=true` only after V2-043 threshold decision, shadow-mode false positives below 0.5 percent for 14 days, support path readiness, and Security approval.
9. Support override: enable `phone_change_support_override_enabled=true` only after V2-030/V2-042, V2-052, and V2-026 gates pass, 20 successful support rehearsal cases complete through linked V2-026 `auth_two_person_approval` shared-guard consumption without bypass, and Support Ops signs staffing/SLA evidence.
10. Passive sweep: enable `phone_recycle_passive_sweep_enabled=true` only after the passive-sweep approval artifact names providers, markets, purpose, retention, cost cap, dry-run result, rollback owner, and privacy approval. Passive sweep starts in dry-run for 14 days and cannot detach aliases without a separate enforcement approval.

Promotion thresholds:
- Raw phone leak detector count is exactly zero.
- Unauthorized completed phone changes are exactly zero.
- Adapter-mediated Kratos revocation/reauthentication observation p95 is at most 60 seconds and no single revocation request remains unobserved for more than 5 minutes.
- OTP delivery failure is below 10 percent over 24 hours.
- Phone-change recovery cases are at most 1 per 1,000 completed changes unless every case is explained and approved by Security.
- Support phone-security queue p95 first action is at most 2 business hours and p95 decision is at most 1 business day.
- Shadow-mode recycled guard false positives are below 0.5 percent before enforcement.

Abort thresholds:
- Any raw-phone leak, OTP code leak, support evidence leak, unauthorized completed change, two-person support bypass, cross-tenant access, or adapter-mediated Kratos revocation observation failure over 5 minutes.
- OTP provider delivery failure at or above 20 percent for 5 minutes or 10 percent for 15 minutes.
- Recovery cases above 1 per 1,000 completed changes in 24 hours without Security approval.
- Passive sweep provider lookup without approval artifact or while disabled.
- Support queue p95 first action above 2 business hours during any phase where support recovery or recycled review is customer-visible.

Rollback runbook:
- Soft rollback: set `phone_change_flow_enabled=false`. New start preflights and creates are denied with generic unavailable status. Current status and cancel routes remain available.
- Active request handling during soft rollback: `started`, `old_verified`, `new_verified`, and `support_review_required` requests are paused for up to 30 minutes if no security incident exists; users can cancel. If the flag remains disabled after 30 minutes, `phone_change_request_expirer` expires them, invalidates OTP challenges, and emits `phone_change.expired.v1`.
- Security rollback: set `phone_change_force_expire_active_requests=true`. All nonterminal requests expire immediately, OTP challenges are invalidated, notification intents use generic cancellation text, and high-risk actions remain frozen for 24 hours.
- Support rollback: set `phone_change_support_override_enabled=false`. Existing support envelopes linked to pending V2-026 approvals pause and cannot mutate. Approved-but-not-consumed V2-026 approvals must revalidate gates before any domain commit.
- Recycled guard rollback: set `phone_recycled_guard_enforce_high=false` while leaving shadow metrics on. Deterministic active-alias conflict remains enforced.
- Passive sweep rollback: set `phone_recycle_passive_sweep_enabled=false`; worker must stop before provider calls and emit configuration state.
- Completed changes during rollback window: adapter-mediated Kratos revocation/reauthentication request and observation remain mandatory. If incident response suspects unauthorized change, open recovery cases and follow the completed-change recovery state machine; do not silently reverse.

# Production enablement gates

Evidence format for every gate: a release evidence record named `V2-055-GATE-<gate_id>-<YYYYMMDD>` with owner role, named owner, approver, timestamp, environment, code version, schema version, flag state, test run IDs, metric snapshot, rollback decision, incident links, explicit pass/fail, approval scope, review or expiry date, artifact path or link, and verification command. Missing evidence is a production blocker.

A shared V2-052/OQ-004 privacy-retention docket may satisfy V2-055 privacy/sealed-audit evidence only with a V2-055 annex for phone history, identity evidence, call snippets, sealed full-phone reveal, export/deletion eligibility, legal-hold behavior, evidence storage, sealed audit access, approver identity, and review cadence. The shared docket does not close the V2-043 high-risk threshold gate or passive provider sweep approval.

| Gate | Owner | Required approval evidence |
| --- | --- | --- |
| V2-011 provider/notification readiness | Notifications engineering | Provider credentials, approved templates, sender registration where applicable, webhook verification, DLQ test, cost guard, abuse monitoring, and 200-attempt staging OTP result. |
| V2-052 retention/sealed audit | Privacy engineering/DPO | Retention classes, TTLs, legal hold behavior, export/deletion eligibility, evidence artifact storage, sealed full-phone reveal audit, and access review. |
| V2-030/V2-042 support operations | Support Ops and Support Platform engineering | Case workflow, staffing plan, SLA, evidence handling, masked UI, escalation owner, and operator training. |
| V2-026 auth adapter/step-up/send-policy | Identity engineering | `ZapnaAuthAdapter` safe context, phone-risk/send-policy, restricted review behavior, step-up target binding test, single-use proof test, `auth_two_person_approval` shared-guard enforcement evidence, `auth_support_recovery_case` fail-closed evidence, local device/risk lock evidence, and approved Kratos revocation request/observation evidence. |
| V2-043 risk thresholds | Risk/Security engineering | Normalized risk threshold, shadow-mode false-positive review, enforcement approval, and support fallback evidence. |
| V2-048 flags/rollback | Platform/SRE | Flag audit, environment scoping, rollback drill, force-expire drill, and owner/on-call acknowledgement. |
| V2-050 generated clients | API platform | OpenAPI schema publication, generated client compile evidence, backward compatibility decision, and problem-code fixtures. |
| V2-051 event registry | Event platform | Event schemas registered, replay/idempotency proof, DLQ proof, consumer ownership, and privacy classification review. |
| V2-004 API/RLS/idempotency | Platform security | RLS/object authorization tests, tenant isolation tests, durable idempotency tests, rate-limit fixtures, and problem envelope conformance. |
| Passive sweep approval | Privacy, Provider owner, Finance/Cost owner, SRE | Purpose, provider, market, retention, cost cap, dry-run result, budget threshold, rollback owner, and explicit approval before any provider-based background checks. |

# BLOCKED DECISIONS AND PRODUCTION GATES

BLOCKED DECISION: High-risk recycled-number enforcement threshold.
- Owner: V2-043 Risk/Security engineering with Product approval.
- Required decision: exact normalized risk-score threshold, required signals, false-positive tolerance, and support fallback for customer-impacting denial.
- Engineering gate: `phone_recycled_guard_enforce_high` must remain false in production except deterministic active-alias conflict until the gate record exists.
- Dated evidence required: V2-043 threshold approval must include Product and Risk/Security approval, shadow-mode false-positive review, support fallback evidence, flag state, metric evidence, rollback decision, artifact path or link, review or expiry date, and verification command. No threshold, owner, or enforcement approval may be inferred from role names or spec prose.

BLOCKED DECISION: Retention for raw encrypted phone history, evidence, call snippets, and sealed reveal.
- Owner: V2-052 Privacy engineering/DPO.
- Required decision: retention class, TTL, legal hold behavior, export/deletion eligibility, and sealed audit access policy.
- Engineering gate: evidence upload, call snippets, full-phone reveal, and raw encrypted phone-history retention remain disabled until the gate record exists.
- Dated evidence required: V2-052 privacy/sealed-reveal approval must cover retention classes, TTLs, legal-hold behavior, export/deletion eligibility, evidence storage, sealed full-phone reveal audit, access review, artifact path or link, review or expiry date, and verification command. Legal hold blocks deletion, purge, retention shortening, and sealed-evidence removal unless a separately approved override workflow exists.

BLOCKED DECISION: Passive recycled-number provider sweep.
- Owner: Privacy, provider owner, Finance/Cost owner, and SRE.
- Required decision: approved providers, markets, purpose limitation, daily lookup budget, retention, dry-run duration, and customer-impacting enforcement rules.
- Engineering gate: `phone_recycle_passive_sweep_enabled` remains false and runtime provider lookup cap remains zero until the gate record exists.
- Dated evidence required: passive-sweep approval must name approved providers and markets, purpose limitation, daily lookup budget and cost cap, retention, dry-run duration and result, budget threshold, rollback owner, customer-impacting enforcement rules, artifact path or link, review or expiry date, and verification command. Provider lookup, detach, denial, or enforcement from passive checks remains disabled until that artifact is attached.

# Acceptance criteria

1. A proposed new phone is submitted, parsed by a libphonenumber-compatible normalizer, and canonicalized to E.164 where possible before V2-026 step-up target creation.
2. A start request creates no state and sends no OTP until the fresh single-use step-up proof matches `phone_change.start.v1`, `tenant_id`, `user_id`, `new_phone_hash`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `target_nonce`, and `expires_at`.
3. A user with verified current phone can complete phone change only after fresh target-bound step-up, current phone OTP, and new phone OTP.
4. A user without current-phone verification cannot self-service complete the change.
5. `current_phone_reachability_state` is deterministic and `unknown` fails closed.
6. New phone OTP can be verified before current proof only into `new_verified`; it never activates the alias until current proof or linked V2-026 `auth_two_person_approval` shared-guard consumption exists.
7. Support-assisted recovery and completed-change restoration are impossible while their flags/gates are disabled.
8. When support-assisted recovery is enabled, linked V2-026 `auth_two_person_approval` shared-guard consumption, V2-026 `auth_support_recovery_case` execution when risk unlock is required, valid evidence, reason code, and restored-alias OTP are required.
9. New phone OTP is mandatory for every completed change, including support-assisted change.
10. V2-055 requests Kratos session revocation/reauthentication through `ZapnaAuthAdapter` or the approved Kratos admin path after successful change and after recovery restore, observes the outcome, and applies local Zapna device/risk locks where required.
11. Active alias conflict prevents phone reuse without exposing account details.
12. High-risk recycled-number login does not receive a normal account session while enforcement is enabled; before V2-043 approval it may run only in shadow mode except deterministic conflicts.
13. Restricted review context cannot access account data and grants no normal Kratos session/refresh capability.
14. Raw phone numbers do not appear in logs, metrics, events, support notes, problem responses, or general audit.
15. Notification intents are emitted through V2-011 and no direct provider call exists in V2-055.
16. Old/disputed-phone notifications and recovery notifications use generic text and do not include raw old/new phone values together.
17. Feature flags can disable flow, force-expire active requests, support override, high-risk enforcement, and passive sweeps independently.
18. Migrations are idempotent, have dry-run output, and block duplicate active aliases.
19. OpenAPI, generated clients, event schemas, RLS tests, and observability checks pass.
20. Event payload schemas include producer, consumers, idempotency fields, replay behavior, and privacy classification.
21. Metrics and dashboards include required dimensions, privacy class, and alert thresholds without raw phone or OTP labels.
22. Rollout promotion and abort thresholds are measurable and require named owner approval evidence.
23. Production is not enabled while any BLOCKED DECISION or production gate record is missing.
24. V2-055 has no local support approval authority: support override, high-risk recycled-number detach, and completed-change restoration consume linked V2-026 `auth_two_person_approval` or `auth_support_recovery_case` state through the shared guard, and fail closed when V2-026 runtime is deferred, unavailable, disabled, or not enforcing.

# Definition of done

Implementation is done when:
- All V2-055 routes, data models, state machines, jobs, events, metrics, and flags are implemented behind conservative defaults.
- Unit, integration, RLS, contract, event replay, migration, and operational tests pass.
- Adapter-mediated Kratos revocation/reauthentication request and observation are verified after phone change.
- Provider calls are isolated behind V2-011.
- Raw phone redaction checks pass.
- Feature flag rollback is tested.
- `phone_change_flow_enabled` remains disabled in production until production enablement gates pass.

Production is done when:
- V2-011, V2-052, V2-030/V2-042, V2-026, V2-043, V2-048, V2-050, V2-051, and V2-004 gates have written evidence.
- Every BLOCKED DECISION in this spec has a dated gate record with owner approval, or the dependent production flag remains disabled.
- No telecom, template, sender, provider, privacy, or Support Ops gate approval is inferred.
- `phone_recycled_guard_enforce_high` and `phone_recycle_passive_sweep_enabled` remain disabled in production except deterministic active-alias conflict behavior until their dated approval artifacts are attached and verified.
- Rollout has progressed through internal, limited cohort, and monitored production stages while meeting every promotion threshold and no abort threshold.
