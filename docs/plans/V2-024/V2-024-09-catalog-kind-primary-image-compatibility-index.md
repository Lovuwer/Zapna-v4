# V2-024 Catalog-Kind And Primary-Image Compatibility Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan set task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete the current V2-024 contract by adding canonical `catalog_kind` and backend-owned `primary_image_state` facts to the existing one-store catalog without creating another catalog, stock, image, upload, approval, API, or runtime authority.

**Architecture:** The work extends the merged `internal/catalog`, `product`, and
`listing` authorities in four serial checkpoints. Plan 10 establishes pure
domain decisions, Plan 11 adds expand-only persistence and deep-module runtime
behavior, Plan 12 performs the sole serialized V2-050 contract/generated-client
change, and Plan 13 captures final evidence and independent review.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8, Goose v3, pgx v5, sqlc v1.29.0, Huma v2, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript.

---

## Planning Baseline

- Exact post-V2-033 planning and execution base:
  `cfccbb11ae9a245886cb35b202a8f4904ea8f1cf`.
- Before Plan 10 execution, prove this exact merged V2-033 head is an ancestor.
- Existing V2-024 Plans 00-08 are accepted historical implementation plans.
  Reuse their merged catalog, publication, snapshot, visibility, RLS,
  idempotency, OpenAPI, generated-client, and evidence work.
- This append-only set does not rewrite Plans 00-08 or rerun a historical slice
  unless a focused compatibility test reproduces a material defect.

## Current Gap

- `product.catalog_kind` is absent. The closed values are exactly `packaged`
  and `fresh_produce`.
- `listing.primary_image_state` is absent. The closed values are exactly
  `pending`, `ready`, and `blocked`.
- Existing rows predate both facts. They must be backfilled conservatively:
  products become `packaged`; listings become `pending` and non-orderable.
  Existing `image_upload_id` values never imply `ready`.
- Customer reads and checkout currently do not require a ready clean primary
  image. Compatibility work must fail closed without moving V2-029 upload
  ownership into V2-024.
- Publication hashes and visible listing versions do not bind the new facts.

## Foundation Usage Evidence

- Owning product/spec slice: V2-024 canonical catalog compatibility.
- API/runtime/RLS/idempotency owner: V2-004.
- Capability/audit owner: V2-026.
- Upload scan, image processing, variants, and readiness owner: V2-029.
- Approved import/apply owner: V2-025.
- Route/OpenAPI/generated-client owner: V2-050.
- Future image selection/generation owner: V2-066; it is not a dependency or
  authority for this compatibility set.
- Deferred/forbidden dependencies: V2-035, V2-048, V2-066 production behavior,
  live POS/ERP, another catalog/stock model, another upload/image table, and AI
  direct publication.
- New foundation introduced: No.

## Plan Set

| Order | Plan | Owned result | Dependency |
|---:|---|---|---|
| 1 | `V2-024-10-catalog-kind-primary-image-domain.md` | Closed types, shared validation/eligibility decisions, hashes, and pure tests. | Review-clean Plan 09. |
| 2 | `V2-024-11-catalog-kind-primary-image-persistence-runtime.md` | V2-029-owned transactional readiness prerequisite, expand-only migration, SQLC, publication/read/snapshot/visibility behavior, injected live deep-module proof. | Review-clean Plan 10 and merged V2-033. |
| 3 | `V2-024-12-catalog-kind-primary-image-v2-050-integration.md` | V2-050-owned request-migration decision plus one serialized response/OpenAPI/generated-client/runtime checkpoint. | Review-clean Plan 11. |
| 4 | `V2-024-13-catalog-kind-primary-image-evidence-review.md` | Combined disabled deployment, startup, drain, migration, re-enable, mixed-version/rollback evidence, gate inventory, and independent verdicts. | Review-clean Plan 12. |

## Execution And Merge Order

- [ ] Independently review Plans 09-13 concurrently with `codex-auto-review`
  at `xhigh` for executability/security/RLS/failure/idempotency coverage and
  Terra at `xhigh` for current-spec, foundation, migration, and integration
  authority.
- [ ] Prove or reproduce each proposed finding. Repair every valid P0-P2 in
  these plan files and repeat both affected review surfaces until clear.
- [ ] Commit the review-clean planning set before implementation.
- [ ] Execute Plan 10 and obtain its independent review before Plan 11.
- [ ] Execute Plan 11 serially, including migration and shared PostgreSQL
  evidence, then obtain its independent review.
- [ ] Execute Plan 12 in the same compatibility history after Plan 11. No
  other worktree may edit OpenAPI, compatibility baselines, generated clients,
  API gates, route records, or shared runtime files concurrently.
