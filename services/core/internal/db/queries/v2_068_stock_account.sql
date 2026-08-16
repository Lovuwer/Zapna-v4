-- name: GetV2068StockAccount :one
SELECT
  tenant_id,
  store_id,
  outlet_id,
  listing_id,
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
  updated_at
FROM public.listing_stock_account
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id;

-- name: LockV2068StockAccount :one
SELECT
  tenant_id,
  store_id,
  outlet_id,
  listing_id,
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
  updated_at
FROM public.listing_stock_account
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
FOR UPDATE;

-- name: ListV2068StockOvercommitmentExceptions :many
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
  fulfilled_consumption_after_source_observed_at,
  detected_at
FROM public.stock_overcommitment_exception
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
ORDER BY detected_at, exception_id;
