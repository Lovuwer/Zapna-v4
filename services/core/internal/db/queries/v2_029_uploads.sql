-- name: CreateV2029UploadObject :one
INSERT INTO upload_object (
  tenant_id, store_id, outlet_id, upload_id, kind, state,
  original_filename, declared_content_type, storage_reference_envelope,
  scan_state, processing_state, uploaded_by_actor_id, work_version,
  attempt_count, created_at, updated_at
)
VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @upload_id::uuid, @kind,
  'requested', @original_filename, @declared_content_type,
  @storage_reference_envelope::bytea, 'not_required', 'not_started',
  @uploaded_by_actor_id::uuid, 0, 0, @created_at::timestamptz, @created_at::timestamptz
)
RETURNING *;

-- name: GetV2029UploadForFinalize :one
SELECT *
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state IN ('requested', 'uploaded', 'finalize_pending')
FOR UPDATE;

-- name: GetV2029UploadForCancel :one
SELECT *
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state IN ('requested', 'uploaded', 'finalize_pending', 'scan_queued')
FOR UPDATE;

-- name: MarkV2029UploadUploaded :one
UPDATE upload_object
SET state = 'uploaded',
    uploaded_at = @uploaded_at::timestamptz,
    work_version = work_version + 1,
    updated_at = @uploaded_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND uploaded_by_actor_id = @uploaded_by_actor_id::uuid
  AND state = 'requested'
  AND work_version = @expected_work_version
RETURNING *;

-- name: MarkV2029UploadFinalizePending :one
UPDATE upload_object
SET state = 'finalize_pending',
    detected_content_type = @detected_content_type::text,
    final_size_bytes = @final_size_bytes::bigint,
    content_sha256 = @content_sha256::bytea,
    storage_reference_envelope = @storage_reference_envelope::bytea,
    finalized_at = @finalized_at::timestamptz,
    failure_code = NULLIF(@validation_failure_code::text, ''),
    work_version = work_version + 1,
    updated_at = @finalized_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'uploaded'
  AND work_version = @expected_work_version
RETURNING *;

-- name: QueueV2029UploadForScan :one
UPDATE upload_object
SET state = 'scan_queued',
    scan_state = 'queued',
    processing_state = 'not_started',
    next_attempt_at = @updated_at::timestamptz,
    lease_owner = NULL,
    lease_expires_at = NULL,
    failure_code = NULL,
    work_version = work_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'finalize_pending'
  AND failure_code IS NULL
  AND work_version = @expected_work_version
RETURNING *;

-- name: FailV2029UploadValidation :one
UPDATE upload_object
SET state = 'failed_validation',
    scan_state = 'failed',
    processing_state = 'failed',
    failure_code = @failure_code::text,
    lease_owner = NULL,
    lease_expires_at = NULL,
    next_attempt_at = NULL,
    work_version = work_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'finalize_pending'
  AND work_version = @expected_work_version
RETURNING *;

-- name: CancelV2029PendingUpload :one
UPDATE upload_object
SET state = 'cancelled',
    scan_state = 'not_required',
    processing_state = 'not_started',
    lease_owner = NULL,
    lease_expires_at = NULL,
    next_attempt_at = NULL,
    failure_code = NULL,
    cancelled_at = @cancelled_at::timestamptz,
    work_version = work_version + 1,
    updated_at = @cancelled_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND uploaded_by_actor_id = @uploaded_by_actor_id::uuid
  AND state IN ('requested', 'uploaded', 'finalize_pending', 'scan_queued')
  AND work_version = @expected_work_version
RETURNING upload_id, tenant_id, store_id, outlet_id, kind, state,
  original_filename, declared_content_type, detected_content_type,
  final_size_bytes, content_sha256, scan_state, processing_state,
  uploaded_by_actor_id, created_at, updated_at;

-- name: GetV2029UploadSafeMetadata :one
SELECT safe.*
FROM v2029_upload_safe_metadata safe
WHERE tenant_id = $1
  AND store_id = $2
  AND outlet_id = $3
  AND upload_id = $4;

-- name: GetV2029UploadAuthorizationProjection :one
SELECT uploaded_by_actor_id, state
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state <> 'deleted';

-- name: GetV2029ReadyStockSheetSourceCandidate :one
SELECT tenant_id, store_id, outlet_id, upload_id, kind, state, scan_state,
       processing_state, detected_content_type, final_size_bytes,
       content_sha256, ready_at, storage_reference_envelope
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid;

-- name: GetV2029CleanStockSheetReadiness :one
SELECT safe.*
FROM v2029_upload_safe_metadata safe
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND kind IN ('stock_sheet', 'fresh_produce_sheet')
  AND state = 'ready'
  AND scan_state = 'clean'
  AND processing_state = 'complete';

