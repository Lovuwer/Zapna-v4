# V2-026 Target Hash Canonicalization Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the canonical step-up target hash algorithm, binding modes, KMS pepper seam, dual-read rotation, and golden vector tests.
**Architecture:** Protected routes load server-owned target objects and compute HMAC-SHA256 over the exact canonical JSON object. Clients never provide authoritative target hash, tenant, owner, actor, risk, or capability fields.
**Tech Stack:** Go 1.26.4, crypto/hmac, crypto/sha256, base64url encoding, KMS pepper interface, existing authz object predicate helpers.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-021, Target Hash and Nonce Canonicalization, Domain Invariants, Implementation Notes, Unit Tests, Acceptance Criteria
- Registry dependency: `docs/plans/V2-026/V2-026-05-step-up-registry-schema-seed.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/pepper.go`
- Create: `services/core/internal/authstepup/pepper_test.go`
- Create: `services/core/internal/authstepup/target_hash.go`
- Create: `services/core/internal/authstepup/target_hash_test.go`
- Create: `services/core/internal/authstepup/target_loader.go`
- Create: `services/core/internal/authstepup/target_loader_test.go`
- Modify: `services/core/internal/authz/object_predicate.go`
- Modify: `services/core/internal/authz/object_predicate_test.go`

## Tasks

- [ ] Define `PepperProvider` for purpose `auth_target_hash`, active pepper lookup, pepper lookup by id, and explicit unavailable error.
- [ ] Implement canonical target object field order: `action_key`, `actor_id`, `binding`, `case_id`, `owner_actor_id`, `target_id`, `target_type`, `tenant_id`, `v`.
- [ ] Serialize canonical JSON with no whitespace, lowercase UUID strings, JSON `null` for absent nullable fields, and version `auth-target-v1`.
- [ ] Compute `HMAC-SHA256(pepper, canonical_json)` and encode as `v1:<pepper_id>:<base64url_no_padding(hmac)>`.
- [ ] Implement binding mode validation for `none`, `actor`, `tenant`, `resource`, and `case`.
- [ ] Add target loader interfaces for actor, tenant, resource, and platform case sources of truth.
- [ ] Add tests for all four spec golden vectors: Actor, Tenant, Resource, and Case.
- [ ] Add tests for pepper-id parsing, dual-read rotation, retired pepper read window, and fail-closed behavior when KMS cannot return the required pepper.
- [ ] Add tests proving route handlers reject client-provided `target_hash`, client-provided tenant authority, cross-tenant targets, soft-deleted resources, expired cases, and missing target objects without existence disclosure.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/authz -run "TestTargetHash|TestPepper|TestTargetLoader|TestEvaluateObjectPredicate" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-026 --report json
```

Expected output:

- Golden vector tests produce the exact hashes listed in V2-026.
- Tests prove KMS pepper outage returns `auth.step_up_unavailable` through callers that create or consume challenges.
- Security gate reports no raw target payloads in logs, audit, metrics, or analytics.

## Acceptance Criteria

- [ ] Target hashes are computed only from the canonical algorithm.
- [ ] Clients cannot provide authoritative target hashes.
- [ ] Pepper rotation is dual-read and single-write.
- [ ] Missing KMS pepper fails closed for challenge creation and token consume.
