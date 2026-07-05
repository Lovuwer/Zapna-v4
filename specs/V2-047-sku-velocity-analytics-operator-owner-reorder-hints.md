spec_id: V2-047
title: SKU Velocity Analytics and Operator/Owner Reorder Hints
contract_status: Blocked - local contract repaired, upstream readiness gate unresolved
production_enablement_status: Disabled by Default
source_v2_spec: specs_v2/V2-047-sku-velocity-analytics-operator-owner-reorder-hints.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-047.repair.json
generated_at: 2026-06-15

# V2-047: SKU Velocity Analytics and Operator/Owner Reorder Hints

## Status

`contract_status`: Blocked pending the explicit dependency-readiness decision
below. This file defines the deterministic V2-047 implementation contract, but
it must not be treated as production-ready or independently launchable until the
dependency gate is closed.

`production_enablement_status`: Disabled by default. All routes, workers,
webhooks, exports, and BYO advisory export side effects ship behind independent
feature flags and remain off until rollout gates pass.

`mvp_classification`: deferred_post_pilot_wave_6.

### BLOCKED DECISION: upstream foundation readiness

- Owner: Engineering readiness owner, Commerce analytics owner, and owners of
  V2-024, V2-048, V2-050, V2-051, and V2-052.
- Required decision: Confirm that the canonical catalog/inventory shape,
  feature-flag contract, API conventions, event registry, and audit/redaction
  contracts named by this spec are accepted and compatible with these V2-047
  schemas.
- Engineering gate: Do not start production implementation or tenant rollout
  for V2-047 until this dependency decision is recorded outside this spec.
  Local mocks may be used only for contract tests and must fail closed when an
  upstream field, event, permission, or audit requirement is unavailable.

## Owner

Commerce analytics owner, with Store Operations as product approver, Security as
privacy approver, Support Operations as support-surface approver, and SRE as
batch, observability, rollout, and rollback approver.

## Summary

V2-047 builds tenant-isolated SKU velocity analytics and deterministic,
rule-based reorder hints at `(tenant_id, store_id, store_listing_id,
calendar_date)` grain. It consumes registered commerce, stock, batch, listing,
store-hours, and reorder-policy events; computes daily facts, 7-day and 28-day
velocity scores, stockout-adjusted velocity, day-of-week factors, and
deterministic hints for low stock, expiry risk, fast movers, slow movers, and
missing reorder policy.

The v1 system is read-only with respect to procurement, inventory, pricing, and
customer behavior. V2-047 may write analytics facts, source-event ledger rows,
score rows, hint records, acknowledgements, export jobs, backfill jobs, audit
rows, and outbox side effects. It must not create purchase orders, adjust
inventory, transfer stock, call AI forecasting providers, alter prices, choose
suppliers, or profile customers.

## Goals

- Produce daily facts for every enabled tenant, store, and `store_listing_id`.
- Preserve weighted and loose item quantities as integer milliunits.
- Generate deterministic, evidence-backed reorder and inventory-risk hints.
- Show freshness, stale, partial, empty, denied, export, acknowledgement,
  backfill, webhook, and BYO advisory export states in owner, operator, admin,
  and support surfaces.
- Provide idempotent batch processing, resumable backfills, audit, metrics,
  alerts, dashboards, tests, and safe-disable controls.
- Keep analytics aggregate-only and free of customer identity joins.

## Non-Goals

- AI/ML demand forecasting.
- Automatic purchase orders, supplier orders, supplier selection, or procurement
  commitments.
- Automatic inventory adjustment, stock transfer, stock correction, or
  shrinkage attribution.
- Dynamic price recommendations or promotion execution.
- Customer-facing recommendations or customer-level basket analysis.
- ONDC channel-specific velocity splits.
- Cross-store transfer optimization.
- Mobile app surface creation.

## Personas and Permissions Summary

| Persona | Need | Denied scope |
|---|---|---|
| Store owner | Review velocity, stale/partial data, hints, SKU drilldowns, exports, and acknowledgements. | Cross-tenant access, auto-procurement, raw customer history. |
| Store operator/manager | Review urgent assigned-store hints and acknowledge operational follow-up. | Other stores, owner exports unless granted, stock mutation. |
| Platform analytics admin | Monitor rollup health, start/cancel backfills, replay failed jobs with reason. | Tenant data browsing without purpose-bound authority. |
| Support analyst | Inspect safe formula traces, watermarks, job state, and checksums for a scoped ticket. | Customer identifiers, raw order baskets, secrets, or purchase-order creation. |
| System worker | Run rollups, score recomputes, hint generation, expiry cleanup, exports, BI webhook dispatch, and optional BYO advisory export. | Cross-tenant writes without tenant context, AI calls, inventory mutation. |

## Source of Truth and Boundaries

- Canonical source events are the registered V2-051 events listed in this spec.
  V2-047 does not accept dashboard, BI, client-cache, CSV, ERP-screen, or search
  index data as source of truth.
- Canonical product/listing/UOM/pack-size/weighted-precision and inventory
  shapes come from V2-024-compatible source events. V2-047 stores immutable
  snapshots for analytics provenance; it does not own catalog or inventory
  state.
- Canonical API, cursor, error, and client-generation behavior comes from
  V2-050-compatible conventions plus the explicit route schemas below.
- Canonical audit retention and redaction comes from V2-052-compatible audit
  contracts plus the safe-field lists below.
- `sku_velocity_daily`, `sku_velocity_score`, and `reorder_hint` are derived
  analytics records. If source events are replayed and checksums differ, source
  events win and derived records are rebuilt.
- BI dashboards, exports, and BYO advisory exported suggestions are consumers only.
  They must not feed back into source facts or hint state.

## Timezone and Batch Semantics

- `calendar_date` is always the tenant-local date derived from the accepted
  `tenant_timezone` at event time. Default v1 timezone is `Asia/Kolkata`.
- Batch scheduling is tenant-local. The scheduler runs in UTC but enqueues each
  enabled tenant for the previous tenant-local date at 00:30 local time.
- Rollup SLO is tenant-local: previous-date daily rollup complete by 02:00
  local time for 99% of enabled production tenants, and hint generation complete
  by 02:30 local time for 99%.
- Stale-source UI is tenant-local: stale when the previous tenant-local date
  rollup is incomplete or max `source_watermark_at` is older than 30 hours.
- If a tenant timezone changes, old facts keep the original timezone in
  `timezone_name`; future dates use the new accepted timezone. Same
  `(tenant_id, store_id, store_listing_id, calendar_date)` facts cannot be
  recomputed under two timezones without a backfill job and checksum record.

## Functional Requirements

- FR-047-001: Roll up daily velocity at `(tenant_id, store_id,
  store_listing_id, calendar_date)`.
- FR-047-002: Persist quantity facts as `*_milliunits BIGINT`; reject floats in
  persisted rows, APIs, exports, BI payloads, BYO advisory payloads, and tests.
- FR-047-003: Persist money facts as `*_paise BIGINT`.
- FR-047-004: Store event-time snapshots for UOM, quantity precision, pack size,
  category, `master_product_id`, listing version, and timezone.
- FR-047-005: Compute 7-day, 28-day, stockout-adjusted 7-day, 13-week
  day-of-week, and effective velocity scores from completed tenant-local dates
  only.
- FR-047-006: Generate hints only from the deterministic rule table and golden
  fixtures in this spec.
- FR-047-007: Store evidence values, source watermarks, data-quality status,
  formula version, config version, and rule decision on every hint.
- FR-047-008: Maintain at most one active hint per `(tenant_id, store_id,
  store_listing_id, hint_type)`.
- FR-047-009: Acknowledge hints idempotently with an opaque `Idempotency-Key`
  through V2-004 `idempotency_record`, expected version, audit row, and
  server canonical `request_hash`; same key plus different canonical request
  returns 409 `idempotency.key_reuse`.
- FR-047-010: Enforce tenant, store, capability, and object predicates on every
  read and action.
- FR-047-011: Exports use aggregate facts only and never contain customer,
  address, payment, or raw order-basket identifiers.
- FR-047-012: BI webhooks are aggregate-only, tenant opt-in, signed, rate
  limited, retryable, and disabled by default.
- FR-047-013: BYO ERP advisory export or any future bridge mirror is
  queue-only, optional, disabled by default, advisory-only, and cannot create
  purchase orders.
- FR-047-014: Backfills are bounded, resumable, idempotent, tenant-scoped,
  audited, and checksum-validated.
- FR-047-015: Flags independently disable rollups, hint generation, owner UI,
  operator alerts, exports, BI webhooks, and BYO advisory exports without deleting
  history.

## Non-Functional Requirements

- Owner/operator summary p95 <= 400 ms for tenants up to 10 stores and 50,000
  active listings when data is precomputed.
