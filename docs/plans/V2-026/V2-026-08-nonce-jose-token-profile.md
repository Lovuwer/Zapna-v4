# V2-026 Nonce JOSE Token Profile Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement step-up nonce hashing, JOSE signing, JWKS publication, key rotation, and verifier claim validation.
**Architecture:** Step-up tokens are compact JWT/JWS values signed with Ed25519 `EdDSA` keys through a reviewed JOSE implementation. The verifier checks signature, key profile, issuer, audience, time claims, required claims, nonce hash, and DB-backed token state before any route can execute.
**Tech Stack:** Go 1.26.4, Go JOSE or equivalent reviewed JOSE implementation, Ed25519, KMS/secret-manager key seam, Postgres token rows.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-011, FR-026-022, FR-026-027, Step-up nonce contract, Step-up JOSE signing profile, Domain Invariants, Unit Tests, Acceptance Criteria
- Target hash dependency: `docs/plans/V2-026/V2-026-07-target-hash-canonicalization.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/go.mod`
- Modify: `services/core/go.sum`
- Create: `services/core/internal/authstepup/nonce.go`
- Create: `services/core/internal/authstepup/nonce_test.go`
- Create: `services/core/internal/authstepup/token_signer.go`
- Create: `services/core/internal/authstepup/token_signer_test.go`
- Create: `services/core/internal/authstepup/token_verifier.go`
- Create: `services/core/internal/authstepup/token_verifier_test.go`
- Create: `services/core/internal/authstepup/jwks.go`
- Create: `services/core/internal/authstepup/jwks_test.go`
- Modify: `services/core/internal/api/openapi.go`

## Tasks

- [ ] Add a reviewed JOSE dependency after license, provenance, vulnerability, and security review evidence is linked in the plan execution notes.
- [ ] Define `NoncePepperProvider` for purpose `auth_nonce_pepper`.
- [ ] Generate 128-bit CSPRNG nonce values and return base64url nonce only once in challenge creation.
- [ ] Store only `challenge_nonce_hash = HMAC-SHA256(auth_nonce_pepper, "auth-step-up-nonce-v1:<challenge_id>:<nonce>")` as `v1:<pepper_id>:<base64url_no_padding(hmac)>`.
- [ ] Add nonce tests for both spec golden vectors.
- [ ] Implement token signer requiring durable challenge row, durable proof verification timestamp, nonce hash, target hash, registry version, and durable token row before JWT output.
- [ ] Sign only with Ed25519 `EdDSA`; reject `none`, `HS*`, `RS*`, mixed-audience keys, missing `kid`, unknown `kid`, and algorithm fallback.
- [ ] Publish public verification keys at `/v1/auth/.well-known/jwks.json` with `kty = OKP`, `crv = Ed25519`, `use = sig`, `alg = EdDSA`, and required `kid`.
- [ ] Add verifier checks for exact issuer, exact audience `step_up`, `iat`, `nbf`, `exp`, `jti`, `sid`, `did`, conditional `tenant_id`, `action_key`, `capability`, `target_hash`, `nonce_hash`, `challenge_id`, and `registry_version`.
- [ ] Allow at most 30 seconds clock skew for JWT `iat`, `nbf`, and `exp`, with no extension to Postgres row expiry.
- [ ] Add tests proving decode-only claim reads are diagnostics only and cannot authorize protected actions.
- [ ] Add key rotation tests proving new verification key publishes before signing, retired keys remain through max TTL plus 60 seconds, and remaining issued tokens for retired `kid` expire or revoke after the window.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/api -run "TestNonce|TestTokenSigner|TestTokenVerifier|TestJWKS|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm repo:security -- --spec V2-026 --report json
```

Expected output:

- Nonce golden vectors match V2-026 exactly.
- Token tests reject malformed tokens, unknown/missing `kid`, wrong issuer, wrong audience, wrong algorithm, expired tokens, nonce mismatch, and decode-only authorization attempts.
- API lint includes JWKS route metadata without raw key secrets.

## Execution Notes

- JOSE dependency selected: `github.com/go-jose/go-jose/v4 v4.1.4` in `services/core/go.mod`, with `go list -m -json github.com/go-jose/go-jose/v4` reporting module time `2026-03-31T23:33:50Z`, Go version `1.24.0`, sum `h1:moDMcTHmvE6Groj34emNPLs/qtYXRVcd6S7NHbHz3kA=`, and go.mod sum `h1:x4oUasVrzR7071A4TnHLGSPpNOm2a21K9Kf04k1rs08=`.
- License evidence: local module cache file `C:\Users\Joel\go\pkg\mod\github.com\go-jose\go-jose\v4@v4.1.4\LICENSE` is Apache License, Version 2.0.
- Vulnerability/SBOM evidence: `corepack pnpm repo:security -- --spec V2-026 --report json` generated `artifacts/security/syft.cyclonedx.json` containing `pkg:golang/github.com/go-jose/go-jose/v4@v4.1.4`; `artifacts/security/grype.json` had no vulnerability matches for `go-jose`.
- Repo security gate status: the same `repo:security` run exited `50` with global failures in Gitleaks, OSV unused ignore `GHSA-fixture`, pnpm audit advisory `1119441`, and gosec. This blocks overall production readiness until those repo-wide findings are resolved or policy-approved.
- JOSE usage review: signing and verification use `go-jose` compact JWT/JWS paths with explicit `EdDSA` only, Ed25519 key material only, required `kid`, exact `aud = step_up`, and a public JWKS projection that cannot marshal private key material.
- Independent review blocker fixes: runtime `/v1/auth/.well-known/jwks.json` is wired through a `StepUpJWKSProvider`, the runtime route inventory, and production `cmd/core` public-key JWKS config via `ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON`; signing keys must have `PublishAt <= now`; verifier keys must be publishable; token issue/state inputs enforce registry `ttl_seconds`; retired key retention is exactly max registry TTL plus 60 seconds; generated OpenAPI and TypeScript client artifacts were refreshed.
- Fresh verification after fixes: `go test ./internal/authstepup ./internal/api -run "TestNonce|TestTokenSigner|TestTokenVerifier|TestJWKS|TestOpenAPI" -count=1` exited `0`; `go test ./internal/authstepup ./internal/api ./internal/httpserver -count=1` exited `0`; `corepack pnpm api:generate --report json --spec V2-026`, `corepack pnpm api:check-drift --report json --spec V2-026`, and `corepack pnpm api:lint --report json --spec V2-026` exited `0`.
- Fresh `repo:security` rerun after review fixes exited process code `1` with report `exit_code = 50`: Syft and Grype passed, `artifacts/security/syft.cyclonedx.json` contains `pkg:golang/github.com/go-jose/go-jose/v4@v4.1.4`, and `artifacts/security/grype.json` has zero `go-jose` matches. Remaining blocking failures are repo-wide Gitleaks findings, OSV unused ignore `GHSA-fixture`, pnpm audit advisory `1119441`, and existing gosec findings. This remains a production-readiness blocker outside the slice-8 code path.

## Acceptance Criteria

- [ ] Step-up nonce persistence, verify echo, JWT `nonce_hash`, token row hash, and replay denial are covered.
- [ ] Step-up token handling uses a reviewed JOSE implementation.
- [ ] Hand-rolled signing, verification, and decode-only authorization are rejected.
- [ ] Verifier profile remains specific to `aud = step_up`.
