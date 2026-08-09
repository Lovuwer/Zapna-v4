# Structured `AGENTS.md` and parallel agents for Zapna

Date: 2026-08-10

## Verdict

The workflow contains one strong idea, but Zapna has already implemented most
of it in a better form.

Keep the root `AGENTS.md` short and stable, keep changing product authority
outside it, and retrieve task-specific context on demand. Do **not** add a
`shared-protocol.md` layer or Markdown persona hierarchy. Zapna already has the
right Codex-native equivalents:

- `AGENTS.md` for durable repository rules;
- `docs/specs/` for current product authority;
- `pnpm repo:context` for computed, current task context;
- `.codex/agents/*.toml` for role-specific agents;
- scoped skills for repeatable workflows.

The useful missing piece is not more documentation. It is an explicit,
conditional parallel-dispatch rule for the coordinator.

## What the source actually establishes

The quoted workflow is a comment by `zhssnym`, not the parent post's author. It
says its author uses `CLAUDE.md` as a roughly 90-line index pointing to a
shared protocol, technical specifications, and job-specific persona files. It
also says agents should update specifications and never cross another agent's
job. This is one person's reported workflow, not a measured result. The parent
post supports keeping volatile status out of the always-loaded file and
deriving live status from scripts. Its claim that a script “cannot go stale” is
too categorical: code and its inputs can also become obsolete, although
computed and validated state is safer than remembered status prose. In the next
reply, the original poster specifically questions whether agent-maintained
specification files remain current. The supplied
`75/100`, freshness, and confidence scores are generated library metadata, not
evidence from the Reddit discussion.

Source: [original Reddit post and comment](https://www.reddit.com/r/ClaudeCode/comments/1vf9vsa/comment/p1njvmi/)

## Claim assessment for Codex

| Proposal, translated to Codex | Assessment | Reason |
|---|---|---|
| Use `AGENTS.md` as a concise index | **Supported, with limits** | OpenAI recommends a short, accurate `AGENTS.md` containing durable repository guidance and says large files can link to task-specific documents. It should still contain the essential rules and commands directly; a pure pointer tree adds failure points. |
| Keep changing technical facts elsewhere | **Supported** | `AGENTS.md` is automatically loaded durable guidance. Live status is safer when computed by tooling. Zapna's `repo:context` is stronger than a manually maintained status document. |
| Add `shared-protocol.md` | **Redundant for Zapna** | The concise root `AGENTS.md` already is the shared protocol. Another mandatory read adds tokens and a second place for rules to diverge. |
| Put specifications in `docs/specs/` | **Supported and already done** | This matches Zapna's authority model. Root `specs/` remains intentionally excluded. |
| Tell every agent to update specifications | **Risky; reject** | Zapna specifications are requirements authority, not implementation notes. An implementation agent must not silently rewrite requirements to match its code. Spec changes should be explicit user-authorized work. |
| Add `docs/team/*.md` personas | **Use Codex custom agents instead** | Codex natively supports project-scoped `.codex/agents/*.toml` profiles with a name, description, instructions, model, reasoning effort, and sandbox. Zapna already has these profiles. |
| Never cross another agent's job | **Too rigid** | Clear ownership is useful, but universal escalation creates queues and integration gaps. The correct rule is disjoint write ownership plus coordinator-owned contracts and integration. |
| Never use `/init`; hand-write the file | **Unsupported as a rule** | OpenAI describes `/init` as a useful starting point and advises editing its result. Hand-writing does not itself prevent staleness. |
| Use more parallel agents | **Conditionally supported** | OpenAI recommends parallelism first for bounded read-heavy work and warns that parallel writes increase conflicts and coordination cost. Each subagent also consumes additional tokens. |

OpenAI documents that Codex discovers `AGENTS.md` automatically from the
repository root toward the working directory, with closer files taking
precedence. It reads at most one instruction file per directory and has a
combined default limit of 32 KiB. This makes nested `AGENTS.md` appropriate for
genuinely local rules; arbitrary persona documents are not automatically part
of that discovery chain. See [Custom instructions with AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md).

OpenAI also recommends turning repeatable task methods into scoped skills,
whose metadata is visible first and whose full instructions load when relevant.
That is progressive retrieval and avoids always loading every workflow. See
[Skills](https://developers.openai.com/plugins/concepts/skills) and
[Codex best practices](https://learn.chatgpt.com/guides/best-practices).

## Why Zapna is not currently using much parallelism

Zapna permits two concurrent spawned threads and has implementer, reviewer,
critical-reviewer, evidence-worker, and adjudicator profiles. However:

- `repo:context` emits maximum call counts, not concrete parallel work
  packages;
- the root `AGENTS.md` does not tell the coordinator when parallel delegation
  is worthwhile;
- every custom agent correctly forbids child spawning, so only the coordinator
  can initiate parallelism;
- final review depends on a completed diff, and an active integration journey
  intentionally serializes repairs around the first broken edge.

In other words, the system has a concurrency ceiling but no dispatch trigger.
This is why creating more persona documents would not solve the problem.

## Recommended Zapna policy

Add one short rule to the root `AGENTS.md` and make `repo:context` return
concrete `parallel_work[]` items rather than merely an allowance:

> The coordinator may spawn up to two agents when there are at least two
> independently completable outputs with disjoint write ownership, or one
> bounded read-only evidence task can run while the coordinator implements.
> Do not parallelize the same contract, first broken journey edge, shared
> runtime, or overlapping files. The coordinator owns integration and waits
> for concise results.

Each emitted work item should contain:

- goal and exact question;
- owned files or read-only scope;
- dependencies and candidate SHA;
- expected output shape;
- focused verification;
- done condition.

Good parallel uses for Zapna:

- current-spec and existing-customer-app audits;
- code mapping, log triage, or fixture inspection while the coordinator works;
- tests for an already stable contract;
- independent UI work in separate applications after the API contract is
  fixed;
- one bounded evidence worker alongside one implementation owner.

Do not parallelize:

- two agents repairing the same journey edge;
- changes to the same order state machine or public API contract;
- work sharing a mutable cloud host, database fixture, or deployment;
- broad review before the final diff;
- speculative duplicate implementations.

Official Codex guidance says subagents can be triggered directly or by
applicable `AGENTS.md` or skill instructions, recommends read-heavy exploration,
tests, triage, and summarization as the starting point, and warns that
write-heavy parallel work can create conflicts. It also notes the additional
token cost. See [Subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents).

## Final recommendation

Adopt approximately **25%** of the proposed workflow:

1. Retain the existing concise root `AGENTS.md`.
2. Retain `repo:context`, current specs, custom agent TOMLs, and scoped skills.
3. Do not create `shared-protocol.md` or `docs/team` persona files.
4. Never require implementation agents to update product specifications.
5. Add a mechanical, bounded parallel-work decision to `repo:context` and a
   four-line coordinator rule to `AGENTS.md`.

This gains parallel execution without restoring the documentation and
procedural overhead Zapna just removed.