- SKU detail p95 <= 500 ms for a 90-day range.
- Admin historical-read p95 <= 800 ms for a 90-day scoped query.
- Batch workers process one tenant context at a time and verify tenant IDs by
  reloading target objects.
- Logs, traces, audits, metrics, exports, BI payloads, and BYO advisory payloads
  exclude secrets, customer PII, raw payment identifiers, raw order IDs, and full
  export contents.
- Routes meet WCAG 2.2 AA and keyboard requirements.

## Domain Invariants

- Listings with different pack size, sales UOM, precision, or incompatible
  listing version are never merged into one SKU score.
- Unknown stock is not available stock for low-stock confidence.
- Stale or partial stock caps confidence at low and suppresses high-confidence
  notifications.
- Hints are recommendations. They never reserve stock, create purchase orders,
  change prices, alter catalog rows, alter inventory, or select suppliers.
- Acknowledging, expiring, or superseding a hint never deletes its evidence.
- Customer-level joins are forbidden in workers, APIs, exports, BI webhooks,
  dashboards, metrics, logs, support debug bundles, and tests.
- BI webhook and BYO advisory export side effects occur only after the source hint
  transaction commits.
- Fast-mover and slow-mover hints are visibility hints only; they never include
  suggested order quantities.
- Expiry-risk hints may suggest operational review actions only; promotions,
  discounts, and markdown execution remain outside V2-047.

## Data Model

DDL below is the canonical V2-047 migration contract. Implementations may add
physical index names, but they must not remove listed fields, constraints,
enums, RLS predicates, retention, or JSON schemas.

### Enums

```sql
CREATE TYPE sku_velocity_data_quality_status AS ENUM (
  'complete',
  'partial_source_missing',
  'stale_source',
  'schema_mismatch',
  'stock_unknown',
  'closed_store',
  'backfill_gap'
);

CREATE TYPE reorder_hint_type AS ENUM (
  'low_stock',
  'expiry_risk',
  'fast_mover',
  'slow_mover',
  'reorder_policy_missing'
);

CREATE TYPE reorder_hint_severity AS ENUM ('info', 'warning', 'urgent');
CREATE TYPE reorder_hint_confidence AS ENUM ('low', 'medium', 'high');
CREATE TYPE reorder_hint_status AS ENUM ('active', 'acknowledged', 'superseded', 'expired');
CREATE TYPE reorder_policy_scope_type AS ENUM ('platform', 'tenant', 'tenant_store', 'category', 'sku');
CREATE TYPE sku_velocity_backfill_status AS ENUM (
  'queued',
  'running',
  'completed',
  'completed_with_gaps',
  'failed_retryable',
  'failed_terminal',
  'cancelled'
);
CREATE TYPE sku_velocity_export_status AS ENUM ('queued', 'building', 'ready', 'failed', 'expired');
CREATE TYPE reorder_hint_side_effect_type AS ENUM ('bi_webhook', 'erp_purchase_suggestion');
CREATE TYPE reorder_hint_side_effect_status AS ENUM (
  'not_requested',
  'queued',
  'delivered',
  'duplicate_replayed',
  'rejected',
  'dead_lettered'
);
```

### Tables

```sql
CREATE TABLE sku_velocity_event_ledger (
  tenant_id UUID NOT NULL,
  event_id TEXT NOT NULL,
  event_type TEXT NOT NULL,
  schema_version TEXT NOT NULL,
  store_id UUID NOT NULL,
  aggregate_id TEXT NOT NULL,
  occurred_at TIMESTAMPTZ NOT NULL,
  source_updated_at TIMESTAMPTZ NOT NULL,
  payload_hash_sha256 TEXT NOT NULL,
  source_payload_redacted_json JSONB NOT NULL,
  accepted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  data_quality_status sku_velocity_data_quality_status NOT NULL,
  dlq_reason_code TEXT NULL,
  PRIMARY KEY (tenant_id, event_id),
  CHECK (NOT (source_payload_redacted_json ? 'customer_id')),
  CHECK (NOT (source_payload_redacted_json ? 'phone_e164')),
  CHECK (NOT (source_payload_redacted_json ? 'email')),
  CHECK (NOT (source_payload_redacted_json ? 'payment_method_id'))
);

CREATE TABLE sku_velocity_daily (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  store_listing_id UUID NOT NULL,
  master_product_id UUID NOT NULL,
  category_id UUID NULL,
  calendar_date DATE NOT NULL,
  timezone_name TEXT NOT NULL,
  sales_uom TEXT NOT NULL,
  quantity_precision SMALLINT NOT NULL CHECK (quantity_precision BETWEEN 0 AND 3),
  pack_size_milliunits BIGINT NULL CHECK (pack_size_milliunits IS NULL OR pack_size_milliunits > 0),
  listing_version BIGINT NOT NULL,
  sold_qty_milliunits BIGINT NOT NULL DEFAULT 0,
  returned_qty_milliunits BIGINT NOT NULL DEFAULT 0,
  net_sold_qty_milliunits BIGINT NOT NULL,
  gross_revenue_paise BIGINT NOT NULL DEFAULT 0,
  refund_revenue_paise BIGINT NOT NULL DEFAULT 0,
  stockout_minutes INTEGER NOT NULL DEFAULT 0 CHECK (stockout_minutes >= 0),
  sellable_minutes INTEGER NOT NULL DEFAULT 0 CHECK (sellable_minutes >= 0),
  source_watermark_at TIMESTAMPTZ NOT NULL,
  data_quality_status sku_velocity_data_quality_status NOT NULL,
  rollup_version TEXT NOT NULL,
  source_event_count INTEGER NOT NULL DEFAULT 0,
  source_checksum_sha256 TEXT NOT NULL,
  computed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, store_id, store_listing_id, calendar_date)
) PARTITION BY RANGE (calendar_date);

CREATE TABLE sku_velocity_score (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  store_listing_id UUID NOT NULL,
  master_product_id UUID NOT NULL,
  score_7d_milliunits_per_day BIGINT NOT NULL,
  score_28d_milliunits_per_day BIGINT NOT NULL,
  stockout_adjusted_7d_milliunits_per_day BIGINT NOT NULL,
  dow_factor_json JSONB NOT NULL,
  store_rank_7d INTEGER NULL CHECK (store_rank_7d IS NULL OR store_rank_7d > 0),
  store_rank_percentile INTEGER NULL CHECK (store_rank_percentile IS NULL OR store_rank_percentile BETWEEN 1 AND 100),
  fresh_as_of TIMESTAMPTZ NOT NULL,
  data_quality_status sku_velocity_data_quality_status NOT NULL,
  score_version TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, store_listing_id)
);

CREATE TABLE reorder_policy (
  id UUID PRIMARY KEY,
  tenant_id UUID NULL,
  store_id UUID NULL,
  store_listing_id UUID NULL,
  category_id UUID NULL,
  scope_type reorder_policy_scope_type NOT NULL,
  lead_time_days INTEGER NOT NULL CHECK (lead_time_days BETWEEN 0 AND 90),
  safety_stock_days INTEGER NOT NULL CHECK (safety_stock_days BETWEEN 0 AND 90),
  target_cover_days INTEGER NOT NULL CHECK (target_cover_days BETWEEN 1 AND 180),
  min_order_milliunits BIGINT NULL CHECK (min_order_milliunits IS NULL OR min_order_milliunits >= 0),
  pack_multiple_milliunits BIGINT NULL CHECK (pack_multiple_milliunits IS NULL OR pack_multiple_milliunits > 0),
  hint_silence_days INTEGER NOT NULL CHECK (hint_silence_days BETWEEN 0 AND 90),
  expiry_watch_days INTEGER NOT NULL CHECK (expiry_watch_days BETWEEN 0 AND 180),
  config_version TEXT NOT NULL,
  updated_by_actor_id UUID NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE reorder_hint (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  store_listing_id UUID NOT NULL,
  master_product_id UUID NOT NULL,
  hint_type reorder_hint_type NOT NULL,
  severity reorder_hint_severity NOT NULL,
  confidence reorder_hint_confidence NOT NULL,
  status reorder_hint_status NOT NULL,
  suggested_order_qty_milliunits BIGINT NULL CHECK (suggested_order_qty_milliunits IS NULL OR suggested_order_qty_milliunits >= 0),
  suggested_action_code TEXT NULL,
  evidence_json JSONB NOT NULL,
  source_watermark_at TIMESTAMPTZ NOT NULL,
  data_quality_status sku_velocity_data_quality_status NOT NULL,
  formula_version TEXT NOT NULL,
  config_version TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NULL,
  acknowledged_at TIMESTAMPTZ NULL,
  acknowledged_by_actor_id UUID NULL,
  acknowledgement_note_scrubbed TEXT NULL,
  acknowledgement_outcome_code TEXT NULL,
  superseded_by_hint_id UUID NULL REFERENCES reorder_hint(id),
  version BIGINT NOT NULL DEFAULT 1,
  CHECK ((hint_type = 'low_stock') OR suggested_order_qty_milliunits IS NULL),
  CHECK (NOT (evidence_json ? 'customer_id')),
  CHECK (NOT (evidence_json ? 'order_id')),
  CHECK (NOT (evidence_json ? 'payment_method_id'))
);

CREATE UNIQUE INDEX reorder_hint_one_active
  ON reorder_hint (tenant_id, store_id, store_listing_id, hint_type)
  WHERE status = 'active';

CREATE TABLE sku_velocity_backfill_job (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  requested_by_actor_id UUID NOT NULL,
  store_ids UUID[] NULL,
  date_from DATE NOT NULL,
  date_to DATE NOT NULL,
  timezone_name TEXT NOT NULL,
  status sku_velocity_backfill_status NOT NULL,
  cursor_json JSONB NOT NULL,
  dry_run BOOLEAN NOT NULL DEFAULT false,
  reason TEXT NOT NULL,
  progress_source_events INTEGER NOT NULL DEFAULT 0,
  progress_daily_rows INTEGER NOT NULL DEFAULT 0,
  pre_checksum_sha256 TEXT NULL,
  post_checksum_sha256 TEXT NULL,
  validation_result_json JSONB NULL,
  failure_code TEXT NULL,
  idempotency_record_scope TEXT NULL,
  idempotency_record_ref_hash TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (date_to >= date_from),
  CHECK (date_to - date_from <= 399)
);

CREATE TABLE sku_velocity_export_job (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  requested_by_actor_id UUID NOT NULL,
  format TEXT NOT NULL CHECK (format IN ('csv', 'xlsx')),
  filters_json JSONB NOT NULL,
  status sku_velocity_export_status NOT NULL,
  row_count INTEGER NULL CHECK (row_count IS NULL OR row_count >= 0),
  file_sha256 TEXT NULL,
  expires_at TIMESTAMPTZ NULL,
  failure_code TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE reorder_hint_side_effect_outbox (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  hint_id UUID NOT NULL REFERENCES reorder_hint(id),
  side_effect_type reorder_hint_side_effect_type NOT NULL,
  status reorder_hint_side_effect_status NOT NULL,
  payload_json JSONB NOT NULL,
  side_effect_business_key TEXT NOT NULL,
  attempt_count INTEGER NOT NULL DEFAULT 0,
  next_attempt_at TIMESTAMPTZ NULL,
  last_error_code TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, side_effect_type, side_effect_business_key)
);
```

