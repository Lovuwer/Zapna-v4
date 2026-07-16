# Single-Supermarket Spec Rewrite Map

## Foundation Specs

These are not rewritten for this reset. Future specs consume them.

| Spec | Disposition | Reset Use |
|---|---|---|
| `V2-001` | Keep foundation | Repo layout, canonical app paths, toolchain, CI/release conventions. |
| `V2-004` | Keep foundation | Go API, Postgres/RLS, tenant/outlet context, API envelope, idempotency, webhooks/workers. |
| `V2-050` | Keep foundation | `/v1`, OpenAPI, route lifecycle, generated TypeScript clients, mobile compatibility. |
| `V2-026` | Keep foundation | Auth, roles, capabilities, step-up, protected actions, audit discipline. |
| `V2-048` | Partial/non-default; do not consume for Phase 1 | Domain specs own their default-off guards and emergency stops. Do not introduce V2-048 rollout, SDK, experiment, or kill-switch dependencies. |

## Phase 1 Rewrite Lanes

### Stock Import To Publish

| Spec | Disposition | Phase 1 Purpose | Preserve | Cut Or Defer | Estimate |
|---|---|---|---|---|---|
| `V2-029` | Rewrite smaller | Stock-sheet upload plus optional product-image upload. | `upload_id`, checksum, MIME/size checks, scan-clean state, file metadata. | Broad upload platform, support files, invoice uploads, legal-hold program, public CDN complexity. | 70-80% cut |
| `V2-033` | Merge into import spec | CSV/XLSX parser that produces staged rows. | Row numbers, source columns, raw values, parser version, checksum, safe parser errors. | Generic adapter certification, Tally/Marg/InfoShoppe certification, live ERP/local-agent paths. | 75-85% cut |
| `V2-035` | Rewrite lean | Gemini-assisted mapping suggestions only. | Structured suggestions, provider boundary, prompt-injection checks, confidence, human approval, active mapping profile. | Heavy provider registry, drift/remap platform, broad eval program. | 55-70% cut |
| `V2-024` | Rewrite smaller | One-store product/category/listing/price/stock model after publish. | `store_id`, `outlet_id`, SKU/barcode, paise price, MRP guard, UOM/pack, stock authority. | Global catalog platform, multi-tenant dedup, marketplace moderation. | 50-65% cut |
| `V2-025` | Merge into publish pipeline | Validate, preview, approve, and apply staged rows. | Validation errors, duplicate detection, reject/quarantine, apply ledger. | Advanced moderation/dedup/enrichment platforms. | 65-75% cut |
| `V2-032` | Reference only | Source-of-truth guardrails. | Zapna becomes online authority after approved import; no live ERP checkout; no writeback. | Registry/mode resolver, connector marketplace, broad BYO ERP gates. | 85-90% cut if rewritten |

Recommended output: one integrated Phase 1 stock import-to-publish spec.

### Commerce, Payment, Operator, Delivery, Search

| Spec | Disposition | Phase 1 Purpose | Preserve | Cut Or Defer | Estimate |
|---|---|---|---|---|---|
| `V2-003` | Rewrite into order lifecycle | Simple backend-owned order lifecycle. | Order snapshots, state machine, idempotency, fulfillment gated by payment/manual payment. | Full reservation saga, stock holds, re-reserve flows, ERP/POS commit, automated refunds. | 80-90% cut |
| `V2-012-razorpay-full-integration` | Rewrite small | Razorpay-only prepaid attempt, verification, and paid state. | Server-created Razorpay order, paise, receipt, provider refs, signature/webhook verification. | Route, transfers, settlements, reversals, automated refunds, multi-provider abstraction. | 80-85% cut |
| `V2-012-phonepe-payment-gateway-integration` | Retire active scope | Legacy caution only. | None for active implementation. | All PhonePe names, routes, flags, schemas, provider decisions. | 100% cut |
| `V2-013` | Rewrite | Operator upload/review/publish/order board. | Operator boundary, generated clients, capability checks, dense operations UI, disabled states. | Platform admin shell, returns/RTO, settlements, broad support mode. | 70-80% cut |
| `V2-030` | Merge into `V2-013` | Useful admin/control-room ideas only. | Role/team/config patterns if needed for operator control. | Full platform admin product. | 90-100% cut as standalone |
| `V2-014` | Rewrite | Simple serviceability: address, pincode/radius/manual area. | Server-authoritative serviceability and reason codes. | Live Mappls/OSRM graph ops, polygon editor, ETA precision, multi-outlet routing. | 75-90% cut |
| `V2-028` | Merge with delivery assignment | Manual first-party delivery assignment and status. | First-party riders, operator recovery, failed-delivery reason. | Express SLA, slots, capacity engine, route optimization, 3PL. | 85-90% cut |
| `V2-011` | Rewrite smaller | Minimal transactional notifications or pending-feed events. | Stub sink, no raw PII, route-hint payloads, provider-disabled fallback. | Multi-provider notification platform and marketing consent system. | 80-90% cut |
| `V2-018` | Rewrite smaller | Postgres-first one-store catalog search. | API-proxied search, tenant/outlet filters, barcode lookup, query redaction. | Meilisearch outbox/shadow/DLQ/rebuild system until proven needed. | 85-95% cut |

### Mobile Apps

The mobile app specs are not reduced as long-term product specs.

| Spec | Disposition | Phase 1 Slice | Long-Term Scope Preserved |
|---|---|---|---|
| `V2-010` | Preserve product vision; add Phase 1 slice | Direct one-supermarket storefront, catalog, search/browse, PDP, cart, checkout/order creation, order status. | Instamart-style richness, store selection, QR/deep links, personalization, support/privacy, notifications, app-store readiness. |
| `V2-016` | Preserve product vision; add Phase 1 slice | Assigned orders, picked/unavailable state, optional manual substitution note, packed state, rider handoff. | Device pairing, scanning, scale evidence, robust substitutions, offline queue, hardware/edge future. |
| `V2-015` | Preserve product vision; add Phase 1 slice | Delivery tasks, accept, pickup/customer details, map handoff, picked-up, delivered/failed. | Production-grade location, OTP/POD, proof upload, support, battery/device gates, advanced delivery operations. |

Future spec writers must wait for user UI designs before finalizing layout, visual language, copy, component behavior, or interaction polish.

## Phase 2 Or Later

| Spec | Disposition |
|---|---|
| `V2-036` | Phase 2/later report-only reconciliation; not Phase 1 blocker. |
| `V2-057` | Later physical-vs-system stock adjustment/spot count tools. |
| `V2-034` | Future local-agent transport reference only. |
| `V2-065` | Phase 2/later old POS or Tally writeback lane only if explicitly reopened. |
| `V2-051` | Use tiny local status/job events in Phase 1; full event schema registry not a Phase 1 blocker. |
| `V2-052` | Use simple internal history in Phase 1; full retention matrix not a Phase 1 blocker. |

