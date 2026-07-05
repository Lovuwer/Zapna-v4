# OSS Repository Research Addendum

Generated: 2026-06-27

Status: research addendum only. This file is not production approval and does
not supersede any numbered spec by itself.

Scope: targeted open-source and vendor-reference discovery for the Zapna V3
spec bundle, with emphasis on the active MVP set in
`specs/_mvp_merged_spec_set.md`. Initial research was read-only. Follow-up
spec updates on 2026-06-27 applied the recommended OSS/vendor decision sections
to the first-slice specs and aligned active payment references to Razorpay.

## Executive Findings

1. The repo already has the right governance rule in
   `specs/_spec_creation_governance.md`: every new active spec must include an
   `OSS/vendor research and build-vs-fork decision` section.
2. Follow-up edits on 2026-06-27 added that section to the recommended
   first-slice specs. This addendum remains a seed inventory and dated research
   artifact; the numbered specs now carry the implementation-facing decision
   records.
3. The highest-leverage path is to use established dependencies and adapters for
   infrastructure, import, search, maps, auth, testing, and mobile UI. Full
   commerce platforms are useful as schema and workflow references, but they
   should not be wholesale forks for the MVP because Zapna's tenant/RLS/BYO ERP
   flow is custom.
4. `specs/V2-012-razorpay-full-integration.md` exists and declares Razorpay as
   the production payment provider path for prepaid payments. Follow-up edits
   tombstoned the old PhonePe V2-012 file as a superseded legacy reference and
   aligned active V2-003, V2-017, V2-023, route, metric, secret, source, smoke,
   and MVP support docs to Razorpay.
5. Several attractive projects are copyleft or open-core. They can still be
   useful, but adoption needs explicit license/legal review and an adapter or
   external-service boundary.

## Method And Verification Limits

- Five parallel read-only research agents each handled 1-5 specs.
- Local files were searched for existing GitHub/source references and for the
  governance section.
- Web search was used to spot-check key repos, licenses, and current docs.
- The local `gh` CLI account token is invalid, and anonymous GitHub API access
  was rate-limited. Star counts and full metadata were therefore not treated as
  authoritative in this pass.
- Every candidate below still requires the governance gates: license/legal,
  security, provenance, SBOM, vulnerability scan, data/privacy, maintenance,
  wrapper boundary, rollback plan, and owner approval.

## Immediate Shortlist

These are the strongest candidates to consider first because they line up with
the active MVP architecture and are likely to reduce real engineering work.

