# V2-068 Schema, RLS, And Commercial Revisions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`; apply `ponytail:ponytail` at `full` intensity. Track every checkbox.

**Goal:** Add the single reserved order-root schema with forced RLS, immutable commerce snapshots, constraints, indexes, and no duplicate upstream authority.

**Architecture:** One expand-only Goose migration owns V2-068 persistence. Tenant tables use V2-004 session-scoped forced RLS. Commercial configuration is immutable, effective-dated, and limited to the three V2-039 values that V2-068 owns at runtime.

**Tech Stack:** PostgreSQL 16.8, goose v3, pgx v5 integration tests.

---

## Scope And Ownership

- Create `services/core/migrations/202607200068_v2_068_order_root.sql`, `services/core/internal/orderroot/migration_contract_test.go`, `services/core/internal/orderroot/schema_integration_test.go`, and `services/core/internal/orderroot/rls_integration_test.go`.
- The migration owns: `commerce_configuration_revision`, `customer_cart`, `customer_cart_line`, `checkout_quote`, `checkout_quote_line`, `order_root`, `order_line`, `order_applied_fact`, `order_timeline_event`, `listing_stock_account`, `stock_commitment_group`, `stock_commitment`, `stock_consumption_ledger`, `stock_overcommitment_exception`, and narrow `order_root_outbox_event`.
- Do not create window/address/serviceability/provider/catalog/idempotency tables. V2-071 owns bookings; V2-012 owns provider attempts; V2-024 owns `stock_snapshot`.
- Reserved migration: `202607200068`; no other slice may edit it after Plan 04 approval.
- Required skills: all Plan 00 defaults plus `codebase-design`, `golang-database`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`. Review is Luna `xhigh`.
- Depends on Plan 02. May run concurrently with Plans 05 and 07.

## Schema Contract

- Every tenant row includes `tenant_id`; store/outlet-owned rows also include both IDs and composite foreign keys prevent cross-scope references.
- One active cart per `(tenant_id, customer_id, store_id, outlet_id)` uses a partial unique index. Cart lines are unique by cart/listing and include revision-safe timestamps.
- Quotes are immutable after insert except guarded `consumed_at/order_id` or `superseded_at/superseded_by_quote_id` transitions. Database triggers reject edits to totals, expiry, context/window/config versions, and every quote-line field. A quote can be consumed or superseded, never both. Lines freeze price/name/quantity/subtotal and catalog/stock versions.
- Orders/lines/timeline persist every field needed to reconstruct `orderlifecycle.OrderFacts`, including refund/payment amounts and milestone timestamps; line revision is stored separately from order version. `order_applied_fact` deduplicates one source fact, while timeline transition ordinal permits all ordered transitions emitted by that fact. Customer ownership has an indexed `(tenant_id, customer_id, order_id)` lookup.
- Commitment group is unique by order. Commitments are unique per group/listing with positive whole-pack quantities. Consumption ledger has a unique lifecycle fact/effect key. Overcommitment exceptions are append-only and safely keyed.
- `order_root_outbox_event` accepts only `orderroot.payment_initiation.authorize.v1`, `orderroot.picking_task.cancel.v1`, and `orderroot.completion.emit.v1`; payload integrity uses canonical JSON hash and unique `(tenant_id, aggregate_id, aggregate_version, fact_type)`. Picker-unavailable availability is updated locally, not emitted. Refund obligations are durable source records in the later reserved migration, not outbox events.
- The base migration does not add the stock rebase trigger because V2-025 has not yet published authoritative `source_observed_at`. Plan 07 alone owns the reserved additive stock-rebase migration after that contract merges; V2-024 `freshness_at` must never be substituted.
- Commercial revisions use `version > 0`, `effective_at`, `minimum_order_subtotal_paise > 0`, non-negative delivery fee, and free threshold greater than or equal to minimum. No mutable `current` pointer exists; transaction time selects the greatest effective revision, preventing a pointer race.
- The migration publishes `orderroot_lock_commercial_revision(tenant_id, store_id, outlet_id)`, which takes one transaction-scoped advisory lock derived from the three canonical UUID strings. It is `SECURITY INVOKER`, pins `search_path` to `pg_catalog, public`, rejects missing/mismatched `app.tenant_id`, rejects callers that are not members of `zapna_core_runtime`, revokes `PUBLIC`, and grants execute only to `zapna_core_runtime`. Admission acquires it after quote lock; future V2-013 activation must acquire it and insert a new version—UPDATE/DELETE are trigger-rejected. The config-activation-vs-admission integration test proves a changed revision cannot slip between recheck and commit; ACL tests prove arbitrary/mismatched tenant calls fail before taking a lock.
- `listing_stock_account` includes imported base, active/consumed counters, computed ATS, nullable attested source observation/provenance/version, and nullable `online_suppressed_at`, `online_suppression_reason='picker_unavailable'`, and unique source fact ID. Base/counters/ATS are `BIGINT >= 0`; cart/order/commitment/ledger line quantities are `BIGINT > 0`.
- The migration backfills one account for every existing V2-024 snapshot but leaves `source_observed_at/provenance` null because `freshness_at` is not evidence. `orderroot_catalog_stock_projection` emits `0.000` when suppression is active or observation provenance is absent, otherwise account ATS as `N.000`; it never falls back to uncommitted imported-on-hand. Before Plan 07 approval, the V2-024/V2-025 catalog-owner worktree must switch the three reads in `internal/db/queries/v2_024_catalog.sql`, regenerate `internal/db/queries_v2_024.go`, and extend `v2_024_catalog_queries_test.go` plus catalog read tests. A reviewed V2-025 re-apply/repair supplies attested observation for legacy rows. Imports do not clear suppression.
- All money columns are `BIGINT` paise with checked non-negative domain constraints.
- Runtime ACLs are explicit and least-privilege, never supplied by the integration harness. Revoke all table/view privileges from `PUBLIC` and `zapna_core_runtime`, then grant `zapna_core_runtime`: `SELECT,INSERT` on immutable append-only tables (`commerce_configuration_revision`, `checkout_quote_line`, `order_applied_fact`, `order_timeline_event`, `stock_consumption_ledger`, `stock_overcommitment_exception`); `SELECT,INSERT,UPDATE` on guarded mutable tables (`customer_cart`, `checkout_quote`, `order_root`, `order_line`, `listing_stock_account`, `stock_commitment_group`, `stock_commitment`, `order_root_outbox_event`); `SELECT,INSERT,UPDATE,DELETE` on `customer_cart_line` because its parent-open trigger owns line removal; and `SELECT` on `orderroot_catalog_stock_projection`. Revoke `PUBLIC` execution from every V2-068 function; grant only the commercial-lock function to `zapna_core_runtime`. UUID application keys require no sequence grants. The integration role receives membership in `zapna_core_runtime` only and asserts the exact table/view/function ACL matrix from `pg_catalog`; blanket `ALL TABLES`, `ALL SEQUENCES`, or `ALL FUNCTIONS` test grants are forbidden.

## Tasks

After every migration-contract micro-step run `Push-Location services/core; go test ./internal/orderroot -run 'TestMigrationContract' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; RED must name the just-missing table/constraint/policy, and GREEN is exit `0`. After every live-database micro-step run `Push-Location services/core; go test -tags=integration ./internal/orderroot -run 'TestSchemaIntegration|TestForcedRLS|TestCommercialActivationSerialization' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; RED must be the asserted PostgreSQL invariant and GREEN is exit `0`.

### Exact migration body

The executor copies this body into the reserved migration and lets the RED tests drive one statement at a time. Constraint, index, function, trigger, view, and policy names are exact. UUIDs are application supplied; timestamps use the database clock. The later context/refund/rebase migrations add their own columns/tables and do not rewrite this file.

Goose execution annotations are transport syntax, not changes to the SQL contract. Wrap every multiline PL/pgSQL function body and `DO` body that contains internal semicolons with `-- +goose StatementBegin` immediately before its `CREATE ... FUNCTION` or `DO` statement and `-- +goose StatementEnd` immediately after that complete statement. Do not change, split, reorder, or omit any SQL statement inside the annotated body. The migration contract test must require balanced annotations, and the live integration RED/GREEN must prove Goose applies the complete function/`DO` bodies without SQLSTATE `42601`.

`order_root_outbox_event.payload_sha256` is a stored generated column and is recomputed by PostgreSQL after `BEFORE UPDATE` triggers. `orderroot_guard_outbox_update` therefore excludes `payload_sha256` as well as the explicitly mutable delivery-state fields from both `to_jsonb(NEW)` and `to_jsonb(OLD)` identity comparisons. This does not make the hash caller-mutable: the column remains generated always from `payload`, and `payload` remains inside the immutable comparison. Contract and live tests must prove a valid `queued -> claimed` transition succeeds, payload mutation is rejected, and the stored hash still equals the exact payload bytes.

```sql
-- +goose Up
CREATE TABLE commerce_configuration_revision (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, version BIGINT NOT NULL,
  minimum_order_subtotal_paise BIGINT NOT NULL, delivery_fee_paise BIGINT NOT NULL,
  free_delivery_subtotal_threshold_paise BIGINT NOT NULL, effective_at TIMESTAMPTZ NOT NULL,
  created_by_actor_id TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, version),
  CONSTRAINT commerce_configuration_revision_outlet_fkey FOREIGN KEY (tenant_id,store_id,outlet_id) REFERENCES outlet(tenant_id,store_id,outlet_id),
  CONSTRAINT commerce_configuration_revision_version_positive CHECK (version > 0),
  CONSTRAINT commerce_configuration_revision_minimum_positive CHECK (minimum_order_subtotal_paise > 0),
  CONSTRAINT commerce_configuration_revision_fee_nonnegative CHECK (delivery_fee_paise >= 0),
  CONSTRAINT commerce_configuration_revision_threshold_valid CHECK (free_delivery_subtotal_threshold_paise >= minimum_order_subtotal_paise)
);
CREATE INDEX commerce_configuration_revision_effective_idx ON commerce_configuration_revision
  (tenant_id,store_id,outlet_id,effective_at DESC,version DESC);

