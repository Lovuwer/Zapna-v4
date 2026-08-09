# V2-029 Universal Agent Prompts

This file is a compatibility shim for historical V2-029 plans. Do not copy its
former implementation/review prompts.

Start from the active V2-029 spec, plan index, and assigned capsule, then run:

```text
pnpm repo:context --intent "<task>" --mode plan|implement|review \
  --spec V2-029 [--path <likely-path>]
```

The result owns invocation shape, model routing, focused checks, and skills.
Start or resume its candidate-bound journey whenever one is required.
Use [`execution-capsules.md`](execution-capsules.md) for full-capsule mechanics.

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