| Area | Candidate | URL | Preliminary decision | Why first |
|---|---|---|---|---|
| Go API | chi | https://github.com/go-chi/chi | Use | Matches Go `net/http` router baseline. |
| Go OpenAPI | Huma | https://github.com/danielgtaylor/huma | Use | OpenAPI 3.1 from Go handlers. |
| DB | pgx | https://github.com/jackc/pgx | Use | Strong Postgres/RLS/transaction fit. |
| SQL codegen | sqlc | https://github.com/sqlc-dev/sqlc | Use | Type-safe SQL while keeping queries visible. |
| Migrations | goose | https://github.com/pressly/goose | Use | SQL migration baseline already named in specs. |
| Jobs | River | https://github.com/riverqueue/river | Use | Postgres-native transactional jobs. |
| Mobile foundation | Expo | https://github.com/expo/expo | Use | Customer/operator companion app baseline. |
| Server state | TanStack Query | https://github.com/TanStack/query | Use | Cache/stale/retry UX without making cache authority. |
| Mobile catalog lists | FlashList | https://github.com/Shopify/flash-list | Use | Fast grocery/product grids in React Native. |
| Web ops UI | shadcn/ui | https://github.com/shadcn-ui/ui | Adapt | Copy-owned dense operator primitives. |
| Data grids | TanStack Table | https://github.com/TanStack/table | Use | Import queues, review tables, reconciliation. |
| Upload UX | Uppy | https://github.com/transloadit/uppy | Use/adapt | Upload progress and restrictions, with V2-029 backend authority. |
| XLSX import | Excelize | https://github.com/qax-os/excelize | Use | Go-side XLSX parser for BYO ERP uploads. |
| CSV import | csvutil | https://github.com/jszwec/csvutil | Use | CSV row mapping in Go workers. |
| Search | Meilisearch | https://github.com/meilisearch/meilisearch | Use CE only | Search projection already appears in specs. |
| Search SDK | Meilisearch Go | https://github.com/meilisearch/meilisearch-go | Use | Backend indexing adapter. |
| Fuzzy matching | RapidFuzz | https://github.com/rapidfuzz/RapidFuzz | Use behind sidecar/wrapper | Strong deterministic matching for mapping/dedup. |
| Entity dedup | dedupe | https://github.com/dedupeio/dedupe | Adapt | Candidate generation for product/entity matching. |
| Routing | OSRM backend | https://github.com/Project-OSRM/osrm-backend | Use | ETA/table routing already named in V2-014. |
| Geometry | Turf | https://github.com/Turfjs/turf | Use lightly | Client/operator geometry QA hints. |
| Geo cache | H3 | https://github.com/uber/h3 | Use | Serviceability cache/prefilter cells. |
| Maps UI | MapLibre GL JS | https://github.com/maplibre/maplibre-gl-js | Adapt | Open map canvas alternative for operator tools. |
| Flags API | OpenFeature Go SDK | https://github.com/open-feature/go-sdk | Adapt | Vendor-neutral flag interface shape. |
| Flags engine | GO Feature Flag | https://github.com/thomaspoignant/go-feature-flag | Adapt | Lightweight Go evaluator patterns. |
| Step-up auth | go-webauthn | https://github.com/go-webauthn/webauthn | Adapt/backup | Passkey/WebAuthn backend if not delegated to Kratos. |
| Authz | OpenFGA | https://github.com/openfga/openfga | Adapt | Fine-grained case/support authorization patterns. |
| Observability | OpenTelemetry Go | https://github.com/open-telemetry/opentelemetry-go | Use | Traces/spans across API/jobs. |
| Metrics | Prometheus Go client | https://github.com/prometheus/client_golang | Use | Service metric instrumentation. |
| Security gate | Gitleaks | https://github.com/gitleaks/gitleaks | Use | Secret scanning. |
| Dependency gate | OSV Scanner | https://github.com/google/osv-scanner | Use | Vulnerability scanning. |
| SBOM | Syft | https://github.com/anchore/syft | Use | SBOM generation. |
| Image/file scan | Grype | https://github.com/anchore/grype | Use | SBOM/image vulnerability scanning. |
| Signing | Cosign | https://github.com/sigstore/cosign | Use | Artifact/image signing. |
| Razorpay | razorpay-go | https://github.com/razorpay/razorpay-go | Use behind adapter | Official Go SDK for V2-012 Razorpay provider adapter. |

## Candidate Matrix