`sku_velocity_backfill_job` stores only non-authoritative `idempotency_record_scope` and `idempotency_record_ref_hash` refs. `reorder_hint_side_effect_outbox.side_effect_business_key` is a side-effect business dedupe invariant, not HTTP replay authority and not a substitute for V2-004 idempotency.

### Indexes, partitions, retention, and RLS

- `sku_velocity_daily` partitions are monthly by `calendar_date`; create the
  next three monthly partitions before the first day of each month.
- Required indexes: daily `(tenant_id, store_id, calendar_date)`, daily
  `(tenant_id, store_listing_id, calendar_date DESC)`, score `(tenant_id,
  store_id, score_7d_milliunits_per_day DESC)`, hint `(tenant_id, store_id,
  status, severity, created_at DESC)`, export `(tenant_id, requested_by_actor_id,
  created_at DESC)`, and outbox `(tenant_id, status, next_attempt_at)`.
- Retention: event ledger redacted payloads 400 days, daily facts 400 days,
  scores current only plus audit history, hints 400 days, exports 14 days,
  backfill jobs 400 days, outbox payloads 90 days after terminal state.
- RLS: every table has `tenant_id = current_setting('app.tenant_id')::uuid` for
  tenant users and workers. Store-scoped users additionally require requested
  `store_id` in `current_setting('app.store_ids')`. Platform admin access
  requires `app.platform_admin = true`, purpose-bound reason, and audit row.
- Migration rollback: disabling V2-047 may drop new indexes only after workers
  are stopped. Tables, partitions, RLS policies, audit rows, and historical
  reads remain. Destructive data rollback is forbidden inside retention.

### JSON schemas

- `dow_factor_json`: object with string keys `"0"` through `"6"` and decimal
  string values with two fractional digits, default `"1.00"`.
- `evidence_json`: object containing `inputs`, `thresholds`, `formulas`,
  `source_event_ids`, `source_checksum_sha256`, `rule_decision`, and
  `suppression_reason`. It may include SKU, store, batch, policy, and aggregate
  quantity identifiers. It must not include customer, address, payment, raw
  order, device, or session identifiers.
- `cursor_json`: object with `last_event_id`, `last_calendar_date`,
  `last_store_id`, and `resume_token_hash`. Raw queue tokens are forbidden.
- `filters_json`: object matching the export request schema below.
- `validation_result_json`: object with `source_event_count`, `daily_row_count`,
  `sum_sold_qty_milliunits`, `sum_returned_qty_milliunits`,
  `sum_net_sold_qty_milliunits`, `sum_gross_revenue_paise`,
  `sum_refund_revenue_paise`, `pre_checksum_sha256`, `post_checksum_sha256`,
  `mismatch_count`, and `mismatch_examples_redacted`.

## Data Quality Status Taxonomy

| Status | Deterministic entry condition | Hint behavior | Exit condition |
|---|---|---|---|
| `complete` | All required event types for the tenant/store/date are present, schemas match, stock freshness <= 30 hours, and sellable minutes are known. | All rules may run; high confidence allowed. | Any required source becomes stale, missing, or malformed. |
| `partial_source_missing` | At least one required source family is absent for the date, but order and listing facts are usable. | Low confidence only; fast-mover notifications suppressed. | Missing source arrives and checksum rebuild passes. |
| `stale_source` | Max source watermark for required stock/listing/batch source is older than 30 hours. | Low confidence only; no operator urgent badge. | Fresh source event consumed and recompute passes. |
| `schema_mismatch` | Event schema version is unregistered or incompatible. | Suppress all merchant-visible new hints; admin health only. | Accepted schema fixture and replay pass. |
| `stock_unknown` | Stock source exists but current available quantity is unknown. | Low-stock suppressed; other hints may be low confidence. | Stock source provides available quantity. |
| `closed_store` | Store sellable minutes are zero for the full date. | No low-stock or fast/slow-mover hint from that date. | Next sellable date rolls up. |
| `backfill_gap` | Backfill completed with source gaps or checksum mismatch. | Existing hints remain readable; new high-confidence hints suppressed. | Rebuild checksum reaches exact match. |

## Event Inputs and Source Event Schemas

All input events must be registered in V2-051 and include `event_id`,
`event_type`, `schema_version`, `tenant_id`, `store_id`, `occurred_at`,
`source_updated_at`, `aggregate_id`, and `payload_hash_sha256`. Producers must
not include customer identifiers in V2-047-consumed payloads. Consumers are the
`sku_velocity_event_ledger`, daily rollup worker, score recompute worker, hint
worker, and admin health dashboard.

| Event | Producer | Required payload fields | V2-047 use | Reject/DLQ behavior |
|---|---|---|---|---|
| `order_item.finalized.v1` | Order lifecycle source | `store_listing_id`, `master_product_id`, `listing_version`, `sales_uom`, `quantity_precision`, `sold_qty_milliunits`, `gross_revenue_paise`, `finalized_at`, `terminal_order_state` | Sold quantity and revenue daily facts. | Missing SKU/UOM/precision or non-terminal state goes to DLQ. |
| `order_adjustment.finalized.v1` | Order lifecycle source | `store_listing_id`, `adjustment_qty_milliunits`, `adjustment_revenue_paise`, `adjustment_reason_code`, `finalized_at` | Removal/substitution/refund deltas. | Negative precision or missing listing goes to DLQ. |
| `return_item.accepted.v1` | Returns source | `store_listing_id`, `returned_qty_milliunits`, `refund_revenue_paise`, `accepted_at` | Return and refund daily facts. | Missing accepted timestamp or SKU goes to DLQ. |
| `stock_level.changed.v1` | Inventory source | `store_listing_id`, `available_qty_milliunits`, `reserved_qty_milliunits`, `stockout_started_at`, `stockout_ended_at`, `source_watermark_at` | Current available quantity and stockout minutes. | Unknown available quantity sets `stock_unknown`; malformed intervals go to DLQ. |
| `stock_batch.changed.v1` | Inventory/batch source | `store_listing_id`, `batch_id`, `batch_status`, `available_qty_milliunits`, `expiry_date`, `source_watermark_at` | Expiry-risk quantity and expiry windows. | Missing expiry for perishable batch sets partial data. |
| `store_listing.changed.v1` | Catalog/listing source | `store_listing_id`, `master_product_id`, `category_id`, `sales_uom`, `quantity_precision`, `pack_size_milliunits`, `listing_version`, `active_state` | SKU snapshot and lineage. | Incompatible UOM/pack changes start new score lineage. |
| `store_hours.changed.v1` | Store operations source | `store_id`, `calendar_date`, `timezone_name`, `sellable_minutes` | Denominator for stockout-adjusted velocity and closed-store state. | Missing sellable minutes sets partial data. |
| `reorder_policy.changed.v1` | Owner/admin config source | `policy_id`, `scope_type`, `store_listing_id`, `category_id`, `lead_time_days`, `safety_stock_days`, `target_cover_days`, `min_order_milliunits`, `pack_multiple_milliunits`, `hint_silence_days`, `expiry_watch_days`, `config_version` | Policy resolution and hint recompute. | Invalid precedence or negative values goes to DLQ. |

