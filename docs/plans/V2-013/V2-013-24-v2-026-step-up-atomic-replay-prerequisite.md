# V2-013 Import Host V2-026 Step-Up Atomic Replay Prerequisite

**Goal:** Repair the reproduced protected-action verification path so one
successful proof produces one durable token issue and one exact replay
response, without attempting to overwrite a terminal V2-004 idempotency row.

**Architecture:** This is a bounded V2-026-owned foundation prerequisite for
the V2-013 import host. Extend the existing V2-026 proof-verify, token signer,
and token-issue store seams only. The store stages the challenge transition,
token row, and security event in the existing tenant transaction, then invokes
an opaque transaction-bound finalizer. Only that finalizer may use the signer
path that accepts a transactionally staged token row. It produces the compact
token in memory and the existing token-free replay descriptor; the store
persists the exact descriptor bytes as the successful V2-004 completion and
commits. The compact token leaves the service only after the store reports a
successful commit. Definite signer, completion, or audit failure rolls the
transaction back and returns no compact token. A commit error is treated as
ambiguous: the in-memory token is discarded, no success is claimed, and retry
must recover the committed token-free descriptor if the commit landed or
follow the existing V2-004 in-progress/restart path if it did not. V2-004
terminal-state protection remains unchanged.

**Base:** `3b451d55602b0f36b89eb65614833a9415af1f83`

## Reproduced defect

- Chrome reached `POST /v1/auth/step-up/challenges`.
- Core created the challenge and accepted the refreshed same-session/device
  TOTP evidence.
- PostgreSQL contained a committed `token_issued` challenge, token row, and
  `auth.step_up.proof_verified` event.
- The client still received `503 auth.step_up_unavailable`.
- The matching V2-004 row was already `completed` with the fail-closed
  placeholder before the service attempted its successful completion.
- The second completion correctly failed because V2-004 forbids overwriting a
  terminal row.

## Authority and scope

Module decision: **extend** `core.auth-step-up`.

Production/test ownership is limited to:

- `services/core/internal/authstepup/proof_verify.go`
- `services/core/internal/authstepup/proof_verify_test.go`
- `services/core/internal/authstepup/challenge_store.go`
- `services/core/internal/authstepup/challenge_store_test.go`
- `services/core/internal/authstepup/challenge_test.go`
- `services/core/internal/authstepup/token_signer.go`
- `services/core/internal/authstepup/token_signer_test.go`

No migration, route, OpenAPI, generated client, V2-004 implementation, tenant
policy, session/device authority, or token-consume behavior changes.

## Tasks

- [ ] Preserve the focused RED reproducer proving the current post-commit
      second completion fails with `terminal_state_protected`.
- [ ] Change the token-issue store seam to accept a private transaction-bound
      finalizer and return its signed result only after the tenant transaction
      commits. The Postgres store constructs the opaque staging proof only
      after the token INSERT succeeds; no service caller may construct it.
- [ ] Add a signer entry point that requires that opaque staging proof and
      validates its exact challenge/JTI hash, tenant, session, device, action,
      capability, target, nonce, registry version, issue time, and expiry
      binding. Keep the existing public `Sign` guard requiring an already
      durable token row unchanged.
- [ ] Invoke the transaction-bound signer from the store finalizer, build the
      token-free replay descriptor, and return status `200` plus those exact
      descriptor bytes to the store for the one in-transaction V2-004
      completion.
- [ ] Remove the post-commit legacy `Store.Complete` call. Do not weaken or
      special-case V2-004 terminal protection.
- [ ] Preserve signer-failure behavior: no token row, proof-verified event, or
      successful idempotency response.
- [ ] Preserve store-failure behavior: a signed in-memory value is discarded
      and never returned, logged, audited, or persisted.
- [ ] Add a deterministic error-after-commit fake-store test. The first call
      must return no token; a retry against the same V2-004 record must load
      the committed descriptor/token row and produce the semantic replay. Pair
      it with the finalizer-failure rollback test so both sides of ambiguous
      commit are explicit. Do not interpret a commit error as proof of rollback.
- [ ] Preserve exact replay, same tenant/session/device/action/capability/
      target/nonce binding, and absence of raw token/proof material from
      durable records.
- [ ] Preserve the established V2-026 replay boundary: V2-004 stores the exact
      token-free descriptor bytes, while V2-026 may re-sign the same canonical
      JTI/claims/iat/exp under the currently authorized signing key. Do not
      persist a compact token or retired private key. Add restart-plus-key-
      rotation coverage proving equivalent canonical claims and expiry, a
      current allowlisted `kid`, and no raw-token persistence; compact JWT bytes
      are intentionally not an idempotency invariant across key rotation.

## Focused verification

All Go commands run through `zapna-cloud-worker` from an immutable exact-source
snapshot.

```text
gofmt -l internal/authstepup/proof_verify.go internal/authstepup/proof_verify_test.go internal/authstepup/challenge_store.go internal/authstepup/challenge_store_test.go internal/authstepup/challenge_test.go internal/authstepup/token_signer.go internal/authstepup/token_signer_test.go
go test -count=1 ./internal/authstepup -run '^TestProofVerify(AtomicallyCompletesSingleReplayResponse|AmbiguousCommitReturnsNoTokenAndRetryReplaysCommittedDescriptor|SignerFailureDoesNotLeaveReplayableSuccess|StoreFailureReturnsNoSignedToken|IssuesDurableNonceBoundTokenAfterFreshProof|ReplayAfterRestartAndKeyRotationPreservesCanonicalClaims)$|^TestTokenSigner(TransactionBoundStagingProof|RejectsForgedTransactionProof)$'
go test -count=1 ./internal/authstepup -run '^TestTokenStoreIntegration(IssuesTokenAuditAndIdempotency|RollsBackWhenTransactionFinalizerFails)$'
go test -count=1 ./internal/idempotency -run '^Test(MemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|PostgresStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal)$'
```

Then rebuild only the integrated Core from the exact candidate and repeat the
real creator mapping activation in Chrome. Require:

- challenge create `2xx`;
- challenge verify `2xx`;
- mapping activation success;
- one durable successful proof-verify replay response;
- replay preserves the canonical JTI, claims, issuance/expiry, and current
  authorized signing profile without persisting compact-token bytes;
- no new `auth.audit_unavailable`, `auth.step_up_unavailable`, terminal
  overwrite, tenant/RLS denial, or secret-bearing evidence.

## Review

The independent high-risk final-diff reviewer checks atomicity, the staging
proof's unforgeable package boundary and exact issue binding, terminal-state
protection, signer/store/definite-rollback and ambiguous-commit crash paths,
restart/key-rotation semantic
replay, tenant isolation, token and proof secrecy, and the candidate-bound
cloud/live evidence. Repair confirmed P0-P2 findings and narrowly rereview.
