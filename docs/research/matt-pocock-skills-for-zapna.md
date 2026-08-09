# Matt Pocock skills: selective adoption for Zapna

> Historical routing note: the model-role examples below predate Zapna's
> accepted cost-aware routing policy. Current execution authority is
> `tools/repo-layout/config/agent-routing.v1.json` as emitted by
> `pnpm repo:context`; Luna is now restricted to bounded read-only evidence.

Researched 2026-08-08 against Matt Pocock's current public repository at
commit [`84fdeffd`](https://github.com/mattpocock/skills/tree/84fdeffd12f2ee307994d1eb6feb48173b6e0502)
and his first-party AI Hero guides. This is a proposal, not an instruction to
install or enable every upstream skill.

## Decision

Adopt a **small set of practices**, integrated with Zapna's existing current
specifications, execution capsules, module catalog, focused verification, and
Luna review loop. Do **not** adopt the upstream end-to-end workflow unchanged.

Matt's repository intentionally presents skills as small, editable and
composable rather than as one process that owns engineering. Its supplied main
flow is nevertheless a complete alternative process:

```text
grill-with-docs -> to-spec -> to-tickets -> implement -> code-review
```

([source](https://github.com/mattpocock/skills/tree/84fdeffd12f2ee307994d1eb6feb48173b6e0502),
[workflow overview](https://www.aihero.dev/skills)). It has valuable ideas,
but it would create competing specification, ticket, documentation, and review
authorities in Zapna. The benefit comes from applying the useful disciplines at
the existing Zapna control points, not from multiplying mandatory prompts.

**Do not install or update the upstream bundle blindly.** The public source is
actively changing. Pin any copied/adapted behavior to a reviewed revision and
make the Zapna-owned version authoritative. The skills are prompt instructions,
not a correctness mechanism; adding all of them increases startup context,
tool use, human checkpoints, and chances that one process contradicts another.

## Why routine brainstorming is the wrong default

The reported problem is real. The generic `brainstorming` skill currently
requires design approval for every behavior change, asks questions one at a
time, requires several design stages, and writes a parallel design document.
That is disproportionate for a ready, bounded capsule.

Matt's own material does **not** say grilling is appropriate for every normal
implementation. `grill-with-docs` is explicitly for a fuzzy change with
unsettled domain language, and it deliberately walks a decision tree one
question at a time while writing a glossary and rare ADRs
([guide](https://www.aihero.dev/skills-grill-with-docs),
[source](https://github.com/mattpocock/skills/blob/84fdeffd12f2ee307994d1eb6feb48173b6e0502/skills/engineering/grill-with-docs/SKILL.md)).
His guide on failure modes likewise warns that low-fidelity details can cause
endless grilling when the right next action is to build
([9 common mistakes](https://www.aihero.dev/things-people-get-wrong-with-grill-me-and-grill-with-docs)).

### Replace it with a lean Zapna decision gate

Before implementation, the coordinator should:

1. Run `zapna-module-discovery` / `pnpm repo:context`, read the applicable
   current `docs/specs/` authority, and check capsule readiness.
2. State the selected `use`, `extend`, or `introduce` decision, the intended
   behavior, test seam, non-goals, and any evidence-backed assumptions.
3. Proceed without asking the user anything if those sources resolve the work.
4. Ask the user only if one of these is materially unresolved: product
   semantics, a conflict between current authorities, a new capability boundary,
   or an irreversible data/security/payment/contract decision. Ask at most
   three decision questions together, each with a recommendation.
5. Record the accepted decision in the current spec, plan, or capsule—not a
   shadow `CONTEXT.md` or a second requirements system.

Use a time-boxed manual grilling session only for the four stop conditions
above. It is a product/architecture workshop, not an agent startup ritual.

## Skill selection for Zapna

| Category | Skill / practice | When it may run | Zapna adaptation and cost control |
| --- | --- | --- | --- |
| Required for shared capability work | `zapna-module-discovery` | Before implementation or review dispatch when a protected/shared capability may be involved | Run `pnpm repo:context`; give the compact result to the new agent; make one `use` / `extend` / `introduce` decision. It replaces repository rediscovery. |
| Required before a completion claim | `verification-before-completion` plus Zapna evidence policy | Every implementation capsule | Use focused gates and fresh/reusable evidence per the current capsule policy. Deterministic checks come before an LLM review. |
| Required when its surface matches | Zapna tenant, PII, idempotency, paise, cloud-worker and other scoped safety skills | Only for the named risk surface | These are more valuable than generic guidance because they encode Zapna constraints. Do not load unrelated safety skills. |
| Recommended | `tdd` | A bounded behavioral feature or bug fix with a useful automated seam | Keep its vertical red-green idea: one behavior, one failing test, minimum code, then the next behavior. Tests should cross a public seam and obtain expected values independently of the implementation ([guide](https://www.aihero.dev/skills-tdd)). The current spec/capsule selects the seam; do not require a new user conversation for an already accepted one. Skip only when a focused test is genuinely impractical, and record the substitute verification. |
| Recommended for difficult defects | `diagnosing-bugs` | A regression, intermittent bug, performance problem, or failed first diagnosis | Its highest-value rule is to build and run a small red-capable repro *before* theorizing ([guide](https://www.aihero.dev/skills-diagnosing-bugs)). Use it for difficult defects, not a simple, already reproduced one-line repair. Preserve the regression test/repro in capsule evidence. |
| Conditional reference | `codebase-design` | A new shared module, materially changed public interface, or poor test seam | Use its deep-module and seam vocabulary to choose a reusable owner and small interface; it is intentionally a vocabulary rather than a restructuring workflow ([guide](https://www.aihero.dev/skills-codebase-design)). It complements the module catalog. Do not load it for ordinary internal edits. |
| Conditional, human-authorized | `domain-modeling` | A real terminology conflict or a consequential domain decision | It is useful for sharpening ambiguous terms and distinguishing a glossary from an ADR ([guide](https://www.aihero.dev/skills-domain-modeling)). Any durable result must be folded into Zapna's current architecture/spec authority after review. Do not silently create a parallel root `CONTEXT.md` authority. |
| Conditional | `prototype` | A UI, state-machine, or product behavior question is cheaper to answer by seeing/running an artifact than debating it | Keep it disposable, clearly scoped, and delete or absorb only the decision. It is not production implementation. |
| Conditional | `research` | Material external, high-stakes, or volatile uncertainty | Use an independent background research pass with primary sources; save a cited note. Do not research facts that current specs or code already establish. |
| Conditional, coordinator-owned | `to-tickets` | An accepted current spec needs more than one Zapna capsule | Borrow vertical tracer-bullet slices and explicit blocking edges ([guide](https://www.aihero.dev/skills-to-tickets)). Convert them to existing ready execution capsules; do not create a competing issue/ticket authority. |
| Exceptional, human-led | `wayfinder` | A multi-session initiative has several still-unknown material decisions | It is specifically for a route that cannot yet be seen, not a normal feature plan ([guide](https://www.aihero.dev/skills-wayfinder)). Use it only with an explicitly chosen tracker/map owner and a clear destination. |
| Periodic, owner-led | `improve-codebase-architecture` | Repeated review findings, weak seams, or a planned maintenance window | Run it as an advisory survey. Turn only accepted candidates into normal current-spec/capsule work; never let it trigger an unbounded refactor campaign. |

### Do not make these default Zapna skills

| Skill | Reason |
| --- | --- |
| `setup-matt-pocock-skills` | Do not run it wholesale. It configures an issue tracker and domain documents under `docs/agents/`, and edits `CLAUDE.md` when present otherwise `AGENTS.md` ([source](https://github.com/mattpocock/skills/blob/84fdeffd12f2ee307994d1eb6feb48173b6e0502/skills/engineering/setup-matt-pocock-skills/SKILL.md)). AI Hero documents a Codex-specific caveat: a leftover `CLAUDE.md` can receive the block that Codex never reads ([guide](https://www.aihero.dev/skills-setup-matt-pocock-skills)). Zapna already has current specification authority, agent guides, execution capsules, and module discovery. |
| `ask-matt` | A general router cannot be authoritative about Zapna capability ownership. `repo:context` and the scoped Zapna skills have better local evidence. |
| `brainstorming`, `grill-me`, `grill-with-docs`, `grilling` | They turn ordinary implementation into an exhaustive human interview and create separate glossary/ADR artifacts. Invoke manually only under the lean decision-gate stop conditions. Never force an implementation agent to wait for them. |
| `to-spec` | Its good ideas—synthesizing a settled discussion, test seams, and explicit non-goals—belong in Zapna's current `docs/specs/` process. Used directly, it publishes to an externally configured tracker and would compete with Zapna's authority hierarchy ([guide](https://www.aihero.dev/skills-to-spec)). |
| `implement` | It always invokes the upstream review process, runs a full suite, and commits. That conflicts with Zapna's capsule-sized gates, evidence reuse, independent review policy, and deliberate commit ownership ([guide](https://www.aihero.dev/skills-implement)). |
| Upstream `code-review` | It always launches two parallel review agents, one for standards and one for spec ([guide](https://www.aihero.dev/skills-code-review)). Keep its fixed-base and separate spec/standards *checklist*, but not its two-agent executor. |
| `triage` | Use only if Zapna deliberately wants its issue/PR tracker state machine. It is not part of normal coding-agent dispatch. |

## Final implementation and review workflow

This is the Zapna workflow to give coordinators—not Matt's complete upstream
spine.

```text
Current docs/spec + ready capsule
        |
        v
repo:context + Zapna module decision
        |
        +--> unresolved material decision? --> lean decision gate --> record authority
        |
        v
Luna author: targeted Zapna skills + TDD/diagnosis when applicable
        |
        v
focused deterministic verification and evidence ledger
        |
        v
one risk-routed independent final-diff review
        |
        +--> no P0-P2 --> slice verdict --> REPO_COMPLETE
        |
        +--> confirm findings --> one batched repair --> focused verification
                                          |
                           P0/P1 only ----+--> one narrow rereview
                           P2 ------------+--> confirm repaired invariant
                           P3 ------------+--> record; do not reopen loop
```

The upstream two-axis insight remains useful, but as one review packet:

- **Spec axis:** exact current spec/capsule requirements, owning foundation,
  non-goals and module decision.
- **Standards/risk axis:** applicable Zapna rules, public entry points, data
  isolation, contracts, migrations, observability, error behavior and tests.

The reviewer should not spend tokens on a universal Fowler-smell sweep,
formatting, or failures already determined by tooling. It should use
`zapna-slice-review-verdict` for evidence attribution and scope verdicts.

### Proposed review model routing

| Change class | Review action |
| --- | --- |
| Formatting, documentation, generated output, or a deterministic mechanical change | Deterministic checks only; no model review. |
| Small, single-module behavioral capsule | One independent read-only Luna-high final-diff review. |
| Payment, tenant isolation, PII, transaction, migration, authorization, or other high-risk capsule | One independent read-only Luna-xhigh final-diff review. |
| Real architecture dispute or a materially disputed finding | Escalate to a high-capability/Terra adjudicator or a qualified human owner; do not add generalist review passes. |

This is a **proposed target policy**. Zapna's current model-orchestration
instructions require Luna-xhigh for normal capsule review and Luna-max for
architecture adjudication. Do not silently override those rules in an active
capsule. Adopt this routing only through an explicit current-process change,
then validate it against held-out regressions and clean diffs before treating
Luna-high as the normal behavioral reviewer.

### Cost-controlled Luna review contract

1. **Route before dispatch:** classify the changed surface using the table
   above. If deterministic checks cover the change, stop there; otherwise
   select the one review tier before any reviewer sees the diff.
2. **Author first:** a Luna implementation agent completes the bounded capsule
   and provides the base/head SHAs, changed paths, spec/capsule requirements,
   module decision, relevant safety skills, and verification ledger.
3. **One independent review:** a different read-only reviewer at the selected
   Luna tier reviews the final merge-base diff. The author never reviews or
   approves its own work.
4. **Evidence threshold:** each P0-P2 finding must state the exact location,
   violated invariant, causal path from the diff, and a minimal reproducer,
   failing test, or direct authoritative proof. Unsupported concern is P3 or a
   question.
5. **Triage before edits:** reproduce or directly prove each material finding.
   Batch confirmed fixes; reject preferences, duplicates, and speculation.
6. **Narrow closure:** P0/P1 repairs receive exactly one rereview limited to
   their behavior and plausible regression surface. P2 gets focused proof.
   P3 does not restart a capsule. Escalate a real dispute instead of asking a
   third general reviewer.

This is the efficient loop documented in
[`agent-code-review-loop-efficiency.md`](agent-code-review-loop-efficiency.md).
It follows the evidence that small review units and test-before-review improve
review quality ([Google: small CLs](https://google.github.io/eng-practices/review/developer/small-cls.html)),
while repeated undirected LLM review produces costly noise. OpenAI likewise
places deterministic rules with CI and positions code-review rules as a
complement for consequential repository-specific checks
([OpenAI guidance](https://developers.openai.com/blog/custom-code-review-rules-for-codex/)).

## What coordinators should tell agents

### Normal behavioral capsule

```text
Use zapna-module-discovery before implementation. Run repo:context with the
task intent, current spec ID, and likely path. Select use, extend, or introduce
and include that decision in the capsule.

Implement only the ready capsule. Use TDD when a focused behavioral seam is
practical; use the matching Zapna safety skills when the surface matches. Run
the focused unit, integration, type/static, and contract checks. Record fresh
or reusable evidence.

Do not use brainstorming, grilling, to-spec, to-tickets, implement, or the
upstream code-review skill unless this task explicitly meets their exception
criteria. If a material product or irreversible architecture decision remains,
stop with a compact decision brief instead of interviewing by default.
```

### Independent reviewer

```text
Review <base>..<head> as an independent, read-only reviewer at the assigned
model tier. Use the
current spec, capsule, module context, applicable Zapna skills, and verification
ledger. Review only the declared slice and relevant surrounding owners.

Report P0-P2 only when each finding gives: exact location, violated invariant,
causal path, and a minimal reproducer/test or direct proof. Label unsupported
concerns P3/questions. Do not repeat deterministic failures already in the
evidence ledger. Use zapna-slice-review-verdict for the final scope and
repository-completion classification.
```

## Rollout and measurement

1. Leave the existing current authority and installed skills untouched; do not
   run the Matt setup skill.
2. Make the normal and reviewer prompts above the coordinator's default
   dispatch templates.
3. Pilot on 25 behavioral capsules. Log discovery tokens, author/reviewer
   tokens, elapsed time, number of P0-P2 findings, reproduced-finding rate,
   reruns, and review closure count.
4. Compare against recent baseline tasks. The target is one review per clean
   capsule, no more than one P0/P1 rereview, fewer duplicate-module attempts,
   and no drop in verification or acceptance success.
5. After the pilot, promote only the skills that improved a measurable outcome.
   Remove any default prompt clause that generates questions or review comments
   without changing a decision.

## Sources

- [Matt Pocock skills repository at reviewed revision](https://github.com/mattpocock/skills/tree/84fdeffd12f2ee307994d1eb6feb48173b6e0502)
- [AI Hero: workflow/skill map](https://www.aihero.dev/skills)
- [AI Hero: setup skill](https://www.aihero.dev/skills-setup-matt-pocock-skills)
- [AI Hero: grilling with docs](https://www.aihero.dev/skills-grill-with-docs)
- [AI Hero: TDD](https://www.aihero.dev/skills-tdd)
- [AI Hero: diagnosing bugs](https://www.aihero.dev/skills-diagnosing-bugs)
- [AI Hero: codebase design](https://www.aihero.dev/skills-codebase-design)
- [AI Hero: code review](https://www.aihero.dev/skills-code-review)
- [AI Hero: wayfinder](https://www.aihero.dev/skills-wayfinder)
- [OpenAI: custom code-review rules](https://developers.openai.com/blog/custom-code-review-rules-for-codex/)
- [Google Engineering Practices: small CLs](https://google.github.io/eng-practices/review/developer/small-cls.html)
- [Zapna: efficient agent code-review loops](agent-code-review-loop-efficiency.md)