CREATE TABLE customer_cart (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, cart_id UUID NOT NULL,
  customer_id UUID NOT NULL, version BIGINT NOT NULL DEFAULT 1, reconciled_facts_sha256 BYTEA NOT NULL, closed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,cart_id), UNIQUE (tenant_id,store_id,outlet_id,cart_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,cart_id),
  CONSTRAINT customer_cart_outlet_fkey FOREIGN KEY (tenant_id,store_id,outlet_id) REFERENCES outlet(tenant_id,store_id,outlet_id),
  CONSTRAINT customer_cart_version_positive CHECK (version > 0),
  CONSTRAINT customer_cart_reconciled_digest_exact CHECK (octet_length(reconciled_facts_sha256) = 32)
);
CREATE UNIQUE INDEX customer_cart_one_active_idx ON customer_cart(tenant_id,customer_id,store_id,outlet_id) WHERE closed_at IS NULL;
CREATE TABLE customer_cart_line (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, cart_id UUID NOT NULL, listing_id UUID NOT NULL,
  quantity_whole_packs BIGINT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,cart_id,listing_id),
  CONSTRAINT customer_cart_line_cart_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,cart_id) REFERENCES customer_cart(tenant_id,store_id,outlet_id,cart_id),
  CONSTRAINT customer_cart_line_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT customer_cart_line_quantity_positive CHECK (quantity_whole_packs > 0)
);

CREATE TABLE checkout_quote (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, quote_id UUID NOT NULL,
  cart_id UUID NOT NULL, customer_id UUID NOT NULL, version BIGINT NOT NULL DEFAULT 1, cart_version BIGINT NOT NULL,
  customer_context_version BIGINT NOT NULL, commercial_revision BIGINT NOT NULL,
  fulfilment_mode TEXT NOT NULL, slot_id UUID NOT NULL, slot_version BIGINT NOT NULL,
  subtotal_paise BIGINT NOT NULL, minimum_subtotal_paise BIGINT NOT NULL, minimum_met BOOLEAN NOT NULL,
  delivery_fee_paise BIGINT NOT NULL, free_delivery_threshold_paise BIGINT NOT NULL, total_paise BIGINT NOT NULL,
  blockers JSONB NOT NULL DEFAULT '[]'::jsonb, payment_methods JSONB NOT NULL DEFAULT '[]'::jsonb,
  expires_at TIMESTAMPTZ NOT NULL, consumed_at TIMESTAMPTZ, consumed_order_id UUID,
  superseded_at TIMESTAMPTZ, superseded_by_quote_id UUID, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,cart_id,quote_id),
  CONSTRAINT checkout_quote_cart_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,cart_id) REFERENCES customer_cart(tenant_id,store_id,outlet_id,customer_id,cart_id),
  CONSTRAINT checkout_quote_version_positive CHECK (version > 0 AND cart_version > 0 AND customer_context_version > 0 AND commercial_revision > 0 AND slot_version > 0),
  CONSTRAINT checkout_quote_mode_check CHECK (fulfilment_mode IN ('delivery','pickup')),
  CONSTRAINT checkout_quote_money_nonnegative CHECK (subtotal_paise >= 0 AND minimum_subtotal_paise > 0 AND delivery_fee_paise >= 0 AND free_delivery_threshold_paise >= minimum_subtotal_paise AND total_paise >= 0),
  CONSTRAINT checkout_quote_terminal_once CHECK (NOT (consumed_at IS NOT NULL AND superseded_at IS NOT NULL)),
  CONSTRAINT checkout_quote_consumed_pair CHECK ((consumed_at IS NULL) = (consumed_order_id IS NULL)),
  CONSTRAINT checkout_quote_superseded_pair CHECK ((superseded_at IS NULL) = (superseded_by_quote_id IS NULL))
);
CREATE UNIQUE INDEX checkout_quote_one_current_per_cart_idx ON checkout_quote(tenant_id,cart_id) WHERE consumed_at IS NULL AND superseded_at IS NULL;
CREATE TABLE checkout_quote_line (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, quote_id UUID NOT NULL, listing_id UUID NOT NULL,
  display_name TEXT NOT NULL, pack_display TEXT NOT NULL, quantity_whole_packs BIGINT NOT NULL,
  selling_price_paise BIGINT NOT NULL, mrp_paise BIGINT, line_subtotal_paise BIGINT NOT NULL,
  catalog_version BIGINT NOT NULL, stock_version BIGINT NOT NULL,
  PRIMARY KEY (tenant_id,quote_id,listing_id),
  CONSTRAINT checkout_quote_line_quote_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,quote_id) REFERENCES checkout_quote(tenant_id,store_id,outlet_id,quote_id),
  CONSTRAINT checkout_quote_line_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT checkout_quote_line_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT checkout_quote_line_money_valid CHECK (selling_price_paise >= 0 AND (mrp_paise IS NULL OR mrp_paise >= selling_price_paise) AND line_subtotal_paise >= 0),
  CONSTRAINT checkout_quote_line_versions_positive CHECK (catalog_version > 0 AND stock_version > 0)
);

