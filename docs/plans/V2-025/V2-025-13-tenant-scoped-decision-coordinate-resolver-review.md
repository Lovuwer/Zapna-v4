# V2-025 Tenant-Scoped Decision Coordinate Resolver Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use
> `verification-before-completion`, `zapna-cloud-worker`, and `ponytail` at
> `full`. Review is read-only against the implementation candidate; reviewers
> do not repair source files or approve overall production readiness.

**Goal:** Independently prove that Plan 12 is the smallest safe product-owned
handoff for the V2-050 decision and identity-binding routes: exact trusted
scope, cross-tenant concealment, duplicate/mismatch fail-closed behavior,
stable typed coordinates, assertion-only body pairs, and no V2-050 persistence
or ID-alias authority.

**Reviewer:** One separate `gpt-5.6-luna` reviewer at reasoning effort `max`.
The reviewer returns `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE` only; this
slice does not issue `APPROVE_PRODUCTION_READY`.

If the required Luna-max reviewer is unavailable, record
`BLOCK_SLICE_SCOPE` as an external-evidence blocker; do not substitute another
model or self-approve the candidate.

**Review inputs:** The immutable Plan 12 implementation SHA, its direct parent
and base ancestry, the current V2-025 spec and Plans 00-12, V2-004/V2-026
foundation ownership, and the exact V2-050 consumer blobs from commit
`d4b1ceb103e23cb9588bb8e65da014946ce5350a`:
`V2-050-11-operator-import-http-contract-runtime-integration.md`
(`132c33b806322c73dd43d0d67e358ca7ba6ac49d`) and
`V2-050-12-operator-import-http-contract-runtime-review.md`
(`454b4f757328deebadf6390b463f2f4627065af2`). Also require the focused worker
evidence, SQLC generation hashes, changed-path manifest, and local
`git diff --check` result. Any source, query, generated artifact, or evidence
input change creates a new candidate and invalidates this review.

---

## Immutable packet requirements

The coordinator freezes and records:

- base SHA `fd618a0c0de738fcf5bc28dc2b62c12d3588f444`, implementation SHA,
  direct-parent SHA, and `git merge-base --is-ancestor` results;
- V2-025 spec SHA-256
  `1e2280222f8782f181acff857fc52d2a469b3390bca70e28d37fdcf5bef45bdc` and
  the exact Plan 12 blob SHA;
- changed paths proving that only the declared catalogimport and V2-025 SQLC
  files changed, with no migration, route, OpenAPI, generated-client, or
  runtime-composition path;
- worker snapshot manifest, job ID, exact commands, exit codes, selected/
  passed/failed/skipped counts, durations, real-PostgreSQL authority evidence,
  SQLC second-run hash, and artifact paths; and
- the exact review evidence commit SHA that the coordinator will expose to
  V2-050 as `DECISION_RESOLVER_REVIEW_SHA`.

The review packet must not contain raw staged values, actor identifiers,
idempotency keys, source references, SQL error text, or cross-tenant fixture
IDs beyond opaque test labels.

## Mandatory review matrix

- [ ] `ScopedDecisionCoordinateResolver.ResolveScopedDecisionCoordinate(ctx,
  trustedScope, decisionID)` normalizes only the public UUID, checks the trusted
  V2-026 tenant capability before lookup, applies the existing validate guard,
  and never accepts tenant/store/outlet values from the request. Emergency
  pause blocks this mutation lookup before SQL execution. There is no query
  wrapper or caller-selected pair.
- [ ] Every resolver query carries exact tenant/store/outlet predicates on the
  decision and both parent joins, runs under the V2-004 tenant transaction/RLS
  context, returns all matching rows, and has no `LIMIT 1`, `FOR UPDATE`,
  mutation CTE, `SELECT *`, raw row/source payload, actor, or idempotency field.
- [ ] Zero rows—including a decision ID owned by another tenant, store, or
  outlet—return one stable not-found error with no scope facts. One internally
  consistent row returns one canonical triple. Duplicate rows, absent parent
  facts, parse-run mismatch, malformed UUIDs, and database projection drift
  return one corruption/dependency error without selecting a winner.
- [ ] The public `ScopedDecisionCoordinate` and
  `ScopedDecisionCoordinateResolver` types expose only `DecisionID`,
  `ImportRunID`, and `StagedRowID`; no pgx transaction, SQLC row, repository,
  scope override, parser payload, or error detail crosses the product
  boundary. Both V2-050 Plans 11/12 adapters compile against the product
  interface without importing `internal/db`.
- [ ] `DecisionCommand.DecisionID` accepts only a complete canonical resolver
  handoff (or the unchanged internal pair-only form), rejects partial/malformed
  targets before the store, and is included in the request fingerprint when
  present. Existing pair-only hash bytes remain stable.