Input rejection rules:

- Missing tenant, store, or SKU dimensions go to DLQ and do not enter rollups.
- Event ledger dedupes by `(tenant_id, event_id)`.
- Static contract tests fail if payloads contain `customer_id`, `user_id`,
  `phone_e164`, `email`, `address_id`, `payment_method_id`, raw `order_id`, or
  raw payment identifiers.
- UOM, pack-size, or precision changes preserve old facts and start new score
  lineage under the new listing version when incompatible.

## Metric Formulas

- Daily net quantity:
  `net_sold_qty_milliunits = sold_qty_milliunits - returned_qty_milliunits +
  adjustment_qty_milliunits`.
- 7-day score:
  `ROUND(SUM(net_sold_qty_milliunits for D-7 through D-1) / 7)`.
- 28-day score:
  `ROUND(SUM(net_sold_qty_milliunits for D-28 through D-1) / 28)`.
- Stockout-adjusted 7-day score:
  `ROUND(SUM(net_sold_qty_milliunits) / NULLIF(SUM(sellable_minutes -
  stockout_minutes), 0) * SUM(sellable_minutes))` when stock and store-hours
  data are complete; otherwise equal to the 7-day score and
  `data_quality_status` is not `complete`.
- Day-of-week factor: prior 13 occurrences for each tenant-local weekday `0..6`
  divided by the overall 13-week daily average; use `"1.00"` if fewer than 4
  occurrences exist.
- Effective daily velocity:
  `MAX(score_7d, stockout_adjusted_7d, ROUND((score_7d * 65 + score_28d * 35) / 100))`.
- Partial-data rate:
  `COUNT(daily rows where data_quality_status != 'complete') / COUNT(daily rows)`.
- Hint actionable acknowledgement rate:
  `acknowledged hints with outcome_code in ('restocked','already_ordered','policy_updated','promotion_reviewed') / acknowledged hints`.
- Hint false-positive proxy:
  `acknowledged hints with outcome_code in ('data_wrong','not_needed') / acknowledged hints`.

All formulas use integer math with deterministic half-up rounding after the
division or multiplication step named in the formula.

## Reorder Hint Rules

`formula_version` for v1 is `sku_velocity_hint_rules_v1`. `config_version` is
the resolved reorder policy `config_version`. The rule engine evaluates active
SKU records only, in this order: low stock, expiry risk, fast mover, slow mover,
reorder policy missing. Re-evaluation is idempotent for the same source
checksum, formula version, and config version.

### Canonical rule table

| Hint | Required inputs | Emit threshold and formula | Severity | Confidence and data quality | Silence and expiry |
|---|---|---|---|---|---|
| `low_stock` | Effective velocity, current available quantity, stock freshness, lead time, safety stock, target cover, min order, pack multiple. | Emit when `effective_daily_velocity >= 500` and `current_available_qty_milliunits < reorder_point`. `reorder_point = effective_daily_velocity * (lead_time_days + safety_stock_days)`. `target_qty = effective_daily_velocity * (lead_time_days + target_cover_days)`. `raw_suggested_qty = target_qty - current_available_qty_milliunits`. Suggested quantity is max of zero, raw quantity rounded up to `pack_multiple_milliunits`, and `min_order_milliunits` when present. | `urgent` when available quantity is less than one day of effective velocity; otherwise `warning`. | `high` only when data quality is `complete`, stock watermark <= 30 hours, and 28-day score >= 5000. `medium` when stock watermark <= 30 hours and 28-day score >= 1000. Otherwise `low`; no urgent operator badge when low. | Suppress if acknowledged inside `hint_silence_days` unless severity increases. Expire after two consecutive recomputes where available quantity >= reorder point. |
| `expiry_risk` | Perishable flag from listing, batch quantities, expiry dates, effective velocity, expiry watch days, stock freshness. | Emit when a non-expired available batch expires within `expiry_watch_days` and `expiring_qty_milliunits > expected_sale_before_expiry`. `expected_sale_before_expiry = effective_daily_velocity * whole tenant-local days until expiry`, minimum 1 day. | `urgent` when earliest expiry <= 2 days and unsold risk quantity >= one day velocity; otherwise `warning`. | `high` only with complete batch and score data. `medium` for complete batch but partial score data. `low` for stale batch source; no operator badge. | Expire when batch expires, batch quantity becomes zero, or expected sale covers expiring quantity. Silence follows policy `hint_silence_days`. |
| `fast_mover` | Score rows, rank, rank percentile, 7-day and 28-day velocity. | Emit weekly when `store_rank_percentile <= 10`, `score_7d_milliunits_per_day >= 5000`, and `score_7d >= score_28d * 150 / 100`. | `info`. | `high` only with complete score data; otherwise suppress merchant-visible notification and keep admin-only quality note. | Expires after 7 days or when weekly recompute no longer qualifies. No suggested quantity. |
| `slow_mover` | Listing age, current stock, 14 completed dates of net sales, active listing state. | Emit weekly when listing age >= 30 days, current available quantity > 0, and `SUM(net_sold_qty_milliunits D-14 through D-1) = 0`. | `warning`. | `medium` with complete stock/listing data; `low` with stale stock. Suppress if listing inactive. | Expires after 7 days or when net sales become positive. No suggested quantity. |
| `reorder_policy_missing` | Effective velocity, resolved policy scope, recent hint history. | Emit when `effective_daily_velocity >= 500`, resolved policy is only `platform`, and a low-stock or expiry-risk hint was active in the last 30 days. | `warning`. | `medium` with complete score and policy data; `low` with partial policy source. | Expires immediately when tenant, store, category, or SKU policy is configured. No suggested quantity. |

### Golden fixtures

| Fixture | Inputs | Expected output |
|---|---|---|
| `LOW-001` | `effective_daily_velocity=2000`, `score_28d=6000`, `available=1000`, `lead=2`, `safety=1`, `target=5`, `min_order=1000`, `pack_multiple=1000`, `data_quality=complete` | Emit `low_stock`, `severity=urgent`, `confidence=high`, `reorder_point=6000`, `target_qty=14000`, `suggested_order_qty_milliunits=13000`, `status=active`. |
| `LOW-002` | `effective_daily_velocity=1000`, `score_28d=1200`, `available=500`, `lead=1`, `safety=1`, `target=4`, `pack_multiple=1000`, `data_quality=stale_source` | Emit `low_stock`, `severity=urgent`, `confidence=low`, `suggested_order_qty_milliunits=5000`, no operator urgent badge. |
| `EXP-001` | Perishable SKU, `expiry_watch_days=5`, earliest batch expires in 3 tenant-local days, `expiring_qty=10000`, `effective_daily_velocity=2000`, `data_quality=complete` | Emit `expiry_risk`, `severity=warning`, `confidence=high`, `expected_sale_before_expiry=6000`, `risk_qty_milliunits=4000`, `suggested_action_code=promote_before_expiry`. |
| `EXP-002` | Same as `EXP-001`, but `effective_daily_velocity=4000` | Suppress `expiry_risk` because expected sale before expiry is `12000`, which covers expiring quantity. |
| `FAST-001` | `store_rank_percentile=6`, `score_7d=8000`, `score_28d=4000`, `data_quality=complete` | Emit `fast_mover`, `severity=info`, `confidence=high`, no suggested quantity. |
| `SLOW-001` | Listing age 45 days, current available `5000`, net sales over previous 14 completed dates `0`, active listing, complete stock | Emit `slow_mover`, `severity=warning`, `confidence=medium`, `suggested_action_code=review_assortment`, no suggested quantity. |
| `POL-001` | `effective_daily_velocity=1500`, resolved policy scope `platform`, low-stock hint active 10 days ago, complete policy source | Emit `reorder_policy_missing`, `severity=warning`, `confidence=medium`, `suggested_action_code=configure_reorder_policy`, no suggested quantity. |
| `POL-002` | Same as `POL-001`, but category policy exists | Suppress `reorder_policy_missing`. |

## API and Payload Contracts

