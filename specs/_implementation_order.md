# Implementation Order

Updated: 2026-07-04.

## Single-Supermarket V3 Reset Override

This section supersedes the lean-MVP order below for the copied Zapna V3
single-supermarket pilot. The older table is retained as historical dependency
evidence only.

The active reset plan lives in `docs/plans/single-supermarket-v3-reset/`.

| Spec id | Current disposition | Reset lane | Notes |
|---|---|---|---|
| V2-001 | Keep foundation | 01 completed foundation | Repo/toolchain/app paths. Do not shrink or reopen product scope here. |
| V2-004 | Keep foundation | 01 completed foundation | Go API, Postgres/RLS, idempotency, webhooks/workers, OpenAPI envelope. |
| V2-050 | Keep foundation | 01 completed foundation | `/v1`, route lifecycle, generated clients, mobile compatibility. |
| V2-026 | Keep foundation | 01 completed foundation | Auth, permissions, protected actions, step-up. |
| V2-048 | Keep through plan 18 | 01 completed foundation | Feature flags, kill switches, evaluator, admin APIs, SDK/bootstrap, experiment-contract gates. Plans 19+ are not Phase 1 blockers. |
| V2-029 | Rewrite smaller | 02 stock import to publish | Stock sheet upload and optional product images only. |
| V2-033 | Merge into import lane | 02 stock import to publish | CSV/XLSX parser/staging boundary only; no live ERP/local-agent work. |
| V2-035 | Rewrite lean | 02 stock import to publish | Gemini suggestions only; operator/backend approval publishes. |
| V2-024 | Rewrite smaller | 02 stock import to publish | One-store catalog/listing/price/stock model; keep `store_id` and `outlet_id`. |
| V2-025 | Merge into publish lane | 02 stock import to publish | Validate, preview, approve, apply. |
| V2-032 | Guardrail reference | 02 stock import to publish | Source-of-truth boundary only; no generic BYO ERP platform. |
| V2-003 | Rewrite smaller | 03 orders and payments | Simple backend-owned order lifecycle, not full reservation saga. |
| V2-012 Razorpay | Rewrite smaller | 03 orders and payments | Razorpay-only prepaid slice or manual payment mode. |
| V2-012 PhonePe | Retire active scope | 03 orders and payments | Legacy provider naming must not enter active work. |
| V2-013 | Rewrite | 04 operator control room | Upload/review/publish/order board for one outlet. |
| V2-030 | Merge into V2-013 | 04 operator control room | Useful admin/control ideas only; no standalone platform admin build. |
| V2-010 | Preserve long-term app spec | 05 mobile apps | Customer app remains future-rich; add Phase 1 one-store storefront/order slice. |
| V2-016 | Preserve long-term app spec | 05 mobile apps | Picker app remains future-rich; add Phase 1 pick/pack/handoff slice. |
| V2-015 | Preserve long-term app spec | 05 mobile apps | Rider app remains future-rich; add Phase 1 delivery loop slice. |
| V2-014 | Rewrite smaller | 06 serviceability and delivery | Pincode/radius/manual area; live routing providers deferred. |
| V2-028 | Merge into delivery assignment | 06 serviceability and delivery | Manual first-party delivery assignment/status only. |
| V2-011 | Rewrite smaller | 07 support utilities | Minimal notifications or pending-feed events only. |
| V2-018 | Rewrite smaller | 07 support utilities | Postgres-first catalog search; Meilisearch deferred. |
| V2-036 | Defer Phase 2/later | 08 deferred integration | Report-only reconciliation later; not Phase 1 blocker. |
| V2-057 | Defer later | 08 deferred integration | Spot count/manual stock adjustment later. |
| V2-034 | Future reference | 08 deferred integration | Local-agent transport only if future accepted scope reopens it. |
| V2-065 | Defer Phase 2/later | 08 deferred integration | POS/Tally writeback only if future accepted scope reopens it. |

## Historical Lean MVP Order Superseded On 2026-07-04

This section used to supersede the generated table below for lean MVP planning.
It is now superseded by the single-supermarket reset override above and is
retained as historical dependency evidence only. It must not be used to defer
customer ordering, picker fulfillment, rider delivery, Razorpay/manual payment,
or the operator order board for the copied Zapna V3 pilot.

