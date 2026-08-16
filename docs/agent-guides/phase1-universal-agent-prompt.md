# Retired Phase 1 Universal Prompt

This compatibility path remains for historical plans. Do not copy the former
universal prompt.

Use the product-first repository guidance. For Phase 1 execution, run:

```text
pnpm phase1:golden -- --mode demo --resume --catalog-mode sampled \
  --device zapna_pixel --config <absolute-private-config>
```

Develop with focused module checks and `pnpm verify:fast`. The old
`repo:context`, capsule, and journey workflow is available only as an optional
legacy audit path documented in `execution-capsules.md`.
