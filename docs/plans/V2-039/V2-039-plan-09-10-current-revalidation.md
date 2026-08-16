# V2-039 Plans 09-10 Current Revalidation

Revalidation baseline: `c15fcbcf394a1b346c7c696f1758027b16804220`

## Result

Plans 09-10 remain current for the bounded V2-039 activation and independent
review scope, but Plan 09 is not dispatch-ready yet. The V2-013 and V2-026
implementation prerequisites and the accepted V2-004 consumer contract are
merged ancestors. Merged ancestry does not establish V2-013 or V2-026
implementation acceptance. Fresh independent review evidence is missing for
those exact heads and for the already-merged V2-039 Plans 01-06 implementation
heads. In addition, V2-026 has no accepted commercial-configuration target
source for its `TargetBindingResource`, so Plan 09 cannot yet receive a trusted
target binding for either first or later activation.

## Exact merged dependency provenance

| Dependency | Final plan/audit head | Implementation head | Merge | Ancestor of baseline |
| --- | --- | --- | --- | --- |
| V2-013 typed transport | `31eb825faf163c6f9fde71f4e0086659195edfc5` | `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e` | `bc325934a95f8fba99ba58a052baaa89ad634535` | yes |
| V2-026 capability/authorization | `b3198751ee7ac2e2f9cdbc21f5e5a14567bea455` | `43512fdb4632e5626d816bc160d1b76e28a61909` | `5d305cc22ad0086953242a2d98e7c34e5b8353e3` | yes |
| V2-004 idempotency consumer contract | `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4` | accepted retry/restart/fencing chain recorded in the audit | `2649e64de9f0cadaf46c9d37383986eae3cda831` | yes |

The V2-004 audit records
`ACCEPTED_REPOSITORY_CONSUMER_CONTRACT`. Its accepted implementation inventory
is `19172173529335f757e8e665d4da5fbb56859540`,
`0e5914802e22784afb988800033da2ac776e5f69`,
`3e9c15ccd52b8287245ed747d7b7689ffa385663`, and
`d190bb0a5935cf6f1f3a74643cfab047a1784c1d`, with the dedicated migration
authority review head
`dc08ad27b8e0082734c80a9a25bf02dd788af540`. Those commits are also ancestors
of the revalidation baseline.

Before Plan 09 implementation and again before its merge, rerun:

```sh
git merge-base --is-ancestor bc325934a95f8fba99ba58a052baaa89ad634535 HEAD
git merge-base --is-ancestor 5d305cc22ad0086953242a2d98e7c34e5b8353e3 HEAD
git merge-base --is-ancestor 2649e64de9f0cadaf46c9d37383986eae3cda831 HEAD
```

Every command must exit `0`.

## V2-013 and V2-026 implementation review evidence

| Review authority | Immutable implementation commit | Durable exact-head verdict found |
| --- | --- | --- |
| Fresh independent V2-013 Plan 01 implementation review | `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e` | no |
| V2-026 Plan 25 forensic review | `43512fdb4632e5626d816bc160d1b76e28a61909` | no |
| V2-026 Plan 25 Terra source-authority review | `43512fdb4632e5626d816bc160d1b76e28a61909` | no |

Repository-tree, all-ref history, review-flavored commit, and Git-note searches
found no durable independent verdict bound to either exact implementation
head. V2-026 Plan 25 is a review template, not an executed ledger; V2-013
Plan 03 is reserved for the later concrete adapter and does not substitute for
review of Plan 01. Before Plan 09 dispatch, run a fresh independent V2-013
Plan 01 implementation review against
`fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`, and run both
V2-026 Plan 25 forensic security/tenant/step-up/expected-version and Terra
source-authority reviews against
`43512fdb4632e5626d816bc160d1b76e28a61909`. Commit durable ledgers with the
exact heads, reviewer roles/models/effort, findings, proofs/resolutions, and
final verdicts.

## Missing V2-026 commercial-configuration target source

The merged V2-026 registry entry establishes the action, capability, and
`TargetBindingResource` classification. It does not establish the focused
source contract that supplies the exact commercial-configuration resource
target identity and version. The gap is material for first activation because
the caller's `expected_version = 0` represents no existing row.

Before Plan 09, a V2-026-owned focused prerequisite plan must define and
implement the target source and its exact identity/version semantics for both
the no-current-row and existing-row cases. Independent forensic and Terra
source-authority reviewers must approve its exact immutable contract and
implementation heads, the result must merge, and the exact plan,
implementation, review, and merge SHAs must be recorded. This revalidation
does not choose the target representation. Plan 09 remains
`commercialconfig`-only and may only consume the trusted authorization result.