### Platform, API, DB, Jobs, And Release Engineering

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-001/V2-004 | chi | https://github.com/go-chi/chi | MIT | Go | Use | Router/middleware baseline. |
| V2-001/V2-004/V2-050 | Huma | https://github.com/danielgtaylor/huma | MIT | Go | Use | OpenAPI 3.1 and JSON Schema API contracts. |
| V2-004 | pgx | https://github.com/jackc/pgx | MIT | Go/Postgres | Use | Postgres access, transactions, RLS session settings. |
| V2-004 | sqlc | https://github.com/sqlc-dev/sqlc | MIT | Go/SQL | Use | Type-safe generated DB code. |
| V2-001/V2-004 | goose | https://github.com/pressly/goose | MIT | Go/SQL | Use | Database migrations. |
| V2-004/V2-018/V2-025/V2-051 | River | https://github.com/riverqueue/river | MPL-2.0 | Go/Postgres | Use | Background jobs and transactional enqueue. |
| V2-051 | Watermill | https://github.com/ThreeDotsLabs/watermill | MIT | Go | Reference/adapt | Event-driven/outbox patterns. |
| V2-051 | CloudEvents Go SDK | https://github.com/cloudevents/sdk-go | Apache-2.0 | Go | Adapt | Envelope conventions and interop tests. |
| V2-050 | oapi-codegen | https://github.com/oapi-codegen/oapi-codegen | Check license before use | Go | Evaluate | Go server/client code from OpenAPI. |
| V2-050 | openapi-typescript | https://github.com/openapi-ts/openapi-typescript | MIT | TS | Use | Generated client types. |
| V2-050 | Orval | https://github.com/orval-labs/orval | MIT | TS | Spike/use | Generated clients and TanStack Query hooks. |
| V2-050 | Redocly CLI | https://github.com/Redocly/redocly-cli | MIT | Node/TS | Use | OpenAPI linting. |
| V2-050 | Spectral | https://github.com/stoplightio/spectral | Apache-2.0 | Node/TS | Use | Custom OpenAPI rules. |
| V2-050 | oasdiff | https://github.com/oasdiff/oasdiff | Apache-2.0 | Go/CLI | Use/adapt | Breaking-change detection. |
| V2-051 | santhosh-tekuri/jsonschema | https://github.com/santhosh-tekuri/jsonschema | Apache-2.0 | Go | Use | JSON Schema 2020-12 validation. |
| V2-051 | Ajv | https://github.com/ajv-validator/ajv | MIT | TS/Node | Use | TS-side JSON Schema validation. |
| V2-051 | invopop/jsonschema | https://github.com/invopop/jsonschema | MIT | Go | Adapt | Schema scaffold generation from Go types. |
| V2-023 | CUE | https://github.com/cue-lang/cue | Apache-2.0 | Go/CLI | Adapt | Gate/readiness manifest validation. |
| V2-023 | Open Policy Agent | https://github.com/open-policy-agent/opa | Apache-2.0 | Go/Rego | Adapt | Waiver/gate policy checks. |
| V2-023 | testcontainers-go | https://github.com/testcontainers/testcontainers-go | MIT | Go/Docker | Use | Repeatable Postgres/OSRM/provider fake tests. |
| V2-023 | gotestsum | https://github.com/gotestyourself/gotestsum | Apache-2.0 | Go | Use | JUnit/evidence-friendly Go test output. |
| V2-023/V2-050 | Schemathesis | https://github.com/schemathesis/schemathesis | MIT | Python/CLI | Use in CI | OpenAPI fuzz/contract smoke. |
| V2-001 | Gitleaks | https://github.com/gitleaks/gitleaks | MIT | Go/CLI | Use | Secret scanning. |
| V2-001 | OSV Scanner | https://github.com/google/osv-scanner | Apache-2.0 | Go/CLI | Use | Dependency vulnerability scanning. |
| V2-001 | Syft | https://github.com/anchore/syft | Apache-2.0 | Go/CLI | Use | SBOM generation. |
| V2-001 | Grype | https://github.com/anchore/grype | Apache-2.0 | Go/CLI | Use | Vulnerability scanning over SBOM/images. |
| V2-001 | Cosign | https://github.com/sigstore/cosign | Apache-2.0 | Go/CLI | Use | Artifact signing/verification. |
| V2-001 | Licensee | https://github.com/licensee/licensee | MIT | Ruby | Use | License detection. |
| V2-001 | actionlint | https://github.com/rhysd/actionlint | MIT | Go | Use | GitHub Actions linting. |
| V2-001 | zizmor | https://github.com/zizmorcore/zizmor | MIT | Rust | Use | GitHub Actions security linting. |
| V2-001 | gosec | https://github.com/securego/gosec | Apache-2.0 | Go | Use | Go static security checks. |
| V2-001 | Harden-Runner | https://github.com/step-security/harden-runner | Apache-2.0 | GitHub Action | Use selectively | Runner egress/process monitoring. |
| V2-001 | SLSA GitHub Generator | https://github.com/slsa-framework/slsa-github-generator | Apache-2.0 | GitHub Actions | Adapt/use | Build provenance. |

### Auth, Step-Up, Permissions, And Privacy Controls

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-026 | Ory Kratos | https://github.com/ory/kratos | Apache-2.0 | Go service | Use behind adapter | Identity, sessions, MFA/passkey flows. |
| V2-026 | go-webauthn | https://github.com/go-webauthn/webauthn | BSD-3 | Go | Adapt/backup | WebAuthn/passkey backend. |
| V2-026 | pquerna/otp | https://github.com/pquerna/otp | Apache-2.0 | Go | Use if TOTP needed | TOTP/HOTP implementation. |
| V2-026 | go-jose | https://github.com/go-jose/go-jose | Apache-2.0 | Go | Use | JOSE/JWT/JWK primitives. |
| V2-026/V2-052 | OpenFGA | https://github.com/openfga/openfga | Apache-2.0 | Go service | Adapt | Fine-grained authorization and case grants. |
| V2-026 | Casbin | https://github.com/apache/casbin | Apache-2.0 | Go | Adapt/reference | RBAC/ABAC policy engine patterns. |
| V2-026 | phonenumbers | https://github.com/nyaruka/phonenumbers | MIT | Go | Use | E.164 phone parsing. |
| V2-052 | Microsoft Presidio | https://github.com/microsoft/presidio | MIT | Python | Evaluate | PII detection/redaction support. |
| V2-052 | pgaudit | https://github.com/pgaudit/pgaudit | PostgreSQL license | Postgres extension | Use carefully | DB audit supplement, not app audit authority. |