-- name: GetV2029CleanProductImageReadiness :one
SELECT safe.*
FROM v2029_upload_safe_metadata safe
WHERE safe.tenant_id = @tenant_id::uuid
  AND safe.store_id = @store_id::uuid
  AND safe.outlet_id = @outlet_id::uuid
  AND safe.upload_id = @upload_id::uuid
  AND safe.kind = 'product_image'
  AND safe.state = 'ready'
  AND safe.scan_state = 'clean'
  AND safe.processing_state = 'complete'
  AND (SELECT COUNT(*) FROM product_image_variant variant
       WHERE variant.tenant_id = safe.tenant_id
         AND variant.store_id = safe.store_id
         AND variant.outlet_id = safe.outlet_id
         AND variant.parent_upload_id = safe.upload_id) = 3;

-- name: InsertV2029ProductImageVariantSet :many
WITH variant_input AS (
  SELECT ids.variant_id, names.variant_name, hashes.content_sha256,
         widths.width_pixels, heights.height_pixels, refs.public_reference,
         opaque.opaque_reference, sealed.storage_reference_envelope
  FROM unnest(sqlc.arg(variant_ids)::uuid[]) WITH ORDINALITY
       AS ids(variant_id, ordinal)
  JOIN unnest(sqlc.arg(variant_names)::text[]) WITH ORDINALITY
       AS names(variant_name, ordinal) USING (ordinal)
  JOIN unnest(sqlc.arg(content_sha256s)::bytea[]) WITH ORDINALITY
       AS hashes(content_sha256, ordinal) USING (ordinal)
  JOIN unnest(sqlc.arg(width_pixels)::integer[]) WITH ORDINALITY
       AS widths(width_pixels, ordinal) USING (ordinal)
  JOIN unnest(sqlc.arg(height_pixels)::integer[]) WITH ORDINALITY
       AS heights(height_pixels, ordinal) USING (ordinal)
  JOIN unnest(sqlc.arg(public_references)::text[]) WITH ORDINALITY
       AS refs(public_reference, ordinal) USING (ordinal)
  JOIN unnest(sqlc.arg(opaque_references)::text[]) WITH ORDINALITY
       AS opaque(opaque_reference, ordinal) USING (ordinal)
  JOIN unnest(sqlc.arg(storage_reference_envelopes)::bytea[]) WITH ORDINALITY
       AS sealed(storage_reference_envelope, ordinal) USING (ordinal)
), valid_input AS (
  SELECT candidate.*
  FROM variant_input candidate
  WHERE cardinality(sqlc.arg(variant_ids)::uuid[]) = 3
    AND cardinality(sqlc.arg(variant_names)::text[]) = 3
    AND cardinality(sqlc.arg(content_sha256s)::bytea[]) = 3
    AND cardinality(sqlc.arg(width_pixels)::integer[]) = 3
    AND cardinality(sqlc.arg(height_pixels)::integer[]) = 3
    AND cardinality(sqlc.arg(public_references)::text[]) = 3
    AND cardinality(sqlc.arg(opaque_references)::text[]) = 3
    AND cardinality(sqlc.arg(storage_reference_envelopes)::bytea[]) = 3
    AND (SELECT COUNT(DISTINCT variant_name) = 3 FROM variant_input)
    AND ARRAY(SELECT variant_name FROM variant_input)
        <@ ARRAY['thumbnail', 'listing', 'detail']::text[]
    AND NOT EXISTS (
      SELECT 1
      FROM variant_input input
      WHERE input.storage_reference_envelope IS NULL
         OR octet_length(input.storage_reference_envelope) NOT BETWEEN 64 AND 4096
         OR input.opaque_reference IS NULL
         OR input.opaque_reference !~ '^[0-9a-f]{64}$'
         OR input.public_reference IS NULL
         OR right(input.public_reference, length(input.opaque_reference) + 1) IS DISTINCT FROM '/' || input.opaque_reference
    )
)
INSERT INTO product_image_variant (
  tenant_id, store_id, outlet_id, variant_id, parent_upload_id, parent_kind,
  variant_name, content_sha256, width_pixels, height_pixels, public_reference,
  storage_reference_envelope, opaque_reference, created_at
)
SELECT upload.tenant_id, upload.store_id, upload.outlet_id, input.variant_id,
       upload.upload_id, 'product_image', input.variant_name, input.content_sha256,
       input.width_pixels, input.height_pixels, input.public_reference,
       input.storage_reference_envelope, input.opaque_reference, @created_at::timestamptz
FROM upload_object upload
CROSS JOIN valid_input input
WHERE upload.tenant_id = @tenant_id::uuid
  AND upload.store_id = @store_id::uuid
  AND upload.outlet_id = @outlet_id::uuid
  AND upload.upload_id = @upload_id::uuid
  AND upload.kind = 'product_image'
  AND upload.state = 'processing'
  AND upload.scan_state = 'clean'
  AND upload.processing_state = 'in_progress'
  AND upload.work_version = @expected_work_version
  AND upload.lease_owner = @lease_owner::text
  AND upload.lease_expires_at > @created_at::timestamptz
