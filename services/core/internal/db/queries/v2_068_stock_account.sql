-- name: GetV2068StockAccount :one
SELECT
  tenant_id::uuid AS tenant_id,
  store_id::uuid AS store_id,
  outlet_id::uuid AS outlet_id,
  listing_id::uuid AS listing_id,
  imported_on_hand::bigint AS imported_on_hand,
  active_unfulfilled_commitments::bigint AS active_unfulfilled_commitments,
  fulfilled_consumption_after_source_observed_at::bigint
    AS fulfilled_consumption_after_source_observed_at,
  available_to_sell::bigint AS available_to_sell,
  source_observed_at,
  source_provenance_kind,
  source_provenance_hash,
  source_fact_id,
  source_version,
  online_suppressed_at,
  online_suppression_reason,
  online_suppression_source_producer,
  online_suppression_source_fact_id,
  version::bigint AS version,
  updated_at::timestamptz AS updated_at
FROM public.listing_stock_account
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id;

-- name: LockV2068StockAccount :one
SELECT
  tenant_id::uuid AS tenant_id,
  store_id::uuid AS store_id,
  outlet_id::uuid AS outlet_id,
  listing_id::uuid AS listing_id,
  imported_on_hand::bigint AS imported_on_hand,
  active_unfulfilled_commitments::bigint AS active_unfulfilled_commitments,
  fulfilled_consumption_after_source_observed_at::bigint
    AS fulfilled_consumption_after_source_observed_at,
  available_to_sell::bigint AS available_to_sell,
  source_observed_at,
  source_provenance_kind,
  source_provenance_hash,
  source_fact_id,
  source_version,
  online_suppressed_at,
  online_suppression_reason,
  online_suppression_source_producer,
  online_suppression_source_fact_id,
  version::bigint AS version,
  updated_at::timestamptz AS updated_at
FROM public.listing_stock_account
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
FOR UPDATE;

-- name: LockV2068StockSnapshot :one
SELECT
  stock_snapshot_id,
  listing_id,
  quantity_available,
  stock_state,
  source_import_run_id,
  freshness_at,
  version
FROM public.stock_snapshot
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
FOR UPDATE;

-- name: UpdateV2068StockAccountRebase :one
UPDATE public.listing_stock_account
SET
  imported_on_hand = @imported_on_hand::bigint,
  available_to_sell = @available_to_sell::bigint,
  source_observed_at = @source_observed_at::timestamptz,
  source_provenance_kind = @source_provenance_kind::text,
  source_provenance_hash = @source_provenance_hash::text,
  source_fact_id = @source_fact_id::text,
  source_version = @source_version::bigint,
  version = version + 1,
  updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
  AND version = @expected_version::bigint
  AND active_unfulfilled_commitments = @preserved_active_unfulfilled_commitments::bigint
  AND fulfilled_consumption_after_source_observed_at =
    @preserved_fulfilled_consumption_after_source_observed_at::bigint
RETURNING
  imported_on_hand,
  active_unfulfilled_commitments,
  fulfilled_consumption_after_source_observed_at,
  available_to_sell,
  source_observed_at,
  source_provenance_kind,
  source_provenance_hash,
  source_fact_id,
  source_version,
  online_suppressed_at,
  online_suppression_reason,
  online_suppression_source_producer,
  online_suppression_source_fact_id,
  version,
  updated_at;

-- name: UpdateV2068StockProjection :one
UPDATE public.stock_snapshot
SET
  quantity_available = @quantity_available::text,
  stock_state = @stock_state::text,
  source_import_run_id = @source_import_run_id::uuid,
  freshness_at = @freshness_at::timestamptz,
  version = version + 1,
  updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
  AND version = @expected_version::bigint
RETURNING stock_snapshot_id, listing_id, quantity_available, stock_state,
  source_import_run_id, freshness_at, version, updated_at;