### Feature Flags, Kill Switches, And Experiments

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-048 | OpenFeature Go SDK | https://github.com/open-feature/go-sdk | Apache-2.0 | Go | Adapt | Vendor-neutral flag API shape. |
| V2-048 | OpenFeature JS SDK | https://github.com/open-feature/js-sdk | Apache-2.0 | JS/TS | Adapt | Web/Expo flag API shape. |
| V2-048 | flagd | https://github.com/open-feature/flagd | Apache-2.0 | Go | Adapt | Deterministic evaluator/service patterns. |
| V2-048 | GO Feature Flag | https://github.com/thomaspoignant/go-feature-flag | MIT | Go | Adapt | Lightweight Go feature-flag implementation. |
| V2-048 | Unleash | https://github.com/Unleash/unleash | Check OSS/enterprise boundary | Node/TS | Reference/adapt | Flag UI and rollout concepts. |
| V2-048 | Flagsmith | https://github.com/Flagsmith/flagsmith | Check license/current edition | Python/JS | Reference | Flag service UX and targeting concepts. |
| V2-048 | GrowthBook | https://github.com/growthbook/growthbook | Open-core, MIT core | TS/Node | Reference | Experiment metrics and rollout UX. |
| V2-048 | GrowthBook Go SDK | https://github.com/growthbook/growthbook-golang | MIT | Go | Evaluate | SDK behavior if GrowthBook used for experiments. |

### Mobile Customer App, Operator UI, And Onboarding UX

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-010 | Expo | https://github.com/expo/expo | MIT | Expo/RN/TS | Use | Mobile app foundation. |
| V2-010 | React Navigation | https://github.com/react-navigation/react-navigation | MIT | RN/TS | Use | Navigation primitives. |
| V2-010 | TanStack Query | https://github.com/TanStack/query | MIT | TS/React/RN | Use | Server state, stale markers, retries. |
| V2-010 | FlashList | https://github.com/Shopify/flash-list | MIT | RN/TS | Use | High-performance product lists. |
| V2-010 | React Native Reanimated | https://github.com/software-mansion/react-native-reanimated | MIT | RN/C++/TS | Use | High-quality gestures/animations. |
| V2-010 | React Native Gesture Handler | https://github.com/software-mansion/react-native-gesture-handler | MIT | RN | Use | Gesture foundation. |
| V2-010 | Bottom Sheet | https://github.com/gorhom/react-native-bottom-sheet | MIT | RN/TS | Use | Cart, filters, store selector, substitution sheets. |
| V2-010 | gluestack-ui | https://github.com/gluestack/gluestack-ui | MIT | RN/Next | Adapt | Shared UI primitives. |
| V2-010 | Tamagui | https://github.com/tamagui/tamagui | MIT-style, verify | RN/Web | Evaluate | Cross-platform UI system. |
| V2-010 | React Native Paper | https://github.com/callstack/react-native-paper | MIT | RN | Evaluate | Production-ready RN components. |
| V2-010 | Enatega multivendor | https://github.com/enatega/food-delivery-multivendor | MIT | Expo/RN/Node | Adapt, not fork | Zomato-like UX reference. |
| V2-013 | shadcn/ui | https://github.com/shadcn-ui/ui | MIT | Next/React | Adapt | Dense web ops UI components. |
| V2-013 | Radix Primitives | https://github.com/radix-ui/primitives | MIT | React | Use | Accessible primitives. |
| V2-013/V2-017/V2-037 | TanStack Table | https://github.com/TanStack/table | MIT | React/TS | Use | Import/review/operator tables. |
| V2-013/V2-037 | TanStack Virtual | https://github.com/TanStack/virtual | MIT | React/TS | Use | Large list/table virtualization. |
| V2-013/V2-037 | React Hook Form | https://github.com/react-hook-form/react-hook-form | MIT | React/TS | Use | Wizard/forms. |
| V2-013/V2-037 | Zod | https://github.com/colinhacks/zod | MIT | TS | Use | Client/schema validation. |
| V2-013 | MSW | https://github.com/mswjs/msw | MIT | TS | Use | Mock API fixtures. |
| V2-013 | Storybook | https://github.com/storybookjs/storybook | MIT | TS/React | Use | Visual state catalog. |
| V2-013/V2-023 | Playwright | https://github.com/microsoft/playwright | Apache-2.0 | TS/Node | Use | E2E, smoke, screenshot tests. |
| V2-013/V2-023 | axe-core | https://github.com/dequelabs/axe-core | MPL-2.0 | JS | Use | Accessibility checks. |
| V2-013 | Recharts | https://github.com/recharts/recharts | MIT | React/TS | Use | Operator/dashboard charts. |
| V2-013 | Nivo | https://github.com/plouc/nivo | MIT | React/TS | Evaluate | Rich charting if Recharts insufficient. |
| V2-013/V2-017 | react-admin | https://github.com/marmelab/react-admin | MIT | React/TS | Adapt | Admin CRUD and data-provider patterns. |
| V2-013/V2-017 | Refine | https://github.com/refinedev/refine | MIT | React/TS | Evaluate | Admin resource/data-provider patterns. |
| V2-037 | Uppy | https://github.com/transloadit/uppy | MIT | React/TS | Use/adapt | Upload progress UX. |
| V2-037 | react-spreadsheet-import | https://github.com/UgnisSoftware/react-spreadsheet-import | MIT | React/TS | Adapt/fork | Column matching/import review UX. |
| V2-037 | Glide Data Grid | https://github.com/glideapps/glide-data-grid | MIT | React/Canvas | Use/adapt | Large mapping/review grids. |
| V2-037 | ExcelJS | https://github.com/exceljs/exceljs | MIT | JS/TS | Use narrowly | Client-side XLSX preview/fixtures. |
| V2-037 | PapaParse | https://github.com/mholt/PapaParse | MIT | JS | Use | Client-side CSV preview. |
| V2-064 | node-qrcode | https://github.com/soldair/node-qrcode | MIT | JS | Use | QR asset generation. |
| V2-064 | qr-code-styling | https://github.com/kozakdenys/qr-code-styling | MIT | JS | Use cautiously | Styled QR, scan reliability caveat. |
| V2-064 | Play Install Referrer RN | https://github.com/uerceg/play-install-referrer-react-native | MIT | RN/Android | Adapt/build in-house | Deferred attribution bridge. |