ON CONFLICT (tenant_id, store_id, outlet_id, parent_upload_id, variant_name)
DO UPDATE SET public_reference = EXCLUDED.public_reference
WHERE product_image_variant.variant_id = EXCLUDED.variant_id
  AND product_image_variant.content_sha256 = EXCLUDED.content_sha256
  AND product_image_variant.width_pixels = EXCLUDED.width_pixels
  AND product_image_variant.height_pixels = EXCLUDED.height_pixels
  AND product_image_variant.public_reference = EXCLUDED.public_reference
  AND product_image_variant.opaque_reference = EXCLUDED.opaque_reference
  AND product_image_variant.storage_reference_envelope = EXCLUDED.storage_reference_envelope
RETURNING *;

-- name: ListV2029ProductImageVariants :many
SELECT tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
       parent_kind, variant_name, content_sha256, width_pixels, height_pixels,
       public_reference, created_at
FROM product_image_variant
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND parent_upload_id = @upload_id::uuid
ORDER BY variant_name;

-- name: ListV2029VariantOriginCandidates :many
SELECT variant.tenant_id,
       variant.store_id,
       variant.outlet_id,
       variant.variant_id,
       variant.parent_upload_id,
       variant.variant_name,
       variant.content_sha256,
       variant.public_reference,
       variant.storage_reference_envelope,
       variant.opaque_reference,
       parent.kind AS parent_kind,
       parent.state AS parent_state,
       parent.scan_state AS parent_scan_state,
       parent.processing_state AS parent_processing_state
FROM product_image_variant variant
JOIN upload_object parent
  ON parent.tenant_id = variant.tenant_id
 AND parent.store_id = variant.store_id
 AND parent.outlet_id = variant.outlet_id
 AND parent.upload_id = variant.parent_upload_id
 AND parent.kind = variant.parent_kind
WHERE variant.tenant_id = @tenant_id::uuid
  AND variant.store_id = @store_id::uuid
  AND variant.outlet_id = @outlet_id::uuid
  AND variant.opaque_reference = @opaque_reference::char(64)
ORDER BY variant.variant_id
LIMIT 2;

-- name: ListV2029VariantActivationCandidates :many
SELECT tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
       variant_name, content_sha256, width_pixels, height_pixels,
       public_reference, storage_reference_envelope, opaque_reference
FROM product_image_variant
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND (storage_reference_envelope IS NULL OR opaque_reference IS NULL)
ORDER BY variant_id
LIMIT @limit_count;

-- name: ActivateV2029ProductImageVariantAuthority :one
UPDATE product_image_variant
SET storage_reference_envelope = @storage_reference_envelope::bytea,
    opaque_reference = @opaque_reference::text
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND variant_id = @variant_id::uuid
  AND parent_upload_id = @upload_id::uuid
  AND variant_name = @variant_name
  AND content_sha256 = @content_sha256::bytea
  AND public_reference = @public_reference
  AND storage_reference_envelope IS NULL
  AND opaque_reference IS NULL
RETURNING variant_id;

-- name: CountV2029VariantActivationPending :one
SELECT COUNT(*)
FROM product_image_variant
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND (storage_reference_envelope IS NULL OR opaque_reference IS NULL);

-- name: ListV2029UploadGuardSnapshot :many
SELECT *
FROM upload_guard_policy
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
ORDER BY guard_key;

-- name: LockV2029UploadGuardScope :exec
SELECT pg_advisory_xact_lock(hashtextextended(
  'v2-029:upload-guard:' || @tenant_id::text || ':' || @store_id::text || ':' || @outlet_id::text,
  0
));

-- name: UpsertV2029UploadGuardPolicy :one
WITH guard_lock AS (
  SELECT pg_advisory_xact_lock(hashtextextended(
    'v2-029:upload-guard:' || @tenant_id::text || ':' || @store_id::text || ':' || @outlet_id::text,
    0
  ))
)
INSERT INTO upload_guard_policy (
  tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id,
  created_at, updated_at
)
SELECT
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @guard_key, @enabled,
  @updated_by_actor_id::uuid, @updated_at::timestamptz, @updated_at::timestamptz
FROM guard_lock
ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO UPDATE
SET enabled = EXCLUDED.enabled,
    updated_by_actor_id = EXCLUDED.updated_by_actor_id,
    updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: ListV2029LiveStorageReferenceInventory :many
SELECT tenant_id::text, store_id::text, outlet_id::text, upload_id::text,
  kind, state, (finalized_at IS NOT NULL)::boolean AS is_finalized,
  storage_reference_envelope, work_version, updated_at
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND state <> 'deleted'
  AND deleted_at IS NULL
  AND (@after_upload_id::text = '' OR upload_id::text > @after_upload_id)
ORDER BY upload_id::text
LIMIT @limit_count;

-- name: SetV2029UploadWorkerContext :exec
SELECT set_config('app.upload_worker_upload_id', @upload_id::text, true);

-- name: DiscoverV2029UploadWorkCandidates :many
SELECT tenant_id::text, store_id::text, outlet_id::text, upload_id::text,
  kind, state, scan_state, processing_state, work_version, next_attempt_at,
  lease_expires_at
FROM upload_object
WHERE v2029_upload_work_discoverable(
  kind, state, scan_state, processing_state, lease_owner,
  lease_expires_at, next_attempt_at, @now_at::timestamptz
)
ORDER BY COALESCE(next_attempt_at, lease_expires_at, created_at), upload_id
LIMIT @limit_count;