-- name: InsertV2068StockOvercommitmentException :one
WITH requested AS (
  SELECT
    @tenant_id::uuid AS tenant_id,
    @store_id::uuid AS store_id,
    @outlet_id::uuid AS outlet_id,
    @exception_id::uuid AS exception_id,
    @listing_id::uuid AS listing_id,
    @source_fact_id::text AS source_fact_id,
    @source_provenance_hash::text AS source_provenance_hash,
    @imported_on_hand::bigint AS imported_on_hand,
    @active_unfulfilled_commitments::bigint
      AS active_unfulfilled_commitments,
    @fulfilled_consumption_after_source_observed_at::bigint
      AS fulfilled_consumption_after_source_observed_at
),
inserted AS (
  INSERT INTO public.stock_overcommitment_exception (
    tenant_id,
    store_id,
    outlet_id,
    exception_id,
    listing_id,
    source_fact_id,
    source_provenance_hash,
    imported_on_hand,
    active_unfulfilled_commitments,
    fulfilled_consumption_after_source_observed_at
  )
  SELECT
    tenant_id,
    store_id,
    outlet_id,
    exception_id,
    listing_id,
    source_fact_id,
    source_provenance_hash,
    imported_on_hand,
    active_unfulfilled_commitments,
    fulfilled_consumption_after_source_observed_at
  FROM requested
  ON CONFLICT (
    tenant_id,
    store_id,
    outlet_id,
    listing_id,
    source_fact_id
  ) DO NOTHING
  RETURNING exception_id, listing_id, source_fact_id, source_provenance_hash,
    imported_on_hand, active_unfulfilled_commitments,
    fulfilled_consumption_after_source_observed_at, detected_at
)
SELECT
  inserted.exception_id,
  inserted.listing_id,
  inserted.source_fact_id,
  inserted.source_provenance_hash,
  inserted.imported_on_hand,
  inserted.active_unfulfilled_commitments,
  inserted.fulfilled_consumption_after_source_observed_at,
  inserted.detected_at,
  true AS exact_match
FROM inserted
UNION ALL
SELECT
  existing.exception_id,
  existing.listing_id,
  existing.source_fact_id,
  existing.source_provenance_hash,
  existing.imported_on_hand,
  existing.active_unfulfilled_commitments,
  existing.fulfilled_consumption_after_source_observed_at,
  existing.detected_at,
  existing.exception_id = requested.exception_id
    AND existing.source_provenance_hash = requested.source_provenance_hash
    AND existing.imported_on_hand = requested.imported_on_hand
    AND existing.active_unfulfilled_commitments
      = requested.active_unfulfilled_commitments
    AND existing.fulfilled_consumption_after_source_observed_at
      = requested.fulfilled_consumption_after_source_observed_at
    AS exact_match
FROM public.stock_overcommitment_exception AS existing
CROSS JOIN requested
WHERE existing.tenant_id = requested.tenant_id
  AND existing.store_id = requested.store_id
  AND existing.outlet_id = requested.outlet_id
  AND existing.listing_id = requested.listing_id
  AND existing.source_fact_id = requested.source_fact_id
  AND NOT EXISTS (SELECT 1 FROM inserted)
LIMIT 1;

-- name: GetV2068StockOvercommitmentExceptionBySource :one
SELECT exception_id, listing_id, source_fact_id, source_provenance_hash,
  imported_on_hand, active_unfulfilled_commitments,
  fulfilled_consumption_after_source_observed_at, detected_at
FROM public.stock_overcommitment_exception
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
  AND source_fact_id = @source_fact_id;

-- name: VerifyV2068StockRebaseResult :one
SELECT
  account.imported_on_hand,
  account.active_unfulfilled_commitments,
  account.fulfilled_consumption_after_source_observed_at,
  account.available_to_sell,
  account.source_observed_at,
  account.source_provenance_kind,
  account.source_provenance_hash,
  account.source_fact_id,
  account.source_version,
  account.online_suppressed_at,
  account.online_suppression_reason,
  account.online_suppression_source_producer,
  account.online_suppression_source_fact_id,
  account.version AS account_version,
  snapshot.quantity_available,
  snapshot.stock_state,
  snapshot.source_import_run_id,
  snapshot.freshness_at,
  snapshot.version AS projection_version
FROM public.listing_stock_account AS account
JOIN public.stock_snapshot AS snapshot
  ON snapshot.tenant_id = account.tenant_id
  AND snapshot.store_id = account.store_id
  AND snapshot.outlet_id = account.outlet_id
  AND snapshot.listing_id = account.listing_id
WHERE account.tenant_id = @tenant_id
  AND account.store_id = @store_id
  AND account.outlet_id = @outlet_id
  AND account.listing_id = @listing_id;

-- name: ListV2068StockOvercommitmentExceptions :many
SELECT
  tenant_id::uuid AS tenant_id,
  store_id::uuid AS store_id,
  outlet_id::uuid AS outlet_id,
  exception_id::uuid AS exception_id,
  listing_id::uuid AS listing_id,
  source_fact_id::text AS source_fact_id,
  source_provenance_hash::text AS source_provenance_hash,
  imported_on_hand::bigint AS imported_on_hand,
  active_unfulfilled_commitments::bigint AS active_unfulfilled_commitments,
  fulfilled_consumption_after_source_observed_at::bigint
    AS fulfilled_consumption_after_source_observed_at,
  detected_at::timestamptz AS detected_at
FROM public.stock_overcommitment_exception
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
ORDER BY detected_at, exception_id;