CREATE TABLE order_root (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, order_id UUID NOT NULL,
  customer_id UUID NOT NULL, quote_id UUID NOT NULL, version BIGINT NOT NULL, legal_state TEXT NOT NULL,
  payment_state TEXT NOT NULL, refund_state TEXT NOT NULL, payment_mode TEXT NOT NULL, fulfilment_mode TEXT NOT NULL, slot_id UUID NOT NULL,
  subtotal_paise BIGINT NOT NULL, delivery_fee_paise BIGINT NOT NULL, total_paise BIGINT NOT NULL,
  amount_due_paise BIGINT NOT NULL, captured_paise BIGINT NOT NULL DEFAULT 0, allocated_refund_paise BIGINT NOT NULL DEFAULT 0, refunded_paise BIGINT NOT NULL DEFAULT 0,
  payment_expires_at TIMESTAMPTZ, first_picked_at TIMESTAMPTZ, cod_collected_at TIMESTAMPTZ, pickup_payment_received_at TIMESTAMPTZ,
  picking_release_at TIMESTAMPTZ NOT NULL, picker_task_exists BOOLEAN NOT NULL, window_booked BOOLEAN NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,order_id), UNIQUE (tenant_id,store_id,outlet_id,order_id), UNIQUE (tenant_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,quote_id,order_id),
  CONSTRAINT order_root_quote_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,quote_id) REFERENCES checkout_quote(tenant_id,store_id,outlet_id,customer_id,quote_id),
  CONSTRAINT order_root_version_positive CHECK (version > 0),
  CONSTRAINT order_root_legal_state_check CHECK (legal_state IN ('awaiting_payment','confirmed','scheduled','picking','packed','rider_accepted','out_for_delivery','ready_for_pickup','delivered','collected','payment_expired','cancelled','delivery_failed','unable_to_fulfil')),
  CONSTRAINT order_root_payment_state_check CHECK (payment_state IN ('not_required','awaiting_capture','captured','failed')),
  CONSTRAINT order_root_refund_state_check CHECK (refund_state IN ('none','refund_pending','refunded','refund_failed')),
  CONSTRAINT order_root_payment_mode_check CHECK (payment_mode IN ('razorpay','cod','pay_at_pickup')),
  CONSTRAINT order_root_fulfilment_mode_check CHECK (fulfilment_mode IN ('delivery','pickup')),
  CONSTRAINT order_root_money_nonnegative CHECK (subtotal_paise >= 0 AND delivery_fee_paise >= 0 AND total_paise >= 0 AND amount_due_paise >= 0 AND captured_paise >= 0 AND allocated_refund_paise >= 0 AND refunded_paise >= 0),
  CONSTRAINT order_root_refund_amounts_ordered CHECK (refunded_paise <= allocated_refund_paise AND allocated_refund_paise <= captured_paise),
  CONSTRAINT order_root_expiry_required CHECK (legal_state <> 'awaiting_payment' OR payment_expires_at IS NOT NULL)
);
CREATE INDEX order_root_customer_created_idx ON order_root(tenant_id,customer_id,created_at DESC,order_id DESC);
CREATE INDEX order_root_due_payment_expiry_idx ON order_root(tenant_id,payment_expires_at,order_id) WHERE legal_state='awaiting_payment' AND payment_expires_at IS NOT NULL;
CREATE TABLE order_line (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, order_id UUID NOT NULL, line_id UUID NOT NULL, listing_id UUID NOT NULL,
  display_name TEXT NOT NULL, pack_display TEXT NOT NULL, quantity_whole_packs BIGINT NOT NULL,
  selling_price_paise BIGINT NOT NULL, mrp_paise BIGINT, line_subtotal_paise BIGINT NOT NULL, line_state TEXT NOT NULL, revision BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (tenant_id,order_id,line_id), UNIQUE (tenant_id,order_id,listing_id), UNIQUE (tenant_id,store_id,outlet_id,order_id,listing_id),
  CONSTRAINT order_line_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,order_id),
  CONSTRAINT order_line_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT order_line_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT order_line_money_valid CHECK (selling_price_paise >= 0 AND (mrp_paise IS NULL OR mrp_paise >= selling_price_paise) AND line_subtotal_paise >= 0),
  CONSTRAINT order_line_revision_positive CHECK (revision > 0),
  CONSTRAINT order_line_state_check CHECK (line_state IN ('pending','picked','unavailable'))
);
ALTER TABLE checkout_quote ADD CONSTRAINT checkout_quote_superseded_quote_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,cart_id,superseded_by_quote_id) REFERENCES checkout_quote(tenant_id,store_id,outlet_id,customer_id,cart_id,quote_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE checkout_quote ADD CONSTRAINT checkout_quote_consumed_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,quote_id,consumed_order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,customer_id,quote_id,order_id);
CREATE TABLE order_applied_fact (
  tenant_id UUID NOT NULL, order_id UUID NOT NULL, source_fact_id TEXT NOT NULL, producer TEXT NOT NULL, fact_type TEXT NOT NULL,
  source_aggregate_id TEXT NOT NULL, source_version BIGINT NOT NULL, fact_fingerprint_sha256 TEXT NOT NULL,
  expected_order_version BIGINT NOT NULL, resulting_order_version BIGINT NOT NULL, applied_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id,producer,source_fact_id),
  CONSTRAINT order_applied_fact_order_identity_key UNIQUE (tenant_id,order_id,producer,source_fact_id),
  CONSTRAINT order_applied_fact_order_fkey FOREIGN KEY (tenant_id,order_id) REFERENCES order_root(tenant_id,order_id),
  CONSTRAINT order_applied_fact_versions_valid CHECK (source_version > 0 AND expected_order_version > 0 AND resulting_order_version >= expected_order_version),
  CONSTRAINT order_applied_fact_fingerprint_check CHECK (fact_fingerprint_sha256 ~ '^[0-9a-f]{64}$')
);
CREATE TABLE order_timeline_event (
  tenant_id UUID NOT NULL, order_id UUID NOT NULL, event_id UUID NOT NULL, order_version BIGINT NOT NULL, transition_ordinal SMALLINT NOT NULL,
  fact_kind TEXT NOT NULL, previous_state TEXT, next_state TEXT NOT NULL, reason TEXT NOT NULL, source_producer TEXT NOT NULL, source_fact_id TEXT NOT NULL, occurred_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id,order_id,event_id), UNIQUE (tenant_id,order_id,source_producer,source_fact_id,transition_ordinal),
  CONSTRAINT order_timeline_event_order_fkey FOREIGN KEY (tenant_id,order_id) REFERENCES order_root(tenant_id,order_id),
  CONSTRAINT order_timeline_event_fact_fkey FOREIGN KEY (tenant_id,order_id,source_producer,source_fact_id) REFERENCES order_applied_fact(tenant_id,order_id,producer,source_fact_id),
  CONSTRAINT order_timeline_event_version_positive CHECK (order_version > 0 AND transition_ordinal > 0),
  CONSTRAINT order_timeline_event_previous_state_check CHECK (previous_state IS NULL OR previous_state IN ('awaiting_payment','confirmed','scheduled','picking','packed','rider_accepted','out_for_delivery','ready_for_pickup','delivered','collected','payment_expired','cancelled','delivery_failed','unable_to_fulfil')),
  CONSTRAINT order_timeline_event_next_state_check CHECK (next_state IN ('awaiting_payment','confirmed','scheduled','picking','packed','rider_accepted','out_for_delivery','ready_for_pickup','delivered','collected','payment_expired','cancelled','delivery_failed','unable_to_fulfil'))
);