All APIs use `/v1`, V2-050 problem envelopes, cursor pagination, deterministic
sort keys, generated TypeScript clients, and server-side capability checks.
Responses must include `request_id`, `schema_version`, and `source_watermark_at`
when returning facts or hints.
Mutating routes require an opaque `Idempotency-Key`; V2-004 owns the shared
`idempotency_record (tenant_id, scope, key)`, server canonical `request_hash`,
stored replay response, and 409 `idempotency.key_reuse` on key reuse with a
different canonical request.

### Common API schemas

```json
{
  "Cursor": {
    "after": "opaque base64url token of tenant_id, stable_sort_key, id, and filter_fingerprint",
    "limit": "integer 1..100, default 50"
  },
  "Problem": {
    "type": "string",
    "title": "string",
    "status": "integer",
    "code": "analytics.* or idempotency.key_reuse",
    "request_id": "string",
    "safe_detail": "string"
  },
  "Hint": {
    "hint_id": "uuid",
    "tenant_id": "uuid",
    "store_id": "uuid",
    "store_listing_id": "uuid",
    "hint_type": "low_stock|expiry_risk|fast_mover|slow_mover|reorder_policy_missing",
    "severity": "info|warning|urgent",
    "confidence": "low|medium|high",
    "status": "active|acknowledged|superseded|expired",
    "suggested_order_qty_milliunits": "integer|null",
    "suggested_action_code": "string|null",
    "data_quality_status": "sku_velocity_data_quality_status",
    "source_watermark_at": "date-time",
    "formula_version": "string",
    "config_version": "string",
    "version": "integer"
  }
}
```

Stable errors are `analytics.invalid_date_range`,
`analytics.range_too_large`, `analytics.stale_source`,
`analytics.partial_data`, `analytics.permission_denied`,
`analytics.store_scope_denied`, `analytics.hint_not_found`,
`analytics.hint_version_conflict`, `idempotency.key_reuse`,
`analytics.backfill_already_running`, `analytics.export_too_large`,
`analytics.export_not_ready`, `analytics.webhook_rate_limited`,
`analytics.webhook_signature_failed`, and
`analytics.source_event_schema_mismatch`.

### Owner routes

| Method | Path | Request schema | Response schema | Capability |
|---|---|---|---|---|
| GET | `/v1/owner/inventory-insights/summary` | Query: `store_ids[]`, `date_from`, `date_to`, `data_quality_status[]`, `include_stale=false`. Date range max 90 days. | `InventoryInsightsSummary`: counts by hint type/severity/status, top 10 movers, stale/partial counts, freshness, export eligibility. | `owner.insights.velocity.read` |
| GET | `/v1/owner/inventory-insights/hints` | Query: `store_ids[]`, `hint_type[]`, `severity[]`, `confidence[]`, `status=active`, `data_quality_status[]`, `updated_after`, `sort`, `after`, `limit`. Allowed sort: `severity_desc`, `created_at_desc`, `velocity_desc`, `expiry_date_asc`. | `HintList`: `items[]`, `next_cursor`, aggregate counts. | `owner.insights.hints.read` |
| GET | `/v1/owner/inventory-insights/hints/{hint_id}` | Path `hint_id`. | `ReorderHintDetail`: common hint fields, scrubbed evidence, lifecycle history, side-effect status, acknowledgement state. | `owner.insights.hints.read` |
| POST | `/v1/owner/inventory-insights/hints/{hint_id}/acknowledge` | Header `Idempotency-Key`; body `expected_version`, `outcome_code`, `note`. Allowed outcomes: `restocked`, `already_ordered`, `policy_updated`, `promotion_reviewed`, `data_wrong`, `not_needed`, `other`. | `HintAcknowledgement`: updated hint, `idempotent_replay` boolean. | `owner.insights.hints.acknowledge` |
| GET | `/v1/owner/inventory-insights/skus/{store_listing_id}` | Query: `store_id`, `date_from`, `date_to` max 90 days, `include_hints=true`. | `SkuVelocityDetail`: daily facts, scores, active/recent hints, source freshness, data-quality transitions. | `owner.insights.velocity.read` |
| POST | `/v1/owner/inventory-insights/exports` | Body `format=csv|xlsx`, `store_ids[]`, `date_from`, `date_to`, `include_scores`, `include_hints`, `filters`. CSV max 366 days; XLSX max 92 days. | `ExportJob`: `export_id`, `status`, `created_at`, `expires_at`. | `owner.insights.export` |
| GET | `/v1/owner/inventory-insights/exports/{export_id}` | Path `export_id`. | `ExportJobStatus`: status, row count, file hash when ready, failure code. | `owner.insights.export` |
| GET | `/v1/owner/inventory-insights/exports/{export_id}/download` | Authenticated session only; bearer-only notification links forbidden. | CSV/XLSX binary with file hash header. | `owner.insights.export` |

### Operator routes

| Method | Path | Request schema | Response schema | Capability |
|---|---|---|---|---|
| GET | `/v1/operator/inventory-hints` | Query: assigned `store_ids[]` only, `hint_type[]`, `severity[]`, `status=active`, `sort=severity_desc|created_at_desc`, `after`, `limit`. | `HintList`, store-scoped and without owner export fields. | `operator.inventory_hints.read` |
| GET | `/v1/operator/inventory-hints/{hint_id}` | Path `hint_id`. | `ReorderHintDetail`, store-scoped. | `operator.inventory_hints.read` |
| POST | `/v1/operator/inventory-hints/{hint_id}/acknowledge` | Header `Idempotency-Key`; body `expected_version`, `outcome_code`, `note`. | `HintAcknowledgement`. | `operator.inventory_hints.acknowledge` |

### Admin and support routes

| Method | Path | Request schema | Response schema | Capability |
|---|---|---|---|---|
| GET | `/v1/admin/analytics/sku-velocity/health` | Query: `tenant_id`, optional `store_id`, `date_from`, `date_to`. | Health panels: lag, partial rate, DLQ counts, job state, checksum state. | `analytics.velocity.admin.read` |
| GET | `/v1/admin/analytics/sku-velocity/historical-read` | Query: `tenant_id`, `store_id`, `store_listing_id`, `date_from`, `date_to`, `reason`. | Read-only facts, scores, hints, checksums, and audit-safe evidence even when owner/operator routes are disabled. | `analytics.velocity.support.read` |
| POST | `/v1/admin/analytics/sku-velocity/backfills` | Header `Idempotency-Key`; body `tenant_id`, `store_ids[]`, `date_from`, `date_to`, `timezone_name`, `dry_run`, `reason`. | `BackfillJob`. | `analytics.velocity.backfill.write` |
| GET | `/v1/admin/analytics/sku-velocity/backfills/{job_id}` | Path `job_id`; query `tenant_id`. | `BackfillJob` plus progress and validation result. | `analytics.velocity.backfill.read` |
| POST | `/v1/admin/analytics/sku-velocity/backfills/{job_id}/cancel` | Body `tenant_id`, `reason`, `expected_status`. | Updated `BackfillJob`. | `analytics.velocity.backfill.write` |
| POST | `/v1/admin/analytics/sku-velocity/jobs/{job_id}/replay` | Body `tenant_id`, `job_type`, `reason`, `replay_from_event_ledger=true`. | Replay job state and shared idempotency record audit ref. | `analytics.velocity.job.replay` |

### Export schema

Export columns, in order: `calendar_date`, `timezone_name`, `store_id`,
`store_name`, `store_listing_id`, `sku_code`, `barcode_or_gtin`,
`master_product_id`, `product_name`, `category_id`, `sales_uom`,
`quantity_precision`, `pack_size_milliunits`, `sold_qty_milliunits`,
`returned_qty_milliunits`, `net_sold_qty_milliunits`,
`gross_revenue_paise`, `refund_revenue_paise`, `stockout_minutes`,
`sellable_minutes`, `score_7d_milliunits_per_day`,
`score_28d_milliunits_per_day`, `stockout_adjusted_7d_milliunits_per_day`,
`current_available_qty_milliunits`, `active_hint_types`,
`data_quality_status`, `source_watermark_at`, `formula_version`,
`config_version`. Exports must not include customer, address, payment, raw
order, actor, device, or session identifiers.

### BI webhook payload

BI webhooks are disabled unless `reorder_hint_bi_webhooks_enabled` and a
tenant endpoint are configured.

```json
{
  "event_type": "reorder_hint.aggregate.v1",
  "schema_version": "1.0",
  "delivery_id": "uuid",
  "tenant_id": "uuid",
  "generated_at": "date-time",
  "source_watermark_at": "date-time",
  "hints": [
    {
      "hint_id": "uuid",
      "store_id": "uuid",
      "store_listing_id": "uuid",
      "hint_type": "string",
      "severity": "string",
      "confidence": "string",
      "status": "string",
      "suggested_order_qty_milliunits": "integer|null",
      "data_quality_status": "string",
      "formula_version": "string",
      "config_version": "string"
    }
  ]
}
```

