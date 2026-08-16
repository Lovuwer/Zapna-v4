# Efficient agent code-review loops

Researched 2026-08-08. This is a workflow recommendation, not evidence that an
LLM reviewer can prove a change correct or replace tests, ownership review, or
release controls.

> Historical routing note: the model-role examples below predate Zapna's
> accepted cost-aware routing policy. Current execution authority is
> `tools/repo-layout/config/agent-routing.v1.json` as emitted by
> `pnpm repo:context`; Luna is now restricted to bounded read-only evidence.

## Bottom line

Use one independent, read-only review of the **final, verified capsule diff**;
repair all confirmed material findings in one batch; then re-review only the
repaired P0/P1 surface. Do not make author -> reviewer -> repair an unbounded
conversation. The expensive part is not merely model choice: it is repeatedly
re-sending a large, noisy diff and asking several agents to rediscover the same
context.

This matches established review practice: small, self-contained changes with
their related tests are easier to review thoroughly, less likely to miss
important concerns, and cheaper to reject or roll back ([Google: Small
CLs](https://google.github.io/eng-practices/review/developer/small-cls.html)).
Google's reviewer guidance also expects authors to test before review and keeps
review focused on design, edge cases, concurrency, and other concerns that
tools may not establish ([What to look for](https://google.github.io/eng-practices/review/reviewer/looking-for.html)).

## What Luna is—and is not publicly documented to be

The current public Codex model guide describes `gpt-5.6-luna` as the fast
option for clear, repeatable, narrowly scoped or high-volume work; it advises
using the lowest reasoning effort that produces the needed result. It also
states that higher reasoning effort consumes more time and tokens
([Models](https://learn.chatgpt.com/docs/models.md)). The Codex multi-agent
guide similarly warns that each subagent performs its own model/tool work and
therefore consumes more tokens ([Subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents.md)).

In the reviewed public OpenAI/Codex documentation, Luna is **not** described as
a code-review-specialist model, and OpenAI does not publish a Luna-specific
code-review accuracy, false-positive rate, or per-review price. Treat the
repository policy of a separate Luna-xhigh capsule reviewer as a Zapna routing
decision, not as a public performance guarantee. It is a good fit only when
the reviewer receives a clear, bounded brief and a final diff; a vague,
repository-wide "find anything wrong" prompt defeats the reason to choose the
faster/narrower model.

Codex supports this separation operationally: `/review` can review an exact
branch diff, commit, or working-tree scope, and reports prioritized findings
without changing the working tree ([Codex code review](https://learn.chatgpt.com/docs/code-review.md)). Set the review delivery to a separate chat or
use a distinct read-only agent so the implementation owner does not approve its
own work.

## Recommended Zapna loop

| Stage | Owner and minimum input | Output / stop condition |
| --- | --- | --- |
| 0. Bound the work | Coordinator: a ready capsule, accepted spec/plan, affected paths, intended invariant, and focused unit + integration gates. | Split broad work before implementation. A reviewer should not be asked to invent the scope. |
| 1. Implement and prove basics | Luna-max author: small focused diff, tests, type/static checks, and capsule gates. | A short evidence ledger: command, exit code, result, artifact, and known limits. No reviewer yet if the deterministic gate is red. |
| 2. Independent review | A **different**, read-only Luna-xhigh reviewer. Give the exact base/head (or commit) diff, declared scope/invariants, relevant local rules, and the evidence ledger. | Only P0–P2 findings meeting the finding schema below. The reviewer does not edit and does not approve its own prior implementation. |
| 3. Triage before changing code | Coordinator/author reproduces or directly proves every material finding. | Reject duplicates, preferences, and unsupported speculation. Escalate a disputed material finding to an independent Luna-max adjudicator or qualified human owner. |
| 4. One repair batch | Author fixes every confirmed P0–P2 finding at its owning boundary. | Run the focused reproducer plus only verification affected by the repair. Do not request a broad review after each individual fix. |
| 5. Narrow closure | P0/P1: one independent rereview of the repaired diff and plausible regression surface. P2: confirmation of the repaired invariant/reproducer only. | `REPO_COMPLETE` when no P0/P1 remains, required gates pass, and only recorded P3/nits remain. |

The normal budget is therefore **one author pass + one independent review + at
most one affected rereview**, not “review every push.” A second reviewer is
justified only for two genuinely independent high-risk surfaces (for example,
RLS and a payment state machine) or a real architecture dispute. A P3,
formatting preference, unproven concern, external-staging blocker, or unrelated
CI failure never restarts this capsule loop.

### Finding schema: make review output cheap to use

Require every blocking finding to include:

1. severity (P0, P1, or P2) and the exact changed location;
2. the violated user, security, data, or contract invariant;
3. a causal explanation tied to the diff and surrounding authoritative code;
4. a minimal failing test, reproducible scenario, or direct proof; and
5. the smallest safe correction boundary.

Anything lacking that evidence is a question or P3 note, not a repair ticket.
This is an inference from the evidence, not a claim that a model is always
wrong: a two-model repair system at Microsoft reduced false positives by 25.8%
on its evaluated Python cases when a ranker filtered proposed changes
([CORE](https://www.microsoft.com/en-us/research/publication/frustrated-with-code-quality-issues-llms-can-help/)). A separate filtering/confirmation step
is usually more valuable than another undirected review pass.

## Cost controls that retain useful independence

- **Make deterministic checks the first reviewer.** Formatters, types, static
  analysis, contract checks, focused unit tests, and focused integration tests
  remove mechanical failures before model tokens are spent. Keep repository
  rules for consequential, hard-to-encode local invariants; OpenAI explicitly
  positions tests/linters as the home for deterministic checks and Codex review
  rules as complementary ([Custom Code Review Rules](https://developers.openai.com/blog/custom-code-review-rules-for-codex/)).
- **Review the merge-base diff, not the whole repository or chat transcript.**
  Send a compact review packet: task, invariants, exact base/head, changed
  files/diff, named risk surfaces, relevant `AGENTS.md` rules, and the evidence
  ledger. The reviewer may read adjacent code to prove a claim, but must not
  rediscover irrelevant history. This preserves independence without paying to
  duplicate all exploration.
- **Keep changes conceptually small.** Google’s guidance reports that large
  changes produce long back-and-forth where important issues can be missed;
  it recommends asking authors to split oversized reviews
  ([Small CLs](https://google.github.io/eng-practices/review/developer/small-cls.html),
  [review speed](https://google.github.io/eng-practices/review/reviewer/speed.html)).
  Zapna’s ready-capsule limits are a stronger local version of the same idea.
- **Batch confirmed repairs.** At Google, author shepherding time grew roughly
  linearly with the number of review comments; its deployed ML suggestions
  addressed 7.5% of all comments ([Resolving Code Review Comments](https://research.google/pubs/resolving-code-review-comments-with-machine-learning/)).
  Avoid creating needless comments and avoid one agent turn per comment.
- **Reuse evidence deliberately.** Reuse receipts when the relevant source,
  test, dependency, generated-artifact, fixture, worker-image, and toolchain
  inputs are unchanged. Re-run only a focused reproducer for a bounded repair;
  reserve batch/milestone gates for their integration boundary. A new commit
  message or review note is not a reason to re-run an expensive command.
- **Route by risk, not ceremony.** Use deterministic inspection for exact-text
  docs/generated changes; one Luna-xhigh reviewer for normal behavioral
  capsules; and Luna-max adjudication/human ownership only for disputed or
  independent high-risk concerns. Do not run parallel generalist reviewers on
  the same diff merely to create consensus.
- **Measure the loop.** Record reviewer input/output tokens (or product usage
  units), elapsed time, number of findings, reproduced P0–P2 findings, repair
  retests, and accepted/rejected findings. Review the distribution monthly and
  remove rules or prompt clauses that generate noise. OpenAI’s own rule-guided
  evaluation used both known violations and safe counterexamples; that is the
  right shape for a Zapna evaluation, not a raw comment count
  ([Custom Code Review Rules](https://developers.openai.com/blog/custom-code-review-rules-for-codex/)).

## Independence, stopping rules, and escalation

Separate agent threads/read-only permissions make a review operationally
independent, but they do not make two LLM judgments statistically independent:
they can share training biases, prompt framing, and incomplete context. Do not
allow the author to be the final approver. In an AAAI 2025 study of 19 models,
choice-supportive bias increased when a model perceived it controlled the
choice ([Wang et al.](https://doi.org/10.1609/aaai.v39i25.34843)).

Stop the normal loop after the first independent review has been triaged and
the bounded closure above has passed. Reopen it only for a newly confirmed P0
or P1 caused by the repair. Escalate immediately instead of looping when:

- the issue changes capsule/spec authority or crosses an undeclared high-risk
  surface;
- the reviewer and author disagree after the supplied proof/reproducer;
- a failing gate cannot be attributed to the capsule; or
- required expertise is missing (privacy, security, concurrency, accessibility,
  internationalization, and similar domains need a qualified owner, not more
  generic review passes) ([Google reviewer guidance](https://google.github.io/eng-practices/review/reviewer/looking-for.html)).

Google’s review standard is a useful stopping principle: approve once the
change demonstrably improves code health; do not demand perfection or block on
non-critical polish ([The Standard of Code Review](https://google.github.io/eng-practices/review/reviewer/standard.html)).

## Limits and evaluation discipline

LLM review is a search-and-triage aid, not a correctness oracle. Microsoft’s
ICLR study found cost-aware self-repair gains were often modest, variable, and
sometimes absent; better feedback improved outcomes, while self-repair still
lagged human-level debugging in its small human-feedback study
([Is Self-Repair a Silver Bullet?](https://www.microsoft.com/en-us/research/publication/is-self-repair-a-silver-bullet-for-code-generation/)). This is why an
author should not repeatedly self-review and self-approve.

Real-world review comments also have non-trivial noise. In a mixed open/closed
source study of 587 patch reviews, only 7.2–8.1% of generated comments were
accepted; 14.6–20.5% more were rated valuable, with functional comments
accepted much less often than refactoring comments. The system used retrieval
plus LLM-as-judge filtering ([RevMate study](https://www.mozillafoundation.org/en/research/library/impact-of-llm-based-review-comment-generation-in-practice-a-mixed-open-closed-source-user-study/),
[paper](https://arxiv.org/abs/2411.07091)). These results are not Zapna’s
expected rate, but they are strong reason to optimize for high-precision,
evidence-backed findings rather than maximum comment volume.

Before changing the policy, run a small Zapna-held-out evaluation with known
P0/P1 regressions, safe counterexamples, representative clean diffs, and
current review rules. Measure high-severity recall, precision of blocking
findings, repair regression rate, tokens, and elapsed time by diff size and
risk. Do not use an LLM judge alone as the scorekeeper; sample findings and
non-findings for qualified human adjudication.

## Copy-paste operating prompts

**Author completion handoff**

```text
Capsule: <id and intended behavior>
Review base/head: <sha>..<sha>
Changed paths: <list>
Invariants and forbidden dependencies: <list>
Verification ledger: <command, exit code, result, artifact>
Known limits / intentionally out of scope: <list>

Request one independent, read-only review of this final diff only.
```

**Independent Luna reviewer**

```text
Review <base>..<head> as a read-only independent reviewer. Review only the
declared capsule, its changed code, relevant surrounding owners, and the
listed invariants. Do not edit files or redesign unrelated code.

Report only P0–P2 findings. Each must state: exact location, violated
invariant, causal path from the diff, and a minimal reproducer/test or direct
authoritative proof. Label unsupported concerns as questions/P3 and do not
repeat deterministic failures already covered by the evidence ledger.
```

**Repair and closure**

```text
Triage the findings against the supplied evidence. Reproduce or directly prove
each P0–P2 before changing code. Batch all confirmed repairs, run their focused
reproducers and affected capsule gates, then request one rereview only if a
P0/P1 repair changed the behavioral surface. P2 gets narrow confirmation; P3
is recorded without reopening the loop.
```

## Primary sources

- [OpenAI: Codex Code Review](https://learn.chatgpt.com/docs/code-review.md)
- [OpenAI: Models](https://learn.chatgpt.com/docs/models.md) and [Subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents.md)
- [OpenAI: Custom Code Review Rules for Codex](https://developers.openai.com/blog/custom-code-review-rules-for-codex/)
- [Google Engineering Practices: Small CLs](https://google.github.io/eng-practices/review/developer/small-cls.html), [what to look for](https://google.github.io/eng-practices/review/reviewer/looking-for.html), and [the review standard](https://google.github.io/eng-practices/review/reviewer/standard.html)
- [Sadowski et al., *Modern Code Review: A Case Study at Google* (ICSE-SEIP 2018)](https://research.google/pubs/modern-code-review-a-case-study-at-google/)
- [Frömmgen et al., *Resolving Code Review Comments with Machine Learning* (ICSE-SEIP 2024)](https://research.google/pubs/resolving-code-review-comments-with-machine-learning/)
- [Olausson et al., *Is Self-Repair a Silver Bullet for Code Generation?* (ICLR 2024)](https://www.microsoft.com/en-us/research/publication/is-self-repair-a-silver-bullet-for-code-generation/)
- [Wadhwa et al., *Frustrated with Code Quality Issues? LLMs can Help!*](https://www.microsoft.com/en-us/research/publication/frustrated-with-code-quality-issues-llms-can-help/)
- [Wang et al., *Choice-Supportive Bias in LLM Agents* (AAAI 2025)](https://doi.org/10.1609/aaai.v39i25.34843)
- [Kocanda et al., *Impact of LLM-Based Review Comment Generation in Practice*](https://www.mozillafoundation.org/en/research/library/impact-of-llm-based-review-comment-generation-in-practice-a-mixed-open-closed-source-user-study/) and [first-party paper](https://arxiv.org/abs/2411.07091)