CREATE TABLE listing_stock_account (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, listing_id UUID NOT NULL,
  imported_on_hand BIGINT NOT NULL DEFAULT 0, active_unfulfilled_commitments BIGINT NOT NULL DEFAULT 0,
  fulfilled_consumption_after_observation BIGINT NOT NULL DEFAULT 0, available_to_sell BIGINT NOT NULL DEFAULT 0,
  source_observed_at TIMESTAMPTZ, source_provenance TEXT, source_version BIGINT,
  online_suppressed_at TIMESTAMPTZ, online_suppression_reason TEXT, online_suppression_source_producer TEXT, online_suppression_source_fact_id TEXT,
  version BIGINT NOT NULL DEFAULT 1, updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT listing_stock_account_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT listing_stock_account_counts_nonnegative CHECK (imported_on_hand >= 0 AND active_unfulfilled_commitments >= 0 AND fulfilled_consumption_after_observation >= 0 AND available_to_sell >= 0),
  CONSTRAINT listing_stock_account_version_positive CHECK (version > 0),
  CONSTRAINT listing_stock_account_source_complete CHECK ((source_observed_at IS NULL AND source_provenance IS NULL AND source_version IS NULL) OR (source_observed_at IS NOT NULL AND source_provenance IS NOT NULL AND source_version > 0)),
  CONSTRAINT listing_stock_account_suppression_complete CHECK ((online_suppressed_at IS NULL AND online_suppression_reason IS NULL AND online_suppression_source_producer IS NULL AND online_suppression_source_fact_id IS NULL) OR (online_suppressed_at IS NOT NULL AND online_suppression_reason = 'picker_unavailable' AND online_suppression_source_producer IS NOT NULL AND online_suppression_source_fact_id IS NOT NULL)),
  UNIQUE (tenant_id,online_suppression_source_producer,online_suppression_source_fact_id)
);
CREATE TABLE stock_commitment_group (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, commitment_group_id UUID NOT NULL, order_id UUID NOT NULL,
  state TEXT NOT NULL, released_at TIMESTAMPTZ, release_source_producer TEXT, release_source_fact_id TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,commitment_group_id), UNIQUE (tenant_id,store_id,outlet_id,commitment_group_id), UNIQUE (tenant_id,store_id,outlet_id,commitment_group_id,order_id), UNIQUE (tenant_id,order_id),
  CONSTRAINT stock_commitment_group_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,order_id),
  CONSTRAINT stock_commitment_group_state_check CHECK (state IN ('active','released','consumed')),
  CONSTRAINT stock_commitment_group_release_pair CHECK ((state='released' AND released_at IS NOT NULL AND release_source_producer IS NOT NULL AND release_source_fact_id IS NOT NULL) OR (state IN ('active','consumed') AND released_at IS NULL AND release_source_producer IS NULL AND release_source_fact_id IS NULL))
);
CREATE TABLE stock_commitment (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, commitment_group_id UUID NOT NULL, order_id UUID NOT NULL, listing_id UUID NOT NULL,
  quantity_whole_packs BIGINT NOT NULL, state TEXT NOT NULL, terminal_source_producer TEXT, terminal_source_fact_id TEXT,
  PRIMARY KEY (tenant_id,commitment_group_id,listing_id),
  CONSTRAINT stock_commitment_group_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,commitment_group_id,order_id) REFERENCES stock_commitment_group(tenant_id,store_id,outlet_id,commitment_group_id,order_id),
  CONSTRAINT stock_commitment_account_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing_stock_account(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT stock_commitment_order_line_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id,listing_id) REFERENCES order_line(tenant_id,store_id,outlet_id,order_id,listing_id),
  CONSTRAINT stock_commitment_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT stock_commitment_state_check CHECK (state IN ('active','released','consumed')),
  CONSTRAINT stock_commitment_terminal_fact_check CHECK ((state='active' AND terminal_source_producer IS NULL AND terminal_source_fact_id IS NULL) OR (state IN ('released','consumed') AND terminal_source_producer IS NOT NULL AND terminal_source_fact_id IS NOT NULL))
);
CREATE TABLE stock_consumption_ledger (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, ledger_id UUID NOT NULL,
  order_id UUID NOT NULL, listing_id UUID NOT NULL, source_producer TEXT NOT NULL, source_fact_id TEXT NOT NULL, effect_kind TEXT NOT NULL,
  quantity_whole_packs BIGINT NOT NULL, occurred_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id,ledger_id), UNIQUE (tenant_id,order_id,listing_id,source_producer,source_fact_id,effect_kind),
  CONSTRAINT stock_consumption_ledger_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,order_id),
  CONSTRAINT stock_consumption_ledger_account_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing_stock_account(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT stock_consumption_ledger_order_line_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id,listing_id) REFERENCES order_line(tenant_id,store_id,outlet_id,order_id,listing_id),
  CONSTRAINT stock_consumption_ledger_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT stock_consumption_ledger_effect_check CHECK (effect_kind = 'consume')
);
CREATE INDEX stock_consumption_ledger_rebase_idx ON stock_consumption_ledger(tenant_id,store_id,outlet_id,listing_id,occurred_at);
CREATE TABLE stock_overcommitment_exception (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, exception_id UUID NOT NULL, listing_id UUID NOT NULL,
  source_fact_id TEXT NOT NULL, imported_on_hand BIGINT NOT NULL, active_commitments BIGINT NOT NULL, consumption_after_observation BIGINT NOT NULL,
  detected_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY (tenant_id,exception_id), UNIQUE (tenant_id,store_id,outlet_id,listing_id,source_fact_id),
  CONSTRAINT stock_overcommitment_exception_account_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing_stock_account(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT stock_overcommitment_exception_counts_nonnegative CHECK (imported_on_hand >= 0 AND active_commitments >= 0 AND consumption_after_observation >= 0)
);
CREATE TABLE order_root_outbox_event (
  tenant_id UUID NOT NULL, event_id UUID NOT NULL, aggregate_id UUID NOT NULL, aggregate_version BIGINT NOT NULL,
  fact_type TEXT NOT NULL, payload BYTEA NOT NULL, payload_sha256 TEXT GENERATED ALWAYS AS (encode(sha256(payload),'hex')) STORED, state TEXT NOT NULL DEFAULT 'queued',
  attempt_count INTEGER NOT NULL DEFAULT 0, next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(), claim_owner TEXT, claim_expires_at TIMESTAMPTZ,
  last_error_code TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), published_at TIMESTAMPTZ,
  PRIMARY KEY (tenant_id,event_id), UNIQUE (tenant_id,aggregate_id,aggregate_version,fact_type),
  CONSTRAINT order_root_outbox_aggregate_fkey FOREIGN KEY (tenant_id,aggregate_id) REFERENCES order_root(tenant_id,order_id),
  CONSTRAINT order_root_outbox_version_positive CHECK (aggregate_version > 0),
  CONSTRAINT order_root_outbox_state_check CHECK (state IN ('queued','claimed','published')),
  CONSTRAINT order_root_outbox_attempt_nonnegative CHECK (attempt_count >= 0),
  CONSTRAINT order_root_outbox_error_code_check CHECK (last_error_code IS NULL OR last_error_code IN ('publish_failed','context_cancelled','dependency_unready')),
  CONSTRAINT order_root_outbox_state_fields CHECK ((state='queued' AND claim_owner IS NULL AND claim_expires_at IS NULL AND published_at IS NULL) OR (state='claimed' AND claim_owner IS NOT NULL AND claim_expires_at IS NOT NULL AND published_at IS NULL) OR (state='published' AND claim_owner IS NULL AND claim_expires_at IS NULL AND published_at IS NOT NULL)),
  CONSTRAINT order_root_outbox_fact_type_check CHECK (fact_type IN ('orderroot.payment_initiation.authorize.v1','orderroot.picking_task.cancel.v1','orderroot.completion.emit.v1')),
  CONSTRAINT order_root_outbox_payload_nonempty CHECK (octet_length(payload) > 0),
  CONSTRAINT order_root_outbox_payload_object_check CHECK (jsonb_typeof(convert_from(payload,'UTF8')::jsonb) = 'object')
);
CREATE INDEX order_root_outbox_due_queued_idx ON order_root_outbox_event(tenant_id,next_attempt_at,created_at,event_id) WHERE state='queued';
CREATE INDEX order_root_outbox_due_claimed_idx ON order_root_outbox_event(tenant_id,claim_expires_at,created_at,event_id) WHERE state='claimed';

