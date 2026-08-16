---
name: zapna-module-discovery
description: Use Zapna's single task-context command before nontrivial repository planning, implementation, or review.
---

# Zapna Module Discovery

Run from the repository root:

```text
pnpm repo:context --intent "<task>" --mode plan|implement|review \
  [--spec V2-NNN] [--path <likely-path>]
```

Follow the returned authorities, candidates, module decision, task lane,
capsule requirement, model route, required skills, focused checks, and agent
envelope. Read full source only after selecting a candidate.

Resolve `ambiguous_ownership` before editing. `no_match` never creates an owner.
`stale_graph` means optional graph evidence was omitted. Root `specs/` is
legacy and never current authority.
