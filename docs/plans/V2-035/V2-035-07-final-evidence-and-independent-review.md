# V2-035 Plan 07: Final Evidence And Independent Review

## Candidate and evidence

- [ ] Freeze one immutable combined V2-035 candidate after Plans 01-06 and
  required V2-026/V2-050 integration.
- [ ] Run all plan-required focused commands through `zapna-cloud-worker`,
  one affected-package checkpoint, and only the queue’s one final combined
  gate.
- [ ] Record exact command, cwd, exit, summary, duration, candidate SHA, and
  artifact path. A skipped or unrun required command is a blocker.
- [ ] Bind fake-provider and separate real-Gemini evidence without secrets or
  raw provider content.

## Independent reviews

Run read-only reviews concurrently:

- `codex-auto-review` at `xhigh`: RLS, idempotency, retry/concurrency,
  provider-outside-transaction, prompt injection, structured output, privacy,
  failure paths, logs, tests, and evidence.
- Terra at `xhigh`: V2-033/V2-035/V2-025/V2-024/V2-026/V2-050 authority,
  V2-048 rejection, migration/rollback, shared-file ownership, and readiness.

## Repair loop

Reproduce proposed P0-P2 before repair. Repair every confirmed P0-P2 in the
owning checkpoint, rerun affected gates, freeze a new candidate, and repeat
affected reviews. Record P3 without blocking.

The slice verdict is exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`.
Terra separately returns `APPROVE_PRODUCTION_READY` or
`BLOCK_NOT_PRODUCTION_READY`. External Gemini evidence may block provider
enablement/readiness without blocking merge of a default-off review-clean
slice.

Stop after the reviewed V2-035 scope. Gemini remains advisory and incapable of
approval, apply, catalog mutation, stock mutation, or publication.
