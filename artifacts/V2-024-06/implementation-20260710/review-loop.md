# V2-024-06 Independent Review Loop

Scope: `docs/plans/V2-024/V2-024-06-operator-visibility-overlay.md`.

The repository-required `docs/agent-guides/v2-foundation-spec-usage.md` was absent during each review pass. The declared foundations remain V2-004 (audit/idempotency/RLS), V2-026 (session/capability), V2-025 (published catalog authority), and V2-050 (route/OpenAPI).

## Review Round 1

- GPT-5.4 xhigh found a slice-owned cross-outlet authorization bypass: production session authorization returned a tenant-scoped generic object and visibility scope fell back to request-body store/outlet fields.
- GPT-5.4 high corroborated the bypass and identified missing production resolver scope coverage.
- GPT-5.6 Luna corroborated the bypass and the default-off production guard ordering issue.

Remediation:

- Bound the production operator resolver to the Phase 1 configured V2-025 tenant/store/outlet values.
- Restricted the resolver to V2-026 `tenant_member` sessions for the configured tenant.
- Required `catalog_visibility_scope` and rejected untrusted object scope in the HTTP scope resolver.
- Recorded the route with `operator_tenant_membership` object authorization and runtime control evidence.
- Made the production/no-resolver default-off response return `catalog.feature_disabled` through the high-risk rate limiter.
- Added production resolver, untrusted-scope, default-off, and rate-limit regression tests.

## Review Round 2

- GPT-5.4 high found three slice-owned material issues:
  - unrestricted operational reason-code taxonomy,
  - rejected-audit facts derived from untrusted request body fields and lost business reason,
  - completed replay disagreement when the compatible `idempotency_key_hash` body echo was added or omitted.

Remediation:

- Added a closed visibility reason-code allowlist in code and OpenAPI.
- Rejected-audit facts now use trusted tenant/store/outlet scope and path listing ref, retain an allowed business reason, and record a separate bounded failure reason.
- Preserved the compatible optional body hash echo, required any echo to equal the header hash, and added route-specific canonicalization that excludes the echo from the durable idempotency request hash.
- Added regressions for unknown reason codes, trusted rejected audit facts, mismatched echoed hash, and replay with an added matching echo.

## Final Review

- GPT-5.4 xhigh reviewed the final uncommitted worktree after all remediation and found no blocking or material V2-024-06 flaw. It confirmed trusted `catalog_visibility_scope` enforcement, action capability checks before idempotency, compatible hash-echo canonicalization, trusted rejected-audit facts, and transactional audit behavior.
- GPT-5.6 Luna reviewed the final uncommitted worktree after all remediation and found no slice-owned material finding. It confirmed API lint, drift, compatibility, targeted tests, closed reason-code handling, and generated artifacts.

Final slice verdict: `APPROVE_SLICE_SCOPE` / review-clean for declared V2-024-06 scope.

Final production readiness verdict: `BLOCK_NOT_PRODUCTION_READY`. This is not an overall V2-024 production approval: the foundation guide is absent, live observability backend provisioning is external/pending, and V2-024-07/V2-024-08 own the complete release-readiness packet and independent final readiness verdict.