-- name: ListV2029OldestScanQueueTimes :many
SELECT kind, MIN(finalized_at)::timestamptz AS oldest_finalized_at
FROM upload_object
WHERE state = 'scan_queued'
  AND scan_state = 'queued'
GROUP BY kind
ORDER BY kind;

-- name: ResolveV2029UploadWorkerScope :one
SELECT tenant_id::text, store_id::text, outlet_id::text, upload_id::text,
  kind, state, scan_state, processing_state, work_version
FROM upload_object
WHERE upload_id = @upload_id::uuid;

-- name: ClaimV2029ScanWork :one
WITH candidate AS (
  SELECT candidate_upload.tenant_id, candidate_upload.store_id,
         candidate_upload.outlet_id, candidate_upload.upload_id
  FROM upload_object candidate_upload
  WHERE candidate_upload.tenant_id = @tenant_id::uuid
    AND candidate_upload.store_id = @store_id::uuid
    AND candidate_upload.outlet_id = @outlet_id::uuid
    AND candidate_upload.upload_id = @upload_id::uuid
    AND candidate_upload.state = 'scan_queued'
    AND candidate_upload.scan_state = 'queued'
    AND candidate_upload.work_version = @expected_work_version
    AND candidate_upload.lease_owner IS NULL
    AND candidate_upload.lease_expires_at IS NULL
    AND COALESCE(candidate_upload.next_attempt_at, '-infinity'::timestamptz) <= @now_at::timestamptz
    AND v2029_upload_work_discoverable(
      candidate_upload.kind, candidate_upload.state, candidate_upload.scan_state,
      candidate_upload.processing_state, candidate_upload.lease_owner,
      candidate_upload.lease_expires_at, candidate_upload.next_attempt_at,
      @now_at::timestamptz
    )
    AND v2029_upload_lease_window_valid(
      @now_at::timestamptz, @lease_expires_at::timestamptz
    )
  FOR UPDATE SKIP LOCKED
)
UPDATE upload_object upload
SET state = 'scanning', lease_owner = @lease_owner::text,
    lease_expires_at = @lease_expires_at::timestamptz, next_attempt_at = NULL,
    attempt_count = attempt_count + 1, work_version = work_version + 1,
    updated_at = @now_at::timestamptz
FROM candidate
WHERE upload.tenant_id = candidate.tenant_id
  AND upload.store_id = candidate.store_id
  AND upload.outlet_id = candidate.outlet_id
  AND upload.upload_id = candidate.upload_id
RETURNING upload.*;

-- name: ClaimV2029ProcessingWork :one
WITH candidate AS (
  SELECT candidate_upload.tenant_id, candidate_upload.store_id,
         candidate_upload.outlet_id, candidate_upload.upload_id
  FROM upload_object candidate_upload
  WHERE candidate_upload.tenant_id = @tenant_id::uuid
    AND candidate_upload.store_id = @store_id::uuid
    AND candidate_upload.outlet_id = @outlet_id::uuid
    AND candidate_upload.upload_id = @upload_id::uuid
    AND candidate_upload.state = 'processing'
    AND candidate_upload.processing_state = 'queued'
    AND candidate_upload.scan_state = 'clean'
    AND candidate_upload.work_version = @expected_work_version
    AND candidate_upload.lease_owner IS NULL
    AND candidate_upload.lease_expires_at IS NULL
    AND COALESCE(candidate_upload.next_attempt_at, '-infinity'::timestamptz) <= @now_at::timestamptz
    AND v2029_upload_work_discoverable(
      candidate_upload.kind, candidate_upload.state, candidate_upload.scan_state,
      candidate_upload.processing_state, candidate_upload.lease_owner,
      candidate_upload.lease_expires_at, candidate_upload.next_attempt_at,
      @now_at::timestamptz
    )
    AND v2029_upload_lease_window_valid(
      @now_at::timestamptz, @lease_expires_at::timestamptz
    )
  FOR UPDATE SKIP LOCKED
)
UPDATE upload_object upload
SET processing_state = 'in_progress', lease_owner = @lease_owner::text,
    lease_expires_at = @lease_expires_at::timestamptz, next_attempt_at = NULL,
    attempt_count = attempt_count + 1, work_version = work_version + 1,
    updated_at = @now_at::timestamptz
FROM candidate
WHERE upload.tenant_id = candidate.tenant_id
  AND upload.store_id = candidate.store_id
  AND upload.outlet_id = candidate.outlet_id
  AND upload.upload_id = candidate.upload_id
RETURNING upload.*;