- [ ] `PostgresStore.Decide` locks the exact pair and compares the locked
  decision ID before any row, preview, identity-binding, or audit mutation and
  before committing durable idempotency. The reservation made earlier in the
  same transaction rolls back on mismatch; a tampered or stale triple cannot
  alias a different decision.
- [ ] Both V2-050 consumers resolve the path ID before their product call and
  require body `import_run_id` plus `staged_row_id` to match the resolved pair.
  In the frozen identity-binding shape, `selections.binding_row_id` is the
  staged-row field. A mismatch is concealed as not-found; body values never
  choose scope or replace the resolver result.
- [ ] Mutation order remains auth/guard, then `beginWorkflowMutation` inside the
  tenant transaction, then import-run/row locks, then public-ID/pair check,
  then product mutation. A mismatch rolls back the entire transaction and its
  idempotency reservation, leaving no durable idempotency, audit, preview,
  decision, identity-binding, or allocation fact.
- [ ] Barrier-controlled concurrent tests prove stable lock order, no deadlock
  or cross-run alias, retry after transient failure, and exact durable replay
  after a successful commit for both decision and identity-binding consumers.
- [ ] Real PostgreSQL evidence proves an exact hit, wrong-tenant/store/outlet
  concealment, duplicate decision IDs across two import runs fail closed,
  parent mismatch rejection, and no state change after a public-ID mismatch.
  Unit tests prove cancellation, closed dependency, malformed row, and store
  authorization paths.
- [ ] Plan 12 adds no migration or new index, no second catalog/decision store,
  no V2-048 dependency, no internal HTTP path, and no V2-050 route/OpenAPI/
  generated-client/runtime edit. V2-050 Plans 11/12 copy the typed triple
  unchanged and map only not-found to concealed `object.not_found` and
  corruption/database failures to `system.dependency_unready`.
- [ ] Focused worker selections are nonzero with zero skips; SQLC is twice
  stable; `go vet` and local `git diff --check` pass; and no secret or raw
  source fact appears in logs, errors, audit, metrics, or review artifacts.

## Review reproduction and finding loop

The reviewer reuses valid Plan 12 evidence and runs only these bounded checks
through the cloud worker against the frozen candidate. The command must select
at least one test and may not skip:

```powershell
& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand @'
set -euo pipefail
cd /home/jtkongogle25_gmail_com/zapna-snapshots/v2025-decision-resolver-plan/services/core
go test -json ./internal/catalogimport ./internal/db -count=1 -run 'Test.*(ScopedDecisionCoordinate|DecisionCommand|IdentityBinding|V2025DecisionResolver)' | tee /tmp/v2025-decision-resolver-review-unit.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2025-decision-resolver-review-unit.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
: "${ZAPNA_AUTHORITY_TEST_CLUSTER_URL:?ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required}"
export ZAPNA_REQUIRE_INTEGRATION_DB=1
go test -json -tags=integration -p=1 ./internal/catalogimport ./internal/db -count=1 -run 'Test.*(ScopedDecisionCoordinate|DecisionCommand|IdentityBinding).*Integration' | tee /tmp/v2025-decision-resolver-review-integration.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2025-decision-resolver-review-integration.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
'@
```

Each proposed P0-P2 finding records priority, exact path/line, a focused
reproducer or direct authority proof, the violated invariant, and the smallest
Plan 12-owned repair. Unconfirmed or stylistic observations do not block.
Confirmed material findings return to Plan 12; the coordinator obtains a new
implementation SHA, reruns affected focused evidence, and repeats this review
against that immutable candidate. The reviewer never edits the candidate.

## Verdict and V2-050 handoff

The reviewer records exactly one of:

- `APPROVE_SLICE_SCOPE`: all mandatory checks pass, no valid P0-P2 remains,
  and the packet is sufficient for V2-050 Plans 11/12 to consume the typed
  port for both decision and identity-binding requests.
- `BLOCK_SLICE_SCOPE`: a material finding or required-evidence blocker remains,
  classified as slice-owned, inherited-global, external-evidence, or
  future-full-spec gate.

After `APPROVE_SLICE_SCOPE`, the coordinator records the immutable review
evidence commit SHA as `DECISION_RESOLVER_REVIEW_SHA` and hands V2-050 Plans
11/12 both that SHA and the exact `DECISION_RESOLVER_IMPLEMENTATION_SHA`.
V2-050 must prove both SHAs are ancestors of its integration head, invoke only
`ResolveScopedDecisionCoordinate` plus the existing `Service.Decide` and
`Service.BindCatalogIdentity` commands, enforce both assertion-only body-pair
checks, and retain the specified not-found/corruption problem mapping. A later
V2-050 source/query/contract change does not alter these SHAs; a Plan 12 source
change requires a fresh implementation and independent review pair.