### Catalog, Commerce Models, Search, Import, Dedup, And Data Quality

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-024 | Medusa | https://github.com/medusajs/medusa | MIT | TS/Node | Adapt ideas | Product/catalog primitives and modules. |
| V2-024 | Saleor | https://github.com/saleor/saleor | BSD-3, verify | Python/Django | Adapt ideas | Mature product/channel/category modeling. |
| V2-024 | Spree | https://github.com/spree/spree | BSD-3 | Ruby/Rails | Adapt ideas | Catalog/taxonomy/stock patterns. |
| V2-024 | Solidus | https://github.com/solidusio/solidus | BSD-3, verify | Ruby/Rails | Reference | Commerce modeling patterns. |
| V2-024 | Vendure | https://github.com/vendurehq/vendure | GPLv3 | TS/Node | Reference only | Headless commerce concepts, license caution. |
| V2-024/V2-025 | shopspring/decimal | https://github.com/shopspring/decimal | MIT | Go | Use | Exact decimal quantities/UOM, not money. |
| V2-025 | Open Food Facts Go | https://github.com/openfoodfacts/openfoodfacts-go | MIT | Go | Use cautiously | Optional GTIN/product lookup adapter. |
| V2-025 | Open Food Facts Python | https://github.com/openfoodfacts/openfoodfacts-python | MIT | Python | Evaluate | Offline enrichment tooling. |
| V2-025 | Open Food Facts Server | https://github.com/openfoodfacts/openfoodfacts-server | AGPL | Perl/JS | Reference only | Product data concepts, license/data caution. |
| V2-018 | Meilisearch | https://github.com/meilisearch/meilisearch | MIT + BUSL split | Rust | Use CE only | Search projection engine. |
| V2-018 | Meilisearch Go | https://github.com/meilisearch/meilisearch-go | MIT | Go | Use | Backend search adapter. |
| V2-018 | instant-meilisearch | https://github.com/meilisearch/instant-meilisearch | MIT, verify | JS | Evaluate | Search UI integration patterns. |
| V2-018 | Bleve | https://github.com/blevesearch/bleve | Apache-2.0 | Go | Build only if needed | Embedded fallback/search fixtures. |
| V2-025/V2-033 | Excelize | https://github.com/qax-os/excelize | BSD-3 | Go | Use | XLSX/XLSM parsing. |
| V2-025/V2-033 | csvutil | https://github.com/jszwec/csvutil | MIT | Go | Use | CSV row-to-struct mapping. |
| V2-025/V2-033 | gocsv | https://github.com/gocarina/gocsv | MIT | Go | Evaluate | Alternative CSV mapping. |
| V2-025 | go-playground/validator | https://github.com/go-playground/validator | MIT | Go | Use selectively | Field validation scaffolding. |
| V2-025 | adrg/strutil | https://github.com/adrg/strutil | MIT | Go | Use | String similarity scoring. |
| V2-025 | lithammer/fuzzysearch | https://github.com/lithammer/fuzzysearch | MIT | Go | Adapt | Lightweight fuzzy matching. |
| V2-025 | authenticvision/gs1-go | https://github.com/authenticvision/gs1-go | MIT, verify | Go | Evaluate | GS1 barcode parsing helpers. |
| V2-025 | boombuler/barcode | https://github.com/boombuler/barcode | MIT | Go | Use for tests | Barcode fixture generation. |
| V2-025/V2-035 | RapidFuzz | https://github.com/rapidfuzz/RapidFuzz | MIT | Python/C++ | Use behind wrapper | Header/UOM/category fuzzy matching. |
| V2-025/V2-035 | dedupe | https://github.com/dedupeio/dedupe | MIT | Python | Adapt | Entity/product duplicate detection. |
| V2-025/V2-035 | Splink | https://github.com/moj-analytical-services/splink | MIT | Python/SQL | Adapt offline | Probabilistic linkage diagnostics. |
| V2-025/V2-035 | pgvector | https://github.com/pgvector/pgvector | PostgreSQL-style, verify | Postgres ext | Optional, gated | Embedding dedup if privacy approval exists. |
| V2-033/V2-017 | DuckDB | https://github.com/duckdb/duckdb | MIT | C++/bindings | Use wrapper | Import profiling and reconciliation snapshots. |
| V2-033/V2-025 | Frictionless | https://github.com/frictionlessdata/frictionless-py | MIT | Python | Adapt | Table Schema validation and data packages. |
| V2-033/V2-025 | Data Contract CLI | https://github.com/datacontract/datacontract-cli | MIT | Python/JS | Use in CI | Versioned import contracts. |
| V2-033/V2-025 | Great Expectations | https://github.com/great-expectations/great_expectations | Apache-2.0 | Python | Adapt selectively | Rich data-quality suites. |
| V2-033/V2-017 | OpenRefine | https://github.com/OpenRefine/OpenRefine | BSD-3 | Java | Adapt patterns | Messy-data cleaning concepts. |
| V2-035 | promptfoo | https://github.com/promptfoo/promptfoo | MIT | TS/CLI | Use in CI | AI mapping eval/red-team tests. |
| V2-035/V2-017 | Label Studio | https://github.com/HumanSignal/label-studio | Apache-2.0 | Python/TS | Adapt patterns | Human review workflows. |
| V2-037/V2-017 | react-jsonschema-form | https://github.com/rjsf-team/react-jsonschema-form | Apache-2.0 | React/TS | Use/adapt | Schema-driven mapping/profile forms. |
| V2-017/V2-013 | Superset | https://github.com/apache/superset | Apache-2.0 | Python/TS | Use separately | Internal read-only dashboards. |
| V2-017/V2-013 | Evidence | https://github.com/evidence-dev/evidence | MIT | JS | Adapt | SQL/Markdown BI as code. |
| V2-017/V2-033 | Grist Core | https://github.com/gristlabs/grist-core | Apache-2.0 | TS/Python | Adapt/fork only | Spreadsheet-like review UX. |