CREATE OR REPLACE FUNCTION orderroot_lock_commercial_revision(p_tenant_id UUID,p_store_id UUID,p_outlet_id UUID) RETURNS void
LANGUAGE plpgsql SECURITY INVOKER SET search_path = pg_catalog, public AS $$
DECLARE configured_tenant_id UUID;
BEGIN
  configured_tenant_id := nullif(current_setting('app.tenant_id',true),'')::uuid;
  IF configured_tenant_id IS NULL OR configured_tenant_id <> p_tenant_id OR NOT pg_has_role(session_user,'zapna_core_runtime','MEMBER') THEN
    RAISE EXCEPTION 'runtime role and exact tenant context required for commercial revision lock' USING ERRCODE='42501';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended(p_tenant_id::text || ':' || p_store_id::text || ':' || p_outlet_id::text,68039));
END $$;
CREATE OR REPLACE FUNCTION orderroot_reject_quote_business_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.consumed_at IS NOT NULL OR OLD.superseded_at IS NOT NULL THEN
    RAISE EXCEPTION 'checkout_quote terminal state is immutable' USING ERRCODE='23514',CONSTRAINT='checkout_quote_terminal_immutable';
  END IF;
  IF (to_jsonb(NEW)-ARRAY['consumed_at','consumed_order_id','superseded_at','superseded_by_quote_id']) IS DISTINCT FROM
     (to_jsonb(OLD)-ARRAY['consumed_at','consumed_order_id','superseded_at','superseded_by_quote_id']) THEN
    RAISE EXCEPTION 'checkout_quote business fields are immutable' USING ERRCODE='23514',CONSTRAINT='checkout_quote_immutable';
  END IF;
  IF NOT (((NEW.consumed_at IS NOT NULL AND NEW.consumed_order_id IS NOT NULL) AND NEW.superseded_at IS NULL AND NEW.superseded_by_quote_id IS NULL)
       OR ((NEW.superseded_at IS NOT NULL AND NEW.superseded_by_quote_id IS NOT NULL) AND NEW.consumed_at IS NULL AND NEW.consumed_order_id IS NULL)) THEN
    RAISE EXCEPTION 'checkout_quote requires one null-to-terminal transition' USING ERRCODE='23514',CONSTRAINT='checkout_quote_terminal_transition';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER checkout_quote_immutable BEFORE UPDATE ON checkout_quote FOR EACH ROW EXECUTE FUNCTION orderroot_reject_quote_business_update();
