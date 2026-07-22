# V2-068 Runtime And Operations Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `review-failure-invariants` and `ponytail:ponytail` full, and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Validate runtime composition, default-off release behavior, jobs, telemetry/privacy, failure recovery, and staging evidence.

**Architecture:** Read-only independent review of the serialized Plan 15 runtime/operations integration over already-reviewed product and contract slices; it owns evidence only.

**Tech Stack:** Go composition/jobs/observability tests, Prometheus rules, Grafana JSON, Node.js smoke/security/readiness gates, staging.

**Required skills:** `codebase-design`, `golang-database`, `golang-concurrency`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`; Luna `xhigh`.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/15-runtime/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` uses the exact paired-review schema in Plan 00 with `plan_path=docs/plans/V2-068/V2-068-15-runtime-observability-and-rollback.md` and this file as `review_plan_path`. Every artifact binds the immutable `evidence/candidate.json` SHA; writing or committing review evidence must change only `docs/release/production-readiness/v2-068/**`.

## Review Tasks

- [ ] Trace each route/job from registration to the one deep interface; reject direct SQL, duplicated business logic, provider calls under locks, alternative schedulers/flags/clients, and missing middleware. Verify the already-integrated V2-012 bridge consumes the exact committed authorization fact and returns verified outcomes through the closed payment-fact route/capabilities; Plan 15 may supply only its owned `OutboxPublisher` runtime composition and must not edit or duplicate the V2-012 worker.
- [ ] Prove guards default off and rollback disables only new entry while expiry/cancellation/release/audit/recovery remain operational.
- [ ] Review deterministic-key expiry and the thin outbox-dispatch job wiring, graceful shutdown, backlog gauges, claim/retry policy, and provider calls staying outside orderroot transactions. Reject any jobs-layer order/outbox SQL or direct consumer table access.
- [ ] Inspect metric cardinality, log/trace fields, alert thresholds, runbook commands, retention/evidence scrubbing, and tenant isolation.
- [ ] Execute Plan 15's closed candidate-refresh command set directly on the immutable candidate: the underlying `V2_068_COMMANDS`, Linux race, and staging concurrency/rollback drills, and inspect artifacts rather than accepting summaries. The immutable implementation-stage ledger already exists and must not be rerun or overwritten; this review does not invoke either `v2-068:verify --stage implementation` or `--stage paired`. Plan 17 invokes the paired-stage runner only after all eight refreshed paired reviews, including this one, are complete.
- [ ] After the source candidate is fixed, dispatch independent refreshes for Plans 02/04/06/08/10/12/14 against the manifest SHA. Each reruns its owned commands, verifies its owned paths in the final candidate, and rewrites only its paired evidence with the same-candidate attestation; any P0-P2 returns to the owning implementation/review loop. This Plan 16 review is the eighth paired review: complete it once, after those seven refreshes are clean, and write its own Plan 15 evidence against the same manifest SHA. It does not dispatch or depend on another Plan 16 review.
- [ ] Verify the Plan 15 source commit atomically changed the unlanded seed/code records to lifecycle `active`, registered all handlers/controls, moved `registerOrderrootDocumentationRoutes` into ordinary BuildAPI, removed the temporary contract builder/writer/CLI/api-gate flag, regenerated only the five named artifacts, and kept database/runtime/OpenAPI status and exactly-once membership aligned under nonlocal reconciliation. Verify the exact middleware boundary: lifecycle mismatch stops before actor authentication; after trusted actor/tenant auth and rate, default-off guards stop before object resolution/capability authorization, idempotency, orderroot DB, audit, or handler; completed replay still reauthorizes. Verify `compareScope`, Plan 09 telemetry/bounded lag consumption without runtime SQL, and immutable candidate-manifest binding.
- [ ] Classify each missing dependency/evidence as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`. Return P0–P3 findings and both verdicts.
- [ ] Persist the signed verdict, resolutions, reviewed SHAs/hashes, and command evidence in the owned directory using the exact Plan 00 schema. Commit only evidence paths if a commit is required; do not change the manifest candidate SHA.

**Acceptance:** `APPROVE_SLICE_SCOPE` requires no P0–P2 and fresh exit-0 slice evidence. Production remains blocked until Plan 17 independently verifies every gate.