Headers are `X-Zapna-Webhook-Id`, `X-Zapna-Webhook-Timestamp`,
`X-Zapna-Webhook-Key-Id`, and `X-Zapna-Webhook-Signature`. Signature is HMAC
SHA-256 over timestamp, delivery id, and body. Replay window is 5 minutes.
Retries use exponential backoff for 24 hours, then DLQ. Rate limit is 60
deliveries per tenant endpoint per minute. Secret rotation supports two active
key ids; API responses return fingerprints only.

### BYO ERP advisory purchase suggestion payload

Advisory export is disabled unless `purchase_order_suggestion_bridge_enabled`
is reopened by V2-047 rollout evidence or a future accepted bridge spec and the
tenant has an approved BYO advisory destination. Payloads are advisory-only.

```json
{
  "event_type": "purchase_order_suggestion.requested.v1",
  "schema_version": "1.0",
  "suggestion_id": "uuid",
  "tenant_id": "uuid",
  "store_id": "uuid",
  "store_listing_id": "uuid",
  "hint_id": "uuid",
  "advisory_only": true,
  "must_human_review": true,
  "creates_purchase_order": false,
  "suggested_order_qty_milliunits": "integer",
  "sales_uom": "string",
  "confidence": "low|medium|high",
  "data_quality_status": "string",
  "source_watermark_at": "date-time",
  "formula_version": "sku_velocity_hint_rules_v1",
  "config_version": "string",
  "disclaimer": "Analytics suggestion only. ERP user must review supplier, price, quantity, and approval before any procurement action."
}
```

Advisory destination state values are `not_requested`, `queued_to_bridge`,
`destination_acknowledged`, `duplicate_replayed`, `destination_rejected`, and
`dead_lettered`. `destination_acknowledged` means only that an advisory
suggestion document was mirrored to the approved destination. V2-047 never
creates a purchase order, chooses a supplier, approves procurement, or changes
stock.

## State Machines

### Hint lifecycle

| State | Allowed transitions |
|---|---|
| `active` | `acknowledged`, `superseded`, `expired` |
| `acknowledged` | terminal |
| `superseded` | terminal |
| `expired` | terminal |

Forbidden: `acknowledged -> active`, `expired -> acknowledged`, evidence
mutation after insert, and acknowledgement without current capability and store
scope.

### Backfill lifecycle

| State | Allowed transitions |
|---|---|
| `queued` | `running`, `cancelled` |
| `running` | `completed`, `completed_with_gaps`, `failed_retryable`, `failed_terminal`, `cancelled` |
| `failed_retryable` | `queued`, `failed_terminal` |
| `completed`, `completed_with_gaps`, `failed_terminal`, `cancelled` | terminal until new job |

## Background Jobs and Async Work

| Job | Trigger | Recovery |
|---|---|---|
| `sku_velocity_daily_rollup` | Tenant-local 00:30 and targeted backfill. | Replay tenant/store/date from event ledger. |
| `sku_velocity_score_recompute` | Rollup completion, listing change, or policy change. | Recompute tenant/store with source checksum. |
| `reorder_hint_generate` | Score recompute and tenant-local 01:30. | Rerun tenant/store/date; idempotent by checksum. |
| `reorder_hint_expire` | Hourly TTL and qualification cleanup. | Replay by hint id. |
| `sku_velocity_backfill` | Admin request or onboarding. | Resume/cancel/recreate by cursor. |
| `purchase_order_suggestion_sync` | Qualified high-confidence low-stock hint outbox. | Admin replay with reason; DLQ after retry budget. |
| `tenant_bi_hint_webhook_dispatch` | BI webhook outbox. | Disable endpoint, rotate key, or replay. |
| `sku_velocity_partition_maintenance` | Monthly partition work. | Manual create/detach with SRE approval. |

Workers process one tenant context at a time, reload target objects before
tenant-scoped writes, and never let BI/BYO advisory export side-effect failure
roll back source hint transactions. Backfills never process more than 400
calendar dates per job.

## Permissions Matrix

| Action | Capability | Scope predicate | Required audit |
|---|---|---|---|
| Owner summary/detail read | `owner.insights.velocity.read` | Owner tenant owns requested store/SKU. | Denied reads only. |
| Owner hint read | `owner.insights.hints.read` | Hint tenant/store belongs to owner tenant. | Denied reads only. |
| Operator hint read | `operator.inventory_hints.read` | Operator is assigned to hint store. | Denied reads only. |
| Acknowledge hint | `owner.insights.hints.acknowledge` or `operator.inventory_hints.acknowledge` | Hint active and actor has tenant/store scope. | Success and denial. |
| Create/download export | `owner.insights.export` | Aggregate data for owner tenant; authenticated download only. | Success, failure, download. |
| Admin health read | `analytics.velocity.admin.read` | Platform admin with tenant target and reason. | Success and denial. |
| Support historical read | `analytics.velocity.support.read` | Platform support with ticket id, tenant target, and reason. | Success and denial. |
| Start/cancel backfill | `analytics.velocity.backfill.write` | Platform analytics admin with reason and tenant target. | Success and denial. |
| Replay failed job | `analytics.velocity.job.replay` | Admin reason; target reloaded server-side. | Success and denial. |
| Update reorder policy | Owner or platform config capability | Policy scope belongs to tenant/store/SKU. | Success and denial. |
| Configure BI webhook | `tenant_bi.webhook.manage` | Endpoint tenant equals owner tenant; secret write-only. | Success and denial. |

Every row requires allow, same-tenant missing-capability deny, cross-tenant deny
without existence leak, wrong-store deny, stale-token/revoked-membership deny,
and denial audit tests.

## Dashboard Semantics and Analytics

Dashboard panels are read-only projections of V2-047 tables and source-event
watermarks. They are not source of truth.

| Panel | Source fields/events | Formula/query semantics | Labels/filters | Owner |
|---|---|---|---|---|
| Rollup freshness | `sku_velocity_daily.source_watermark_at`, job completion timestamps | Max watermark and lag seconds by tenant/store/date. | `tenant_cohort`, `store_region`, `data_quality_status`; no SKU labels in platform metrics. | SRE |
| Partial data rate | `sku_velocity_daily.data_quality_status` | Partial-data formula above over selected date range. | Tenant, store, date range, quality status. | Commerce analytics |
| Hint inventory | `reorder_hint.status`, `hint_type`, `severity`, `confidence` | Counts by type/status/severity and active aging buckets. | Tenant, store, hint type, severity, confidence. | Store Operations |
| Hint quality | `reorder_hint.acknowledgement_outcome_code`, lifecycle timestamps | Actionable acknowledgement rate and false-positive proxy. | Tenant cohort, store, hint type; no actor labels. | Store Operations |
| Backfill health | `sku_velocity_backfill_job` and checksums | Job status, progress, mismatch count, resume age. | Tenant, status, date range. | SRE |
| Side-effect health | `reorder_hint_side_effect_outbox` | Delivery success, retry, DLQ age, signature failures, ERP rejects. | Tenant cohort, side-effect type, status. | SRE |
| Support trace | Hint/job/export id | Safe formula trace, source checksums, redacted event ids, audit trail. | Ticket id, tenant, store, SKU. | Support Operations |

Merchant-visible dashboards aggregate at minimum `(tenant_id, store_id,
store_listing_id, calendar_date)` or hint level. Platform observability metrics
must not use product names, SKU names, hint ids, event ids, order ids, actor
ids, customer ids, addresses, or payment identifiers as labels.

## Privacy Aggregation

- Owner and operator analytics aggregate at tenant, store, SKU, date, score, or
  hint level only. No panel, export, webhook, support view, or metric may expose
  customer-level rows, order baskets, addresses, payment instruments, devices,
  or sessions.
- BI webhook payloads are hint-level aggregate notifications and must not
  include raw event payloads or customer/order identifiers.
- Platform observability aggregates by tenant cohort, environment, job type,
  status, hint type, severity, and data-quality status. High-cardinality
  merchant, SKU, product, actor, event, order, and customer labels are
  forbidden.
- Support/debug evidence may show redacted source event ids and checksums only
  for a scoped ticket. It must not display full raw event payloads.
- Privacy regression tests must assert that banned identifiers are absent from
  SQL projections, generated clients, export fixtures, webhook fixtures,
  support responses, logs, traces, and metrics.

## Security, Privacy, and Abuse Controls

- Workers and APIs must not select, join, log, export, emit, or test against
  customer identifiers.
- Static scans reject banned analytics fields in worker, dashboard, export, BI
  webhook, BYO advisory export, support, and test code paths: `customer_id`, `user_id`,
  `phone_e164`, `email`, `address_id`, `payment_method_id`, raw `order_id`,
  raw payment identifiers, device identifiers, and session identifiers.