CREATE OR REPLACE FUNCTION orderroot_reject_all_update() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'row is immutable' USING ERRCODE='23514',CONSTRAINT='orderroot_immutable_row'; END $$;
CREATE TRIGGER commerce_configuration_revision_immutable BEFORE UPDATE OR DELETE ON commerce_configuration_revision FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER checkout_quote_line_immutable BEFORE UPDATE OR DELETE ON checkout_quote_line FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER checkout_quote_no_delete BEFORE DELETE ON checkout_quote FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER stock_consumption_ledger_immutable BEFORE UPDATE OR DELETE ON stock_consumption_ledger FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER stock_overcommitment_exception_immutable BEFORE UPDATE OR DELETE ON stock_overcommitment_exception FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER order_applied_fact_immutable BEFORE UPDATE OR DELETE ON order_applied_fact FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER order_timeline_event_immutable BEFORE UPDATE OR DELETE ON order_timeline_event FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE OR REPLACE FUNCTION orderroot_guard_root_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['version','legal_state','payment_state','refund_state','amount_due_paise','captured_paise','allocated_refund_paise','refunded_paise','first_picked_at','cod_collected_at','pickup_payment_received_at','picker_task_exists','window_booked','updated_at']) IS DISTINCT FROM
     (to_jsonb(OLD)-ARRAY['version','legal_state','payment_state','refund_state','amount_due_paise','captured_paise','allocated_refund_paise','refunded_paise','first_picked_at','cod_collected_at','pickup_payment_received_at','picker_task_exists','window_booked','updated_at']) OR NEW.version<>OLD.version+1 THEN
    RAISE EXCEPTION 'order root frozen fields are immutable' USING ERRCODE='23514',CONSTRAINT='order_root_frozen_immutable';
  END IF; RETURN NEW;
END $$;
CREATE TRIGGER order_root_guarded_update BEFORE UPDATE ON order_root FOR EACH ROW EXECUTE FUNCTION orderroot_guard_root_update();
CREATE TRIGGER order_root_no_delete BEFORE DELETE ON order_root FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE OR REPLACE FUNCTION orderroot_guard_line_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['line_state','revision']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['line_state','revision']) OR NEW.revision<>OLD.revision+1 THEN
    RAISE EXCEPTION 'order line frozen fields are immutable' USING ERRCODE='23514',CONSTRAINT='order_line_frozen_immutable';
  END IF; RETURN NEW;
END $$;
CREATE TRIGGER order_line_guarded_update BEFORE UPDATE ON order_line FOR EACH ROW EXECUTE FUNCTION orderroot_guard_line_update();
CREATE TRIGGER order_line_no_delete BEFORE DELETE ON order_line FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE OR REPLACE FUNCTION orderroot_guard_cart_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.closed_at IS NOT NULL OR (to_jsonb(NEW)-ARRAY['version','reconciled_facts_sha256','closed_at','updated_at']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['version','reconciled_facts_sha256','closed_at','updated_at']) OR NEW.version <> OLD.version+1 THEN
    RAISE EXCEPTION 'cart terminal/business fields are immutable' USING ERRCODE='23514',CONSTRAINT='customer_cart_guarded_update';
  END IF; RETURN NEW;
END $$;
CREATE TRIGGER customer_cart_guarded_update BEFORE UPDATE ON customer_cart FOR EACH ROW EXECUTE FUNCTION orderroot_guard_cart_update();
CREATE TRIGGER customer_cart_no_delete BEFORE DELETE ON customer_cart FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE OR REPLACE FUNCTION orderroot_reject_closed_cart_line() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
DECLARE c UUID; t UUID; k UUID; BEGIN
  IF TG_OP='DELETE' THEN t:=OLD.tenant_id; k:=OLD.cart_id; ELSE t:=NEW.tenant_id; k:=NEW.cart_id; END IF;
  SELECT cart_id INTO c FROM public.customer_cart WHERE tenant_id=t AND cart_id=k AND closed_at IS NULL;
  IF c IS NULL THEN RAISE EXCEPTION 'closed cart lines are immutable' USING ERRCODE='23514',CONSTRAINT='customer_cart_line_parent_open'; END IF;
  IF TG_OP='DELETE' THEN RETURN OLD; ELSE RETURN NEW; END IF;
END $$;
CREATE TRIGGER customer_cart_line_parent_open BEFORE INSERT OR UPDATE OR DELETE ON customer_cart_line FOR EACH ROW EXECUTE FUNCTION orderroot_reject_closed_cart_line();
CREATE OR REPLACE FUNCTION orderroot_guard_outbox_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['payload_sha256','state','attempt_count','next_attempt_at','claim_owner','claim_expires_at','last_error_code','published_at']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['payload_sha256','state','attempt_count','next_attempt_at','claim_owner','claim_expires_at','last_error_code','published_at'])
     OR OLD.state='published' OR NOT ((OLD.state='queued' AND NEW.state='claimed' AND NEW.attempt_count=OLD.attempt_count) OR (OLD.state='claimed' AND NEW.state IN ('claimed','published') AND NEW.attempt_count=OLD.attempt_count) OR (OLD.state='claimed' AND NEW.state='queued' AND NEW.attempt_count=OLD.attempt_count+1)) THEN
    RAISE EXCEPTION 'outbox identity or state transition is invalid' USING ERRCODE='23514',CONSTRAINT='order_root_outbox_guarded_update';
  END IF; RETURN NEW;
END $$;
CREATE TRIGGER order_root_outbox_guarded_update BEFORE UPDATE ON order_root_outbox_event FOR EACH ROW EXECUTE FUNCTION orderroot_guard_outbox_update();
CREATE TRIGGER order_root_outbox_no_delete BEFORE DELETE ON order_root_outbox_event FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE OR REPLACE FUNCTION orderroot_guard_commitment_group_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['state','released_at','release_source_producer','release_source_fact_id']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['state','released_at','release_source_producer','release_source_fact_id']) OR OLD.state<>'active' OR NEW.state NOT IN ('released','consumed') THEN
    RAISE EXCEPTION 'commitment group transition is invalid' USING ERRCODE='23514',CONSTRAINT='stock_commitment_group_guarded_update';
  END IF; RETURN NEW;
END $$;
CREATE TRIGGER stock_commitment_group_guarded_update BEFORE UPDATE ON stock_commitment_group FOR EACH ROW EXECUTE FUNCTION orderroot_guard_commitment_group_update();
CREATE TRIGGER stock_commitment_group_no_delete BEFORE DELETE ON stock_commitment_group FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE OR REPLACE FUNCTION orderroot_guard_commitment_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['state','terminal_source_producer','terminal_source_fact_id']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['state','terminal_source_producer','terminal_source_fact_id']) OR OLD.state<>'active' OR NEW.state NOT IN ('released','consumed') THEN
    RAISE EXCEPTION 'commitment transition is invalid' USING ERRCODE='23514',CONSTRAINT='stock_commitment_guarded_update';
  END IF; RETURN NEW;