### Uploads, Malware Scanning, Images, And Object Storage

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-029/V2-052 | AWS SDK Go v2 | https://github.com/aws/aws-sdk-go-v2 | Apache-2.0 | Go | Use if AWS | S3 presign, KMS, Object Lock. |
| V2-029/V2-052 | MinIO Go SDK | https://github.com/minio/minio-go | Apache-2.0 | Go | Use if S3-compatible | Object storage client. |
| V2-029 | MinIO server | https://github.com/minio/minio | AGPLv3 | Go service | Caution/reference | S3-compatible server, license review required. |
| V2-029 | ClamAV | https://github.com/Cisco-Talos/clamav | GPL-2.0 | C/C++ daemon | Use as external service | Malware scan lane; avoid linking. |
| V2-029 | go-clamd | https://github.com/dutchcoders/go-clamd | MIT | Go | Adapt/replace | clamd socket client, may be stale. |
| V2-029 | mimetype | https://github.com/gabriel-vasile/mimetype | MIT | Go | Use | Magic-number MIME sniffing. |
| V2-029 | govips | https://github.com/davidbyttow/govips | MIT | Go/libvips | Use | Image variants and EXIF stripping. |
| V2-029 | imgproxy | https://github.com/imgproxy/imgproxy | Apache-2.0 | Go service | Adapt/deploy if needed | Image proxy/resizer. |
| V2-029 | qpdf | https://github.com/qpdf/qpdf | Apache-2.0 | C++ | Use in sanitizer lane | PDF structural checks. |

