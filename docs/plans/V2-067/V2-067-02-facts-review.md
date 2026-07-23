# V2-067 Facts Independent Review Plan

> **Reviewer mode:** Read-only. Use independent GPT-5.6 Terra for source
> authority/module seams and independent GPT-5.6 Luna `xhigh` for
> auth/privacy/validation. Use Ponytail full. Reviewers do not edit files or
> approve production readiness.

**Goal:** Prove Plan 01 publishes the minimum correct facts while leaving
identity, OTP, serviceability, orders, routes, deletion, and rider disclosure
with their owners.

## Inputs And Exact Diff

Set `BASE_SHA=56768a6d9f083856ebf7c8268f8af26c46a4cd1b` and `HEAD_SHA` to
the Plan 01 commit. Read AGENTS, the V2 foundation guide, V2-026 Plan 00, the
V2-067 spec, Plans 00/01, and the exact diff.

```powershell
git rev-parse --verify "$env:BASE_SHA^{commit}"
git rev-parse --verify "$env:HEAD_SHA^{commit}"
$allowed=@(
  'services/core/internal/customercontext/facts.go',
  'services/core/internal/customercontext/facts_test.go',
  'services/core/internal/customercontext/testdata/v2_067_consumer_contract.json'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" |
  Where-Object { $_ -notin $allowed })
if ($unexpected.Count) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
git diff "$env:BASE_SHA...$env:HEAD_SHA" -- $allowed
```

## Distinct Review Lanes

### Terra: source authority and module depth

Required skills: `dispatching-parallel-agents`, Ponytail full,
`codebase-design`, and `domain-modeling`.

- [ ] Customer ID is exactly the V2-026 actor ID; no account/session/OTP
  authority or duplicate phone normalizer exists.
- [ ] The module interface hides tables and transport and is deep enough for
  V2-068 to consume only stable facts.
- [ ] V2-014 retains serviceability/provider normalization; V2-068 retains
  quote/order decisions.
- [ ] Terms distinguish customer reference, confirmed address version,
  selected address facts, and receiver snapshot.
- [ ] No unmerged branch/worktree code is a dependency.

### Luna: auth, privacy, and hostile validation

Required skills: `dispatching-parallel-agents`, Ponytail full,
`golang-security`, `golang-testing`, `zapna-india-otp-dlt`, and
`zapna-pii-scrubber-india`.

- [ ] Only an exact V2-026 customer auth context can form `CustomerRef`.
- [ ] India E.164, English profile, text limits, pincode, coordinates,
  confirmations, and positive versions fail closed.
- [ ] Error text, safe projections, fixture data, stdout, and test failure text
  cannot expose submitted sensitive values.
- [ ] The published receiver fact is opaque IDs/versions/timestamp/boolean
  only and has no raw receiver value or public lookup/reveal interface.
- [ ] Synthetic sensitive test inputs are runtime-only and static fixture bytes
  contain only opaque IDs/versions.

## Focused Reproduction

Reviewers reuse Plan 01 evidence. Run a focused worker command only to reproduce
a suspected P0-P2:

```powershell
scripts/worker.ps1 start
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^(TestCustomerRefFromAuth|TestRestrictedFactsNeverEnterSafeProjection|TestErrorsNeverEchoPII)$" -count=1'
scripts/worker.ps1 stop
scripts/worker.ps1 status
```

Final status must be `TERMINATED`.

## Verdict

Record findings first with priority P0-P3, exact path/line, failure class,
evidence, invariant, and owner. Emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Conditional approval blocks. For a valid P0-P2, return to Plan 01, add a
failing regression, apply the smallest repair, rerun affected commands, and
request fresh independent review. Plan 03 may start only when both lanes have
no valid P0-P2 and the slice verdict is `APPROVE_SLICE_SCOPE`.
