# OSS Repository Integration Report

Generated: 2026-06-27

Status: planning report only. This file is not production approval and does
not supersede any numbered spec by itself.

Companion inventory:
`specs/_oss_repository_research_addendum_2026-06-27.md`.

## Enhanced Intent

The next research pass should not merely ask "what open-source repositories
exist?" It should ask:

> For every OSS candidate already discovered, how would Zapna integrate it into
> the relevant spec: as a runtime dependency, owned adapter, sidecar service,
> CLI/CI gate, test-only tool, reference-only pattern, or deferred/rejected
> option? For each choice, identify the Zapna-owned boundary, data/control flow,
> required spec changes, tests and evidence, risks, gates, and first buildable
> implementation slice.

This report turns the repository inventory into implementation guidance. It is
intended to seed the required `OSS/vendor research and build-vs-fork decision`
section when each active spec is next touched.

## Parallel Agent Split

Five read-only agents handled independent slices, each limited to 1-5 specs.

| Slice | Specs | Focus |
|---|---|---|
| Platform/API/auth/flags/versioning | V2-001, V2-004, V2-026, V2-048, V2-050 | Go API stack, auth, OpenAPI, flags, CI/release gates |
| Mobile/operator/onboarding/QR | V2-010, V2-013, V2-037, V2-064 | Expo app, operator UI, BYO wizard, QR attribution |
| Catalog/search/import/upload | V2-018, V2-024, V2-025, V2-029 | Commerce references, search, parsers, dedup, upload scanning |
| BYO ERP/mapping/reconciliation | V2-017, V2-032, V2-033, V2-035 | ERP import contracts, AI mapping, Tally research, reconciliation |
| Maps/readiness/events/audit/payments | V2-014, V2-023, V2-051, V2-052, V2-012 | Routing, launch gates, event schemas, audit, Razorpay |

## Boundary Vocabulary

| Boundary | Meaning |
|---|---|
| Dependency | Import into Zapna runtime code, always through a small owned package. |
| Adapter | Wrap an SDK/library behind a Zapna interface so it can be faked, swapped, and policy-checked. |
| Sidecar/service | Run as a separate process/service with HTTP/socket/CLI boundary and explicit failure policy. |
| CLI/CI gate | Used in scripts, release, evidence, or validation gates, not request-path runtime. |
| Test-only | Used for fixtures, smoke tests, conformance tests, or generated evidence only. |
| Reference-only | Read for model, UX, schema, or workflow ideas; no runtime dependency or fork. |
| Reject/defer | Not appropriate for MVP unless a later ADR/spec reopens it. |

## Cross-Cutting Rules

1. Zapna-owned Postgres tables, RLS, idempotency records, audit rows, and
   state machines remain the source of truth. External systems, SDKs, client
   caches, search indexes, and sidecars provide facts or projections only.
2. Every runtime dependency needs a wrapper boundary, fake implementation,
   fixture suite, observability, privacy redaction, and rollback story.
3. Client-side UI libraries can improve UX, but server APIs own validation,
   scan state, store preference mutation, payment authority, and canonical
   catalog writes.
4. Full commerce platforms are reference-only for MVP. Zapna's BYO ERP,
   RLS, tenant/outlet, mapping, and quick-commerce loops are too specific for a
   wholesale fork.
5. Copyleft/open-core tools require an explicit legal/license decision before
   runtime adoption. Many are still useful as external tools or references.
6. AI Mapping is MVP-core, but provider traffic stays gated. Fake/manual
   fallbacks are allowed for local, CI, safety recovery, and provider outages.
7. Razorpay is the selected V2-012 provider path. Live money movement remains
   blocked until the `razorpay_production_evidence_manifest` and related smoke
   evidence exist.

## Alignment Blockers Found

| Blocker | Affected specs | Required resolution |
|---|---|---|
| Razorpay is canonical; active specs and registries were aligned in the 2026-06-27 follow-up edit. | V2-012 Razorpay, old V2-012 PhonePe, V2-003, V2-017, V2-023, `_mvp_merged_spec_set.md`, registries | PhonePe is tombstoned legacy/provenance only. Razorpay fake/sandbox planning may proceed behind disabled live-payment flags; live money stays blocked by V2-012 gates. |
| V2-012 merged-set label was corrected from PhonePe to Razorpay sandbox/test prepaid checkout. | V2-012, `_mvp_merged_spec_set.md` | No further active-doc blocker for provider naming in the first usable MVP slice. |
| Import source enums conflict. | V2-024, V2-025 | Pick one canonical API/DB enum before codegen and parser contracts. |
| Legacy "external-system-of-record-mode" wording conflicts with body/MVP. | V2-032 | Standardize on `byo_import`: ERP/POS exports are evidence only; Zapna canonical is online authority after approved apply. |
| AI Mapping is optional in one onboarding flow but core in the merged MVP. | V2-017, V2-035, `_mvp_merged_spec_set.md` | V2-017 should require V2-035 for the MVP BYO path while provider calls remain gated. |
| Experiment platform scope exceeds MVP. | V2-048, `_mvp_merged_spec_set.md` | Keep kill switches and flag evaluation in MVP; defer GrowthBook/experimentation platform behavior. |
| Operator dashboard non-goals conflict with QR/BYO visibility. | V2-013, V2-037, V2-064 | Follow merged MVP: read-only/default-off QR and BYO panels are allowed; no live ERP or campaign side effects. |
| QR route ownership is split. | V2-010, V2-064 | Decide whether QR suggestions use `/store/select` with params or a separate `/store-suggestion/:suggestionId` route. |
| Meilisearch is detailed but should not become authority. | V2-018, V2-024 | Postgres fallback stays authoritative; Meilisearch CE is default-off projection only. |
| Upload scope is broad. | V2-029 | Start with `catalog_import_sheet`, `product_image`, and `custom_item_image` only. |
| Kratos proof authority can be undermined by local WebAuthn/TOTP adoption. | V2-026 | Kratos owns identity/proof verification unless amended; local libraries are backup/reference only. |

## Platform, API, Auth, Flags, And Release

