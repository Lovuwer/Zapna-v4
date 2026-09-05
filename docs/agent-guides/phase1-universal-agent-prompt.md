# Retired Phase 1 Universal Prompt

This compatibility path remains for historical plans. Do not copy the former
universal prompt.

Use the product-first repository guidance. For current v5 Phase 1 completion, follow the real Owner Run in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`; Phase 2 implementation remains blocked until that run passes.

The historical command below is retained only for old retained-stack diagnostics/integration evidence and is not v5 Phase 1 acceptance:

```text
pnpm phase1:golden -- --mode demo --resume --catalog-mode sampled \
  --device zapna_pixel --config <absolute-private-config>
```

Develop with focused module checks and `pnpm verify:fast`. The old `repo:context`, capsule, journey, and golden-run workflows are optional legacy audit paths documented in `execution-capsules.md`.