### Maps, Routing, Geofencing, And QR Attribution

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-014 | OSRM backend | https://github.com/Project-OSRM/osrm-backend | BSD-2 | C++/HTTP | Use | ETA and route/table engine. |
| V2-014 | Valhalla | https://github.com/valhalla/valhalla | MIT, verify | C++ | Evaluate | Routing/isochrone alternative. |
| V2-014 | GraphHopper | https://github.com/graphhopper/graphhopper | Apache-2.0, verify | Java | Evaluate | Routing alternative. |
| V2-014 | PostGIS | https://github.com/postgis/postgis | GPL-2.0 | Postgres ext | Use carefully | `ST_Covers`, geometry validity, topology. |
| V2-014 | H3 | https://github.com/uber/h3 | Apache-2.0 | C | Use | Geospatial cache/prefilter. |
| V2-014 | h3-go | https://github.com/uber/h3-go | Apache-2.0 | Go/C | Use | Go binding for H3. |
| V2-014 | S2 Geometry | https://github.com/google/s2geometry | Apache-2.0 | C++ | Evaluate | Alternative spatial cells/geometry. |
| V2-014 | MapLibre GL JS | https://github.com/maplibre/maplibre-gl-js | BSD-3 | TS/WebGL | Adapt | Operator map canvas. |
| V2-014 | MapLibre React Native | https://github.com/maplibre/maplibre-react-native | Verify | RN | Evaluate | Native map rendering if mobile maps reopen. |
| V2-014 | Mapbox GL Draw | https://github.com/mapbox/mapbox-gl-draw | ISC | JS | Fork/adapt | Polygon editor model. |
| V2-014 | Turf | https://github.com/Turfjs/turf | MIT | TS/JS | Use lightly | Geometry QA and client hints. |
| V2-014 | go-geom | https://github.com/twpayne/go-geom | BSD-2 | Go | Use | GeoJSON/WKB/EWKB parsing. |
| V2-014 | orb | https://github.com/paulmach/orb | MIT | Go | Use | Lightweight geometry utilities. |
| V2-014 | rbush | https://github.com/mourner/rbush | MIT | JS | Evaluate | Client-side spatial indexing. |
| V2-064 | Dub | https://github.com/dubinc/dub | AGPL-style, verify | TS | Reference only | Link attribution patterns, license caution. |

### BYO ERP, Tally, And Local Connector Candidates

These are not production approval. Most Tally projects expose live local Tally
XML/HTTP or write-capable surfaces, which conflicts with the MVP read-only
manual import boundary unless wrapped and stripped down.

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-033/V2-065 | TallyConnector | https://github.com/Accounting-Companion/TallyConnector | License unclear/no SPDX in quick pass | C# | Research only | Tally XML bridge/fork provenance candidate. |
| V2-033 | tally-database-loader | https://github.com/dhananjay1405/tally-database-loader | MIT | Node/TS | Fork/adapt for fixtures | Tally export-to-DB/CSV/JSON mechanics. |
| V2-033 | Tally.Py | https://github.com/aadil-sengupta/Tally.Py | MIT, verify | Python | Fork snippets only | TallyPrime XML templates. |
| V2-033 | tally-mcp-server | https://github.com/dhananjay1405/tally-mcp-server | MIT | Python | Reference only | Tally local access patterns, high risk. |
| V2-033 | Python_Tally | https://github.com/saivineeth100/Python_Tally | MIT | Python | Reference | Sample TallyConnector usage. |
| V2-033 | TallyXmlsGenerator | https://github.com/Accounting-Companion/TallyXmlsGenerator | MIT, verify | C# | Reference | Tally XML generation. |
| V2-033 | Tally-Automation | https://github.com/hashfx/Tally-Automation | MIT | Python | Reference only | Write-capable automation examples. |

### Payments And Razorpay Alignment Path

Current local state includes a Razorpay provider spec and follow-up active-spec
alignment:

- `specs/V2-012-razorpay-full-integration.md` is present and declares Razorpay
  as the production payment provider path for prepaid payments.
- The Razorpay V2-012 implementation scope is sandbox/test-mode work behind
  disabled live flags until the validated
  `razorpay_production_evidence_manifest` exists.
- `specs/V2-012-phonepe-payment-gateway-integration.md` is tombstoned as a
  superseded legacy reference and must not generate routes, clients, flags, or
  metrics.
- `specs/_mvp_merged_spec_set.md` now names Razorpay sandbox/test prepaid
  checkout with live customer money movement blocked by V2-012 production
  gates.
- `specs/V2-003-reservation-saga.md`, `V2-017`, `V2-023`,
  `_env_secrets_matrix.md`, `_implementation_order.md`,
  `_metric_alert_registry.md`, `_route_namespace_registry.md`,
  `_open_questions.md`, `_production_smoke_suite.md`, and
  `_source_references.md` now align active payment planning to Razorpay.
- Treat any remaining PhonePe references as dated research/provenance or
  explicit legacy warnings unless a later accepted ADR/spec reopens PhonePe.