## Plans 01-06 historical review evidence

The immutable merged implementation commits are:

| Review plan | Implementation plan | Immutable implementation commit | Durable verdict found |
| --- | --- | --- | --- |
| Plan 02 | Plan 01 commercial facts | `57ed21b0894ed96b97bf1e3ad332dd1044c5afa6` | no |
| Plan 04 | Plan 03 persistence/RLS | `29999dea23bce220da00c1b60ebdd05f310ed93c` | no |
| Plan 06 | Plan 05 reader/lock | `3280e261131257b0e436a6c62aea4bd5f9b6079f` | no |

Repository-tree and all-ref history searches found only the Plan 02/04/06
verdict templates. They found no committed review ledger, review artifact, Git
note, or verdict tied to any of the three immutable implementation commits.
The plan-set review evidence approves the planning documents only and does not
substitute for implementation review.

Before Plan 09 dispatch:

1. run the independent review surface already specified by Plan 02 against
   `57ed21b0894ed96b97bf1e3ad332dd1044c5afa6`;
2. run all independent review surfaces specified by Plan 04 against
   `29999dea23bce220da00c1b60ebdd05f310ed93c`;
3. run both independent review surfaces specified by Plan 06 against
   `3280e261131257b0e436a6c62aea4bd5f9b6079f`; and
4. commit a durable ledger that records reviewer role/model/effort, exact
   commit reviewed, findings, proofs/resolutions, and the final exact verdict.

Until all three fresh reviews are durably recorded, do not call Plans 01-06
review-clean and do not dispatch Plan 09.

## Current scheduling authority

The user's explicit current order is:

```text
fresh Plans 02/04/06 reviews
  + fresh V2-013 Plan 01 implementation review
  + fresh V2-026 Plans 24/25 implementation/authority reviews
  + focused V2-026 target-source plan, implementation, reviews, and merge
  -> Plan 09 implementation
  -> Plan 10 independent review
  -> serialized V2-050 route/OpenAPI/generated-client/runtime integration
  -> concrete V2-013 generated-client adapter
```

This order uses the committed V2-039 plan index and this revalidation. It does
not use, read, or edit the untracked dependency router. Plans 07-08 remain a
separate V2-068 consumer lane and do not gate this Plan 09-10 sequence.

## Exact handoff

- V2-013 Plan 01 owns the merged thin typed port/transport contract and no
  persistence; Plan 09 dispatch waits for its fresh exact-head implementation
  review.
- V2-026 owns capability `commercial.configuration.activate`, the canonical
  authorization result, and the protected step-up action; Plan 09 dispatch
  waits for fresh exact-head Plan 25 forensic and source-authority reviews and
  for its focused target-source prerequisite. V2-026 owns the exact resource
  target identity/version contract; V2-039 does not construct it.
- V2-004 owns idempotent claim/replay/stored-response completion.
- V2-039 owns validation, scope lock, expected-version check, append-only
  version allocation, SQL, audit, transaction, and durable response.
- V2-050 owns the later route record, OpenAPI, generated client, and central
  runtime wiring.

No V2-013 capability string, authorizer, SQL, transaction, version allocator,
or direct HTTP composition is allowed.

## Review criteria retained

Plan 10's concurrency, RLS, rollback, exact replay, actor/scope, and
append-only checks remain required. The required forensic reviewer is
`codex-auto-review` at `xhigh` when Luna is unavailable; Terra remains the
architecture/source-authority reviewer.

Plan 10 reviews Plan 09 against the freshly reviewed V2-013 Plan 01 typed
port/transport contract and V2-026 authorization entry point, not against a
concrete generated-client adapter. The serialized V2-050 lane starts only
after Plan 10 is review-clean.

Before plan-set or Plan 10 approval, worker-owned `repo:spec` and `repo:docs`
exits, final worker `TERMINATED` evidence, and staged
`git diff --cached --check` evidence remain mandatory. Unstaged-only local
diff evidence cannot approve the work.

Revalidation disposition:
`BLOCK_PLAN_09_DISPATCH_PENDING_V2_026_TARGET_SOURCE_AND_FRESH_REVIEWS`.

Execution state:
`DEFER_UNTIL_V2_026_TARGET_SOURCE_AND_FRESH_REVIEWS_THEN_RUN_09_10_BEFORE_V2_050`.