- Staff actor IDs are allowed only in audit, acknowledgement, support, and
  admin job records.
- Export downloads require authenticated sessions; notifications must not carry
  bearer-only links.
- BI webhook secrets are write-only and API responses return fingerprints only.
- Evidence JSON contains formula inputs and thresholds only.
- Acknowledgement notes are scrubbed for phone numbers, emails, payment
  identifiers, government IDs, and free-form supplier account numbers.
- Suggested quantities are capped by the target-cover formula and never include
  urgency language such as "must order".
- Partial/stale data forces low confidence and suppresses high-confidence
  operator alerts to reduce overordering risk.
- Fast-mover, slow-mover, and missing-policy hints cannot include order
  quantities.
- Merchant incentive abuse controls: cancelled, test, non-terminal, unpaid, or
  manually fabricated orders are excluded at source-event validation; abnormal
  velocity spikes greater than 5x the 28-day score set confidence to low unless
  a listing or store-hours change explains the spike.
- Supplier and paid-placement influence is forbidden. No rule may rank,
  recommend, or prefer suppliers or brands.

## Recommendation Boundaries and User Copy

Owner/operator UI must label every hint as "Analytics suggestion" and include
`source_watermark_at`, `data_quality_status`, and the safe evidence summary.
Required copy for low-stock detail: "Review stock and supplier terms before
ordering. This does not create a purchase order or reserve inventory." Required
copy for expiry risk: "Review expiry handling. Discounts or promotions are not
created here." Required copy for BYO advisory exported suggestions is the
disclaimer in the BYO advisory payload schema.

## Support and Debuggability

- Support may search by `hint_id`, `export_id`, `backfill_job_id`, tenant,
  store, SKU, date range, and ticket id.
- Support debug views show safe formula inputs, thresholds, source watermarks,
  data-quality transitions, payload hashes, redacted source event ids, job
  state, outbox state, checksums, and audit rows.
- Support views must not show customer identifiers, raw order baskets, secrets,
  BI webhook bodies after retention, or ERP credentials.
- Every support/admin read requires a reason and emits an audit row with
  tenant, store, SKU/date scope, actor, ticket id when present, and safe action
  code.
- Escalation owners: Commerce analytics for formula disputes, Store Operations
  for hint-quality disputes, Security for privacy incidents, SRE for rollup,
  webhook, export, rebuild, and rollback incidents.

## Failure Modes

| Failure | Expected behavior | Recovery/test |
|---|---|---|
| Duplicate source event | Event ledger dedupes by `(tenant_id, event_id)` and rollup checksum is unchanged. | Replay integration test. |
| Malformed source event | Event DLQ; affected date may be partial or schema mismatch. | Contract malformed-event test. |
| Stale stock source | Confidence capped low and UI shows stale/partial reason. | Stock watermark test. |
| Rollup misses SLA | UI stale state, alert fires, high-confidence hint generation pauses. | Batch-lag alert test. |
| Concurrent same-date jobs | Unique key and idempotency keep result deterministic. | Concurrent worker test. |
| UOM/pack change | Facts keep snapshots and new listing version starts new lineage. | Listing-version test. |
| Acknowledgement replay | Same opaque `Idempotency-Key` and canonical `request_hash` returns stored result; same key with a different `request_hash` returns V2-004 409 `idempotency.key_reuse`. | Idempotency test. |
| Permission revoked after page load | Action rechecks permission and returns 403/404 without leak. | Revoked membership E2E. |
| BI webhook or BYO advisory export fails | Source hint remains; side effect retries then DLQs. | Retry/DLQ test. |
| Backfill cancelled | Cursor stops after current transaction; partial results remain marked. | Cancel/resume test. |
| Owner UI disabled | Historical facts remain readable through admin/support historical-read route. | Safe-disable drill. |

## UI/UX Requirements

Owner routes:

- `apps/owner-portal/app/(dash)/inventory-insights/page.tsx`
- `apps/owner-portal/app/(dash)/inventory-insights/hints/page.tsx`
- `apps/owner-portal/app/(dash)/inventory-insights/hints/[hintId]/page.tsx`
- `apps/owner-portal/app/(dash)/inventory-insights/skus/[storeListingId]/page.tsx`
- `apps/owner-portal/app/(dash)/inventory-insights/exports/page.tsx`

Operator routes:

- `apps/operator-dashboard/app/(dash)/inventory/hints/page.tsx`
- `apps/operator-dashboard/app/(dash)/inventory/hints/[hintId]/page.tsx`

Admin routes:

- `apps/admin-dashboard/app/(dash)/analytics/sku-velocity/page.tsx`
- `apps/admin-dashboard/app/(dash)/analytics/sku-velocity/backfills/page.tsx`
- `apps/admin-dashboard/app/(dash)/analytics/sku-velocity/historical-read/page.tsx`

Required visual/test states: initial loading, background refetch, feature
disabled, rollup not run, filtered empty, stale rollup, partial source data,
permission denied, store scope denied, acknowledgement in progress,
acknowledgement conflict, export queued/building/ready/failed, backfill running,
BI webhook failed, BYO advisory export failed, historical-read fallback, and safe-disable
read-only state.

## Observability and Monitoring

Metrics:

- `sku_velocity_rollup_duration_seconds`
- `sku_velocity_rollup_lag_seconds`
- `sku_velocity_source_watermark_lag_seconds`
- `sku_velocity_rows_upserted_total`
- `sku_velocity_partial_rows_total`
- `sku_velocity_score_recompute_total`
- `reorder_hints_generated_total`
- `reorder_hints_active`
- `reorder_hints_acknowledged_total`
- `reorder_hints_false_positive_proxy_ratio`
- `reorder_hints_actionable_ack_ratio`
- `reorder_hint_generation_duration_seconds`
- `sku_velocity_backfill_jobs_total`
- `sku_velocity_backfill_rows_processed_total`
- `sku_velocity_backfill_checksum_mismatch_total`
- `sku_velocity_export_jobs_total`
- `sku_velocity_bi_webhook_delivery_total`
- `sku_velocity_bi_webhook_signature_failure_total`
- `purchase_order_suggestion_advisory_export_total`
- `purchase_order_suggestion_advisory_export_dlq_age_seconds`

Metric labels must stay low-cardinality and exclude product names, SKU names,
hint IDs, event IDs, order IDs, actor IDs, and customer identifiers. Allowed
labels are `tenant_cohort`, `environment`, `job_type`, `status`,
`data_quality_status`, `hint_type`, `severity`, and `side_effect_type`.

Required traces include rollup load/upsert, score recompute, policy resolution,
rule application, hint persist, hint list, acknowledgement, export build,
backfill batch, rebuild checksum, purchase suggestion enqueue, and BI webhook
dispatch.

Alerts:

- P1: rollup lag greater than 10800 seconds for any active tenant/store for 15
  minutes.
- P1: previous-date rollup incomplete by 02:00 tenant-local time for an enabled
  production tenant.
- P2: partial rows exceed 5% for a tenant/date.
- P2: hint generation fails for the same tenant on 2 consecutive runs.
- P2: BI webhook DLQ row older than 24 hours.
- P2: BYO advisory export DLQ high-confidence low-stock row older than 12 hours.
- P1: export job failure rate exceeds 5% over 30 minutes.
- P1: checksum mismatch after rebuild for any enabled tenant/date.

## Testing Plan

Unit tests:

- Milliunit conversion and float rejection.
- Score formulas, stockout adjustment, day-of-week factors, and half-up
  rounding.
- Every hint rule in the golden fixture table, including suppressed outputs.
- Pack/minimum rounding, confidence caps, silence windows, and expiry behavior.
- Hint lifecycle and acknowledgement V2-004 `Idempotency-Key` replay/key-reuse behavior.
- Export schema validation and banned-field rejection.

Integration tests:

- RLS allow/deny for every permission matrix row.
- Event dedupe, malformed-event DLQ, schema mismatch, and replayed daily
  rollups.
- Concurrent workers for the same tenant/store/date.
- Backfill resume, cancel, checksum validation, and 90-day plus 400-day ranges.
- Store assignment and revoked membership denial.
- Export download authorization and expiry.
- BI webhook HMAC, 5-minute replay window, signature rotation, rate limiting,
  retries, and DLQ.
- Queue-only BYO advisory export fake with advisory-only payload and no PO mutation.

E2E tests:

- Owner review/export/acknowledgement and stale-source states.
- Operator urgent badge only for high/medium confidence eligible hints.
- Admin backfill/cancel/replay and support historical-read fallback.
- Safe-disable drill with owner/operator routes disabled and admin historical
  data readable.

Contract tests:

- OpenAPI schemas for every route, filter, sort key, cursor shape, request,
  response, problem code, and idempotency behavior.