- [ ] Execute Plan 13 once from the exact immutable combined candidate.
- [ ] Preserve commit order `Plan 10 -> Plan 11 -> Plan 12 -> Plan 13`; do not
  squash, rebase, push, or open a pull request.

## Cross-Plan Invariants

- `catalog_kind` is a product fact, not an import kind alias. V2-033
  `import_kind` is immutable staging lineage; V2-025 maps approved rows into
  V2-024 catalog facts.
- `primary_image_state` is backend-owned. A client, import file, staged row,
  Gemini suggestion, or image URL cannot declare an image ready.
- `ready` is accepted only for the same tenant/store/outlet V2-029
  `product_image` that is currently scan-clean, processing-complete, ready,
  and has the canonical complete variant set. V2-024 may read that authority;
  it may not mutate or duplicate it.
- `is_orderable = true` implies `primary_image_state = ready`, a non-null
  `image_upload_id`, and current V2-029 readiness.
- Published storefront and checkout eligibility require product/listing/category
  publication, existing price/stock rules, `primary_image_state = ready`, a
  non-null image reference, and current V2-029 readiness.
- `pending` and `blocked` listings are non-orderable and are excluded from
  customer-visible listing reads and checkout snapshots. Reuse
  `catalog.listing_not_published`; do not add a public image-state oracle.
- Fresh-produce MRP remains optional. Packaged MRP remains subject to the
  existing legal/commercial applicability decision owned by V2-025; V2-024
  must not infer applicability from catalog kind.
- Every customer-visible change to catalog kind, image state, image reference,
  or derived orderability increments the affected listing version and changes
  the canonical publication hash. A product catalog-kind/image-reference
  change fans out to every same-scope sibling listing for that product in
  deterministic listing-ID order. Each affected sibling is hashed, audited,
  counted, and version-bumped exactly once per transaction; idempotent replay
  with identical values changes none.
- RLS and tenant/store/outlet predicates remain mandatory for every V2-024 and
  V2-029 readiness read. Cross-scope image references fail indistinguishably
  from unavailable references.
- Existing idempotency records and stored responses remain the sole replay
  authority. The new fields are part of the request digest and stored response;
  conflicting replay fails closed. The exact publish response is completed
  through V2-004 `CompleteStoredResponseTx` in the same `coredb.Tx` as every
  catalog, stock, ledger, and audit write; ordinary completion failure rolls
  the complete transaction back.
- `listing_fanout_updated_count` is the required durable count of unique
  non-input sibling listings updated by product-level compatibility changes.
  Input listing counts retain their existing row-count equation, and no
  listing appears in both counts.
- Plan 13 owns the combined rollout after Plans 11-12 are review-clean:
  disable every old V2-024 route guard, prove route-level denials, drain old
  instances to zero, migrate, deploy the complete runtime/contract while
  disabled, then re-enable in its recorded dependency order. No earlier plan
  may claim this proof or expose stale rows/raw database errors.

## Migration Reservation

- Provisional file:
  `services/core/migrations/202607290024_v2_024_catalog_kind_primary_image_state.sql`.
- Immediately before Plan 11 implementation and again before merge, scan the
  exact integration baseline, all registered worktrees, and the disposable
  test database migration ledger for `202607290024`.
- If the identifier is unused and unapplied, retain it. If another migration
  has reserved it but is unapplied, choose the next globally free timestamp
  identifier and update Plans 09, 11, and 13 together before implementation.
- If any environment reports the identifier applied with different bytes or
  checksum, stop as a genuine migration-authority conflict. Never edit,
  replace, or renumber a real applied migration.

## Verification Ownership

- All builds, tests, migrations, generation, formatting, lint, and diagnostics
  run only through `zapna-cloud-worker`.
- Implementation checkpoints run focused red/green and affected-package
  commands only.
- Plan 13 owns one combined final checkpoint. Do not run unrelated full
  repository suites.
- Local checks are limited to source/docs/Git inspection and
  `git diff --check`.
- Every verification record contains the exact command, source SHA, exit code,
  pass/fail/skip summary, duration, and artifact path.

## Acceptance Criteria

- [ ] Plans 10-13 are independently executable with exact owned paths,
  commands, dependencies, rollback behavior, and acceptance gates.
- [ ] Product, persistence/runtime, V2-050 integration, and evidence/review
  responsibilities are serial and explicit.
- [ ] No new catalog, stock, upload, image, mapping, approval, route, client,
  feature-flag, or AI authority is authorized.
- [ ] No implementation begins until this complete plan set is review-clean and
  committed.
