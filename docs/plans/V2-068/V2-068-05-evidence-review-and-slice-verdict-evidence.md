# V2-068 Plan 05 Evidence, Review, And Slice Verdict

## Candidate

- Base: `af8de12c9ea4b03b7eb24cf92873a90d56369b08`
- Plan 03 reviewed seam head:
  `014c454209249b5591e8e595a5890bd0f2691e85`
- Plan 03 merge: `af8de12c9ea4b03b7eb24cf92873a90d56369b08`
- Plan 04 implementation:
  `f8ec7146d0c34a924f0a401cd9fbf1ba34b22751`
- Plan 04 changed paths: exactly
  `services/core/internal/orderroot/stock_rebase_commitment_test.go` and
  `services/core/internal/db/v2_068_stock_rebase_concurrency_integration_test.go`

The Plan 04 diff adds tests only. It adds no migration, production source,
catalog-import workflow, route, runtime wiring, commitment table, or parallel
stock authority.

## Cloud-worker evidence

The dedicated test-only PostgreSQL container was
`v2-068-plan04-pg-af8de12`, bound only to loopback port `55468`. Its authority
boundary used the accepted V2-004 migration-authority HBA sequence.

The exact Plan 04 selector ran from `services/core` with
`ZAPNA_REQUIRE_INTEGRATION_DB=1`:

```text
go test -tags=integration -p=1 -v ./internal/db ./internal/orderroot -run '^TestV2068(CommitmentPreservation|ImportSurrogateConcurrency|StockLockOrder)$' -count=1
```

Exit was `0`: three top-level tests, 35 pass records, zero failures, and zero
skips. Package times were `internal/db 5.508s` and
`internal/orderroot 0.052s`; wall time was `43.45s`. Evidence:

`/home/jtkongogle25_gmail_com/zapna-snapshots/v2-068-plan04/evidence/green-dev4`

The exact race selector added `-race` to the same command. Exit was `0`: 35
pass records, zero failures, zero skips, and no race warning. Package times
were `internal/db 8.770s` and `internal/orderroot 1.074s`; wall time was
`62.46s`, with maximum RSS `398908 KB`. Evidence:

`/home/jtkongogle25_gmail_com/zapna-snapshots/v2-068-plan04/evidence/final-race-dev4`

Cloud-worker `gofmt` verification and
`go vet -tags=integration ./internal/db ./internal/orderroot` both returned
exit `0`. The normal and race source manifests matched the committed files.
Static evidence:

`/home/jtkongogle25_gmail_com/zapna-snapshots/v2-068-plan04/evidence/final-static-dev4`

`git diff --cached --check` returned exit `0` before commit.

The normal and race commands completed remotely with authoritative exit-code,
log, timing, and source-manifest artifacts. A Windows gcloud client process
crashed after each remote command had completed; this transport failure was
not reported as the test result and did not remove the completed remote
evidence.

Cleanup validated the exact test-only labels and loopback binding, then
removed the container. The container, port, credential file, and all
Plan-04-owned labeled resources were absent afterward. Evidence:

`/home/jtkongogle25_gmail_com/zapna-snapshots/v2-068-plan04/evidence/cleanup/cleanup.log`

The shared worker remained running for the next queued database lane.

## Independent Luna-max reviews

Two independent read-only `gpt-5.6-luna` reviewers at reasoning effort `max`
reviewed the exact commit.

### Forensic concurrency and failure review

Reviewer `/root/v2068_plan04_forensic_review` returned
`APPROVE_SLICE_SCOPE` with no confirmed P0-P2 finding. It accepted the recorded
normal/race/static evidence and found the lock/barrier, both-arrival-order,
tenant denial, counter/suppression preservation, rollback, replay, and
fault-injection lanes coherent.

It recorded only nonblocking P3 test-depth observations:

- cancellation targets a child database-operation context so the live outer
  context can observe rollback;
- the barrier helper polls `pg_locks` with a ticker;
- the test surrogate has a deliberately minimal idempotency fingerprint and
  does not prove V2-004 in-progress conflict behavior;
- the admission surrogate does not implement full future order admission
  suppression policy.

### Authority, scope, and evidence review

Reviewer `/root/v2068_plan04_authority_review` returned
`APPROVE_SLICE_SCOPE` with no confirmed P0-P2 finding. It confirmed the exact
two-file allowlist, existing V2-024/V2-068 generated-query reuse, required lock
order, one caller-owned tenant transaction, and absence of V2-025 or future
order-schema ownership.

It recorded only nonblocking P3 depth observations:

- omitted fixture provenance defaults to a synthetic valid hash and fixture
  timestamps are UTC-normalized, while the explicit invalid-provenance case
  remains invalid and fails closed;
- cancellation is scoped to the database operation rather than the outer
  request;
- the surrogate does not reproduce the complete V2-004 key-reuse/restart
  contract;
- ambiguous commit proves one complete atomic outcome but does not replay the
  same key;
- one consumption race ordering is represented in integration while pure
  boundary coverage remains complete.

One reviewer ran local Go diagnostics despite the worker-only rule. Those
local results are invalid and are not counted. The verdict relies on source
inspection and the recorded cloud-worker evidence above.

## Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
confirmed_p0_p2_findings: 0
plan_04_commit: f8ec7146d0c34a924f0a401cd9fbf1ba34b22751
forensic_review_model: gpt-5.6-luna
forensic_review_reasoning: max
authority_review_model: gpt-5.6-luna
authority_review_reasoning: max
```

The bounded V2-068 stock-account/rebase prerequisite is review-clean and may
be consumed by V2-025. Full V2-068 production readiness remains blocked by the
later complete orderroot commitment schema and production rollout evidence;
that does not block this operator-import milestone.