- V2-051 source event fixtures for all event types.
- CSV/XLSX export columns in exact order.
- BI webhook payload, headers, signature, and retry/DLQ fixtures.
- BYO advisory purchase suggestion payload with advisory disclaimer and no PO creation
  fields.

Timezone tests:

- Asia/Kolkata default tenant: rollup enqueued at 00:30 local and stale by
  30-hour watermark rule.
- Non-IST tenant with accepted `Asia/Dubai`: previous tenant-local date differs
  from IST during boundary hours and SLO remains 02:00 local.
- Timezone change: old facts retain old timezone and new facts use new timezone
  only after accepted change; backfill requires checksum record.
- Store closed all day with `sellable_minutes=0` does not create false
  stockout-adjusted velocity.

Operational drill tests:

- Rebuild from event ledger recreates daily facts and hints with exact checksum
  match.
- Rollback disables workers and side effects while preserving historical read.
- Support debug bundle contains safe formula trace and excludes banned fields.
- BI webhook key rotation and replay-window abuse tests.

## Acceptance Criteria

- [ ] Daily facts are populated at the specified grain and validate against
  seeded source totals with exact integer checksum equality.
- [ ] Weighted and loose quantities never use floats and preserve
  three-decimal milliunit precision.
- [ ] Data model migrations implement the DDL fields, enums, JSON schemas,
  indexes, partitions, retention, RLS policies, and non-destructive rollback
  rules in this spec.
- [ ] Source events match the required producer, payload, consumer, privacy,
  and DLQ behavior.
- [ ] Hint rules produce the exact expected outputs in every golden fixture,
  including expiry-risk expected sales, fast-mover rank/velocity, and
  missing-policy thresholds.
- [ ] Owner/operator/admin/support APIs expose the documented schemas, filters,
  errors, pagination, sort keys, idempotency, permission checks, and safe-field
  behavior.
- [ ] Export, BI webhook, and BYO advisory export payloads match the schemas and reject
  banned fields.
- [ ] Permission tests cover every matrix row and store-scope denial.
- [ ] UI routes implement all required loading, empty, stale, partial, denied,
  export, acknowledgement, backfill, historical-read, and side-effect failure
  states.
- [ ] No worker, API, dashboard, export, BI webhook, BYO advisory export, support view,
  metric, log, or test fixture joins or emits customer identity fields.
- [ ] Dashboard panels, metrics, alerts, runbooks, and support-debug surfaces
  exist before rollout.
- [ ] Backfill resumes after interruption without duplicate facts or hints and
  rebuild checksum validation passes.
- [ ] Flags disable UI routes, hint generation, exports, BI webhooks, and ERP
  mirrors independently.
- [ ] Safe-disable drill keeps historical facts, hints, audits, jobs, and
  checksums readable through admin/support historical-read.
- [ ] Tenant-local timezone tests pass for IST and a non-IST accepted timezone.

## Rollout Plan and Stage Gates

All stages require the upstream blocked decision to be closed first.

| Stage | Owner | Entry | Exit gate |
|---|---|---|---|
| 0. Migrations off | SRE | Dependency decision closed; migrations reviewed. | Tables, RLS, indexes, partitions, flags, and rollback plan deployed with all flags off. |
| 1. Event ingestion hidden | Commerce analytics | Source event schemas registered and fixtures pass. | 14 tenant-local days replay with exact checksum equality for seeded totals and zero banned-field scan failures. |
| 2. Daily rollup hidden | SRE | `sku_velocity_rollup_enabled` for one internal tenant. | Previous-date rollup by 02:00 local for 14/14 days; partial rows <= 2%; zero P1 alerts. |
| 3. Read-only routes internal | Store Operations | Owner/operator/admin routes enabled for internal tenant only. | Stale, partial, empty, denied, long-name, and historical-read fallback states verified; p95 targets met. |
| 4. Hint generation no side effects | Store Operations | `reorder_hints_enabled` on; BI/BYO advisory export off. | One full business week: actionable acknowledgement rate >= 60%, false-positive proxy <= 15%, high-confidence stale-source hints = 0. |
| 5. Exports and acknowledgement | Commerce analytics | Export and ack flags enabled. | Export failure rate < 1% over 7 days, no banned fields, idempotency replay tests pass. |
| 6. Operator alerts | Store Operations | High/medium confidence hints stable. | Urgent badge only for eligible confidence; operator acknowledgement median < 2 business days; no P1 privacy alerts. |
| 7. BI and BYO advisory export opt-in | SRE and Security | Tenant has explicit BI/BYO advisory export configuration. | BI DLQ age < 24h, BYO advisory export DLQ age < 12h, signature/key-rotation tests pass, BYO advisory payload disclaimer verified. |
| 8. Cohort expansion | Product approver and SRE | Prior stages pass for pilot tenant. | 30 days: rollup SLO >= 99%, partial rows <= 5%, actionable ack >= 55%, false-positive proxy <= 20%, zero unresolved P1/P2 privacy/security incidents. |

## Rollback, Safe Disable, and Rebuild

Feature flags:

- `sku_velocity_rollup_enabled`
- `reorder_hints_enabled`
- `owner_inventory_insights_enabled`
- `operator_reorder_hint_alerts_enabled`
- `sku_velocity_exports_enabled`
- `purchase_order_suggestion_bridge_enabled`
- `reorder_hint_bi_webhooks_enabled`

Rollback procedure:

1. Disable BI and ERP side-effect flags first.
2. Disable operator alerts and owner UI routes.
3. Disable hint generation.
4. Disable rollup workers after current tenant transaction commits or cancels.
5. Keep admin/support historical-read enabled for retained data.
6. Verify no outbox rows remain in `queued` for disabled side effects; move
   unrecoverable rows to DLQ with reason.
7. Confirm historical facts, hints, audits, jobs, and checksums are readable.
8. Keep tables and partitions intact for retention; do not delete history.

Rebuild and checksum recovery:

1. Open a `sku_velocity_backfill_job` with `replay_from_event_ledger=true`,
   tenant, store/date scope, reason, and idempotency key.
2. Pause hint generation for the scoped tenant/store/date.
3. Record pre-checksum over sorted source ledger rows, daily facts, scores, and
   active hints.
4. Replay accepted source events from `sku_velocity_event_ledger` in
   `(source_updated_at, event_id)` order.
5. Recompute daily facts, scores, and hints using the same formula/config
   versions.
6. Record post-checksum and validation sums for source event count, daily row
   count, sold, returned, net, gross, refund, hint count, and active hint digest.
7. Gate success on exact integer equality for seeded fixtures and exact
   source-ledger-derived checksum equality for production rebuilds.
8. If mismatch remains, mark `completed_with_gaps`, keep high-confidence hints
   suppressed for scope, and escalate to SRE plus Commerce analytics.

## Implementation Notes

- OpenAPI 3.1 is the API source of truth and generated clients are required for
  owner, operator, admin, and support surfaces.
- Use database transactions for daily fact upsert, source watermark updates,
  score recompute, and hint persistence.
- Use transactional outbox for BI and ERP side effects after hint commit.
- Avoid arbitrary sort columns; allow only documented sort keys.
- Do not import old ADR/spec text as requirements unless restated here or in an
  accepted V2 dependency.
- AI usage is none for v1. The system must not call AI forecasting providers or
  use LLMs to create, rank, summarize, or explain hints.

## Open Questions

No local V2-047 behavior question remains open. The upstream readiness decision
in the `BLOCKED DECISION` section remains a release gate.

Non-blocking deferred defaults:

| ID | Question | Default |
|---|---|---|
| V2-047-OQ-001 | Should intraday/hourly low-stock hints be added later? | No for v1; daily rollup and daily hint generation only. |
| V2-047-OQ-002 | Do tenant BI exports need Parquet? | No for v1; CSV/XLSX only. |
| V2-047-OQ-003 | Should per-SKU supplier lead times become mandatory? | No for v1; use policy precedence with fallback defaults. |
| V2-047-OQ-004 | Should cross-store transfer suggestions be added? | Excluded from V2-047; route to V2-062 or future optimization spec. |

## Definition of Done

- Dependency readiness decision is closed.
- Data models, APIs, jobs, UI routes, permissions, events, metrics, flags,
  dashboards, support views, tests, and rollout gates are implemented or
  explicitly marked out of scope by product owner approval.
- Staging evidence includes one successful tenant-local daily rollup, one
  backfill resume, one checksum rebuild, one low-stock hint, one expiry-risk
  hint, one acknowledgement replay, one denied cross-store operator action, one
  CSV export, one BI webhook signature validation, one advisory-only BYO export,
  one stale-source UI state, one alert, and one safe-disable drill.
- Production enablement is limited to tenants/cohorts selected through feature
  flags and confirmed by freshness, quality, permission, privacy, support, and
  rollback evidence.
