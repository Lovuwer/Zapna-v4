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
  source_observed_at::timestamptz AS source_observed_at,
  source_provenance_kind::text AS source_provenance_kind,
  source_provenance_hash::text AS source_provenance_hash,
  source_fact_id::text AS source_fact_id,
  source_version::bigint AS source_version,
  online_suppressed_at::timestamptz AS online_suppressed_at,
  online_suppression_reason::text AS online_suppression_reason,
  online_suppression_source_producer::text AS online_suppression_source_producer,
  online_suppression_source_fact_id::text AS online_suppression_source_fact_id,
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
  source_observed_at::timestamptz AS source_observed_at,
  source_provenance_kind::text AS source_provenance_kind,
  source_provenance_hash::text AS source_provenance_hash,
  source_fact_id::text AS source_fact_id,
  source_version::bigint AS source_version,
  online_suppressed_at::timestamptz AS online_suppressed_at,
  online_suppression_reason::text AS online_suppression_reason,
  online_suppression_source_producer::text AS online_suppression_source_producer,
  online_suppression_source_fact_id::text AS online_suppression_source_fact_id,
  version::bigint AS version,
  updated_at::timestamptz AS updated_at
FROM public.listing_stock_account
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
FOR UPDATE;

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
