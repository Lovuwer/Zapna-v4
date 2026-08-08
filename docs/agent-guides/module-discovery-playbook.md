# Module Discovery Compatibility Guide

The former multi-step playbook is retired. `repo:context` is the single task
front door:

```text
pnpm repo:context --intent "<task>" --mode plan|implement|review \
  [--spec V2-NNN] [--path <likely-path>]
```

Agents follow the returned authorities, candidates, `use`/`extend`/`introduce`
decision, route, skills, checks, capsule requirement, and call envelope. Users
do not need to name the discovery skill in every prompt.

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