END $$;
CREATE TRIGGER stock_commitment_guarded_update BEFORE UPDATE ON stock_commitment FOR EACH ROW EXECUTE FUNCTION orderroot_guard_commitment_update();
CREATE TRIGGER stock_commitment_no_delete BEFORE DELETE ON stock_commitment FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();

INSERT INTO listing_stock_account(tenant_id,store_id,outlet_id,listing_id,imported_on_hand,available_to_sell,version)
SELECT tenant_id,store_id,outlet_id,listing_id,0,0,1 FROM stock_snapshot
ON CONFLICT (tenant_id,store_id,outlet_id,listing_id) DO NOTHING;
CREATE VIEW orderroot_catalog_stock_projection WITH (security_invoker=true) AS
SELECT tenant_id,store_id,outlet_id,listing_id,
  CASE WHEN online_suppressed_at IS NOT NULL OR source_observed_at IS NULL OR source_provenance IS NULL THEN '0.000'
       ELSE available_to_sell::text || '.000' END AS quantity_available,
  version AS stock_version
FROM listing_stock_account;

REVOKE ALL ON public.commerce_configuration_revision, public.customer_cart, public.customer_cart_line,
  public.checkout_quote, public.checkout_quote_line, public.order_root, public.order_line,
  public.order_applied_fact, public.order_timeline_event, public.listing_stock_account,
  public.stock_commitment_group, public.stock_commitment, public.stock_consumption_ledger,
  public.stock_overcommitment_exception, public.order_root_outbox_event
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT,INSERT ON public.commerce_configuration_revision, public.checkout_quote_line,
  public.order_applied_fact, public.order_timeline_event, public.stock_consumption_ledger,
  public.stock_overcommitment_exception TO zapna_core_runtime;
GRANT SELECT,INSERT,UPDATE ON public.customer_cart, public.checkout_quote, public.order_root,
  public.order_line, public.listing_stock_account, public.stock_commitment_group,
  public.stock_commitment, public.order_root_outbox_event TO zapna_core_runtime;
GRANT SELECT,INSERT,UPDATE,DELETE ON public.customer_cart_line TO zapna_core_runtime;
REVOKE ALL ON public.orderroot_catalog_stock_projection FROM PUBLIC, zapna_core_runtime;
GRANT SELECT ON public.orderroot_catalog_stock_projection TO zapna_core_runtime;

REVOKE ALL ON FUNCTION public.orderroot_lock_commercial_revision(UUID,UUID,UUID),
  public.orderroot_reject_quote_business_update(), public.orderroot_reject_all_update(),
  public.orderroot_guard_root_update(), public.orderroot_guard_line_update(),
  public.orderroot_guard_cart_update(), public.orderroot_reject_closed_cart_line(),
  public.orderroot_guard_outbox_update(), public.orderroot_guard_commitment_group_update(),
  public.orderroot_guard_commitment_update()
  FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.orderroot_lock_commercial_revision(UUID,UUID,UUID) TO zapna_core_runtime;

DO $rls$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['commerce_configuration_revision','customer_cart','customer_cart_line','checkout_quote','checkout_quote_line','order_root','order_line','order_applied_fact','order_timeline_event','listing_stock_account','stock_commitment_group','stock_commitment','stock_consumption_ledger','stock_overcommitment_exception','order_root_outbox_event'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY',t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY',t);
    EXECUTE format('CREATE POLICY %I ON %I USING (tenant_id = nullif(current_setting(''app.tenant_id'',true),'''')::uuid) WITH CHECK (tenant_id = nullif(current_setting(''app.tenant_id'',true),'''')::uuid)',t||'_tenant_isolation',t);
  END LOOP;
END $rls$;

