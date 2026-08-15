# Module Discovery Compatibility Guide

The former multi-step playbook and mandatory `repo:context` front door are
retired. Start with the product specification and the module that owns the
requested behavior. Run focused tests while editing and `pnpm verify:fast`
before handoff.

`repo:context` remains an optional discovery aid for unfamiliar or ambiguous
ownership:

```text
pnpm repo:context --intent "<task>" --mode plan|implement|review \
  [--spec V2-NNN] [--path <likely-path>]
```

Its capsule, journey, and call-envelope recommendations are informational
unless an operator explicitly requests the legacy audit workflow.

## Manifest Maintenance

Ordinary internal edits do not change manifests. Update a manifest only when
capability ownership, scope, a supported entry point, the preferred example,
current authority, or focused check changes. Then run:

```text
pnpm repo:catalog:generate
pnpm repo:catalog:validate --report json
pnpm repo:context:eval
```

Never edit `docs/generated/module-catalog.md` manually. Root `specs/` remains
legacy and cannot be current authority.