| Specs | Candidate | URL | License note | Runtime | Decision | Main use |
|---|---|---|---|---|---|---|
| V2-012 | razorpay-go | https://github.com/razorpay/razorpay-go | MIT | Go | Use behind adapter | Orders, payments, refunds, Route, settlement, and webhook verification where SDK coverage fits. |
| V2-012 | razorpay-node | https://github.com/razorpay/razorpay-node | MIT | JS/Node | Adapt for tooling | Fixtures/admin scripts if needed; backend adapter stays Go-first. |
| V2-012 | react-native-razorpay | https://github.com/razorpay/react-native-razorpay | MIT, verify | React Native | Evaluate | Mobile checkout bridge if native SDK is required after Expo/New Architecture review. |
| V2-012 | razorpay-python | https://github.com/razorpay/razorpay-python | MIT | Python | Reference/tooling | Reconciliation/test utilities if Python sidecars are introduced. |

Non-GitHub Razorpay sources already named by the V2-012 Razorpay spec:

- https://razorpay.com/docs/api/orders/create/
- https://razorpay.com/docs/api/authentication/
- https://razorpay.com/docs/payments/payment-gateway/web-integration/standard/integration-steps/
- https://razorpay.com/docs/payments/server-integration/nodejs/integration-steps/
- https://razorpay.com/docs/api/payments/capture/
- https://razorpay.com/docs/api/refunds/normal-refunds-idempotent/?preferred-country=IN
- https://razorpay.com/docs/webhooks/validate-test/
- https://razorpay.com/docs/webhooks/best-practices/
- https://razorpay.com/docs/api/payments/route/
- https://razorpay.com/docs/payments/route/linked-account/
- https://razorpay.com/docs/api/payments/route/create-linked-account/
- https://razorpay.com/docs/api/payments/route/request-product-config/
- https://razorpay.com/docs/api/payments/route/create-transfers-orders/
- https://razorpay.com/docs/api/payments/route/direct-transfers-idempotent-request/
- https://razorpay.com/docs/api/payments/route/reverse-a-transfer/
- https://razorpay.com/docs/api/payments/route/refund-payments-and-reverse-transfer/
- https://razorpay.com/docs/payments/route/reversal/
- https://razorpay.com/docs/api/settlements/fetch-recon/
- https://razorpay.com/docs/payments/settlements/dashboard/

## Caution And Reject-For-MVP List

| Candidate | URL | Reason |
|---|---|---|
| Open Food Facts Server | https://github.com/openfoodfacts/openfoodfacts-server | AGPL and data reuse obligations; useful for reference, not fork for MVP. |
| Vendure | https://github.com/vendurehq/vendure | GPLv3; useful model reference, not direct MVP fork. |
| Dub | https://github.com/dubinc/dub | Link attribution product is interesting, but license likely unsuitable for direct fork without legal approval. |
| MinIO server | https://github.com/minio/minio | AGPLv3; prefer S3/provider or legal-approved external deployment. |
| Grafana | https://github.com/grafana/grafana | AGPLv3; use managed Grafana or review deployment obligations. |
| ClamAV | https://github.com/Cisco-Talos/clamav | GPLv2; acceptable only as external scanner service after legal review. |
| PostGIS | https://github.com/postgis/postgis | GPLv2 extension; common deployment, still needs packaging/legal review. |
| Random grocery/Zomato clone repos | GitHub topic/search results | Usually stale, incomplete, or license unclear. Read for UX ideas only. |

## Per-Spec Backlog

1. Continue adding the governance section to additional active specs when they
   are touched.
2. Follow-up edits already converted this addendum into per-spec decision
   records for V2-001, V2-004, V2-010, V2-013, V2-017, V2-018, V2-023,
   V2-024, V2-025, V2-026, V2-029, V2-033, V2-035, V2-037, V2-048, V2-050,
   V2-051, V2-052, and V2-064. Remaining adjacent specs such as V2-014 and
   V2-032 should receive the section when their owner packets are edited.
3. Active payment specs and support registries now treat Razorpay as the
   canonical V2-012 provider path. The PhonePe file remains only as a
   tombstoned legacy/provenance artifact.
4. For each `Use`, `Adapt`, or `Fork` candidate, create a dependency decision
   record with license, provenance, SBOM, vulnerability scan, wrapper boundary,
   and rollback evidence.
5. For every copyleft/open-core candidate, choose one of: reject, reference
   only, external service with legal approval, or commercial license.
6. Prefer small, replaceable dependencies and wrapper interfaces over importing
   entire commerce/admin platforms into Zapna's core.