-- +goose Down
DO $$ BEGIN RAISE EXCEPTION 'V2-068 order-root schema is expand-only; use a reviewed forward repair'; END $$;
```

Before copying the block, the implementation test must assert all 15 named tables. A mismatch with a newly merged upstream key/type is a hard re-planning stop; do not weaken or remove a composite FK.

The migration is built table-by-table. For each named table below: add one `TestMigrationContract_<table>` assertion, run it RED, add only that DDL block, run it GREEN, then continue. Use this exact constraint pattern:

```sql
quantity_whole_packs BIGINT NOT NULL CHECK (quantity_whole_packs > 0),
available_to_sell BIGINT NOT NULL DEFAULT 0 CHECK (available_to_sell >= 0),
CONSTRAINT checkout_quote_terminal_once CHECK (
  NOT (consumed_at IS NOT NULL AND superseded_at IS NOT NULL)
)
```

- [ ] Add/green `commerce_configuration_revision`, then its effective lookup index and three paise checks.
- [ ] Add/green `customer_cart`, its exact 32-byte reconciliation-digest constraint and guarded-update allowance, then its partial unique active-cart index; add/green `customer_cart_line` and composite tenant/cart FK. Live tests require the SHA-256 of the empty canonical input on creation, accept a changed digest only with the single cart-version increment, and reject null/short/long digests or digest mutation without that increment.
- [ ] Add/green `checkout_quote`; add/green its consumed/superseded checks; add/green `checkout_quote_line`; add/green immutable-update trigger tests for header then lines.
- [ ] Add/green `order_root`, `order_line`, `order_applied_fact`, then `order_timeline_event` separately; add the customer ownership and partial due-payment-expiry indexes only after their query-plan assertions are RED. Construct an `orderlifecycle.OrderFacts` from the inserted row/lines/timeline and compare every field to the source fixture, including refund/money flags, timestamps, booleans, and line revision.
- [ ] Add/green `listing_stock_account`, `stock_commitment_group`, `stock_commitment`, `stock_consumption_ledger`, and `stock_overcommitment_exception` one at a time. Backfill every preexisting snapshot as an unknown account with on-hand/ATS zero, version one, and null observation/provenance—never parse or truncate `quantity_available`; prove `1.000`, `1.500`, and an overflow-sized fixed-scale string all remain zero/fail-closed until a reviewed V2-025 import supplies attested whole packs. Add the rebase ledger index after its query-plan test is RED. Prove exception deduplication is full listing scope: identical listing/source IDs in two outlets create two evidence rows, while exact same-scope replay creates one.
- [ ] Add/green `order_root_outbox_event`, its three-value fact-type check, exact `BYTEA` payload plus generated SHA-256 column, aggregate-version uniqueness, queued/claimed/published state checks, claim pair, attempt counter, retry time, and published pair separately. Add the partial due-queued and expired-claim indexes only after separate `EXPLAIN` assertions are RED.
- [ ] For each table, add `ENABLE ROW LEVEL SECURITY`, `FORCE ROW LEVEL SECURITY`, and the exact tenant policy; run `TestForcedRLS_<table>` after each policy, using the non-owner role.
- [ ] Add `orderroot_lock_commercial_revision` with this exact call shape and a test proving two equal scopes contend while different outlets do not:

```sql
PERFORM pg_advisory_xact_lock(
  hashtextextended(p_tenant_id::text || ':' || p_store_id::text || ':' || p_outlet_id::text, 68039)
);
```

  First prove the non-runtime role, missing tenant context, and mismatched tenant context all receive SQLSTATE `42501` and acquire no advisory lock; prove only a `zapna_core_runtime` member with exact tenant context reaches the contention assertions.
- [ ] Add a temp-schema shadow regression for `orderroot_reject_closed_cart_line`: as the non-owner runtime member, create `pg_temp.customer_cart`, put `pg_temp` first in `search_path`, and prove mutation under a closed `public.customer_cart` still fails with `customer_cart_line_parent_open`. Inspect `pg_proc.proconfig` and the function body to prove the pinned path plus `public.customer_cart` qualification.
- [ ] Replace integration-only blanket grants with `zapna_core_runtime` membership and exact `has_table_privilege`, `has_function_privilege`, and `information_schema.role_table_grants` assertions for the migration ACL matrix. Tests must fail if any protected table/function is public, if runtime gains `TRUNCATE/REFERENCES/TRIGGER`, if immutable tables gain `UPDATE/DELETE`, or if any sequence privilege is required/granted.
- [ ] Add a barrier-controlled two-transaction source-fact race: two distinct orders concurrently insert the same `(tenant_id,producer,source_fact_id)` with different order coordinates. Exactly one commits; the loser reports `order_applied_fact_pkey`; both orders and every child/timeline row remain otherwise unchanged. A different producer with the same source fact ID remains independent.

- [ ] Backfill accounts with null observation provenance, add `orderroot_catalog_stock_projection`, run RED/GREEN cases for unknown provenance=`0.000`, suppression=`0.000`, and valid ATS=`N.000`. Query the view as the non-owner role with missing tenant context and with the other tenant selected; both must return no cross-scope row, proving `security_invoker=true`.
- [ ] Add the refusing Goose down block last; run the contract test that expects its exact raised exception.

- [ ] **Task 1: Re-scan migrations and write failing contract tests.** Confirm no 12-digit duplicate across every worktree/ref. Tests parse the migration and require every table, primary/composite foreign key, unique constraint/index, check constraint, forced-RLS clause, policy, and down-migration safety marker.
- [ ] Run `Push-Location services/core; go test ./internal/orderroot -run 'TestMigrationContract' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; expected initial failure is the missing migration.
- [ ] **Task 2: Write the expand migration.** Use explicit `CREATE TABLE`, constraints, indexes, projection view, advisory-lock function, `ENABLE ROW LEVEL SECURITY`, `FORCE ROW LEVEL SECURITY`, and tenant policies based on `current_setting('app.tenant_id', true)`. `-- +goose Down` must refuse destructive downgrade with a raised exception explaining live order-root data is expand-only.
- [ ] **Task 3: Prove scope and RLS in live Postgres.** Integration tests apply the migration, create two tenants/stores/customers, prove same-tenant relations work, cross-tenant reads/writes/foreign keys fail, table owner remains subject to forced RLS, missing tenant context fails closed, and transaction rollback leaves no rows.
- [ ] **Task 4: Prove base schema invariants.** Attempt duplicate active carts/current quotes; cart reopen/re-close/business mutation and line mutation after close; each illegal quote transition (terminal target replacement, terminal clear, second consumption, consumption after supersession, supersession after consumption, business-field/line edit); same-outlet cross-customer cart/quote/order references; cross-scope replacement/consumed targets; quote/order line references to a nonexistent or same-tenant different-outlet listing; commitment and consumption references to a nonexistent, different-outlet, or non-order-line listing; frozen order/root/line edits and deletes; commercial revision update/delete; applied-fact/timeline edits and deletes; invalid lifecycle/payment/refund/line states; invalid commitment terminal/source pairs; invalid paise/quantity; zero stock-account counters; positive-line violations; duplicate or mismatched applied-fact fingerprints/transition ordinals/commitment/outbox keys; same `(tenant,producer,source_fact_id)` against two orders; empty/non-UTF8/invalid-JSON/non-object outbox payload, explicit insert/update of the generated hash, exact payload-byte/hash round-trip, outbox identity/payload tamper, state regression, invalid claim/published pairs, and attempt decrement; invalid commercial thresholds; and cross-outlet references. Persist one source fact with two ordered timeline transitions and prove replay dedupes at `order_applied_fact`. Persist the same `source_fact_id` for two different producers against the same order and prove both canonical identities are accepted with independent applied-fact, timeline, and effect/ledger rows. Assert the canonical source-identity uniqueness constraint fails the same-producer cross-order duplicate even under concurrent inserts. Assert `EXPLAIN` uses the customer, due-expiry, due-queued, and expired-claim indexes for tenant-scoped bounded scans; assert full `OrderFacts` round-trip, projection-view RLS/fallback/backfill output, and exact PostgreSQL constraint names. Delivery/pickup serviceability persistence belongs to the exact upstream-owned fields in Plan 09. Rebase behavior belongs only to Plan 07.
- [ ] **Task 5: Prove commercial activation serialization.** Open two live transactions. Admission acquires the quote then advisory lock and reads revision N; a simulated V2-013 insert must block. Reverse the winner and prove admission sees N+1 and produces quote-stale rather than an order. Use channels/barriers and a two-second statement timeout, never sleeps.
- [ ] **Task 6: Verify and commit.** Commit only the reserved migration and three test files with `git commit -m "feat(v2-068): add orderroot schema"`.

## Verification

```powershell
Push-Location services/core
go test ./internal/orderroot -run 'TestMigrationContract' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { Pop-Location; throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/orderroot -run 'Test(SchemaIntegration|ForcedRLS|CommercialActivationSerialization)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
```

The `db:migration:check` invocation is an inherited global regression gate only. Its current CLI ignores `--spec`, so its reported check count must never be described as V2-068 validation or evidence for migration `202607200068`, RLS, ACLs, or any schema invariant. Plan 03's authoritative slice evidence is `TestMigrationContract`, the live `TestSchemaIntegration|TestForcedRLS|TestCommercialActivationSerialization` selector, and Plan 04's applied `pg_catalog` inspection. Plan 15's dedicated `v2-068-verification.ts` must bind those exact authoritative tests into the frozen candidate evidence; editing `scripts/repo/db-gate.ts` is outside Plan 03 ownership.

Expected: all exit `0`, integration tests prove forced RLS and every named invariant. Missing live Postgres blocks completion. Plan 04 approval is required before merge.