No files are deleted by this merge. `specs/_mvp_merged_spec_set.md` is the
current non-destructive merge target.

| Spec id | Current disposition | Lean lane | Notes |
|---|---|---|---|
| V2-001 | Active, rewrite smaller | 01 platform | Go repo/CI/release/client baseline only. |
| V2-004 | Active, rewrite smaller | 01 platform | Core Go API, RLS, idempotency, OpenAPI. |
| V2-026 | Active, rewrite smaller | 01 platform | Proportional auth/step-up for protected mutations. |
| V2-048 | Active, rewrite smaller | 01 platform | Flags and kill switches; experiments deferred. |
| V2-050 | Active | 01 platform | API versioning and generated clients. |
| V2-051 | Active, rewrite smaller | 01 platform | Narrow outbox/event schema discipline. |
| V2-052 | Active, rewrite smaller | 01 platform | Lean audit/retention baseline. |
| V2-049 | Active support, rewrite smaller | 01 platform | Simple caps for AI/SMS/maps spend. |
| V2-029 | Active, rewrite smaller | 02 BYO intake | Upload/import files and product images. |
| V2-032 | Active, rewrite smaller | 02 BYO intake | Manual BYO-ERP import foundation. |
| V2-033 | Active, rewrite smaller | 02 BYO intake | CSV/XLSX/source adapter staging boundary. |
| V2-035 | Active core | 03 AI mapping | Required BYO AI mapping backend; proposal-only. |
| V2-037 | Active, rewrite smaller | 03 AI mapping | BYO onboarding wizard around upload, mapping, review. |
| V2-017 | Active, rewrite smaller | 03 AI mapping | Merchant activation/reconciliation handoff, trimmed. |
| V2-024 | Active, rewrite smaller | 04 catalog | Canonical catalog/listing/stock model. |
| V2-025 | Active, rewrite smaller | 04 catalog | Validation, review, quarantine, canonical apply. |
| V2-018 | Active, rewrite smaller | 04 catalog | Search projection; Meilisearch non-authoritative. |
| V2-014 | Active, rewrite smaller | 05 discovery/QR | Basic geocoding/serviceability; no routing platform. |
| V2-010 | Historical only; superseded | 05 discovery/QR | Superseded by reset override: preserve long-term customer app vision and add Phase 1 storefront/order slice. |
| V2-013 | Active, rewrite smaller | 05 discovery/QR | Operator BYO/catalog/support visibility. |
| V2-064 | Active, rewrite smaller | 05 discovery/QR | QR landing and explicit preferred-store suggestion. |
| V2-023 | Active, rewrite smaller | 06 launch | Lean go/no-go, rollback, support, backup proof. |
| V2-006 | Merged | onboarding | Fold into V2-017 as a simple readiness checklist. |
| V2-007 | Merged | launch | Fold into V2-023 as a thin smoke path. |
| V2-011 | Merged | support | Notification stubs, OTP/security sends, pending feed only. |
| V2-021 | Merged | onboarding | Tenant seed/handoff inside V2-017/V2-030. |
| V2-022 | Merged/deferred split | AI | Keep provider boundary for V2-035; Magic List deferred. |
| V2-030 | Merged | operator/admin | Minimal admin controls inside V2-013/V2-026. |
| V2-036 | Merged | BYO reconciliation | Report-only reconciliation; no sync engine. |
| V2-041 | Merged | app text | en-IN strings only; locale platform deferred. |
| V2-042 | Merged | support | Local tickets only; Freshdesk/provider sync deferred. |
| V2-043 | Merged | security | Shadow risk/rate-limit hooks for auth/QR/BYO. |
| V2-046 | Merged | catalog guardrail | Restricted SKU prevention-only; sale deferred. |
| V2-054 | Merged/deferred split | launch | Backup/restore proof into V2-023; warm standby deferred. |
| V2-055 | Merged/deferred split | auth | Later phone-change hardening; not MVP blocker. |
| V2-057 | Merged | catalog ops | Single-outlet spot count/approved adjustment only. |
| V2-059 | Merged/deferred split | future orders | Ambient substitution note later; cold-chain deferred. |
| V2-061 | Merged/deferred split | admin | Standard tenant export note; full export deferred. |
| V2-062 | Merged/deferred split | catalog foundation | Keep `outlet_id`; live multi-outlet routing deferred. |
| V2-002 | Deferred | future ERP | Native connector/bridge reference only. |
| V2-003 | Deferred | phase 2 commerce | Reservation/checkout after discovery MVP proves demand. |
| V2-005 | Deferred | future realtime | Polling first; realtime only if needed. |
| V2-008 | Archived | future POS | POSNext runtime not active. |
| V2-009 | Deferred | future hardware | Store-edge/hardware gateway not MVP. |
| V2-012 | Reactivated/gated | commerce payments | Razorpay payment contract is active only behind dependency and production evidence gates. |
| V2-015 | Historical only; superseded | future logistics | Superseded by reset override: rider app is a Phase 1 surface with a thin delivery slice and preserved long-term vision. |
| V2-016 | Historical only; superseded | future fulfillment | Superseded by reset override: picker app is a Phase 1 surface with a thin pick/pack slice and preserved long-term vision. |
| V2-019 | Deferred | future logistics | 3PL provider integration not MVP. |
| V2-020 | Archived/merged | notifications | Standalone Mailgun scope remains tombstoned. |
| V2-027 | Deferred | future compliance | Production erasure/export pipeline later. |
| V2-028 | Deferred | future logistics | Delivery promises/dispatch later. |
| V2-031 | Archived | future ONDC | ONDC sandbox/seller app not active. |
| V2-034 | Deferred | future ERP | Local ERP/POS agent transport later. |
| V2-038 | Deferred | phase 2 commerce | Returns/RTO after paid delivery. |
| V2-039 | Deferred | phase 2 commerce | Promotions/coupons/campaign engine later. |
| V2-040 | Deferred | phase 2 commerce | GST invoice/IRP automation later. |
| V2-044 | Deferred | future finance | Wallet/loyalty/stored value later. |
| V2-045 | Deferred | future commerce | Subscriptions later. |
| V2-047 | Deferred | future analytics | Reorder hints later. |
| V2-053 | Deferred | future compliance | Customer data export later. |
| V2-056 | Deferred | future tax | GST rate migration automation later. |
| V2-058 | Deferred | future logistics | Rider tipping later. |
| V2-060 | Deferred/archive | future pricing | Surge pricing not MVP. |
| V2-063 | Deferred | future fulfillment | Overnight prep/cold staging later. |
| V2-065 | Deferred | future ERP writeback | Tally writeback exception lane only if reopened. |