-- name: ClaimV2029BlockedImageWork :one
WITH candidate AS (
  SELECT candidate_upload.tenant_id, candidate_upload.store_id,
         candidate_upload.outlet_id, candidate_upload.upload_id
  FROM upload_object candidate_upload
  WHERE candidate_upload.tenant_id = @tenant_id::uuid
    AND candidate_upload.store_id = @store_id::uuid
    AND candidate_upload.outlet_id = @outlet_id::uuid
    AND candidate_upload.upload_id = @upload_id::uuid
    AND candidate_upload.kind = 'product_image'
    AND candidate_upload.state = 'processing'
    AND candidate_upload.processing_state = 'blocked_by_policy'
    AND candidate_upload.scan_state = 'clean'
    AND candidate_upload.work_version = @expected_work_version
    AND candidate_upload.lease_owner IS NULL
    AND candidate_upload.lease_expires_at IS NULL
    AND COALESCE(candidate_upload.next_attempt_at, '-infinity'::timestamptz) <= @now_at::timestamptz
    AND v2029_upload_work_discoverable(
      candidate_upload.kind, candidate_upload.state, candidate_upload.scan_state,
      candidate_upload.processing_state, candidate_upload.lease_owner,
      candidate_upload.lease_expires_at, candidate_upload.next_attempt_at,
      @now_at::timestamptz
    )
    AND v2029_upload_lease_window_valid(
      @now_at::timestamptz, @lease_expires_at::timestamptz
    )
  FOR UPDATE SKIP LOCKED
)
UPDATE upload_object upload
SET lease_owner = @lease_owner::text, lease_expires_at = @lease_expires_at::timestamptz,
    next_attempt_at = NULL, attempt_count = attempt_count + 1,
    work_version = work_version + 1, updated_at = @now_at::timestamptz
FROM candidate
WHERE upload.tenant_id = candidate.tenant_id
  AND upload.store_id = candidate.store_id
  AND upload.outlet_id = candidate.outlet_id
  AND upload.upload_id = candidate.upload_id
RETURNING upload.*;

-- name: TakeOverV2029ExpiredScanWork :one
UPDATE upload_object
SET lease_owner = @lease_owner::text, lease_expires_at = @lease_expires_at::timestamptz,
    attempt_count = attempt_count + 1, work_version = work_version + 1,
    updated_at = @now_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'scanning'
  AND scan_state = 'queued'
  AND work_version = @expected_work_version
  AND lease_expires_at <= @now_at::timestamptz
  AND v2029_upload_work_discoverable(
    kind, state, scan_state, processing_state, lease_owner,
    lease_expires_at, next_attempt_at, @now_at::timestamptz
  )
  AND v2029_upload_lease_window_valid(
    @now_at::timestamptz, @lease_expires_at::timestamptz
  )
RETURNING *;

-- name: TakeOverV2029ExpiredProcessingWork :one
UPDATE upload_object
SET lease_owner = @lease_owner::text, lease_expires_at = @lease_expires_at::timestamptz,
    attempt_count = attempt_count + 1, work_version = work_version + 1,
    updated_at = @now_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'processing'
  AND processing_state = 'in_progress'
  AND scan_state = 'clean'
  AND work_version = @expected_work_version
  AND lease_expires_at <= @now_at::timestamptz
  AND v2029_upload_work_discoverable(
    kind, state, scan_state, processing_state, lease_owner,
    lease_expires_at, next_attempt_at, @now_at::timestamptz
  )
  AND v2029_upload_lease_window_valid(
    @now_at::timestamptz, @lease_expires_at::timestamptz
  )
RETURNING *;

-- name: TakeOverV2029ExpiredBlockedImageWork :one
UPDATE upload_object
SET lease_owner = @lease_owner::text, lease_expires_at = @lease_expires_at::timestamptz,
    next_attempt_at = NULL, attempt_count = attempt_count + 1,
    work_version = work_version + 1, updated_at = @now_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND kind = 'product_image'
  AND state = 'processing'
  AND processing_state = 'blocked_by_policy'
  AND scan_state = 'clean'
  AND work_version = @expected_work_version
  AND lease_expires_at <= @now_at::timestamptz
  AND v2029_upload_work_discoverable(
    kind, state, scan_state, processing_state, lease_owner,
    lease_expires_at, next_attempt_at, @now_at::timestamptz
  )
  AND v2029_upload_lease_window_valid(
    @now_at::timestamptz, @lease_expires_at::timestamptz
  )
RETURNING *;

-- name: RequeueV2029ScannerTimeout :one
UPDATE upload_object
SET state = 'scan_queued', scan_state = 'queued', lease_owner = NULL,
    lease_expires_at = NULL, next_attempt_at = @next_attempt_at::timestamptz,
    failure_code = @failure_code::text, work_version = work_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'scanning'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_retry_window_valid(
    @updated_at::timestamptz, @next_attempt_at::timestamptz
  )
RETURNING *;

-- name: GetV2029ClaimedUploadWork :one
SELECT *
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @now_at::timestamptz
  AND v2029_upload_observed_at_is_current(@now_at::timestamptz)
  AND (
    (state = 'scanning' AND scan_state = 'queued')
    OR (
      state = 'processing'
      AND scan_state = 'clean'
      AND processing_state IN ('in_progress', 'blocked_by_policy')
    )
  );

-- name: RequeueV2029ProcessingFailure :one
UPDATE upload_object
SET state = 'processing', processing_state = 'queued', lease_owner = NULL,
    lease_expires_at = NULL, next_attempt_at = @next_attempt_at::timestamptz,
    failure_code = @failure_code::text, work_version = work_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'processing'
  AND processing_state = 'in_progress'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_retry_window_valid(
    @updated_at::timestamptz, @next_attempt_at::timestamptz
  )
