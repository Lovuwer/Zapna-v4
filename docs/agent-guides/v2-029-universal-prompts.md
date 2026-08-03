# V2-029 Universal Agent Prompts

This file is a compatibility shim for historical V2-029 plans. Do not copy its
former implementation/review prompts.

Use:

1. [`phase1-universal-agent-prompt.md`](phase1-universal-agent-prompt.md) for
   invocation shape and execution rules;
2. [`execution-capsules.md`](execution-capsules.md) for readiness, gate tiers,
   run state and completion states;
3. [`model-orchestration.md`](model-orchestration.md) for current model effort
   and review routing; and
4. the active V2-029 spec, plan index and assigned capsule.

Before V2-029 implementation, create a bounded capsule and run:

```text
pnpm repo:spec-ready V2-029 --capsule <capsule.json>
```

Use the existing V2-029 delivery branch/PR when the coordinator names it.
Reviewed dependency heads may be stacked only when the invocation provides
their exact SHAs and merge order.

Do not run production-readiness review per capsule. Report repository
completion using `REPO_COMPLETE`, `RELEASE_BLOCKED` or
`EXTERNAL_E2E_BLOCKED`. Plan-level or production-readiness verdicts remain the
responsibility of the explicitly assigned V2-029 integration/release capsule.
