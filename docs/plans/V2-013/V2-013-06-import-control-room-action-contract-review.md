# V2-013 Import Control Room Action Contract Independent Review Plan

> **For agentic workers:** Use `verification-before-completion`,
> `review-failure-invariants`, and Ponytail at `full`. Review is read-only.

**Goal:** Independently prove that Plan 05 makes the complete generated
operator-import flow constructible without weakening tenant isolation,
idempotency, protected actions, transaction ownership, recovery, or privacy.

**Reviewer:** One independent `gpt-5.6-luna` agent with reasoning effort
`max`. It must not have implemented any reviewed file.

## Entry gate

- [ ] Verify the exact Plan 05 commits are ancestors in order:
  V2-033 -> V2-035 -> V2-025 -> V2-050 -> V2-013.
- [ ] Verify scoped diffs and no unrelated/user files, V2-048, V2-024 Plan
  12B, production data, compatibility baseline refresh, new capability, or
  migration other than the exact forward-only V2-050 route row at the path
  recorded by the Plan 11 allocator/ref/worktree/applied-state scan and owner
  approval artifact.
- [ ] Verify recorded worker evidence belongs to the exact source head and
  every required selector is nonzero with zero skips.

## Material review surfaces

- [ ] **Parse concurrency:** prove response `version` is persisted,
  positive, replay-stable, and never inferred.
- [ ] **Mapping authority:** prove V2-035 owns profile lookup; V2-025 uses one
  caller-owned tenant transaction with no internal HTTP/nested transaction;
  wrong-scope/kind/version/revoked profiles fail before preview mutation. Prove
  the new public profile read authenticates/authorizes before lookup, conceals
  wrong scope, returns the existing closed profile envelope, and leaves the
  internal service-token route unchanged.
- [ ] **Source-value privacy:** prove V2-033 alone decodes raw staged JSON and
  returns only the exact `column:N` cells requested by the already-validated
  active profile; blank/duplicate header lookup matches persistence; malformed,
  missing, out-of-range, duplicate-row, wrong-scope, or inconsistent facts fail
  closed; no full raw row reaches V2-025, an API, logs, provider, or evidence.
  Prove the SQLC query calls the fixed V2-033 function rather than directly
  selecting `raw_values_json`; the function validates tenant/actor/request,
  active `catalog.import.validate`, scope/parent/ref bounds, and is executable
  only by the runtime role. It projects only requested ref/value pairs inside
  PostgreSQL, is migration-authority-owned, uses safe fixed search path and
  fully-qualified objects, and revokes all non-runtime execution before grant.
  Direct runtime raw SELECT and raw-role function execution must remain denied,
  and the pre-existing elevated raw reader must remain unchanged.
- [ ] **Decision identity:** prove the separate row action-coordinate read
  resolves the canonical public ID from the exact run/staged pair, rejects
  duplicates and parent mismatch, conceals cross-tenant absence, and leaves the
  existing mutation resolver/body-pair/lock recheck intact; no staged-row alias
  or decision ID in preview/run JSON exists.
- [ ] **Apply coordinates:** prove every present field comes from one selected
  durable generation, state/presence is closed, applying resume binds the
  attempt fence, stale coordinates fail, and UI does not compute or alter
  hashes.
- [ ] **Repair coordinates:** prove classification/agreement/fact digest are
  produced by V2-025 from one RLS-consistent snapshot; partial, duplicate, or
  mismatched receipt/stored-response/audit facts fail closed; the mutation
  locks and revalidates all echoed facts before writing.
- [ ] **Authorization/idempotency:** prove reads do not consume idempotency,
  protected apply/repair/profile activation/profile revocation use the exact
  V2-026 action, capability, target, version, session/device and one-use proof;
  auth precedes lookup; every profile mutation has a fresh key; replay and
  stale-version behavior are unchanged.
- [ ] **Generated/client boundary:** prove one additive generation, byte-stable
  second run, no hand-edited output/direct Zapna fetch/DTO alias or unapproved
  route beyond the allocator-approved public mapping-profile and row
  action-coordinate reads, and
  compatibility/drift/usage gates pass.
- [ ] **Migration authority:** prove the V2-050 route migration path came from
  the recorded Plan 11 allocator/ref/worktree/applied-state scan and exact
  owner approval, with no guessed number or collision. Separately prove the
  V2-033 requested-source function migration was allocator-approved first,
  contains no table/column/grant broadening, and precedes the V2-050 route
  reservation.
- [ ] **UI safety:** prove the controller, not React, owns the generated
  adapter and proof closure; unknown/partial action facts quarantine with no
  mutation; secrets, blobs, signed fields, raw provider data, recovery bytes,
  and credentials cannot reach DOM/cache/storage/log/evidence.

## Focused reproductions

Run only a focused reproducer for a proposed material finding or prove it
directly from authoritative code/spec/plan. Reuse the Plan 05 verification
ledger otherwise. The minimum review commands are:

```powershell
Push-Location services/core
go test ./internal/importparser ./internal/db ./internal/mapping ./internal/catalogimport ./internal/api ./internal/httpserver ./cmd/core -run 'Test.*(ParseRun.*Version|ProfileSourceValues|ProfileSourceValueFunctionACL|ActiveProfile|PublicMappingProfileRead|TrustedPreview|RowActionCoordinate|ActionCoordinates|Recovery|OpenAPI|Runtime|Composition)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm api:check-drift --report json --spec V2-050
corepack pnpm api:compat --report json --spec V2-050
corepack pnpm storefront-api:usage --report json --spec V2-050
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard typecheck
Push-Location services/core
go test -tags=integration ./internal/db -run 'Test.*ProfileSourceValueFunctionACL' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

All commands run through `zapna-cloud-worker`; local review is limited to Git,
source inspection, and `git diff --check`.

## Findings and verdict

Report each P0-P2 with exact path/line, violated invariant, and focused
reproduction or authoritative proof. P3 findings are recorded without
restarting the loop. Confirmed P0-P2 repairs are batched, focused-verified, and
receive one narrow independent rereview.

Allowed slice verdicts:

- `APPROVE_SLICE_SCOPE`
- `BLOCK_SLICE_SCOPE`

Allowed bounded production-readiness verdicts:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

V2-024 external cutover evidence and an unavailable authoritative Gemini
credential are external/future gates, not reasons to block a review-clean
bounded code slice. Any required test, real Gemini smoke, design review, or
Computer Use walkthrough that did not run remains a blocker for its own final
milestone acceptance.