RETURNING *;

-- name: MarkV2029UploadScanClean :one
UPDATE upload_object
SET state = 'processing', scan_state = 'clean', processing_state = 'queued',
    lease_owner = NULL, lease_expires_at = NULL, next_attempt_at = @updated_at::timestamptz,
    failure_code = NULL, work_version = work_version + 1, updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'scanning'
  AND scan_state = 'queued'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_observed_at_is_current(@updated_at::timestamptz)
RETURNING *;

-- name: MarkV2029UploadQuarantined :one
UPDATE upload_object
SET state = 'quarantined', scan_state = @scan_state,
    processing_state = 'failed', lease_owner = NULL, lease_expires_at = NULL,
    next_attempt_at = NULL, failure_code = @failure_code::text,
    work_version = work_version + 1, updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'scanning'
  AND @scan_state IN ('infected', 'failed')
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_observed_at_is_current(@updated_at::timestamptz)
RETURNING *;

-- name: FailV2029UploadScanValidation :one
UPDATE upload_object
SET state = 'failed_validation', scan_state = 'failed',
    processing_state = 'failed', lease_owner = NULL, lease_expires_at = NULL,
    next_attempt_at = NULL, failure_code = @failure_code::text,
    work_version = work_version + 1, updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'scanning'
  AND scan_state = 'queued'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_observed_at_is_current(@updated_at::timestamptz)
RETURNING *;

-- name: MarkV2029UploadProcessingBlocked :one
UPDATE upload_object
SET state = 'processing', processing_state = 'blocked_by_policy',
    lease_owner = NULL, lease_expires_at = NULL, next_attempt_at = @next_attempt_at::timestamptz,
    failure_code = @failure_code::text, work_version = work_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND kind = 'product_image'
  AND state = 'processing'
  AND processing_state = 'in_progress'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_retry_window_valid(
    @updated_at::timestamptz, @next_attempt_at::timestamptz
  )
RETURNING *;

-- name: ResumeV2029BlockedImageProcessing :one
UPDATE upload_object
SET processing_state = 'in_progress', failure_code = NULL,
    work_version = work_version + 1, updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND kind = 'product_image'
  AND state = 'processing'
  AND processing_state = 'blocked_by_policy'
  AND scan_state = 'clean'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_observed_at_is_current(@updated_at::timestamptz)
RETURNING *;

-- name: ReleaseV2029BlockedImageWork :one
UPDATE upload_object
SET processing_state = 'blocked_by_policy', lease_owner = NULL,
    lease_expires_at = NULL, next_attempt_at = @next_attempt_at::timestamptz,
    work_version = work_version + 1, updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND kind = 'product_image'
  AND state = 'processing'
  AND processing_state = 'blocked_by_policy'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_retry_window_valid(
    @updated_at::timestamptz, @next_attempt_at::timestamptz
  )
RETURNING *;

-- name: CompleteV2029UploadProcessing :one
UPDATE upload_object
SET state = 'ready', processing_state = 'complete', ready_at = @ready_at::timestamptz,
    lease_owner = NULL, lease_expires_at = NULL, next_attempt_at = NULL,
    failure_code = NULL, work_version = work_version + 1, updated_at = @ready_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'processing'
  AND processing_state = 'in_progress'
  AND scan_state = 'clean'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @ready_at::timestamptz
  AND v2029_upload_observed_at_is_current(@ready_at::timestamptz)
  AND (
    kind IN ('stock_sheet', 'fresh_produce_sheet')
    OR (
      kind = 'product_image'
      AND (SELECT COUNT(*)
           FROM product_image_variant variant
           WHERE variant.tenant_id = upload_object.tenant_id
             AND variant.store_id = upload_object.store_id
             AND variant.outlet_id = upload_object.outlet_id
             AND variant.parent_upload_id = upload_object.upload_id) = 3
    )
  )
RETURNING *;

-- name: FailV2029UploadProcessing :one
UPDATE upload_object
SET state = 'failed_processing', processing_state = 'failed',
    lease_owner = NULL, lease_expires_at = NULL, next_attempt_at = NULL,
    failure_code = @failure_code::text, work_version = work_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND state = 'processing'
  AND processing_state = 'in_progress'
  AND work_version = @expected_work_version
  AND lease_owner = @lease_owner::text
  AND lease_expires_at > @updated_at::timestamptz
  AND v2029_upload_observed_at_is_current(@updated_at::timestamptz)
RETURNING *;

-- name: SetV2029UploadSupportBindContext :exec
SELECT set_config('app.support_case_id', @case_id::text, true),
       set_config('app.support_upload_id', @upload_id::text, true),
       set_config('app.two_person_request_id', @two_person_request_id::text, true);

-- name: SetV2029UploadSupportResolveContext :exec
SELECT set_config('app.support_case_id', @case_id::text, true),
       set_config('app.support_upload_id', @upload_id::text, true);