| Candidate | Specs | Boundary | Integration plan | Evidence/gates | First slice |
|---|---|---|---|---|---|
| [chi](https://github.com/go-chi/chi) | V2-001, V2-004 | Dependency | Own `services/core/internal/http/router`; `net/http` request -> chi middleware -> Huma operation. | Route inventory, middleware ordering, hidden-route tests. | `/health`, `/readiness`, `/v1/openapi.json`. |
| [Huma](https://github.com/danielgtaylor/huma) | V2-001, V2-004, V2-050 | Dependency | Own `services/core/internal/api`; Go route definitions emit OpenAPI 3.1 and Zapna metadata. | Redocly/Spectral/oasdiff, generated client compile. | Base API and route metadata extensions. |
| [pgx](https://github.com/jackc/pgx) | V2-004 | Dependency | Own `services/core/internal/db`; request/job opens tx -> `SET LOCAL app.*` -> sqlc queries under RLS. | RLS isolation, pooled session contamination tests. | Tenant transaction helper. |
| [sqlc](https://github.com/sqlc-dev/sqlc) | V2-004 | Dependency/codegen | Own `services/core/sqlc.yaml`; checked SQL -> generated Go methods -> service layer. | Generated drift, SQL fixture tests, dynamic SQL lint. | Idempotency/audit/rate-limit query package. |
| [goose](https://github.com/pressly/goose) | V2-001, V2-004 | CLI/dependency | Own `services/core/migrations`; migration files -> CI migration check -> release manifest. | Expand/backfill/contract policy, RLS forced tests. | Baseline schema and seed migrations. |
| [River](https://github.com/riverqueue/river) | V2-004, V2-018, V2-025, V2-051 | Adapter/dependency | Own `services/core/internal/jobs`; tx writes state + enqueues job, worker reloads source object under tenant tx. | Transactional enqueue, replay, tenant-spoof denial. | No-op tenant-scoped job fixture. |
| [openapi-typescript](https://github.com/openapi-ts/openapi-typescript) | V2-001, V2-050 | CLI/codegen | Huma OpenAPI -> TS types -> wrapped web/Expo clients. | Drift check, TS compile across web and Expo fixtures. | Generate base metadata/auth types. |
| [Orval](https://github.com/orval-labs/orval) | V2-050 | Reject/defer or spike | Only evaluate if Zapna wants generated TanStack Query hooks instead of current type-only generation. | Deterministic output, no dual-generator drift. | Non-blocking spike on base routes. |
| [Redocly CLI](https://github.com/Redocly/redocly-cli) | V2-050 | CLI/CI gate | Own `packages/api-contracts/redocly.yaml`; lint OpenAPI snapshots. | Invalid examples fail, privacy/example rules. | Lint committed base spec. |
| [Spectral](https://github.com/stoplightio/spectral) | V2-026, V2-048, V2-050 | CLI/CI gate | Custom rules for auth registry, flags, route lifecycle, idempotency metadata. | Protected route without registry fails. | Step-up and enum-mode rules. |
| [oasdiff](https://github.com/oasdiff/oasdiff) | V2-050 | CLI/CI gate | Compare previous/new OpenAPI against V2-050 compatibility policy. | Removed field and required-field fixture diffs. | Breaking-change gate. |
| [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) | V2-050 | Test-only/defer | Optional test client only; do not invert Huma as route source of truth. | Generated conformance client compiles. | Optional conformance client spike. |
| [Ory Kratos](https://github.com/ory/kratos) | V2-026 | Sidecar/service adapter | Own `services/core/internal/auth/kratosadapter`; Kratos flow -> Zapna actor/session/capability context. | Revoked, expired, downgraded, unavailable fail-closed tests. | Session-context endpoint in staging. |
| [go-webauthn](https://github.com/go-webauthn/webauthn) | V2-026 | Reference/defer | Backup only if Kratos cannot cover passkeys; no parallel credential store in MVP. | Proof freshness and no raw payload persistence. | Reference tests only. |
| [pquerna/otp](https://github.com/pquerna/otp) | V2-026 | Reject/defer | Use only if staff TOTP becomes Zapna-owned by amendment. | No raw TOTP secret/OTP logs. | Defer. |
| [go-jose](https://github.com/go-jose/go-jose) | V2-026 | Dependency | Own `services/core/internal/auth/stepuptoken`; sign/verify single-use step-up proof tokens. | Malformed token, key rotation, nonce/target mismatch tests. | JWS/JWK helper with golden vectors. |
| [OpenFGA](https://github.com/openfga/openfga) | V2-026, V2-052 | Reference/defer sidecar | Future fine-grained authorizer adapter only after Postgres capability baseline matures. | Parity fixtures before adoption; cannot replace RLS. | Model review only. |
| [Casbin](https://github.com/apache/casbin) | V2-026 | Reference/defer | Policy engine ideas only; code/Postgres capability matrix stays v1 authority. | Capability matrix golden tests. | No MVP runtime adoption. |
| [phonenumbers](https://github.com/nyaruka/phonenumbers) | V2-026 | Dependency | Own `services/core/internal/auth/phone`; raw phone -> E.164 -> HMAC/ref storage. | India vectors, no raw-phone storage/log scan. | Normalize/HMAC helper. |
| [OpenFeature Go SDK](https://github.com/open-feature/go-sdk) and [JS SDK](https://github.com/open-feature/js-sdk) | V2-048, V2-050 | Adapter/reference | Shape Zapna SDK API while Postgres flag registry remains authority. | Go/TS parity vectors, fail-closed tests. | OpenFeature-like API surface. |
| [flagd](https://github.com/open-feature/flagd) | V2-048 | Reference/defer | Study evaluator/service patterns; no external flag service in MVP. | Design note only. | Borrow deterministic test ideas. |
| [GO Feature Flag](https://github.com/thomaspoignant/go-feature-flag) | V2-048 | Reference/adapt | Adapt bucketing ideas into Zapna immutable revision evaluator. | Bucketing golden vectors. | Hashing algorithm comparison. |
| [Unleash](https://github.com/Unleash/unleash) | V2-048 | Reference | Study rollout UI and lifecycle concepts; do not adopt service. | License/open-core review if reconsidered. | UX notes only. |
| [Flagsmith](https://github.com/Flagsmith/flagsmith) | V2-048 | Reference | Study targeting/flag-service UX; do not import authority model. | License/current edition review if reconsidered. | UX notes only. |
| [GrowthBook](https://github.com/growthbook/growthbook) and [GrowthBook Go SDK](https://github.com/growthbook/growthbook-golang) | V2-048 | Reject/defer for MVP | Reference experiment metric UX only after MVP. | Align V2-048 to "no experiment platform" MVP boundary. | Defer. |
| [Gitleaks](https://github.com/gitleaks/gitleaks) | V2-001 | CLI/CI gate | Repo diff/full secret scan with waiver policy. | Fake secret fixture. | Report-only then blocking. |
| [OSV Scanner](https://github.com/google/osv-scanner) | V2-001 | CLI/CI gate | Scan Go/pnpm lockfiles and produce vulnerability evidence. | Vulnerable fixture, expiring suppressions. | Lockfile scan. |
| [Syft](https://github.com/anchore/syft) | V2-001 | CLI/CI gate | Build artifact/image -> SBOM -> release manifest. | Schema-valid SBOM. | Core service image SBOM. |
| [Grype](https://github.com/anchore/grype) | V2-001 | CLI/CI gate | Scan SBOM/images against severity policy. | Blocking/nonblocking fixture. | Scan Syft SBOM. |
| [Cosign](https://github.com/sigstore/cosign) | V2-001 | CLI/release gate | Sign and verify artifact digests, SBOM, and provenance. | Unsigned artifact rejected. | Sign CI test image. |
| [Licensee](https://github.com/licensee/licensee) | V2-001 | CLI/CI gate | Detect licenses for dependencies and copied code. | Unknown/restricted license fixture. | License report artifact. |
| [actionlint](https://github.com/rhysd/actionlint) | V2-001 | CLI/CI gate | Lint GitHub workflow syntax and action usage. | Bad workflow fixture. | Blocking workflow lint. |
| [zizmor](https://github.com/zizmorcore/zizmor) | V2-001 | CLI/CI security gate | Check workflow security posture. | Dangerous permission fixture. | Report-only on workflows. |
| [gosec](https://github.com/securego/gosec) | V2-001 | CLI/CI gate | Scan Go code with explicit suppression policy. | Unsafe fixture and approved suppressions. | Scan `services/core`. |
| [Harden-Runner](https://github.com/step-security/harden-runner) | V2-001 | CI gate | Monitor selected release/security job egress and process behavior. | Unexpected egress drill. | Monitor mode on release jobs. |
| [SLSA GitHub Generator](https://github.com/slsa-framework/slsa-github-generator) | V2-001 | CI/release gate | Emit provenance attestation for release artifacts. | Provenance verified by digest. | Dry-run provenance for core image. |

## Mobile, Operator Dashboard, Onboarding, And QR

| Candidate | Specs | Boundary | Integration plan | Evidence/gates | First slice |
|---|---|---|---|---|---|
| [Expo](https://github.com/expo/expo) | V2-010, V2-064 | Dependency | Own `apps/customer-app`; Expo Router shell, deep links, SecureStore/SQLite, generated clients. | Expo Doctor, EAS dev/preview, route/storage/deep-link matrix. | Disabled customer shell with QR/store routes. |
| [React Navigation](https://github.com/react-navigation/react-navigation) | V2-010 | Dependency via Expo Router | Typed tabs/stacks without creating a parallel route authority. | Route params, auth guard, deep-link tests. | Tab layout plus protected route guard. |
| [TanStack Query](https://github.com/TanStack/query) | V2-010, V2-013, V2-037, V2-064 | Dependency/adapter | Own `packages/api-client-ts/query`; generated client calls with stale markers and mutation wrappers. | Query-key taxonomy, raw-fetch lint, idempotency tests. | Bootstrap, QR suggestion, BYO readiness hooks. |
| [TanStack Table](https://github.com/TanStack/table) | V2-013, V2-017, V2-037, V2-064 | Dependency | Cursor pages into guarded operator tables. | Responsive/a11y/sticky-column tests. | QR campaign list and BYO dry-run table. |
| [TanStack Virtual](https://github.com/TanStack/virtual) | V2-013, V2-017, V2-037 | Dependency | Virtualize large queues/import review lists. | 200 percent zoom, keyboard, Playwright visibility. | Virtual BYO rejected-row list. |
| [FlashList](https://github.com/Shopify/flash-list) | V2-010 | Dependency | High-performance product/category lists from server state. | Perf, offline/stale UI, EAS smoke. | Catalog/product grid. |
| [React Native Reanimated](https://github.com/software-mansion/react-native-reanimated) | V2-010, V2-064 | Dependency | UX transitions and sheets only; no state authority. | Reduced-motion and EAS native checks. | Store-suggestion transition. |
| [React Native Gesture Handler](https://github.com/software-mansion/react-native-gesture-handler) | V2-010 | Dependency | Gesture root, sheets, swipe interactions. | Touch regression and nav conflict tests. | Root provider and sheet gestures. |
| [Bottom Sheet](https://github.com/gorhom/react-native-bottom-sheet) | V2-010, V2-064 | Dependency | Cart/filter/store-suggestion sheets with explicit-choice UX. | Focus, a11y, no CTA occlusion. | QR suggestion review sheet. |
| [gluestack-ui](https://github.com/gluestack/gluestack-ui) | V2-010 | Adapter | Candidate shared RN primitive/tokens layer. | Theme, accessibility, bundle, native checks. | Button, input, sheet primitives. |
| [Tamagui](https://github.com/tamagui/tamagui) | V2-010 | Reject/defer pending spike | Evaluate only if shared RN/web payoff beats simpler RN kit. | Compiler/bundle/Expo compatibility. | No MVP adoption. |
| [React Native Paper](https://github.com/callstack/react-native-paper) | V2-010 | Reject/defer fallback | Keep as fallback if gluestack/Tamagui fail. | Avoid mixed component systems. | One-screen fallback spike only. |
| [Enatega multivendor](https://github.com/enatega/food-delivery-multivendor) | V2-010 | Reference-only | Study Zomato-like grocery/food UX; do not fork backend/runtime. | License/provenance review if copying code. | Catalog/store UX notes. |
| [shadcn/ui](https://github.com/shadcn-ui/ui) | V2-013, V2-037, V2-064 | Adapter/copy-owned | Own copied components in `apps/operator-dashboard/src/components/ui`. | Storybook, Playwright, axe. | Dialog/button/table shell. |
| [Radix Primitives](https://github.com/radix-ui/primitives) | V2-013, V2-037, V2-064 | Dependency | Accessible dialogs, menus, tabs, tooltips. | Focus trap, SSR, axe tests. | Dialog, Select, Tabs. |
| [React Hook Form](https://github.com/react-hook-form/react-hook-form) | V2-013, V2-017, V2-037, V2-064 | Dependency/adapter | Client form state for QR/BYO/onboarding forms; server remains authority. | Error focus, disabled submit, stale conflict tests. | QR create and BYO source forms. |
| [Zod](https://github.com/colinhacks/zod) | V2-013, V2-017, V2-037, V2-064 | Dependency/adapter | Client-side schema validation aligned with OpenAPI/server rules. | Fixture/schema conformance. | QR create and BYO metadata schemas. |
| [MSW](https://github.com/mswjs/msw) | V2-013, V2-037, V2-064 | Test-only | Mock V2-004 envelopes for stories and E2E. | Mock-leak smoke, fixture ID rejection. | QR/BYO mock handlers. |
| [Storybook](https://github.com/storybookjs/storybook) | V2-013, V2-037, V2-064 | Test-only/CI | Route-state fixture catalog for operator surfaces. | Visual snapshots, long strings, 200 percent zoom. | QR campaign and BYO mapping stories. |
| [Playwright](https://github.com/microsoft/playwright) | V2-013, V2-014, V2-023, V2-037, V2-064 | CLI/CI gate | Drive public/operator/onboarding/polygon flows and capture screenshots. | E2E, screenshots, mock isolation, no secrets. | `/s/{code}` and operator QR happy/denied paths. |
| [axe-core](https://github.com/dequelabs/axe-core) | V2-013, V2-037, V2-064 | CLI/CI gate | Accessibility scans via Playwright. | Zero-violation gate, canvas/grid exception policy. | Axe QR/BYO/modal fixtures. |
| [Recharts](https://github.com/recharts/recharts) | V2-013, V2-064 | Dependency | Aggregate operator charts for QR/import/support dashboards. | Threshold suppression and snapshot tests. | QR aggregate funnel. |
| [Nivo](https://github.com/plouc/nivo) | V2-013, V2-064 | Reject/defer | Use only if Recharts cannot satisfy chart needs. | Bundle/a11y risk. | Defer. |
| [react-admin](https://github.com/marmelab/react-admin) | V2-013, V2-017 | Reference/adapter only | Borrow data-provider/resource ideas; do not make V2-013 generic CRUD admin. | Authz bypass review. | Pattern notes only. |
| [Refine](https://github.com/refinedev/refine) | V2-013, V2-017 | Reject/defer/evaluate | Resource/data hook reference only. | Avoid admin framework scope creep. | Defer. |
| [Uppy](https://github.com/transloadit/uppy) | V2-029, V2-037 | UI adapter/dependency | Upload progress/retry UI; V2-029 request/finalize/scan remains authority. | Scan fail, quota, object URL redaction. | BYO/catalog import upload widget. |
| [react-spreadsheet-import](https://github.com/UgnisSoftware/react-spreadsheet-import) | V2-037 | Adapter/fork | Column matching UI only; V2-035/server remains authority. | Long columns, formula injection, keyboard tests. | Mapping preview from sanitized fixture. |
| [Glide Data Grid](https://github.com/glideapps/glide-data-grid) | V2-017, V2-035, V2-037 | Dependency/adapter | Large safe row summaries, proposal review, controlled edits. | Keyboard, focus, screen-reader fallback, paste policy. | Read-only proposal/rejected-row grid. |
| [ExcelJS](https://github.com/exceljs/exceljs) | V2-037 | Narrow dependency | Browser header/sample preview only after upload finalization. | Formula/huge-file/memory tests. | XLSX preview headers. |
| [PapaParse](https://github.com/mholt/PapaParse) | V2-037 | Dependency | Browser CSV preview for headers/sample rows only. | Encoding, formula, PII log tests. | CSV preview in upload/mapping flow. |
| [node-qrcode](https://github.com/soldair/node-qrcode) | V2-017, V2-064 | Dependency/adapter | Generate plain QR assets from signed Zapna URLs. | Decode/print-size/revocation tests. | Plain black-white QR asset. |
| [qr-code-styling](https://github.com/kozakdenys/qr-code-styling) | V2-064 | Defer/use cautiously | Optional styled QR output only after scan reliability evidence. | Print/device scan matrix. | Defer behind non-prod flag. |
| [Play Install Referrer RN](https://github.com/uerceg/play-install-referrer-react-native) | V2-010, V2-064 | Adapter/build in-house preferred | Android referrer -> attribution endpoint; no iOS deterministic claim. | Expo/New Architecture/EAS proof, duplicate/expired/suspended tests. | Interface + fake, production flag false. |

## Catalog, Search, Import, Data Quality, And Uploads

| Candidate | Specs | Boundary | Integration plan | Evidence/gates | First slice |
|---|---|---|---|---|---|
| [Medusa](https://github.com/medusajs/medusa) | V2-024 | Reference-only | Study product/variant/channel modules; keep Zapna Postgres/RLS model. | Schema comparison memo. | Map terms to `master_product`/`store_listing`. |
| [Saleor](https://github.com/saleor/saleor) | V2-024 | Reference-only | Use channel/category/attribute ideas only; no GraphQL/platform import. | Modeling review. | Extract category/channel lessons. |
| [Spree](https://github.com/spree/spree) | V2-024 | Reference-only | Taxonomy/stock pattern reference; no Rails dependency. | DDL gap notes. | Review stock/location vocabulary. |
| [Solidus](https://github.com/solidusio/solidus) | V2-024 | Reference-only | Mature commerce modeling reference only. | DDL gap notes. | Same as Spree. |
| [Vendure](https://github.com/vendurehq/vendure) | V2-024 | Reject/defer, license caution | Read concepts only; no dependency/fork for MVP. | Legal decision if reconsidered. | Explicit reference-only note. |
| [shopspring/decimal](https://github.com/shopspring/decimal) | V2-024, V2-025 | Dependency | Exact quantities/UOM/weighted rounding; money remains integer paise. | Golden tests for numeric precision and JSON string policy. | Decimal parser wrapper. |
| [Meilisearch](https://github.com/meilisearch/meilisearch) | V2-018 | Sidecar/service | Outbox worker reloads V2-024 rows -> tenant/outlet documents -> active index alias. | CE/version decision, no raw query logging, alias/rebuild/DLQ tests. | Default-off index and settings snapshot. |
| [meilisearch-go](https://github.com/meilisearch/meilisearch-go) | V2-018 | Adapter/dependency | Own `catalog/search/provider`; SDK use banned outside adapter. | Fake provider plus real Meili integration tests. | `SearchProvider` with task polling. |
| [instant-meilisearch](https://github.com/meilisearch/instant-meilisearch) | V2-018 | Reject/defer | No direct client-to-Meili in MVP; API-proxied search only. | Security approval required for any direct tenant token. | None. |
| [Bleve](https://github.com/blevesearch/bleve) | V2-018 | Test-only/defer | Optional embedded fixture engine; production fallback remains Postgres. | Ranking parity fixtures if used. | Skip unless Meili fake is needed. |
| [Excelize](https://github.com/qax-os/excelize) | V2-025, V2-029, V2-033 | Dependency | Sanitized XLSX -> parser -> staging DTOs, digests, errors. | Hidden sheet, formula, macro, external-link, limit tests. | `generic_xlsx_catalog_v1` parser. |
| [csvutil](https://github.com/jszwec/csvutil) | V2-025, V2-033 | Dependency | CSV/TSV -> field dictionary aliases -> typed staging rows. | Header, encoding, row-limit, duplicate-code fixtures. | `generic_csv_catalog_v1` parser. |
| [gocsv](https://github.com/gocarina/gocsv) | V2-025, V2-033 | Reject/defer alternative | Keep only as fallback candidate if csvutil fails. | Comparative spike only. | None. |
| [go-playground/validator](https://github.com/go-playground/validator) | V2-025 | Selective dependency | Shape checks only; business rules remain explicit validators. | Error-code mapping tests. | Simple struct validation. |
| [adrg/strutil](https://github.com/adrg/strutil) | V2-025 | Dependency | Implement stable lexical/product-name scoring. | Golden score buckets and version freeze. | Normalize + name score prototype. |
| [lithammer/fuzzysearch](https://github.com/lithammer/fuzzysearch) | V2-025 | Adapter/test-only/defer | Candidate recall helper only if strutil is insufficient. | Recall fixture comparison. | Defer. |
| [gs1-go](https://github.com/authenticvision/gs1-go) | V2-025 | Adapter/evaluate | Parse GS1/GTIN syntax; Zapna validates conflicts and check digits. | GTIN/EAN/UPC fixtures. | Local parser spike. |
| [boombuler/barcode](https://github.com/boombuler/barcode) | V2-025 | Test-only | Generate barcode fixture assets. | Reproducible fixture generation. | Barcode test fixture generator. |
| [Open Food Facts Go](https://github.com/openfoodfacts/openfoodfacts-go) | V2-025 | Adapter/defer | Optional GTIN enrichment creates proposals/source facts, never canonical writes. | Data-license, retention, source-hash fixtures. | Disabled adapter interface. |
| [Open Food Facts Python](https://github.com/openfoodfacts/openfoodfacts-python) | V2-025 | CLI/offline defer | Offline enrichment/profiling only if Python tooling is approved. | No production path evidence. | None. |
| [Open Food Facts Server](https://github.com/openfoodfacts/openfoodfacts-server) | V2-025 | Reference-only/reject | Product-data concepts only; AGPL/data obligation caution. | License/data reuse review. | None. |
| [RapidFuzz](https://github.com/rapidfuzz/RapidFuzz) | V2-025, V2-035 | Sidecar/CLI wrapper | Scrubbed headers/UOM/category/name hints -> deterministic scores -> review proposals. | Golden matching vectors, PII-safe inputs, threshold ownership. | Header/UOM fuzzy scorer for fake mapping. |
| [dedupe](https://github.com/dedupeio/dedupe) | V2-025, V2-035 | Sidecar/adapt/defer | Duplicate candidate generation only; no auto-merge. | Label provenance, false-positive review, training data retention. | Offline duplicate candidate generation. |
| [Splink](https://github.com/moj-analytical-services/splink) | V2-025, V2-035 | Offline diagnostics | Probabilistic linkage reports for QA/moderators, not request path. | Reproducible snapshot report. | Test-only comparison against RapidFuzz/dedupe. |
| [pgvector](https://github.com/pgvector/pgvector) | V2-025, V2-035 | Reject/defer for MVP | Embeddings/vector retrieval conflict with current V2-035 restrictions. | Future privacy/model-eval decision required. | None. |
| [DuckDB](https://github.com/duckdb/duckdb) | V2-017, V2-025, V2-033 | Worker/CLI wrapper | Profile safe staging/canonical snapshots for counts, nulls, duplicates, mismatch summaries. | Resource limits, temp cleanup, raw data retention rules. | Local dry-run profiler. |
| [Frictionless](https://github.com/frictionlessdata/frictionless-py) | V2-025, V2-033 | CLI/CI gate | Validate tabular source schemas/profiles; Go validators remain runtime authority. | Accepted/rejected source schema fixtures. | Generic CSV fixture package. |
| [Great Expectations](https://github.com/great-expectations/great_expectations) | V2-025, V2-033 | Test-only/defer | Rich data-quality suites only if lighter contracts are insufficient. | Deterministic expectation evidence. | Spike against certified fixture bundle. |
| [Data Contract CLI](https://github.com/datacontract/datacontract-cli) | V2-025, V2-032, V2-033 | CLI/CI gate | Version staging DTO and source handoff schemas. | Breaking-change CI and schema evidence. | V2-033 staging DTO gate. |
| [OpenRefine](https://github.com/OpenRefine/OpenRefine) | V2-017, V2-025, V2-033 | Reference-only | Borrow facets/clustering UX ideas; never send raw merchant exports to external OpenRefine. | Design review evidence. | Review UX notes. |
| [Label Studio](https://github.com/HumanSignal/label-studio) | V2-017, V2-025, V2-035 | Reference/test-only | Use labeling workflow ideas and sanitized label exports for golden suites. | Reviewer agreement and label export evidence. | JSON label export format. |
| [promptfoo](https://github.com/promptfoo/promptfoo) | V2-025, V2-035 | CLI/CI gate | Run AI mapping evals for schema validity, PII rejection, prompt injection, cost thresholds. | Fake-provider and approved-gateway isolation. | CI fake-provider eval suite. |
| [react-jsonschema-form](https://github.com/rjsf-team/react-jsonschema-form) | V2-017, V2-025, V2-035, V2-037 | UI adapter/dependency | JSON Schema -> mapping/profile/ack forms; server validation remains authority. | Schema drift and required-ack tests. | Profile approval acknowledgement form. |
| [AWS SDK Go v2](https://github.com/aws/aws-sdk-go-v2) | V2-029, V2-052 | Storage adapter dependency | Presigned upload, metadata HEAD, evidence/object-lock operations if AWS is chosen. | Signed policy, encryption, object version/hash tests. | S3 adapter with local fake. |
| [minio-go](https://github.com/minio/minio-go) | V2-029, V2-052 | Storage adapter alternative | S3-compatible client behind same `ObjectStore`/evidence interface. | Same storage contract suite. | Use behind interface only. |
| [MinIO server](https://github.com/minio/minio) | V2-029 | Caution/reference | Avoid runtime deployment without AGPL/legal review. | License decision required. | None. |
| [ClamAV](https://github.com/Cisco-Talos/clamav) | V2-029 | External sidecar/service | Scanner worker streams object to clamd; sets scan state clean/quarantine/fail. | Signature update SLO, clean/malware/down/stale tests. | Staging clamd integration. |
| [go-clamd](https://github.com/dutchcoders/go-clamd) | V2-029 | Adapter/evaluate | Thin clamd socket client wrapper; replace if stale. | Protocol fixture and maintenance review. | One client spike. |
| [mimetype](https://github.com/gabriel-vasile/mimetype) | V2-029 | Dependency | Magic-number sniffing; never trust declared MIME. | Mismatch, binary CSV, OOXML/PDF fixtures. | Finalize-time sniff function. |
| [govips](https://github.com/davidbyttow/govips) | V2-029 | Dependency | Decode images, strip EXIF, emit immutable variants. | GPS/device metadata removal and checksum tests. | Product image thumb/medium pipeline. |
| [imgproxy](https://github.com/imgproxy/imgproxy) | V2-029 | Sidecar/defer | Optional image resize/proxy service if govips pipeline is insufficient. | CDN/variant parity, URL signing review. | Defer. |
| [qpdf](https://github.com/qpdf/qpdf) | V2-029 | CLI/sidecar sanitizer | Structural PDF checks/rewrite before ready state. | JS, embedded file, encrypted PDF fixtures. | PDF reject-only staging check. |

## BYO ERP, Tally, And Local Connector Candidates

Common gate for Tally/local-agent candidates: no runtime MVP dependency, no
public endpoint, no local-agent enablement, no credentials, no writeback. Any
future reuse must pass V2-032 registry approval, V2-033 certification fixtures,
license/provenance/security review, and forbidden-write tests.

| Candidate | Specs | Boundary | Integration plan | Evidence/gates | First slice |
|---|---|---|---|---|---|
| [TallyConnector](https://github.com/Accounting-Companion/TallyConnector) | V2-033, V2-065 | Research only | Possible future fork/provenance candidate; no MVP import. | License unclear locally, write-surface threat model. | Threat-model notes only. |
| [tally-database-loader](https://github.com/dhananjay1405/tally-database-loader) | V2-033 | Fork/adapt for fixtures | Generate sanitized Tally-like exports for V2-033 fixture manifests. | DTO oracle, digest, no live ERP access. | One sanitized CSV/JSON fixture. |
| [Tally.Py](https://github.com/aadil-sengupta/Tally.Py) | V2-033 | Fork snippets only | XML template knowledge for positive/negative parser fixtures. | XXE blocked, import/execute rejected. | Fixture templates only. |
| [tally-mcp-server](https://github.com/dhananjay1405/tally-mcp-server) | V2-033 | Reference/reject for MVP | Live local access pattern is high risk and conflicts with V2-034 deferred boundary. | Rejection/deferred rationale. | Record anti-pattern. |
| [Python_Tally](https://github.com/saivineeth100/Python_Tally) | V2-033 | Reference only | Sample usage informs forbidden-live-access tests. | No runtime import, provenance note. | Anti-pattern test cases. |
| [TallyXmlsGenerator](https://github.com/Accounting-Companion/TallyXmlsGenerator) | V2-033 | Reference only | XML generation ideas for parser fixture oracle. | Mutation XML appears only in rejection fixtures. | XML fixture oracle spike. |
| [Tally-Automation](https://github.com/hashfx/Tally-Automation) | V2-033 | Reference/reject | Write-capable automation conflicts with MVP. | Forbidden operation static/runtime tests. | Denylist examples. |

## Maps, Readiness, Events, Audit, Observability, And Payments

| Candidate | Specs | Boundary | Integration plan | Evidence/gates | First slice |
|---|---|---|---|---|---|
| [OSRM backend](https://github.com/Project-OSRM/osrm-backend) | V2-014, V2-023 | Sidecar/service | Own `services/core/internal/location/providers/osrm`; route/table calls store `osrm_graph_id`. | Graph source/cadence/owner, no public demo URL, golden drift, health. | Fake OSRM server and parser tests. |
| [Valhalla](https://github.com/valhalla/valhalla) | V2-014 | Evaluate | Routing alternative only if OSRM cannot satisfy coverage/ops needs. | Comparative routing and license review. | Defer. |
| [GraphHopper](https://github.com/graphhopper/graphhopper) | V2-014 | Evaluate | Routing alternative; avoid dual routing engines in MVP. | Comparative routing and license review. | Defer. |
| [PostGIS](https://github.com/postgis/postgis) | V2-014 | DB extension/dependency | `ST_Covers` and geometry validity are serviceability authority. | Extension/legal/package review, boundary fixtures. | Geometry/geography migration and boundary tests. |
| [H3](https://github.com/uber/h3) and [h3-go](https://github.com/uber/h3-go) | V2-014 | Dependency/cache hint | H3 prefilter/cache/ETA confidence only; near-boundary forces PostGIS. | Resolution decision and near-boundary tests. | H3 cache key fixture. |
| [S2 Geometry](https://github.com/google/s2geometry) | V2-014 | Evaluate | Alternative spatial cells if H3 fails India/pilot needs. | Comparative cell/edge fixture review. | Defer. |
| [MapLibre GL JS](https://github.com/maplibre/maplibre-gl-js) | V2-014 | Operator UI adapter | Polygon editor canvas emits GeoJSON to server validation. | Tile/style/token origin policy, vertex-table fallback. | Mock editor shell. |
| [MapLibre React Native](https://github.com/maplibre/maplibre-react-native) | V2-014 | Evaluate/defer | Native map rendering only if mobile maps reopen. | Expo/New Architecture review. | Defer. |
| [Mapbox GL Draw](https://github.com/mapbox/mapbox-gl-draw) | V2-014 | Fork/adapt/evaluate | Polygon editing model if compatible with MapLibre/operator constraints. | Import-boundary lint, token policy. | Editor spike. |
| [Turf](https://github.com/Turfjs/turf) | V2-014 | UI dependency, advisory | Client hints for self-intersection/area/vertex warnings before submit. | Server/PostGIS remains authority. | Prevalidation fixtures. |
| [go-geom](https://github.com/twpayne/go-geom) | V2-014 | Backend dependency | Parse/normalize GeoJSON/WKB/EWKB before PostGIS storage. | Invalid geometry, ring closure, antimeridian fixtures. | Geometry parser package. |
| [orb](https://github.com/paulmach/orb) | V2-014 | Backend helper | Bbox/centroid/distance helper around polygon workflows. | Compare advisory output to PostGIS fixtures. | Bbox/centroid test helpers. |
| [rbush](https://github.com/mourner/rbush) | V2-014 | Evaluate | Client-side spatial index for editor hints only. | Must not decide serviceability. | Defer. |
| [Dub](https://github.com/dubinc/dub) | V2-064 | Reference-only | Link attribution product patterns only; license caution. | Legal review before any fork. | Attribution UX notes. |
| [CUE](https://github.com/cue-lang/cue) | V2-023 | CLI/CI gate | Validate readiness manifests and gate result JSON. | Decide CUE vs JSON Schema; `schema_invalid` failures. | Encode launch gate schema. |
| [Open Policy Agent](https://github.com/open-policy-agent/opa) | V2-023 | CLI/policy gate | Evaluate waiver, expiry, non-waivable, and scope rules. | Rego tests for PAY/API/TENANCY failures. | Launch policy tests. |
| [testcontainers-go](https://github.com/testcontainers/testcontainers-go) | V2-023, V2-014, V2-012, V2-051, V2-052 | Test-only | Start Postgres/PostGIS, OSRM fake, Razorpay fake, and provider fixtures. | Docker availability and deterministic seeds. | Shared Postgres/PostGIS harness. |
| [gotestsum](https://github.com/gotestyourself/gotestsum) | V2-023 | CLI/CI evidence | Wrap Go tests and emit JUnit/JSON artifacts. | Artifact paths/hashes captured by gate runner. | `go test` wrapper output contract. |
| [Schemathesis](https://github.com/schemathesis/schemathesis) | V2-023, V2-050 | CLI/CI gate | OpenAPI fuzz/contract smoke against local/staging API. | Avoid mutating live/payment paths except sandbox idempotent flows. | Read-only and fake-backed endpoint fuzzing. |
| [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) | V2-051 | Runtime/CI dependency | Go JSON Schema 2020-12 validation before publish/dispatch. | OpenAPI 3.1 compatibility fixtures. | Validate one payment/location event fixture. |
| [Ajv](https://github.com/ajv-validator/ajv) | V2-051 | TS/CI dependency | Validate generated event registry and TS fixtures. | JSON files remain source of truth. | Generated registry check. |
| [invopop/jsonschema](https://github.com/invopop/jsonschema) | V2-051 | Scaffold adapter | Generate draft schemas from Go types, then commit reviewed schema. | Generated schemas are not unreviewed authority. | Spike one internal event. |
| [Watermill](https://github.com/ThreeDotsLabs/watermill) | V2-051 | Reference/adapt | Borrow dispatcher/retry/DLQ ideas; do not replace Postgres outbox. | Document copied patterns. | Dispatcher pattern note. |
| [CloudEvents Go SDK](https://github.com/cloudevents/sdk-go) | V2-051 | Adapter/test-only | Optional interop conversion tests; Zapna envelope stays canonical. | No "latest" routing or storage authority. | Envelope conversion test. |
| [pgaudit](https://github.com/pgaudit/pgaudit) | V2-052 | DB extension supplement | DB audit logs feed secure retention; `audit_event` remains app authority. | Extension support/legal/log PII review. | Staging-only config proof. |
| [Microsoft Presidio](https://github.com/microsoft/presidio) | V2-052 | Evaluate sidecar/test tool | Scan evidence/log/export samples for PII findings and store codes/counts only. | India-specific false positives and deterministic allow/deny rules. | Offline PII scan fixtures. |
| [OpenTelemetry Go](https://github.com/open-telemetry/opentelemetry-go) | V2-014, V2-012, V2-051, V2-052, V2-023 | Dependency | Own `services/core/internal/observability`; spans for location/payments/events/retention jobs. | No raw payload/PII attributes. | Instrument one location and Razorpay fake flow. |
| [OpenTelemetry Collector](https://github.com/open-telemetry/opentelemetry-collector) | V2-023 and platform | Sidecar/service | Services emit OTLP; collector scrubs/exports to platform backend. | Config ownership and denylisted attributes. | Local collector config. |
| [Prometheus Go client](https://github.com/prometheus/client_golang) | Platform/all assigned specs | Dependency | Low-cardinality `/metrics` wrappers. | No tenant/customer/provider object IDs as labels. | Metrics registry wrapper. |
| [razorpay-go](https://github.com/razorpay/razorpay-go) | V2-012, V2-023 | Backend adapter dependency | Own `services/core/internal/payments/razorpay`; Orders, fetches, refunds, Route/settlement where SDK fits. | All live flags off, raw-body webhook verification, fake/sandbox fixtures. | Adapter interface + fake client + sandbox order/refund fixtures. |
| [razorpay-node](https://github.com/razorpay/razorpay-node) | V2-012 | Tooling/reference | Optional fixture/admin diagnostics only; Go remains backend money path. | No production money path in Node. | Fixture generator if Go SDK lacks coverage. |
| [razorpay-python](https://github.com/razorpay/razorpay-python) | V2-012 | Reference/tooling | Optional reconciliation utilities only if Python sidecars already exist. | Avoid adding runtime language just for payments. | Reference-only until needed. |
| [react-native-razorpay](https://github.com/razorpay/react-native-razorpay) | V2-012, V2-010 future | Evaluate/defer | Mobile bridge receives server-created order and public key only. | Expo/New Architecture review, no client secrets/authority. | Typed mock payment bridge. |
| Razorpay official docs | V2-012 | Reference-only | Provider behavior defaults for orders, signatures, webhooks, refunds, Route, settlements. | Cannot close live evidence; manifest required. | Link docs to adapter contract tests. |

## Spec-Level First Slices

| Spec | Highest-value first OSS-backed slice |
|---|---|
| V2-001 | Add Gitleaks, OSV, Syft, Grype, Cosign, actionlint, zizmor, gosec, Licensee as report-only CI gates, then promote to blocking. |
| V2-004 | Build chi + Huma + pgx/sqlc/goose baseline with tenant tx helper and route metadata. |
| V2-010 | Expo shell with generated-client bootstrap, QR/store route placeholders, FlashList catalog grid, and disabled checkout/payment surfaces. |
| V2-013 | shadcn/Radix/TanStack Table operator shell with QR/BYO read-only panels and MSW fixtures. |
| V2-014 | PostGIS + H3 + fake OSRM contract tests; MapLibre/Turf editor shell remains server-validated. |
| V2-017 | Treat V2-035 as required for BYO MVP; use TanStack/Glide grids for import/reconciliation review only. |
| V2-018 | Default-off Meilisearch CE projection with meilisearch-go adapter, fake provider, and Postgres fallback. |
| V2-023 | CUE manifest validation, OPA waiver policy, gotestsum evidence, and Schemathesis read-only contract smoke. |
| V2-024 | Reference commerce platforms only; adopt decimal wrapper and resolve import enum/outlet scope with V2-025. |
| V2-025 | CSV/XLSX parser staging, deterministic validation, fuzzy scoring, and data-quality CI gates. |
| V2-026 | Kratos adapter as identity/proof authority; defer local WebAuthn/TOTP stores; add go-jose proof tokens. |
| V2-029 | Upload request/finalize/scan-clean path for catalog sheets and product images using MIME sniffing, ClamAV lane, and image sanitizer. |
| V2-032 | Rename behavior around `byo_import`; no external system-of-record mode in APIs, flags, or UI copy. |
| V2-033 | Generic CSV/XLSX source adapter staging contract with Tally fixtures as certification inputs only. |
| V2-035 | RapidFuzz/promptfoo backed fake-provider AI mapping eval path; no embeddings/vector search in MVP. |
| V2-037 | Uppy upload UX plus spreadsheet preview/mapping review; backend/parser remains authoritative. |
| V2-048 | Implement in-house flag/kill-switch evaluator; defer GrowthBook/experiment platform scope. |
| V2-050 | Keep Huma -> OpenAPI -> openapi-typescript as the primary contract path; use Redocly/Spectral/oasdiff gates. |
| V2-051 | JSON Schema source tree with Go/Ajv validation and one payment/location event fixture. |
| V2-052 | App audit remains authority; add evidence storage adapter, PII scan fixtures, OTel/Prometheus redaction rules. |
| V2-064 | Plain node-qrcode assets and explicit store suggestion flow; styled QR and install-referrer attribution remain gated. |
| V2-012 | Razorpay-go adapter behind fake/sandbox, webhook ledger, refund idempotency, and live-money production gates through `razorpay_production_evidence_manifest`. |

## Recommended Execution Order

1. Add the required OSS/vendor decision section to active specs as they are
   touched, using this report as the first draft.
2. Provider naming, AI mapping core status, V2-048 experiment scope, QR route
   ownership, and upload MVP kinds were resolved in the 2026-06-27 spec-update
   pass. Remaining follow-ups before dependency install: import source enum
   steward approval and V2-032 wording/source-registry owner review.
3. Lock the boring foundation first: chi, Huma, pgx, sqlc, goose, River,
   OpenAPI gates, CI security gates, and generated clients.
4. Build upload/parser/mapping slices next: V2-029, V2-033, V2-035, V2-025,
   V2-017, and V2-037 should move together through fake-backed contracts.
5. Add UX libraries after API contracts are visible, so Expo/operator surfaces
   consume generated clients and do not invent authority.
6. Add default-off projections and providers: Meilisearch, OSRM, Razorpay
   sandbox, OTel collector, and evidence storage should all ship behind flags,
   fakes, and rollback paths.
7. Keep reference-only repositories in design notes unless a later decision
   explicitly promotes them to dependency, adapter, sidecar, or fork.