## Historical Generated Order

Updated: 2026-06-17.

Support boundary: This is an ordering reference only. It does not approve
engineering start, mark any numbered spec production-ready, or define behavior,
APIs, schemas, thresholds, migrations, tests, or acceptance criteria. The owning
spec remains authoritative for readiness, acceptance, default-off posture,
blocked decisions, and production gates.

Dependency notes use shortened numeric references so the spec id column remains
the only exact numbered-spec reference in this file.

| Spec id | Lane/order | Readiness/status class | Default-off/deferred gate | Key predecessor/dependency notes |
| --- | --- | --- | --- | --- |
| V2-001 | 01.01 core platform/release foundation | ready_for_immediate_implementation | Repo/CI/release work may proceed; no downstream production approval implied. | Root prerequisite; package, CI, CODEOWNERS, branch protection, release manifest, hook wiring, and store-submission decision evidence remain required. |
| V2-004 | 01.02 core platform/API baseline | ready_for_immediate_implementation | Route/API/RLS/idempotency baseline; production promotion still needs release evidence. | After 001; consumed by nearly every route, worker, webhook, and generated client. |
| V2-026 | 01.03 core platform/auth and step-up | ready_for_immediate_implementation | Security-sensitive actions stay gated by step-up, audit, and owner approvals. | After 001/004; guards account, privacy, admin, payment, and high-risk mutation flows. |
| V2-048 | 01.04 core platform/flags and kill switches | ready_for_immediate_implementation | All rollout flags default off until owner, scope, rollback, and emergency-disable rows exist. | After 001/004; required by gated, deferred, BYO, QR, provider, and app rollout work. |
| V2-050 | 01.05 core platform/API versioning and clients | ready_for_immediate_implementation | Route/version publication needs compatibility and generated-client drift evidence. | After 001/004; precedes mobile/web route consumption and route namespace enforcement. |
| V2-051 | 01.06 core platform/event registry | ready_for_immediate_implementation | Event producers/consumers stay blocked until schemas, owners, versions, and replay rules are registered. | After 001/004/050; required by outbox, audit, BYO, QR, notification, and launch evidence. |
| V2-052 | 01.07 core platform/audit and retention | dependency_or_open_question_gated | Default-off for production audit/retention classes until legal/privacy mappings and evidence close. | After 001/004/026/051; required before privacy, analytics, QR metrics, and support evidence can launch. |
| V2-049 | 01.08 core platform/provider cost guards | ready_for_immediate_implementation | Provider spend and quota paths remain fail-closed without approved caps, budgets, and overrides. | After 001/004/026/048; precedes live AI/provider and metered integration traffic. |
| V2-054 | 01.09 core platform/disaster recovery | deferred_or_future_scope | Regional DR remains deferred; no warm-standby production claim until DR gates and drill evidence pass. | After 001 plus infra/observability foundations; informs later launch hardening rather than first local build. |
| V2-029 | 01.10 core platform/upload service | ready_for_immediate_implementation | Upload paths require scan, ownership, retention, quarantine, and signed URL evidence before production use. | After 001/004/026/048/050/052; required by BYO manual exports and customer/support file flows. |
| V2-002 | 02.01 integration/native connector reserve | reserved_no_implementation_until_future_spec | Paused future reference only; native connector flags, routes, events, and implementation work stay closed. | Optional future reference after 001/004/026/048/050/051/052 and a separate accepted reopening decision. Phase 1 BYO manual import uses V2-032+ instead. |
| V2-005 | 02.02 integration/realtime shim | dependency_or_open_question_gated | Realtime transport stays gated until auth refresh, event compatibility, and client fallback evidence close. | After 001/004/026/050/051; consumed by customer/operator/mobile live-state surfaces. |
| V2-006 | 02.03 tenant onboarding/Act 0 preflight | dependency_or_open_question_gated | State-changing onboarding remains default-off until launch profile, gate transitions, support escalation, and handoff evidence close. | After 001/004/009/021/023; must not advance merchants without deterministic readiness evidence. |
| V2-009 | 02.04 integration/store-edge hardware | dependency_or_open_question_gated | Hardware gateway rollout flags default off until device, queue, signature, support, and rollback evidence pass. | After 001/004/026/048/050/051/052; provides sealed hardware evidence to onboarding and POS. |
| V2-008 | 02.05 integration/POSNext billing reserve | reserved_no_implementation_until_future_spec | Paused future reference only; POSNext cashier flows and POS billing-session routes stay closed. | Optional future reference after 001/003/004/009/026/048/050/051/052 and a separate accepted reopening decision; no BYO or ONDC behavior. |
| V2-017 | 02.06 tenant onboarding/Acts 1-6 | dependency_or_open_question_gated | Tenant activation remains blocked until Act 0, provisioning, reconciliation, launch, and rollback gates pass. | After 001/004/006/021/023 plus catalog, payment, support, and hardware evidence. |
| V2-021 | 02.07 tenant provisioning graduation | dependency_or_open_question_gated | Provisioning mutations stay gated by approvals, secrets, rollback, and tenant-state evidence. | After 001/004/026/048/050/051/052; feeds onboarding, admin, and launch readiness. |
| V2-007 | 02.08 integration/internal end-to-end harness | dependency_or_open_question_gated | Internal harness only; not a production app, tenant, or release gate by itself. | After 001 plus core API, auth, flags, events, and selected lane fixtures. |
| V2-023 | 02.09 launch/readiness gate | conditionally_ready_but_gated | Launch remains no-go until named evidence bundles, smoke, rollback, support, and branch-protection gates close. | Consumes 001 and every launch-critical lane; gates promotion rather than implementing product behavior. |
| V2-018 | 03.01 catalog/search foundation | ready_for_immediate_implementation | Search/indexing still needs event, replay, rebuild, and rollback evidence before production. | After 001/004/048/050/051; precedes catalog discovery and import consumers. |
| V2-024 | 03.02 catalog/canonical model | dependency_or_open_question_gated | Canonical apply stays gated; contract stubs/fixtures may unblock dependent lanes before live apply. | After 001/004/018/048/050/051/052; required by import, BYO, checkout, QR, and fulfillment facts. |
| V2-025 | 03.03 catalog/ingestion and moderation | dependency_or_open_question_gated | Import review/apply default-off until validation, quarantine, dedup, approval, and rollback evidence close. | After 001/004/018/024/029/048/050/051/052; consumes BYO staging and protects canonical writes. |
| V2-003 | 03.04 commerce/reservation saga | dependency_or_open_question_gated | Reservation/commit remains gated until idempotency, lease, inventory, and reconciliation evidence close. | After 001/002/004/024/025/048/050/051/052; must precede charge and checkout completion. |
| V2-039 | 03.05 commerce/pricing and promotions | dependency_or_open_question_gated | Promotion/discount effects stay gated until caps, snapshots, audit, and checkout handoff evidence close. | After 001/003/004/024/025/048/050/051/052; feeds payment, invoice, and order snapshots. |
| V2-040 | 03.06 commerce/GST invoicing | dependency_or_open_question_gated | Invoice/e-invoice paths blocked until tax owner, IRP, PDF, rate, and reconciliation evidence close. | After 001/003/004/024/025/039/048/050/051/052; feeds refunds, settlement, and launch evidence. |
| V2-012 | 03.07 commerce/Razorpay payments | dependency_or_open_question_gated | Razorpay side effects remain disabled until durable order, active reservation, price/tax snapshots, signatures, refund, Route/settlement, and support gates pass. | After 001/003/004/026/039/040/048/050/051/052; payment cannot precede reservation and canonical checks. |
| V2-056 | 03.08 commerce/GST rate migration | dependency_or_open_question_gated | Rate publication and mid-saga pinning remain gated by tax owner approval and migration evidence. | After 001/003/004/024/025/039/040/048/050/051/052; protects active carts, invoices, and catalog slabs. |
| V2-057 | 03.09 commerce/inventory reconciliation | dependency_or_open_question_gated | Physical-vs-system reconciliation remains gated until inventory owners, snapshots, audit, and rollback evidence close. | After 001/003/004/024/025/048/050/051/052; informs reservation reliability and shrinkage review. |
| V2-010 | 04.01 apps/customer Expo foundation | dependency_or_open_question_gated | App behavior stays gated by generated clients, auth, store selection, support, and release channel evidence. | After 001/004/026/048/050/051/052; consumed by QR, support, privacy, and commerce flows. |
| V2-013 | 04.02 apps/operator dashboard | dependency_or_open_question_gated | Operator routes/actions default off until route flags, generated clients, roles, and audit gates close. | After 001/004/026/048/050/051/052; shell for ops, BYO, QR, support, and delivery surfaces. |
| V2-030 | 04.03 apps/admin dashboard | ready_for_immediate_implementation | Admin controls still require step-up, audit, approvals, and release evidence before production actions. | After 001/004/026/048/050/051/052; hosts platform config, admin, and control-room surfaces. |
| V2-011 | 04.04 operations/notifications | dependency_or_open_question_gated | Live sends remain blocked; stub/local sinks only until template, provider, consent, and delivery gates pass. | After 001/004/026/048/050/051/052; consumed by onboarding, orders, support, OTP, QR, and launch comms. |
| V2-014 | 04.05 operations/location and routing | dependency_or_open_question_gated | Live provider egress, graph promotion, polygon publish, and checkout quote binding remain gated. | After 001/004/026/048/050/051/052; feeds serviceability, delivery, QR eligibility, and fulfillment. |
| V2-028 | 04.06 operations/express and scheduled delivery | dependency_or_open_question_gated | Delivery promises and dispatch remain gated by routing, capacity, payment/order, support, and rollback evidence. | After 001/003/004/014/015/016/048/050/051/052; first-party delivery before optional provider handoff. |
| V2-015 | 04.07 apps/rider Expo foundation | dependency_or_open_question_gated | Rider distribution and live order mutation stay gated by battery, location, OTP, offline, and release evidence. | After 001/004/011/014/026/028/048/050/051/052; consumes assignments and POD contracts. |
| V2-016 | 04.08 apps/picker Expo foundation | dependency_or_open_question_gated | Phase 1 local/staging only behind disabled production flags until picking, substitution, handoff, and device gates close. | After 001/003/004/009/011/013/026/048/050/051/052; precedes live customer-order mutation. |
| V2-038 | 04.09 operations/exceptions and returns | dependency_or_open_question_gated | Exceptions, refunds, RTO, and failed-delivery flows remain gated by payment, delivery, support, and audit evidence. | After 001/003/004/012/015/028/040/048/050/051/052; must not bypass refund or invoice authority. |
| V2-041 | 04.10 apps/localization | dependency_or_open_question_gated | Locale strings/templates remain gated by review, fallback, notification, and release compatibility evidence. | After 001/010/011/013/015/016/030/048/050/051/052; supports apps and notifications. |
| V2-042 | 04.11 operations/customer support | dependency_or_open_question_gated | External provider sync and support mutations remain gated by consent, auth, audit, retention, and provider evidence. | After 001/004/010/011/026/048/050/051/052; supports exceptions, onboarding, and launch operations. |
| V2-032 | 05.01 Phase 1 BYO/default-off foundation | phase1_default_off_implementation | Phase 1 BYO is buildable only behind default-off gates; no external checkout authority or writeback. | After 001/004/024/025/029/048/050/051/052; foundation can start before downstream lane enablement using stubs/fixtures. |
| V2-033 | 05.02 Phase 1 BYO/adapter interface | ready_for_disabled_phase1_scaffolding | Disabled scaffolding only; source-specific production adapters require certification and tenant evidence. | After 001/004/029/032/048/050/051/052; owns parser, staging DTO, lineage, and certification contracts. |
| V2-035 | 05.03 Phase 1 BYO/mapping pipeline | phase1_default_off_implementation | Fake-provider/local implementation only by default; live Gemini traffic gated by AI and cost approvals. | After 001/004/022/024/025/029/032/033/048/049/050/051/052; proposes mappings only, never canonical writes. |
| V2-036 | 05.04 Phase 1 BYO/read-only sync | phase1_default_off_implementation | Default-off implementation may start only after manual-upload dependency evidence; tenant rollout separately gated. | After 001/004/024/025/029/032/033/035/048/050/051/052; reconciliation cannot mutate canonical or ERP state. |
| V2-037 | 05.05 Phase 1 BYO/onboarding act | blocked_default_off_phase1_implementation_only | Default-off local/staging fakes only until tenant signoff, support, event, audit, and rollback gates close. | After 001/004/017/024/025/029/032/035/036/048/050/051/052 plus operator/admin/support surfaces. |
| V2-034 | 05.06 Phase 1 BYO/future local agent reserve | reserved_no_implementation_until_future_spec | Reserved design reference only; no route, worker, installer, mock, flag, or capability implementation now. | Optional future transport after 001/004/026/032/033/048/050/051/052 and a separate accepted reopening decision. |
| V2-065 | 05.07 Phase 1 BYO/narrow Tally local-agent writeback lane | accepted_default_off_build_start | Accepted for local/default-off implementation and build-start only; no production writeback until fork review, local-agent proof, exact transaction type approval, duplicate-write, notifications, support, alert, and rollback gates close. | After 001/003/004/011/026/032/033/034/048/050/051/052; narrow Tally-only exception for post-commit sales-voucher writeback. Generic BYO writeback and public ERP access remain closed. |
| V2-027 | 06.01 privacy/erasure pipeline | dependency_or_open_question_gated | Erasure/export side effects remain gated by step-up, retention, target-system, legal hold, and replay evidence. | After 001/004/026/048/050/051/052; precedes broader access/export and privacy launch claims. |
| V2-053 | 06.02 privacy/access and portability | conditionally_ready_but_gated | Customer access/export flow is conditional; production blocked until privacy, artifact, and download-session gates close. | After 001/004/026/027/048/050/051/052; overlaps but does not replace tenant export scope. |
| V2-055 | 06.03 security/phone number change | dependency_or_open_question_gated | Phone-change commits stay gated by recycled-number, OTP, step-up, support, and audit evidence. | After 001/004/011/026/048/050/051/052; protects account takeover and customer identity changes. |
| V2-061 | 06.04 privacy/tenant data export | dependency_or_open_question_gated | Tenant exports stay gated by authorization, retention, artifact security, approvals, and expiry evidence. | After 001/004/026/048/050/051/052; distinct from customer self-service export. |
| V2-043 | 06.05 security/fraud and abuse | ready_for_immediate_implementation | Risk actions remain fail-closed until decision logs, audit, appeal, and rollout gates are wired. | After 001/004/026/048/050/051/052; feeds payments, QR abuse, support, and launch controls. |
| V2-064 | 06.06 first stable/default-off QR build-start | first_stable_default_off_build_start_gated | Build-start only behind disabled flags; production campaign creation, preference mutation, analytics, app-link rollout, attribution, and abuse automation remain blocked. | After 004/010/013/014/024/026/030/043/048/050/051/052/062 contracts for fixture use; named QR gates 001/002/004/005 remain production blockers. |
| V2-019 | 07.01 deferred/provider delivery | deferred_or_future_scope | Live provider traffic deferred; disabled/fake foundation only if owning gates explicitly allow it. | After first-party delivery, payment, support, privacy, and provider certification evidence. |
| V2-020 | 07.02 tombstone/merged email scope | deleted_or_merged_tombstone | Do not implement as a separate scope; mail channel behavior is merged into notifications. | Historical route registry only; consumers should use notification module ownership. |
| V2-022 | 07.03 deferred/customer AI Magic List | deferred_or_future_scope | Customer-facing AI remains deferred and provider-gated; no live model traffic from this spec by default. | After AI gateway, privacy scrubber, cost guard, catalog, cart, and safety evidence. |
| V2-031 | 07.04 deferred/ONDC seller app | deferred_or_future_scope | ONDC remains legally and commercially gated; no production channel traffic until reclassified. | After catalog, order, payment, tax, support, settlement, legal, and network-participant evidence. |
| V2-044 | 07.05 deferred/wallet and loyalty credits | deferred_or_future_scope | Wallet balances, holds, and refund credits deferred; no stored-value behavior until commercial/legal gates close. | After payments, refunds, ledger, audit, risk, support, and regulatory review. |
| V2-045 | 07.06 deferred/subscription orders | deferred_or_future_scope | Subscription order automation deferred; no recurring billing/fulfillment until commerce gates close. | After catalog, pricing, payment, delivery slots, inventory, notifications, and support evidence. |
| V2-046 | 07.07 deferred/restricted SKUs | deferred_or_future_scope | Restricted sale checks deferred; production needs legal, state-rule, proof-review, and delivery gates. | After catalog, identity, rider, support, audit, and jurisdiction-rule evidence. |
| V2-047 | 07.08 deferred/analytics reorder hints | ready_but_deferred_scope | Contract may be ready, but scope remains deferred until product prioritization and rollout gates reopen it. | After catalog, inventory events, owner/operator surfaces, retention, and analytics evidence. |
| V2-058 | 07.09 deferred/rider tipping | deferred_or_future_scope | Tip capture, payout, and refunds deferred until payment, payroll/tax, support, and app gates close. | After payments, rider app, settlement, support, audit, and refund evidence. |
| V2-059 | 07.10 review-gated/substitution and cold-chain SLA | ready_for_review_not_integrator_approved | Not integrator-approved; implementation waits on review outcome and cold-chain/substitution gates. | After picker, pricing, refunds, inventory, notifications, delivery, and legal metrology evidence. |
| V2-060 | 07.11 deferred/surge pricing | deferred_or_future_scope | Live surge charging deferred; curves, approval, cap, refund-adjustment, and customer-copy gates remain closed. | After pricing, delivery, flags, payments, audit, support, and legal/commercial approval. |
| V2-062 | 07.12 deferred/multi-outlet routing | deferred_or_future_scope | Multi-outlet catalog, inventory, and order routing deferred; single-outlet assumptions remain active. | After catalog, serviceability, reservation, delivery, inventory reconciliation, and operator tooling evidence. |
| V2-063 | 07.13 deferred/overnight prep and cold staging | deferred_or_future_scope | Overnight/cold staging deferred; no live staging-location or prep-batch rollout until gates close. | After picker, rider, delivery, cold-chain, inventory, support, and multi-outlet decisions. |