-- name: ResolveV2029UploadTenantLineageForBind :one
SELECT tenant_id::text, store_id::text, outlet_id::text, upload_id::text
FROM upload_object
WHERE tenant_id = @tenant_id::uuid
  AND upload_id = @upload_id::uuid
  AND state <> 'deleted'
  AND deleted_at IS NULL;

-- name: BindV2029UploadSupportCase :one
INSERT INTO upload_support_case_scope (
  case_id, tenant_id, store_id, outlet_id, upload_id, status, expires_at,
  binder_actor_id, binding_version, consumed_bind_request_id,
  consumed_target_hash, created_at, updated_at
)
SELECT support_case.case_id AS case_id,
       @tenant_id::uuid AS tenant_id,
       @store_id::uuid AS store_id,
       @outlet_id::uuid AS outlet_id,
       @upload_id::uuid AS upload_id,
       'active' AS status,
       LEAST(@expires_at::timestamptz, support_case.expires_at,
             COALESCE(capability.expires_at, @expires_at::timestamptz), approval.expires_at) AS expires_at,
       @actor_id::uuid AS binder_actor_id,
       1 AS binding_version,
       approval.request_id AS consumed_bind_request_id,
       approval.target_hash AS consumed_target_hash,
       @now_at::timestamptz AS created_at,
       @now_at::timestamptz AS updated_at
FROM auth_support_recovery_case support_case
JOIN auth_actor_capability capability
  ON capability.actor_id = @actor_id::uuid
 AND capability.source = 'support_case'
 AND capability.case_id = support_case.case_id
 AND capability.capability = @required_capability
JOIN auth_two_person_approval approval
  ON approval.request_id = @two_person_request_id::uuid
 AND approval.target_hash = @consumed_target_hash
 AND approval.tenant_id = @tenant_id::uuid
 AND approval.case_id = support_case.case_id
 AND approval.requester_actor_id = @actor_id::uuid
WHERE support_case.case_id = @case_id::uuid
  AND support_case.status IN ('approved', 'executed')
  AND support_case.approved_at IS NOT NULL
  AND support_case.expires_at > @now_at::timestamptz
  AND capability.status = 'active'
  AND (capability.expires_at IS NULL OR capability.expires_at > @now_at::timestamptz)
  AND approval.action_key = 'v2_029_upload_support_case_bind'
  AND approval.status = 'approved'
  AND approval.approved_at IS NOT NULL
  AND approval.executed_at IS NULL
  AND approval.expires_at > @now_at::timestamptz
ON CONFLICT (case_id, tenant_id, store_id, outlet_id, upload_id) DO NOTHING
RETURNING *;

-- name: GetV2029ExactUploadSupportCaseBinding :one
SELECT binding.*
FROM upload_support_case_scope binding
JOIN v2029_upload_support_authority authority
  ON authority.case_id = binding.case_id
 AND authority.tenant_id = binding.tenant_id
 AND authority.store_id = binding.store_id
 AND authority.outlet_id = binding.outlet_id
 AND authority.upload_id = binding.upload_id
WHERE authority.case_id = @case_id::uuid
  AND authority.upload_id = @upload_id::uuid
  AND authority.binder_actor_id = @actor_id::uuid
  AND authority.consumed_bind_request_id = @two_person_request_id::uuid;

-- name: RevokeV2029UploadSupportCase :one
UPDATE upload_support_case_scope
SET status = 'revoked', revoked_at = @now_at::timestamptz, updated_at = @now_at::timestamptz,
    binding_version = binding_version + 1
WHERE case_id = @case_id::uuid
  AND upload_id = @upload_id::uuid
  AND binder_actor_id = @actor_id::uuid
  AND binding_version = @expected_binding_version
  AND status = 'active'
  AND expires_at > @now_at::timestamptz
RETURNING *;

-- name: ResolveV2029UploadSupportCase :one
SELECT authority.tenant_id::text AS tenant_id,
  authority.store_id::text AS store_id,
  authority.outlet_id::text AS outlet_id,
  authority.upload_id::text AS upload_id
FROM v2029_upload_support_authority authority
WHERE authority.case_id = @case_id::uuid
  AND authority.upload_id = @upload_id::uuid
  AND authority.binder_actor_id = @actor_id::uuid;

-- name: HasV2029RecoveryScopeLineage :one
SELECT EXISTS (
  SELECT 1
  FROM outlet
  WHERE tenant_id = @tenant_id::uuid
    AND store_id = @store_id::uuid
    AND outlet_id = @outlet_id::uuid
) AS exact_scope_present;

-- name: HasV2029RecoveryTargetLease :one
SELECT EXISTS (
  SELECT 1
  FROM upload_restore_lease
  WHERE tenant_id = @tenant_id::uuid
    AND store_id = @store_id::uuid
    AND outlet_id = @outlet_id::uuid
    AND source_maintenance_epoch = @source_maintenance_epoch::uuid
    AND manifest_sha256 = @manifest_sha256::bytea
    AND lease_id = @lease_id::uuid
    AND fencing_token = @fencing_token::bigint
    AND released_at IS NULL
    AND lease_expires_at > statement_timestamp()
) AS exact_lease_held;

