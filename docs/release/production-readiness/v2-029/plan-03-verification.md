# V2-029 Plan 03 Verification

**Slice:** `V2-029-03-upload-domain-policy-capabilities`

**Verified at (UTC):** `2026-07-12T04:05:58.4835311Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Implementation commit:** `cd949d59b2bae4f127cfe0de13cc02527047d8da`

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 Plan 03 pure upload domain policy, stable problems, capability vocabulary/provisioning, and exact metadata object authorization.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050, the Phase 1 workflow/rewrite maps, and `docs/agent-guides/v2-foundation-spec-usage.md`.
- API/runtime owner extended: V2-004 central problem envelope and deterministic domain-before-side-effects pattern.
- Auth/capability/audit owner extended: V2-026 `authz.Actor`, capability checks, object-predicate evaluator, and the existing V2-029 support-bind capability constant.
- OpenAPI/generated-client owner extended: V2-050 ProblemEnvelope enum/status/example generation only. Routes and generated clients remain Plan 07 ownership.
- Release evidence owner extended: V2-001 verification/evidence conventions.
- Forbidden/deferred dependencies considered: V2-048 remains unused; no parallel role/auth/flag/router/envelope/client stack, raw-download authority, generic file manager, customer upload, POS/ERP/Tally/local-agent/Frappe scope, or upload-derived publish/checkout authority was introduced.
- New foundation introduced: No. Three neutral shared modules deepen existing code: `internal/tenantscope`, `internal/domainvalidation`, and `internal/uploadcontract`.

## Maintainability Evidence

- `internal/tenantscope` is the single exact tenant/store/outlet completeness/equality primitive used by uploads, authz, and the existing catalog domain.
- `internal/domainvalidation` owns typed bounded issue/result plumbing; catalog and uploads no longer duplicate that implementation.
- `internal/uploadcontract` is the single registry for all ten upload wire problems; API adapts it and upload policy aliases it without an import cycle.
- One upload-kind policy registry owns MIME allowlists and byte ceilings. One tuple transition table owns lifecycle/scan/processing parity. One guard evaluator owns action mapping. One authz matrix owns all nine capability grants.
- Plan 03 fixtures use `test_fixtures_test.go`, not a production-compiled `test_fixtures.go`, so test-only constructors cannot enter the runtime package surface.
- Exact support authority is request-local on `authz.Object`, never on `authz.Actor`, JWT/capability snapshots, or the existing broad support predicate. Grant fields and the constructor are private; issuance calls `ExactUploadSupportAuthorityResolver` first and maps failure to a bounded denial.

## Test-First And Review-Driven Evidence

| Scenario | RED evidence | GREEN evidence |
| --- | --- | --- |
| Shared scope and validation primitives | `go test ./internal/tenantscope ./internal/domainvalidation -count=1` exited 1 because `Scope`, `Problem`, `Issue`, and `OK` were undefined. | The same command exited 0; catalog validation was then migrated to the shared primitives and its focused suite passed. |
| Stable upload problem taxonomy | Focused API tests exited 1 because all ten codes were absent from the registry, ProblemEnvelope enum, route-status discovery, and examples. | The exact taxonomy/OpenAPI tests exited 0; unknown `upload.*` still becomes non-retryable `system.internal`. |
| Upload domain policy | `go test ./internal/uploads -run 'TestValidation|TestPolicy' -count=1` exited 1 because domain types, validators, lifecycle policy, safe DTOs, and capability-independent decisions were undefined. | The complete upload package and focused policy/validation/guard suites exited 0. |
| Upload capabilities and object predicate | Focused authz tests first failed to compile on the missing nine capabilities/predicate, then exposed missing exact-case/break-glass matrix flags, wrong object-type acceptance, and platform snapshot fallback. | Exact vocabulary, immutable provisioning matrix, dedicated composite predicate, and hidden-denial tests exited 0. |
| Resolver-gated exact support grant | Reviewer found the exported ID/scope constructor forgeable. A new regression test exited 1 because `ResolveExactUploadSupportGrant` did not exist. | Issuance now calls the authoritative resolver before a private constructor; resolver denial/incomplete authority produces no grant. Authz/authstepup suites pass. |
| Action/lifecycle parity | Reviewer found create/finalize/public-variant actions could accept incompatible status tuples. New tests failed for ready/queued inputs. | `policyStatusAllowed` now constrains every action to valid tuple states; regression and full package tests pass. |
| Failed scan handling | Reviewer found `scanning/queued -> quarantined/failed` was accepted. The regression test failed. | Only an infected scan can enter quarantine; failed scans use failed-validation or retry paths. |

## Fresh Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `go test ./internal/uploads ./internal/authz ./internal/api -run "TestProblems|TestProblem|TestValidation|TestPolicy|TestUploadCapability|TestUploadObjectPredicate" -count=1` from `services/core` | 0 | uploads 0.820s, authz 0.972s, API 1.309s. | Console output captured in the implementation session. |
| `go test ./internal/uploads ./internal/authz ./internal/api -count=1` from `services/core` | 0 | uploads 0.873s, authz 0.949s, API 3.158s. | Console output captured in the implementation session. |
| `go test ./internal/uploadcontract ./internal/domainvalidation ./internal/tenantscope ./internal/catalog ./internal/authstepup -count=1` from `services/core` | 0 | Shared contract/scope/validation, catalog refactor, and V2-026 support-bind parity passed; authstepup completed in 7.936s. | Console output captured in the implementation session. |
| `go vet ./internal/uploads ./internal/authz ./internal/api ./internal/authstepup ./internal/catalog ./internal/domainvalidation ./internal/tenantscope ./internal/uploadcontract` from `services/core` | 0 | No vet findings. | Console output captured in the implementation session. |
| `go test ./... -count=1` from `services/core` with `ZAPNA_TEST_DATABASE_URL` and `ZAPNA_REQUIRE_INTEGRATION_DB` unset | 0 | Every Go package passed on the final reviewed tree. | Console output captured in the implementation session. |
| `git diff --cached --check` before implementation commit | 0 | No whitespace errors across all 24 implementation files. | Git output captured in the implementation session. |
| `gh pr view 3 --json number,state,isDraft,headRefName,baseRefName,url,headRefOid` | 0 | PR #3 remains open/draft, head `codex/v2-029-upload`, base `main`. | [PR #3](https://github.com/Lovuwer/Zapna-v4/pull/3) |

## Independent GPT-5.6 Luna Review Loop

| Review | Exact command | Outcome |
| --- | --- | --- |
| Initial xhigh review | `codex exec review --uncommitted --title "V2-029 Plan 03 domain policy authz maintainability review" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="xhigh"'` | Exit 0 after 539.4s. Found three valid issues: forgeable support-grant constructor, action-incompatible lifecycle decisions, and failed-scan quarantine. |
| Remediation xhigh review | `codex exec review --uncommitted --title "V2-029 Plan 03 remediation review" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="xhigh"'` | Exit 0 after 754.9s. Final message: changed packages and full Go suite pass, with no material regression identified. |

## Finding Disposition

- `slice_owned`: support grant was constructible from IDs and scope alone — fixed by resolver-gated issuance and a private constructor.
- `slice_owned`: action policy did not validate lifecycle tuples — fixed with one action/status compatibility boundary shared by later handlers/workers.
- `slice_owned`: `ScanFailed` could enter quarantine — fixed by restricting quarantine to `ScanInfected`; failed scans remain retry/failed-validation owned.
- `future_full_spec_gate`: upload route records, production support resolver transport, OpenAPI operations, and generated client artifacts remain Plans 04 and 07 ownership and are not claimed by this slice.

## Slice Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 03 is complete for its declared domain-policy/capability/problem/authorization scope. Overall V2-029 production readiness remains blocked by Plan 07 Phase A and Plans 04 through 09, including production resolver wiring, upload routes/storage/workers/readiness contracts, observability/rollback evidence, and the independent full-scope production review.
