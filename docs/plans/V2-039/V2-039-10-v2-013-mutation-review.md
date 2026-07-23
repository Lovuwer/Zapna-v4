# V2-039 Plan 10: Later V2-013 Mutation Review

> Deferred with Plan 09.

## Independent review wave

Run three read-only reviewers:

- Luna `xhigh`: idempotency, advisory-lock order, concurrent version
  allocation, rollback injection, ambiguous commit, and same-key replay.
- Luna `high`: paise/domain validation, RLS, capability enforcement, audit
  content, safe failures, and tenant/outlet isolation.
- Terra `high`: V2-013/V2-039/V2-068/V2-004/V2-026 source authority, interface
  minimality, dependency direction, and absence of HTTP/runtime/promotion scope.

Required skills: Ponytail `full`, `codebase-design`, `domain-modeling`,
`golang-database`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`,
`review-failure-invariants`, and `verification-before-completion`.

## Mandatory evidence

- Accepted exact V2-026
  `operator.commercial_configuration.write` capability and trusted authorizer;
  enforcement occurs before idempotency/database calls, exact outlet scope is
  checked, and no boolean/display-role/capability-string substitute exists. No
  legacy `platform.config.pricing.write`.
- Real V2-004 idempotency and audit paths, not fakes at the acceptance boundary.
- Exact lock order and reuse of V2-068's commercial advisory function.
- First version 0-to-1 and later N-to-N+1 semantics.
- Immutable prior rows and atomic fact/audit/idempotency completion.
- Barriers rather than sleeps for different-key activation and
  activation-versus-quote/admission tests.
- No in-process retry, partial patch, future scheduling, HTTP/UI, runtime
  wiring, direct orderroot mutation, or generic configuration engine.
- Safe bounded errors/telemetry and no paise/tenant/outlet/idempotency leakage.
- Plan executability: exact prerequisite contracts, files, transaction order,
  RED/GREEN tests, worker commands, rollback evidence, and checkpoint owner.

Focused reproductions run only through the worker. Each reviewer returns
`APPROVE_PLAN_09` or `BLOCK_PLAN_09`; conditional approval is a block. Report
only evidenced P0-P2 findings with exact file/line, reproduction/counterexample,
and minimum remedy. Confirm material findings, repair, rerun affected gates, and
repeat fresh independent review.