-- name: ListV2029RecoveryInventory :many
WITH recovery_inventory AS (
  SELECT
    upload.upload_id::text AS upload_id,
    upload.kind::text AS kind,
    upload.state::text AS state,
    CASE
      WHEN upload.detected_content_type IS NULL THEN 'pending'
      ELSE 'finalized'
    END::text AS phase,
    ''::text AS variant_name,
    upload.storage_reference_envelope::bytea AS storage_reference_envelope,
    CASE
      WHEN upload.detected_content_type IS NULL THEN upload.declared_content_type
      ELSE upload.detected_content_type
    END::text AS content_type,
    COALESCE(upload.final_size_bytes, 0)::bigint AS size_bytes,
    COALESCE(encode(upload.content_sha256, 'hex'), '')::text AS sha256,
    ''::text AS public_reference,
    ''::text AS opaque_reference
  FROM upload_object upload
  WHERE upload.tenant_id = @tenant_id::uuid
    AND upload.store_id = @store_id::uuid
    AND upload.outlet_id = @outlet_id::uuid
    AND upload.state <> 'deleted'
    AND upload.deleted_at IS NULL

  UNION ALL

  SELECT
    variant.parent_upload_id::text AS upload_id,
    'product_image'::text AS kind,
    parent.state::text AS state,
    ''::text AS phase,
    variant.variant_name::text AS variant_name,
    variant.storage_reference_envelope::bytea AS storage_reference_envelope,
    ''::text AS content_type,
    0::bigint AS size_bytes,
    encode(variant.content_sha256, 'hex')::text AS sha256,
    variant.public_reference::text AS public_reference,
    variant.opaque_reference::text AS opaque_reference
  FROM product_image_variant variant
  JOIN upload_object parent
    ON parent.tenant_id = variant.tenant_id
   AND parent.store_id = variant.store_id
   AND parent.outlet_id = variant.outlet_id
   AND parent.upload_id = variant.parent_upload_id
  WHERE variant.tenant_id = @tenant_id::uuid
    AND variant.store_id = @store_id::uuid
    AND variant.outlet_id = @outlet_id::uuid
    AND parent.state <> 'deleted'
    AND parent.deleted_at IS NULL
)
SELECT upload_id, kind, state, phase, variant_name,
       storage_reference_envelope, content_type, size_bytes, sha256,
       public_reference, opaque_reference
FROM recovery_inventory
ORDER BY upload_id, variant_name;

-- name: GetV2029RecoveryIdempotencyForUpdate :one
SELECT request_hash::text AS request_hash,
       state::text AS state,
       COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8'), ''::bytea)::bytea AS checkpoint
FROM idempotency_record
WHERE tenant_id = @tenant_id::uuid
  AND scope = @scope::text
  AND key = @key::text
  AND expires_at > statement_timestamp()
FOR UPDATE;

-- name: CheckpointV2029RecoveryApply :one
UPDATE idempotency_record
SET response_body = convert_from(@checkpoint::bytea, 'UTF8')::jsonb,
    response_body_bytes = @checkpoint::bytea,
    updated_at = statement_timestamp()
WHERE tenant_id = @tenant_id::uuid
  AND scope = @scope::text
  AND key = @key::text
  AND request_hash = @request_hash::text
  AND state = 'in_progress'
RETURNING state::text;

-- name: CompleteV2029RecoveryApply :one
UPDATE idempotency_record
SET state = 'completed',
    response_status = 200,
    response_body = convert_from(@checkpoint::bytea, 'UTF8')::jsonb,
    response_body_bytes = @checkpoint::bytea,
    updated_at = statement_timestamp()
WHERE tenant_id = @tenant_id::uuid
  AND scope = @scope::text
  AND key = @key::text
  AND request_hash = @request_hash::text
  AND state = 'in_progress'
RETURNING state::text;

-- name: ResealV2029RecoveryUploadObject :one
UPDATE upload_object
SET storage_reference_envelope = @new_storage_reference_envelope::bytea,
    updated_at = statement_timestamp()
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND upload_id = @upload_id::uuid
  AND kind = @kind::text
  AND storage_reference_envelope = @old_storage_reference_envelope::bytea
  AND (
    (
      @phase::text = 'pending'
      AND detected_content_type IS NULL
      AND final_size_bytes IS NULL
      AND content_sha256 IS NULL
    )
    OR (
      @phase::text = 'finalized'
      AND detected_content_type IS NOT NULL
      AND final_size_bytes IS NOT NULL
      AND content_sha256 IS NOT NULL
    )
  )
RETURNING upload_id::text;

-- name: ResealV2029RecoveryProductImageVariant :one
UPDATE product_image_variant
SET storage_reference_envelope = @new_storage_reference_envelope::bytea
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND parent_upload_id = @upload_id::uuid
  AND variant_name = @variant_name::text
  AND content_sha256 = decode(@sha256::text, 'hex')
  AND public_reference = @public_reference::text
  AND opaque_reference = @opaque_reference::text
  AND storage_reference_envelope = @old_storage_reference_envelope::bytea
RETURNING parent_upload_id::text;
