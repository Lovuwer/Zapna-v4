-- name: CreateCatalogImportRun :one
INSERT INTO catalog_import_run (
  tenant_id, store_id, outlet_id, import_run_id, parse_run_id,
  parse_run_version, mapping_profile_id, mapping_profile_version,
  stock_mutation_mode, state, version, created_by_actor_id
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @import_run_id::uuid,
  @parse_run_id::uuid, @parse_run_version::bigint,
  sqlc.narg('mapping_profile_id')::uuid,
  sqlc.narg('mapping_profile_version')::bigint,
  @stock_mutation_mode::text, 'created', 1,
  @created_by_actor_id::text
)
RETURNING import_run_id, parse_run_id, state, version, created_at, updated_at;

-- name: LockActiveCatalogImportRunByParseGeneration :one
SELECT import_run_id, parse_run_id, parse_run_version, state, version
FROM catalog_import_run
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND parse_run_id = @parse_run_id::uuid
  AND parse_run_version = @parse_run_version::bigint
  AND state NOT IN ('applied', 'cancelled', 'superseded')
ORDER BY import_run_id
LIMIT 1
FOR UPDATE;

-- name: LockCatalogImportRun :one
SELECT import_run_id, parse_run_id, parse_run_version, mapping_profile_id,
       mapping_profile_version, stock_mutation_mode, state, version,
       preview_hash, approved_decision_set_hash, provenance_hash,
       identity_binding_set_hash, approved_by_actor_id, approved_at, applied_at
FROM catalog_import_run
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid
FOR UPDATE;

-- name: GetCatalogImportRun :one
SELECT import_run_id, parse_run_id, parse_run_version, mapping_profile_id,
       mapping_profile_version, stock_mutation_mode, state, version,
       preview_hash, approved_decision_set_hash, provenance_hash,
       identity_binding_set_hash,
       preview_summary_json, accepted_row_count, needs_review_row_count,
       rejected_row_count, duplicate_candidate_count, missing_price_count,
       missing_stock_count, suspicious_unit_count, price_above_mrp_count,
       unsafe_image_count, inactive_row_count, created_by_actor_id,
       approved_by_actor_id, approved_at, applied_at, created_at, updated_at
FROM catalog_import_run
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid;

-- name: TransitionCatalogImportRun :one
UPDATE catalog_import_run
SET state = @new_state::text,
    version=version+1,
    preview_hash=sqlc.narg('preview_hash')::text,
    approved_decision_set_hash=sqlc.narg('approved_decision_set_hash')::text,
    provenance_hash=sqlc.narg('provenance_hash')::text,
    identity_binding_set_hash = CASE
      WHEN @new_state::text IN ('created','validating','validation_failed','cancelled','superseded') THEN NULL
      WHEN sqlc.narg('identity_binding_set_hash')::text IS NOT NULL
        THEN sqlc.narg('identity_binding_set_hash')::text
      ELSE identity_binding_set_hash
    END,
    preview_summary_json=sqlc.narg('preview_summary_json')::jsonb,
    accepted_row_count = @accepted_row_count::integer,
    needs_review_row_count = @needs_review_row_count::integer,
    rejected_row_count = @rejected_row_count::integer,
    duplicate_candidate_count = @duplicate_candidate_count::integer,
    missing_price_count = @missing_price_count::integer,
    missing_stock_count = @missing_stock_count::integer,
    suspicious_unit_count = @suspicious_unit_count::integer,
    price_above_mrp_count = @price_above_mrp_count::integer,
    unsafe_image_count = @unsafe_image_count::integer,
    inactive_row_count = @inactive_row_count::integer,
    approved_by_actor_id=sqlc.narg('approved_by_actor_id')::text,
    approved_at=sqlc.narg('approved_at')::timestamptz,
    applied_at=sqlc.narg('applied_at')::timestamptz
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid
  AND version = @expected_version::bigint
RETURNING import_run_id, state, version, preview_hash,
          approved_decision_set_hash, provenance_hash,
          identity_binding_set_hash, updated_at;

-- name: ListCatalogImportPreviewRows :many
SELECT staged.staged_row_id, staged.source_sheet_name, staged.source_row_number,
       staged.normalized_values_json, staged.parser_errors_json, staged.row_hash,
       decision.decision_id, decision.decision, decision.normalized_approved_json,
       decision.validation_errors_json, decision.warnings_json,
       decision.observation_provenance_json, decision.observation_provenance_hash,
       decision.reviewed_by_actor_id, decision.row_version
FROM catalog_import_run run
JOIN stock_import_staged_row staged
  ON staged.tenant_id=run.tenant_id AND staged.store_id=run.store_id
 AND staged.outlet_id=run.outlet_id AND staged.parse_run_id=run.parse_run_id
LEFT JOIN catalog_import_row_decision decision
  ON decision.tenant_id=run.tenant_id AND decision.store_id=run.store_id
 AND decision.outlet_id=run.outlet_id AND decision.import_run_id=run.import_run_id
 AND decision.staged_row_id=staged.staged_row_id
WHERE run.tenant_id = @tenant_id::uuid AND run.store_id = @store_id::uuid
  AND run.outlet_id = @outlet_id::uuid AND run.import_run_id = @import_run_id::uuid
  AND staged.row_state IN ('staged', 'parser_error')
  AND (staged.source_sheet_name COLLATE "C", staged.source_row_number, staged.staged_row_id)
      > (@after_source_sheet_name::text, @after_source_row_number::integer,
         @after_staged_row_id::uuid)
ORDER BY staged.source_sheet_name COLLATE "C", staged.source_row_number, staged.staged_row_id
LIMIT @limit_count::integer;

-- name: UpsertCatalogImportRowDecision :one
INSERT INTO catalog_import_row_decision (
  tenant_id, store_id, outlet_id, import_run_id, parse_run_id, decision_id,
  staged_row_id, decision, normalized_approved_json, validation_errors_json,
  warnings_json, observation_provenance_json, observation_provenance_hash,
  reviewed_by_actor_id, row_version, row_hash, approved_row_hash
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @import_run_id::uuid,
  @parse_run_id::uuid, @decision_id::uuid, @staged_row_id::uuid, @decision::text,
  @normalized_approved_json::jsonb, @validation_errors_json::jsonb,
  @warnings_json::jsonb, @observation_provenance_json::jsonb,
  @observation_provenance_hash::text,
  sqlc.narg('reviewed_by_actor_id')::text, 1,
  @row_hash::text, sqlc.narg('approved_row_hash')::text
)
ON CONFLICT (tenant_id, store_id, outlet_id, import_run_id, staged_row_id)
DO UPDATE SET
  decision=EXCLUDED.decision,
  normalized_approved_json=EXCLUDED.normalized_approved_json,
  validation_errors_json=EXCLUDED.validation_errors_json,
  warnings_json=EXCLUDED.warnings_json,
  observation_provenance_json=EXCLUDED.observation_provenance_json,
  observation_provenance_hash=EXCLUDED.observation_provenance_hash,
  reviewed_by_actor_id=EXCLUDED.reviewed_by_actor_id,
  row_version=catalog_import_row_decision.row_version+1,
  row_hash=EXCLUDED.row_hash,
  approved_row_hash=EXCLUDED.approved_row_hash,
  updated_at=statement_timestamp()
WHERE catalog_import_row_decision.row_version = @expected_row_version::bigint
  AND EXISTS (
    SELECT 1 FROM catalog_import_run run
    WHERE run.tenant_id=EXCLUDED.tenant_id AND run.store_id=EXCLUDED.store_id
      AND run.outlet_id=EXCLUDED.outlet_id AND run.import_run_id=EXCLUDED.import_run_id
      AND run.state IN ('preview_ready','review_in_progress')
  )
RETURNING decision_id, staged_row_id, decision, row_version, row_hash, updated_at;

-- name: DeleteUnapprovedCatalogImportDecisions :execrows
DELETE FROM catalog_import_row_decision decision
WHERE decision.tenant_id = @tenant_id::uuid
  AND decision.store_id = @store_id::uuid
  AND decision.outlet_id = @outlet_id::uuid
  AND decision.import_run_id = @import_run_id::uuid
  AND EXISTS (
    SELECT 1
    FROM catalog_import_run run
    WHERE run.tenant_id=decision.tenant_id AND run.store_id=decision.store_id
      AND run.outlet_id=decision.outlet_id AND run.import_run_id=decision.import_run_id
      AND run.state IN ('preview_ready','review_in_progress')
  )
  AND NOT EXISTS (
    SELECT 1
    FROM catalog_publish_approval_evidence evidence
    WHERE evidence.tenant_id=decision.tenant_id AND evidence.store_id=decision.store_id
      AND evidence.outlet_id=decision.outlet_id
      AND evidence.source_import_run_id=decision.import_run_id
      AND evidence.state='approved'
  );

-- name: LockCatalogImportApprovalAndPendingApply :one
WITH input AS (
  SELECT sqlc.arg('tenant_id')::uuid AS tenant_id,
         sqlc.arg('store_id')::uuid AS store_id,
         sqlc.arg('outlet_id')::uuid AS outlet_id,
         sqlc.arg('import_run_id')::uuid AS import_run_id
),
locked_run AS MATERIALIZED (
  SELECT run.tenant_id, run.store_id, run.outlet_id, run.import_run_id,
         run.version, run.state, run.preview_hash,
         run.approved_decision_set_hash, run.provenance_hash,
         run.identity_binding_set_hash,
         run.approved_by_actor_id, run.approved_at
  FROM catalog_import_run run
  JOIN input ON run.tenant_id=input.tenant_id AND run.store_id=input.store_id
    AND run.outlet_id=input.outlet_id AND run.import_run_id=input.import_run_id
  FOR UPDATE OF run
),
locked_approval AS MATERIALIZED (
  SELECT evidence.approved_evidence_ref, evidence.approved_evidence_hash,
         evidence.approved_rows_hash, evidence.approved_by_actor_id,
         evidence.approved_at, evidence.approved_row_count,
         evidence.v2_025_import_run_version, evidence.v2_025_preview_hash,
         evidence.v2_025_approved_decision_set_hash,
         evidence.v2_025_provenance_hash, evidence.v2_025_apply_ledger_id,
         evidence.v2_025_identity_contract_version,
         evidence.v2_025_identity_binding_set_hash
  FROM catalog_publish_approval_evidence evidence
  JOIN locked_run run
    ON evidence.tenant_id=run.tenant_id AND evidence.store_id=run.store_id
   AND evidence.outlet_id=run.outlet_id
   AND evidence.source_import_run_id=run.import_run_id
  WHERE evidence.v2_025_apply_ledger_id IS NOT NULL
    AND evidence.state='approved'
  FOR UPDATE OF evidence
),
locked_apply AS MATERIALIZED (
  SELECT ledger.apply_ledger_id, ledger.apply_state, ledger.version,
         ledger.import_run_version, ledger.attempt_fence_digest, ledger.identity_contract_version,
         ledger.approved_identity_binding_set_hash, ledger.applied_by_actor_id,
         ledger.catalog_publish_ledger_id, ledger.catalog_publish_input_hash
  FROM catalog_apply_ledger ledger
  JOIN locked_run run
    ON ledger.tenant_id=run.tenant_id AND ledger.store_id=run.store_id
   AND ledger.outlet_id=run.outlet_id AND ledger.import_run_id=run.import_run_id
  LEFT JOIN locked_approval approval ON true
  WHERE ledger.apply_state='pending'
    AND (
      approval.v2_025_apply_ledger_id IS NULL
      OR ledger.apply_ledger_id=approval.v2_025_apply_ledger_id
    )
  FOR UPDATE OF ledger
)
SELECT run.import_run_id, run.version AS import_run_version, run.state,
       run.preview_hash, run.approved_decision_set_hash, run.provenance_hash,
       run.identity_binding_set_hash,
       run.approved_by_actor_id, run.approved_at,
       COALESCE(approval.approved_evidence_ref, '') AS approved_evidence_ref,
       COALESCE(approval.approved_evidence_hash, '') AS approved_evidence_hash,
       COALESCE(approval.approved_rows_hash, '') AS approved_rows_hash,
       COALESCE(approval.approved_by_actor_id, '') AS evidence_approved_by_actor_id,
       COALESCE(approval.approved_at, '-infinity'::timestamptz) AS evidence_approved_at,
       COALESCE(approval.approved_row_count, 0)::integer AS evidence_approved_row_count,
       COALESCE(approval.v2_025_import_run_version, 0)::bigint AS evidence_import_run_version,
       COALESCE(approval.v2_025_preview_hash, '') AS evidence_preview_hash,
       COALESCE(approval.v2_025_approved_decision_set_hash, '') AS evidence_decision_set_hash,
       COALESCE(approval.v2_025_provenance_hash, '') AS evidence_provenance_hash,
       approval.v2_025_identity_contract_version AS evidence_identity_contract_version,
       approval.v2_025_identity_binding_set_hash AS evidence_identity_binding_set_hash,
       approval.v2_025_apply_ledger_id AS evidence_apply_ledger_id,
       apply.apply_ledger_id, COALESCE(apply.import_run_version, 0)::bigint AS apply_import_run_version,
       COALESCE(apply.apply_state, '') AS apply_state,
       COALESCE(apply.version, 0)::bigint AS apply_version,
       COALESCE(apply.attempt_fence_digest, '') AS attempt_fence_digest,
       apply.identity_contract_version AS apply_identity_contract_version,
       apply.approved_identity_binding_set_hash AS apply_identity_binding_set_hash,
       COALESCE(apply.applied_by_actor_id, '') AS apply_applied_by_actor_id,
       apply.catalog_publish_ledger_id,
       COALESCE(apply.catalog_publish_input_hash, '') AS catalog_publish_input_hash
FROM locked_run run
LEFT JOIN locked_approval approval ON true
LEFT JOIN locked_apply apply ON true;

-- name: InsertCatalogImportApprovalEvidence :one
INSERT INTO catalog_publish_approval_evidence (
  tenant_id, store_id, outlet_id, source_import_run_id, approved_evidence_ref,
  approved_evidence_hash, approved_rows_hash, approved_by_actor_id, approved_at,
  approved_row_count, state, v2_025_import_run_version, v2_025_preview_hash,
  v2_025_approved_decision_set_hash, v2_025_provenance_hash,
  v2_025_apply_ledger_id, v2_025_identity_contract_version,
  v2_025_identity_binding_set_hash
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @import_run_id::uuid,
  @approved_evidence_ref::text, @approved_evidence_hash::text,
  @approved_rows_hash::text, @approved_by_actor_id::text, @approved_at::timestamptz,
  @approved_row_count::integer, 'approved', @import_run_version::bigint,
  @preview_hash::text, @approved_decision_set_hash::text, @provenance_hash::text,
  @apply_ledger_id::uuid, @identity_contract_version::smallint,
  @identity_binding_set_hash::text
)
RETURNING approved_evidence_ref, state, created_at;

-- name: RevokeCatalogImportApprovalEvidence :one
UPDATE catalog_publish_approval_evidence
SET state='revoked'
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND source_import_run_id = @import_run_id::uuid
  AND approved_evidence_ref = @approved_evidence_ref::text AND state='approved'
  AND v2_025_apply_ledger_id = @apply_ledger_id::uuid
RETURNING approved_evidence_ref, state;

-- name: SupersedeCatalogImportApprovalEvidence :one
UPDATE catalog_publish_approval_evidence
SET state='superseded'
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND source_import_run_id = @import_run_id::uuid
  AND approved_evidence_ref = @approved_evidence_ref::text AND state='approved'
  AND v2_025_apply_ledger_id = @apply_ledger_id::uuid
RETURNING approved_evidence_ref, state;

-- name: RevokeCatalogApplyLedgerForApproval :one
UPDATE catalog_apply_ledger
SET apply_state='approval_revoked', version=version+1
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid
  AND apply_ledger_id = @apply_ledger_id::uuid
  AND apply_state='pending' AND version=sqlc.arg('expected_version')::bigint
  AND identity_contract_version=1
  AND approved_identity_binding_set_hash=sqlc.arg('identity_binding_set_hash')::text
RETURNING apply_ledger_id, apply_state, version;

-- name: ReopenRevokedCatalogIdentityBindingsForReview :exec
SELECT public.reopen_revoked_catalog_identity_bindings_for_review_v1(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @import_run_id::uuid,
  @expected_run_version::bigint, @decision_id::uuid,
  @expected_decision_version::bigint, @expected_binding_set_hash::text,
  @request_id::uuid
);

-- name: LockCatalogIdentityBindingContext :one
SELECT run.import_run_id, run.parse_run_id, run.version AS run_version,
       run.identity_binding_set_hash,
       run.state AS run_state, decision.decision_id,
       decision.staged_row_id, decision.row_version AS decision_version,
       decision.approved_row_hash, decision.decision
FROM catalog_import_run run
JOIN catalog_import_row_decision decision
  ON decision.tenant_id=run.tenant_id AND decision.store_id=run.store_id
 AND decision.outlet_id=run.outlet_id AND decision.import_run_id=run.import_run_id
WHERE run.tenant_id = @tenant_id::uuid AND run.store_id = @store_id::uuid
  AND run.outlet_id = @outlet_id::uuid AND run.import_run_id = @import_run_id::uuid
  AND decision.decision_id = @decision_id::uuid
FOR UPDATE OF run, decision;

-- name: LockCatalogIdentityBindingForDecision :one
SELECT binding_id, import_run_id, parse_run_id, decision_id, staged_row_id,
  decision_version, approved_row_hash, category_disposition, product_disposition,
  listing_disposition, stock_disposition, category_id, product_id, listing_id, stock_id,
  category_expected_state_hash, product_expected_state_hash,
  listing_expected_state_hash, stock_expected_state_hash,
  category_expected_version, product_expected_version, listing_expected_version,
  stock_expected_version, category_rename_intent, product_rename_intent,
  category_approved_name, product_approved_name, listing_product_id,
  listing_category_id, stock_listing_id, resolver_version, binding_hash,
  binding_version, binding_state, frozen_at
FROM public.lock_catalog_identity_binding_for_decision_v1(
  @tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@import_run_id::uuid,@decision_id::uuid
);

-- name: LockCatalogIdentityAllocationsForBinding :many
SELECT allocation_id, entity_kind, import_run_id, decision_id, binding_id,
  binding_hash, binding_version, lifecycle
FROM public.lock_catalog_identity_allocations_v1(
  @tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@binding_id::uuid
);

-- name: LockCatalogImportDecisionByStagedRow :one
SELECT decision_id, staged_row_id, row_version, decision, row_hash
FROM catalog_import_row_decision
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid
  AND staged_row_id = @staged_row_id::uuid
FOR UPDATE;

-- name: ListCatalogImportDecisionCoordinates :many
SELECT decision.decision_id,
       decision.import_run_id,
       decision.staged_row_id,
       decision.parse_run_id,
       run.parse_run_id AS run_parse_run_id,
       staged.parse_run_id AS staged_parse_run_id
FROM public.catalog_import_row_decision AS decision
LEFT JOIN public.catalog_import_run AS run
  ON run.tenant_id = decision.tenant_id
 AND run.store_id = decision.store_id
 AND run.outlet_id = decision.outlet_id
 AND run.import_run_id = decision.import_run_id
LEFT JOIN public.stock_import_staged_row AS staged
  ON staged.tenant_id = decision.tenant_id
 AND staged.store_id = decision.store_id
 AND staged.outlet_id = decision.outlet_id
 AND staged.parse_run_id = decision.parse_run_id
 AND staged.staged_row_id = decision.staged_row_id
WHERE decision.tenant_id = @tenant_id::uuid
  AND decision.store_id = @store_id::uuid
  AND decision.outlet_id = @outlet_id::uuid
  AND decision.decision_id = @decision_id::uuid
ORDER BY decision.import_run_id, decision.staged_row_id;

-- name: ListCatalogImportRowActionCoordinates :many
SELECT decision.decision_id,
       decision.import_run_id,
       decision.staged_row_id,
       decision.parse_run_id,
       run.parse_run_id AS run_parse_run_id,
       staged.parse_run_id AS staged_parse_run_id,
       run.version AS run_version,
       decision.row_version AS decision_version
FROM public.catalog_import_row_decision AS decision
LEFT JOIN public.catalog_import_run AS run
  ON run.tenant_id = decision.tenant_id
 AND run.store_id = decision.store_id
 AND run.outlet_id = decision.outlet_id
 AND run.import_run_id = decision.import_run_id
LEFT JOIN public.stock_import_staged_row AS staged
  ON staged.tenant_id = decision.tenant_id
 AND staged.store_id = decision.store_id
 AND staged.outlet_id = decision.outlet_id
 AND staged.parse_run_id = decision.parse_run_id
 AND staged.staged_row_id = decision.staged_row_id
WHERE decision.tenant_id = @tenant_id::uuid
  AND decision.store_id = @store_id::uuid
  AND decision.outlet_id = @outlet_id::uuid
  AND decision.import_run_id = @import_run_id::uuid
  AND decision.staged_row_id = @staged_row_id::uuid
ORDER BY decision.decision_id;

-- name: InsertCatalogIdentityBinding :one
SELECT binding_id, import_run_id, parse_run_id, decision_id, staged_row_id,
  decision_version, approved_row_hash, category_disposition, product_disposition,
  listing_disposition, stock_disposition, category_id, product_id, listing_id, stock_id,
  category_expected_state_hash, product_expected_state_hash,
  listing_expected_state_hash, stock_expected_state_hash,
  category_expected_version, product_expected_version, listing_expected_version,
  stock_expected_version, category_rename_intent, product_rename_intent,
  category_approved_name, product_approved_name, listing_product_id,
  listing_category_id, stock_listing_id, resolver_version, binding_hash,
  binding_version, binding_state, frozen_at
FROM public.bind_catalog_identity_v1(
  @attempt_id::uuid,@tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,
  @import_run_id::uuid,@parse_run_id::uuid,@decision_id::uuid,@staged_row_id::uuid,
  @binding_id::uuid,@decision_version::bigint,@approved_row_hash::text,
  @category_disposition::text,@product_disposition::text,
  @listing_disposition::text,@stock_disposition::text,
  @category_id::uuid,@product_id::uuid,@listing_id::uuid,@stock_id::uuid,
  @category_expected_state_hash::text,@product_expected_state_hash::text,
  @listing_expected_state_hash::text,@stock_expected_state_hash::text,
  @category_expected_version::bigint,@product_expected_version::bigint,
  @listing_expected_version::bigint,@stock_expected_version::bigint,
  @category_rename_intent::text,@product_rename_intent::text,
  sqlc.narg('category_approved_name')::text,sqlc.narg('product_approved_name')::text,
  @listing_product_id::uuid,@listing_category_id::uuid,@stock_listing_id::uuid,
  @resolver_version::text,@binding_hash::text,@binding_version::bigint,
  @binding_state::text,sqlc.narg('frozen_at')::timestamptz
);

-- name: InsertCatalogIdentityAllocation :one
SELECT reserve_catalog_identity_allocation_v1
FROM public.reserve_catalog_identity_allocation_v1(
  @attempt_id::uuid,@tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@allocation_id::uuid,
  @entity_kind::text, @import_run_id::uuid, @decision_id::uuid, @binding_id::uuid,
  @binding_hash::text, @binding_version::bigint
);

-- name: DormantCatalogIdentityAllocation :one
SELECT public.dormant_catalog_identity_allocation_v1(
  @attempt_id::uuid,@tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@allocation_id::uuid,
  @entity_kind::text,@import_run_id::uuid,@decision_id::uuid,@binding_id::uuid,
  @binding_hash::text,@binding_version::bigint
);

-- name: ReactivateCatalogIdentityAllocation :one
SELECT public.reactivate_catalog_identity_allocation_v1(
  @attempt_id::uuid,@tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@allocation_id::uuid,
  @entity_kind::text,@import_run_id::uuid,@decision_id::uuid,@binding_id::uuid,
  @binding_hash::text,@binding_version::bigint,@previous_binding_version::bigint
);

-- name: DeactivateCatalogIdentityBindingForDecision :one
SELECT public.deactivate_catalog_identity_binding_v1(
  @attempt_id::uuid,@tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,
  @import_run_id::uuid,@decision_id::uuid,@binding_version::bigint
);

-- name: RefreshCatalogIdentityAllocationFactsForBinding :one
SELECT public.refresh_catalog_identity_allocations_v1(
  @attempt_id::uuid,@tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,
  @binding_id::uuid,@binding_hash::text,@binding_version::bigint
);

-- name: ListCatalogIdentityBindingsForRun :many
SELECT binding_id, import_run_id, parse_run_id, decision_id, staged_row_id,
  decision_version, approved_row_hash, category_disposition, product_disposition,
  listing_disposition, stock_disposition, category_id, product_id, listing_id, stock_id,
  category_expected_state_hash, product_expected_state_hash,
  listing_expected_state_hash, stock_expected_state_hash,
  category_expected_version, product_expected_version, listing_expected_version,
  stock_expected_version, category_rename_intent, product_rename_intent,
  category_approved_name, product_approved_name, listing_product_id,
  listing_category_id, stock_listing_id, resolver_version, binding_hash,
  binding_version, binding_state, frozen_at
FROM catalog_import_identity_binding
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid
  AND binding_state IN ('active','frozen')
ORDER BY staged_row_id, decision_id, binding_id;

-- name: LockCatalogIdentityBindingSetForRun :many
SELECT binding_id, import_run_id, parse_run_id, decision_id, staged_row_id,
  decision_version, approved_row_hash, category_disposition, product_disposition,
  listing_disposition, stock_disposition, category_id, product_id, listing_id, stock_id,
  category_expected_state_hash, product_expected_state_hash,
  listing_expected_state_hash, stock_expected_state_hash,
  category_expected_version, product_expected_version, listing_expected_version,
  stock_expected_version, category_rename_intent, product_rename_intent,
  category_approved_name, product_approved_name, listing_product_id,
  listing_category_id, stock_listing_id, resolver_version, binding_hash,
  binding_version, binding_state, frozen_at
FROM public.lock_catalog_identity_binding_set_v1(
  @tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@import_run_id::uuid,
  ARRAY['active','frozen']::text[]
);

-- name: UpdateCatalogImportIdentityBindingSetHash :one
UPDATE catalog_import_run
SET identity_binding_set_hash = @identity_binding_set_hash::text,
    version=version+1, updated_at=statement_timestamp()
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND import_run_id = @import_run_id::uuid
  AND version = @expected_version::bigint
RETURNING import_run_id, state, version, identity_binding_set_hash;

-- name: LockCatalogIdentityBindingSetForApproval :many
SELECT binding_id, import_run_id, parse_run_id, decision_id, staged_row_id,
  decision_version, approved_row_hash, category_disposition, product_disposition,
  listing_disposition, stock_disposition, category_id, product_id, listing_id, stock_id,
  category_expected_state_hash, product_expected_state_hash,
  listing_expected_state_hash, stock_expected_state_hash,
  category_expected_version, product_expected_version, listing_expected_version,
  stock_expected_version, category_rename_intent, product_rename_intent,
  category_approved_name, product_approved_name, listing_product_id,
  listing_category_id, stock_listing_id, resolver_version, binding_hash,
  binding_version, binding_state, frozen_at
FROM public.lock_catalog_identity_binding_set_for_approval_v1(
  @tenant_id::uuid,@store_id::uuid,@outlet_id::uuid,@import_run_id::uuid
);

-- name: CreateCatalogApplyLedger :one
INSERT INTO catalog_apply_ledger (
  tenant_id, store_id, outlet_id, apply_ledger_id, import_run_id,
  import_run_version, apply_state, approved_preview_hash,
  approved_decision_set_hash, approved_provenance_hash, approved_row_count,
  source_observed_at, source_observed_at_provenance, source_observation_digest,
  applied_by_actor_id, approved_by_actor_id, attempt_fence_digest,
  identity_contract_version, approved_identity_binding_set_hash
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @apply_ledger_id::uuid,
  @import_run_id::uuid, @import_run_version::bigint, 'pending',
  @approved_preview_hash::text, @approved_decision_set_hash::text,
  @approved_provenance_hash::text, @approved_row_count::integer,
  sqlc.narg('source_observed_at')::timestamptz,
  @source_observed_at_provenance::jsonb,
  @source_observation_digest::text, @applied_by_actor_id::text,
  @approved_by_actor_id::text, @attempt_fence_digest::text,
  @identity_contract_version::smallint, @identity_binding_set_hash::text
)
RETURNING apply_ledger_id, import_run_id, apply_state, version, created_at;

-- name: ListCatalogImportApprovedRows :many
SELECT decision.decision_id, decision.staged_row_id, decision.decision,
       decision.normalized_approved_json, decision.observation_provenance_json,
       decision.observation_provenance_hash, decision.row_version,
       decision.row_hash, run.preview_hash, run.approved_decision_set_hash,
       run.provenance_hash
FROM catalog_import_row_decision decision
JOIN catalog_import_run run
  ON run.tenant_id=decision.tenant_id AND run.store_id=decision.store_id
 AND run.outlet_id=decision.outlet_id AND run.import_run_id=decision.import_run_id
WHERE decision.tenant_id = @tenant_id::uuid AND decision.store_id = @store_id::uuid
  AND decision.outlet_id = @outlet_id::uuid
  AND decision.import_run_id = @import_run_id::uuid
  AND run.state IN ('approved','applying')
  AND decision.decision IN ('accept','edit_accept')
ORDER BY decision.staged_row_id, decision.decision_id;

-- name: InsertCatalogApplyPublishReceipt :one
INSERT INTO catalog_publish_ledger (
  tenant_id, store_id, outlet_id, publish_ledger_id, source_import_run_id,
  actor_id, approved_by_actor_id, approved_at, classification,
  before_hash, after_hash, approved_row_count, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, listing_fanout_updated_count,
  stock_created_count, stock_updated_count, idempotency_key_hash,
  apply_ledger_id, created_at
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @publish_ledger_id::uuid,
  @import_run_id::uuid, @actor_id::text, @approved_by_actor_id::text,
  @approved_at::timestamptz, 'applied', @before_hash::text, @after_hash::text,
  @approved_row_count::integer, @category_row_count::integer,
  @product_row_count::integer, @listing_row_count::integer,
  @stock_row_count::integer, @category_created_count::integer,
  @category_updated_count::integer, @product_created_count::integer,
  @product_updated_count::integer, @listing_created_count::integer,
  @listing_updated_count::integer, @listing_fanout_updated_count::integer,
  @stock_created_count::integer, @stock_updated_count::integer,
  @idempotency_key_hash::text, @apply_ledger_id::uuid, statement_timestamp()
)
RETURNING publish_ledger_id, source_import_run_id, classification,
          before_hash, after_hash, approved_row_count, apply_ledger_id, created_at;

-- name: LinkCatalogApplyOutcome :one
UPDATE catalog_apply_ledger
SET apply_state='applied', version=version+1,
    created_product_count = @created_product_count::integer,
    updated_listing_count = @updated_listing_count::integer,
    updated_stock_count = @updated_stock_count::integer,
    stock_rebase_exception_count = @stock_rebase_exception_count::integer,
    before_hash = @before_hash::text, after_hash = @after_hash::text,
    catalog_publish_ledger_id = @catalog_publish_ledger_id::uuid,
    catalog_publish_input_hash = @catalog_publish_input_hash::text,
    applied_at = @applied_at::timestamptz
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND apply_ledger_id = @apply_ledger_id::uuid
  AND import_run_id = @import_run_id::uuid AND apply_state='pending'
  AND version = @expected_version::bigint
RETURNING apply_ledger_id, apply_state, version, before_hash, after_hash, applied_at;

-- name: GetCatalogApplyOutcome :one
SELECT apply.apply_ledger_id, apply.import_run_id, apply.apply_state, apply.version,
       apply.approved_preview_hash, apply.approved_decision_set_hash,
       apply.approved_provenance_hash, apply.approved_row_count,
       apply.created_product_count, apply.updated_listing_count,
       apply.updated_stock_count, apply.stock_rebase_exception_count,
       apply.before_hash, apply.after_hash, apply.applied_at,
       apply.catalog_publish_ledger_id, apply.catalog_publish_input_hash,
       receipt.publish_ledger_id, receipt.classification
FROM catalog_apply_ledger apply
LEFT JOIN catalog_publish_ledger receipt
  ON receipt.tenant_id=apply.tenant_id AND receipt.store_id=apply.store_id
 AND receipt.outlet_id=apply.outlet_id AND receipt.apply_ledger_id=apply.apply_ledger_id
WHERE apply.tenant_id = @tenant_id::uuid AND apply.store_id = @store_id::uuid
  AND apply.outlet_id = @outlet_id::uuid AND apply.apply_ledger_id = @apply_ledger_id::uuid;

-- name: ReadCatalogImportApplyOutcome :one
WITH scoped_run AS (
  SELECT run.import_run_id, run.state, run.version
  FROM catalog_import_run run
  WHERE run.tenant_id=sqlc.arg(tenant_id)::uuid
    AND run.store_id=sqlc.arg(store_id)::uuid
    AND run.outlet_id=sqlc.arg(outlet_id)::uuid
    AND run.import_run_id=sqlc.arg(import_run_id)::uuid
),
evidence_candidates AS (
  SELECT evidence.approved_evidence_ref, evidence.approved_rows_hash,
         evidence.v2_025_apply_ledger_id, evidence.created_at,
         row_number() OVER (
           ORDER BY evidence.created_at DESC, evidence.approved_evidence_ref DESC
         ) AS revoked_rank
  FROM catalog_publish_approval_evidence evidence
  JOIN scoped_run run ON true
  WHERE evidence.tenant_id=sqlc.arg(tenant_id)::uuid
    AND evidence.store_id=sqlc.arg(store_id)::uuid
    AND evidence.outlet_id=sqlc.arg(outlet_id)::uuid
    AND evidence.source_import_run_id=sqlc.arg(import_run_id)::uuid
    AND evidence.v2_025_apply_ledger_id IS NOT NULL
    AND (
      (run.state IN ('approved','applying','applied','apply_failed','repair_required')
        AND evidence.state='approved')
      OR (run.state='approval_revoked' AND evidence.state='revoked')
    )
),
selected_evidence AS (
  SELECT candidate.approved_evidence_ref, candidate.approved_rows_hash,
         candidate.v2_025_apply_ledger_id
  FROM evidence_candidates candidate
  JOIN scoped_run run ON true
  WHERE run.state <> 'approval_revoked' OR candidate.revoked_rank=1
),
evidence_stats AS (
  SELECT count(*)::bigint AS selected_evidence_count,
         min(approved_evidence_ref)::text AS selected_evidence_ref
  FROM selected_evidence
),
selected_evidence_row AS (
  SELECT evidence.approved_evidence_ref, evidence.approved_rows_hash,
         evidence.v2_025_apply_ledger_id
  FROM selected_evidence evidence
  JOIN evidence_stats stats
    ON stats.selected_evidence_ref=evidence.approved_evidence_ref
),
selected_apply_all AS (
  SELECT apply.apply_ledger_id, apply.apply_state, apply.version,
         apply.approved_row_count, apply.created_product_count,
         apply.updated_listing_count, apply.updated_stock_count,
         apply.stock_rebase_exception_count,
         apply.approved_identity_binding_set_hash,
         apply.catalog_publish_input_hash, apply.before_hash, apply.after_hash,
         apply.catalog_publish_ledger_id
  FROM selected_evidence evidence
  JOIN catalog_apply_ledger apply
    ON apply.tenant_id=sqlc.arg(tenant_id)::uuid
   AND apply.store_id=sqlc.arg(store_id)::uuid
   AND apply.outlet_id=sqlc.arg(outlet_id)::uuid
   AND apply.import_run_id=sqlc.arg(import_run_id)::uuid
   AND apply.apply_ledger_id=evidence.v2_025_apply_ledger_id
),
apply_stats AS (
  SELECT count(DISTINCT apply_ledger_id)::bigint AS selected_apply_ledger_count
  FROM selected_apply_all
),
selected_apply_row AS (
  SELECT apply.apply_ledger_id, apply.apply_state, apply.version,
         apply.approved_row_count, apply.created_product_count,
         apply.updated_listing_count, apply.updated_stock_count,
         apply.stock_rebase_exception_count,
         apply.approved_identity_binding_set_hash,
         apply.catalog_publish_input_hash, apply.before_hash, apply.after_hash,
         apply.catalog_publish_ledger_id
  FROM selected_evidence_row evidence
  JOIN catalog_apply_ledger apply
    ON apply.tenant_id=sqlc.arg(tenant_id)::uuid
   AND apply.store_id=sqlc.arg(store_id)::uuid
   AND apply.outlet_id=sqlc.arg(outlet_id)::uuid
   AND apply.import_run_id=sqlc.arg(import_run_id)::uuid
   AND apply.apply_ledger_id=evidence.v2_025_apply_ledger_id
),
linked_receipt_all AS (
  SELECT receipt.publish_ledger_id, receipt.apply_ledger_id,
         receipt.source_import_run_id, receipt.classification,
         receipt.identity_binding_set_hash, receipt.catalog_publish_input_hash,
         receipt.before_hash, receipt.after_hash, receipt.approved_row_count,
         receipt.product_created_count, receipt.listing_updated_count,
         receipt.listing_fanout_updated_count, receipt.stock_created_count,
         receipt.stock_updated_count, receipt.listing_row_count,
         receipt.stock_row_count
  FROM selected_apply_all apply
  JOIN catalog_publish_ledger receipt
    ON receipt.tenant_id=sqlc.arg(tenant_id)::uuid
   AND receipt.store_id=sqlc.arg(store_id)::uuid
   AND receipt.outlet_id=sqlc.arg(outlet_id)::uuid
   AND receipt.source_import_run_id=sqlc.arg(import_run_id)::uuid
   AND receipt.apply_ledger_id=apply.apply_ledger_id
),
receipt_stats AS (
  SELECT count(DISTINCT publish_ledger_id)::bigint AS linked_receipt_count,
         min(publish_ledger_id::text)::uuid AS selected_publish_ledger_id
  FROM linked_receipt_all
),
selected_receipt_row AS (
  SELECT receipt.publish_ledger_id, receipt.apply_ledger_id,
         receipt.source_import_run_id, receipt.classification,
         receipt.identity_binding_set_hash, receipt.catalog_publish_input_hash,
         receipt.before_hash, receipt.after_hash, receipt.approved_row_count,
         receipt.product_created_count, receipt.listing_updated_count,
         receipt.listing_fanout_updated_count, receipt.stock_created_count,
         receipt.stock_updated_count, receipt.listing_row_count,
         receipt.stock_row_count
  FROM linked_receipt_all receipt
  JOIN receipt_stats stats
    ON receipt.publish_ledger_id=stats.selected_publish_ledger_id
)
SELECT
  run.import_run_id,
  run.state AS import_run_state,
  run.version AS import_run_version,
  evidence_stats.selected_evidence_count,
  apply_stats.selected_apply_ledger_count,
  receipt_stats.linked_receipt_count,
  apply.apply_ledger_id,
  apply.apply_state,
  apply.version AS apply_ledger_version,
  apply.approved_row_count,
  apply.created_product_count,
  apply.updated_listing_count,
  apply.updated_stock_count,
  apply.stock_rebase_exception_count,
  apply.approved_identity_binding_set_hash AS identity_binding_set_hash,
  evidence.approved_rows_hash AS catalog_publish_rows_hash,
  apply.catalog_publish_input_hash,
  apply.before_hash AS apply_before_hash,
  apply.after_hash AS apply_after_hash,
  apply.catalog_publish_ledger_id,
  receipt.publish_ledger_id AS receipt_publish_ledger_id,
  receipt.apply_ledger_id AS receipt_apply_ledger_id,
  receipt.source_import_run_id AS receipt_source_import_run_id,
  receipt.classification AS receipt_classification,
  receipt.identity_binding_set_hash AS receipt_identity_binding_set_hash,
  receipt.catalog_publish_input_hash AS receipt_catalog_publish_input_hash,
  receipt.before_hash AS receipt_before_hash,
  receipt.after_hash AS receipt_after_hash,
  receipt.approved_row_count AS receipt_approved_row_count,
  receipt.product_created_count AS receipt_product_created_count,
  receipt.listing_updated_count AS receipt_listing_updated_count,
  receipt.listing_fanout_updated_count AS receipt_listing_fanout_updated_count,
  receipt.stock_created_count AS receipt_stock_created_count,
  receipt.stock_updated_count AS receipt_stock_updated_count,
  receipt.listing_row_count AS receipt_listing_row_count,
  receipt.stock_row_count AS receipt_stock_row_count
FROM scoped_run run
CROSS JOIN evidence_stats
CROSS JOIN apply_stats
CROSS JOIN receipt_stats
LEFT JOIN selected_evidence_row evidence ON true
LEFT JOIN selected_apply_row apply ON true
LEFT JOIN selected_receipt_row receipt ON true;

-- name: ReadCatalogImportActionCoordinates :one
-- This is a read-only, explicit projection.  It follows the immutable
-- approval-evidence -> apply-ledger lineage and aggregates every candidate so
-- the product decoder can reject duplicates instead of choosing a first row.
WITH scoped_run AS (
  SELECT run.import_run_id, run.state, run.version, run.preview_hash,
         run.approved_decision_set_hash, run.provenance_hash,
         run.identity_binding_set_hash, run.approved_by_actor_id,
         run.approved_at, run.applied_at
  FROM catalog_import_run run
  WHERE run.tenant_id=sqlc.arg(tenant_id)::uuid
    AND run.store_id=sqlc.arg(store_id)::uuid
    AND run.outlet_id=sqlc.arg(outlet_id)::uuid
    AND run.import_run_id=sqlc.arg(import_run_id)::uuid
),
evidence_candidates AS (
  SELECT evidence.approved_evidence_ref,
         evidence.approved_evidence_hash,
         evidence.approved_rows_hash,
         evidence.approved_by_actor_id,
         evidence.approved_at,
         evidence.v2_025_import_run_version,
         evidence.v2_025_preview_hash,
         evidence.v2_025_approved_decision_set_hash,
         evidence.v2_025_provenance_hash,
         evidence.v2_025_identity_binding_set_hash,
         evidence.v2_025_identity_contract_version,
         evidence.v2_025_apply_ledger_id,
         evidence.state,
         evidence.created_at,
         row_number() OVER (
           ORDER BY evidence.created_at DESC, evidence.approved_evidence_ref DESC
         ) AS revoked_rank
  FROM catalog_publish_approval_evidence evidence
  JOIN scoped_run run ON true
  WHERE evidence.tenant_id=sqlc.arg(tenant_id)::uuid
    AND evidence.store_id=sqlc.arg(store_id)::uuid
    AND evidence.outlet_id=sqlc.arg(outlet_id)::uuid
    AND evidence.source_import_run_id=sqlc.arg(import_run_id)::uuid
    AND evidence.v2_025_apply_ledger_id IS NOT NULL
    AND (
      (run.state IN ('approved','applying','apply_failed','repair_required')
        AND evidence.state='approved')
      OR (run.state='approval_revoked' AND evidence.state='revoked')
    )
),
selected_evidence AS (
  SELECT candidate.*
  FROM evidence_candidates candidate
  JOIN scoped_run run ON true
  WHERE run.state <> 'approval_revoked' OR candidate.revoked_rank=1
),
evidence_stats AS (
  SELECT count(*)::bigint AS selected_evidence_count
  FROM selected_evidence
),
selected_evidence_row AS (
  SELECT min(candidate.approved_evidence_ref)::text AS approved_evidence_ref,
         min(candidate.approved_evidence_hash)::text AS approved_evidence_hash,
         min(candidate.approved_rows_hash)::text AS approved_rows_hash,
         min(candidate.approved_by_actor_id)::text AS evidence_approved_by_actor_id,
         min(candidate.approved_at)::timestamptz AS evidence_approved_at,
         min(candidate.v2_025_import_run_version)::bigint AS evidence_import_run_version,
         min(candidate.v2_025_preview_hash)::text AS evidence_preview_hash,
         min(candidate.v2_025_approved_decision_set_hash)::text AS evidence_decision_set_hash,
         min(candidate.v2_025_provenance_hash)::text AS evidence_provenance_hash,
         min(candidate.v2_025_identity_binding_set_hash)::text AS evidence_identity_binding_set_hash,
         min(candidate.v2_025_identity_contract_version)::smallint AS evidence_identity_contract_version,
         min(candidate.v2_025_apply_ledger_id::text)::uuid AS evidence_apply_ledger_id
  FROM selected_evidence candidate
),
selected_apply_all AS (
  SELECT apply.apply_ledger_id, apply.import_run_id,
         apply.import_run_version, apply.apply_state, apply.version,
         apply.attempt_fence_digest, apply.approved_preview_hash,
         apply.approved_decision_set_hash, apply.approved_provenance_hash,
         apply.identity_contract_version,
         apply.approved_row_count, apply.created_product_count,
         apply.updated_listing_count, apply.updated_stock_count,
         apply.stock_rebase_exception_count,
         apply.approved_identity_binding_set_hash,
         apply.catalog_publish_input_hash, apply.before_hash, apply.after_hash,
         apply.catalog_publish_ledger_id, apply.applied_by_actor_id,
         apply.approved_by_actor_id, apply.applied_at
  FROM selected_evidence evidence
  JOIN catalog_apply_ledger apply
    ON apply.tenant_id=sqlc.arg(tenant_id)::uuid
   AND apply.store_id=sqlc.arg(store_id)::uuid
   AND apply.outlet_id=sqlc.arg(outlet_id)::uuid
   AND apply.import_run_id=sqlc.arg(import_run_id)::uuid
   AND apply.apply_ledger_id=evidence.v2_025_apply_ledger_id
),
apply_stats AS (
  SELECT count(*)::bigint AS selected_apply_ledger_count
  FROM selected_apply_all
),
selected_apply_row AS (
  SELECT min(apply.apply_ledger_id::text)::uuid AS apply_ledger_id,
         min(apply.import_run_id::text)::uuid AS apply_import_run_id,
         min(apply.import_run_version)::bigint AS apply_import_run_version,
         min(apply.apply_state)::text AS apply_state,
         min(apply.version)::bigint AS apply_ledger_version,
         min(apply.attempt_fence_digest)::text AS attempt_fence_digest,
         min(apply.approved_preview_hash)::text AS approved_preview_hash,
         min(apply.approved_decision_set_hash)::text AS approved_decision_set_hash,
         min(apply.approved_provenance_hash)::text AS approved_provenance_hash,
         min(apply.identity_contract_version)::smallint AS apply_identity_contract_version,
         min(apply.approved_row_count)::integer AS approved_row_count,
         min(apply.created_product_count)::integer AS created_product_count,
         min(apply.updated_listing_count)::integer AS updated_listing_count,
         min(apply.updated_stock_count)::integer AS updated_stock_count,
         min(apply.stock_rebase_exception_count)::integer AS stock_rebase_exception_count,
         min(apply.approved_identity_binding_set_hash)::text AS approved_identity_binding_set_hash,
         min(apply.catalog_publish_input_hash)::text AS catalog_publish_input_hash,
         min(apply.before_hash)::text AS apply_before_hash,
         min(apply.after_hash)::text AS apply_after_hash,
         min(apply.catalog_publish_ledger_id::text)::uuid AS catalog_publish_ledger_id,
         min(apply.applied_by_actor_id)::text AS applied_by_actor_id,
         min(apply.approved_by_actor_id)::text AS apply_approved_by_actor_id,
         min(apply.applied_at)::timestamptz AS apply_applied_at
  FROM selected_apply_all apply
),
linked_receipt_all AS (
  SELECT receipt.publish_ledger_id, receipt.apply_ledger_id,
         receipt.source_import_run_id, receipt.classification,
         receipt.identity_binding_set_hash, receipt.catalog_publish_input_hash,
         receipt.before_hash, receipt.after_hash, receipt.approved_row_count,
         receipt.product_created_count, receipt.listing_updated_count,
         receipt.listing_fanout_updated_count, receipt.stock_created_count,
         receipt.stock_updated_count, receipt.listing_row_count,
         receipt.stock_row_count, receipt.actor_id, receipt.approved_by_actor_id,
         receipt.approved_at, receipt.created_at
  FROM selected_apply_all apply
  JOIN catalog_publish_ledger receipt
    ON receipt.tenant_id=sqlc.arg(tenant_id)::uuid
   AND receipt.store_id=sqlc.arg(store_id)::uuid
   AND receipt.outlet_id=sqlc.arg(outlet_id)::uuid
   AND receipt.source_import_run_id=sqlc.arg(import_run_id)::uuid
   AND receipt.apply_ledger_id=apply.apply_ledger_id
),
receipt_stats AS (
  SELECT count(*)::bigint AS linked_receipt_count
  FROM linked_receipt_all
),
selected_receipt_row AS (
  SELECT min(receipt.publish_ledger_id::text)::uuid AS receipt_publish_ledger_id,
         min(receipt.apply_ledger_id::text)::uuid AS receipt_apply_ledger_id,
         min(receipt.source_import_run_id::text)::uuid AS receipt_source_import_run_id,
         min(receipt.classification)::text AS receipt_classification,
         min(receipt.identity_binding_set_hash)::text AS receipt_identity_binding_set_hash,
         min(receipt.catalog_publish_input_hash)::text AS receipt_catalog_publish_input_hash,
         min(receipt.before_hash)::text AS receipt_before_hash,
         min(receipt.after_hash)::text AS receipt_after_hash,
         min(receipt.approved_row_count)::integer AS receipt_approved_row_count,
         min(receipt.product_created_count)::integer AS receipt_product_created_count,
         min(receipt.listing_updated_count)::integer AS receipt_listing_updated_count,
         min(receipt.listing_fanout_updated_count)::integer AS receipt_listing_fanout_updated_count,
         min(receipt.stock_created_count)::integer AS receipt_stock_created_count,
         min(receipt.stock_updated_count)::integer AS receipt_stock_updated_count,
         min(receipt.listing_row_count)::integer AS receipt_listing_row_count,
         min(receipt.stock_row_count)::integer AS receipt_stock_row_count
  FROM linked_receipt_all receipt
),
receipt_proof AS (
  SELECT bool_and(
           receipt.actor_id = apply.applied_by_actor_id
           AND receipt.approved_by_actor_id = apply.approved_by_actor_id
           AND receipt.approved_at = run.approved_at
           AND receipt.created_at IS NOT NULL
           AND apply.applied_at IS NOT NULL
         ) AS receipt_agreement_valid
  FROM linked_receipt_all receipt
  JOIN selected_apply_all apply ON apply.apply_ledger_id=receipt.apply_ledger_id
  JOIN scoped_run run ON true
),
stored_material AS (
  SELECT candidate.state, candidate.response_status, candidate.actor_id,
         candidate.response_body,
         COALESCE(candidate.response_body_bytes,
                  convert_to(candidate.response_body::text, 'UTF8')) AS body,
         run.import_run_id::text AS run_id,
         (run.version - 1)::bigint AS response_run_version,
         apply.apply_ledger_id::text AS apply_id,
         (apply.apply_ledger_version - 1)::bigint AS response_apply_version,
         to_char(date_trunc('second', apply.apply_applied_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS response_applied_at,
         apply.catalog_publish_input_hash AS apply_input_hash,
         apply.approved_identity_binding_set_hash AS apply_identity_hash,
         apply.apply_before_hash AS apply_before_hash,
         apply.apply_after_hash AS apply_after_hash,
         receipt.receipt_publish_ledger_id::text AS publish_id,
         receipt.receipt_source_import_run_id::text AS receipt_run_id,
         receipt.receipt_identity_binding_set_hash AS receipt_identity_hash,
         receipt.receipt_before_hash AS receipt_before_hash,
         receipt.receipt_after_hash AS receipt_after_hash,
         receipt.receipt_approved_row_count AS receipt_approved_rows,
         receipt.receipt_product_created_count AS receipt_products,
         receipt.receipt_listing_updated_count AS receipt_listing_updated,
         receipt.receipt_listing_updated_count + receipt.receipt_listing_fanout_updated_count AS receipt_listings,
         receipt.receipt_stock_created_count + receipt.receipt_stock_updated_count AS receipt_stock
  FROM idempotency_record candidate
  CROSS JOIN scoped_run run
  LEFT JOIN selected_apply_row apply ON true
  LEFT JOIN selected_receipt_row receipt ON true
  WHERE candidate.tenant_id=sqlc.arg(tenant_id)::uuid
    AND candidate.scope='catalog_import.apply'
    AND candidate.resource_type='catalog_import_run'
    AND candidate.resource_id=run.import_run_id::text
),
stored_stats AS (
  SELECT count(*)::bigint AS stored_record_count,
         count(*) FILTER (WHERE material.state='completed')::bigint AS stored_completed_count,
         (array_agg(material.body))[1]::bytea AS stored_response_body,
         (array_agg(material.response_body))[1]::jsonb AS stored_projection_body,
         max(CASE WHEN material.body IS NOT NULL THEN
           ('sha256:' || encode(sha256(
             convert_to('zapna.catalog-import.apply-stored-response.v1', 'UTF8')
             || decode(lpad(to_hex(octet_length(material.body)), 8, '0'), 'hex')
             || material.body), 'hex'))::text END)::text AS stored_response_hash,
         bool_and(
           material.state='completed'
           AND material.response_status=200
           AND material.body IS NOT NULL
           AND material.response_body IS NOT NULL
           AND jsonb_typeof(material.response_body)='object'
           AND material.response_body ?& ARRAY[
             'import_run_id','apply_ledger_id','publish_ledger_id','catalog_publish_input_hash',
             'identity_binding_set_hash','classification','state','run_version','apply_version','catalog'
           ]
           AND NOT EXISTS (
             SELECT 1 FROM jsonb_object_keys(material.response_body) key
             WHERE key NOT IN ('import_run_id','apply_ledger_id','publish_ledger_id','catalog_publish_input_hash','identity_binding_set_hash','classification','state','run_version','apply_version','catalog')
           )
           AND (CASE WHEN material.response_body->>'run_version' ~ '^[0-9]+$' THEN (material.response_body->>'run_version')::bigint ELSE NULL END) = material.response_run_version
           AND (CASE WHEN material.response_body->>'apply_version' ~ '^[0-9]+$' THEN (material.response_body->>'apply_version')::bigint ELSE NULL END) = material.response_apply_version
           AND material.response_body->>'import_run_id' = material.run_id
           AND material.response_body->>'apply_ledger_id' = material.apply_id
           AND material.response_body->>'publish_ledger_id' = material.publish_id
           AND material.response_body->>'catalog_publish_input_hash' = material.apply_input_hash
           AND material.response_body->>'identity_binding_set_hash' = material.apply_identity_hash
           AND material.response_body->>'classification' = 'applied'
           AND material.response_body->>'state' = 'applied'
           AND material.response_body->>'catalog' IS NOT NULL
           AND jsonb_typeof(material.response_body->'catalog')='object'
           AND material.response_body->'catalog' ?& ARRAY[
             'publish_ledger_id','source_import_run_id','classification','identity_binding_set_hash',
             'before_hash','after_hash','row_counts','mutation_counts','warnings','applied_at'
           ]
           AND NOT EXISTS (
             SELECT 1 FROM jsonb_object_keys(material.response_body->'catalog') key
             WHERE key NOT IN ('publish_ledger_id','source_import_run_id','classification','identity_binding_set_hash','before_hash','after_hash','row_counts','mutation_counts','warnings','applied_at')
           )
           AND material.response_body->'catalog'->>'applied_at' = material.response_applied_at
           AND jsonb_typeof(material.response_body->'catalog'->'row_counts')='object'
           AND material.response_body->'catalog'->'row_counts' ?& ARRAY['category','product','listing','stock']
           AND NOT EXISTS (
             SELECT 1 FROM jsonb_object_keys(material.response_body->'catalog'->'row_counts') key
             WHERE key NOT IN ('category','product','listing','stock')
           )
           AND jsonb_typeof(material.response_body->'catalog'->'mutation_counts')='object'
           AND material.response_body->'catalog'->'mutation_counts' ?& ARRAY['created','updated']
           AND NOT EXISTS (
             SELECT 1 FROM jsonb_object_keys(material.response_body->'catalog'->'mutation_counts') key
             WHERE key NOT IN ('created','updated')
           )
           AND jsonb_typeof(material.response_body->'catalog'->'mutation_counts'->'created')='object'
           AND material.response_body->'catalog'->'mutation_counts'->'created' ?& ARRAY['category','product','listing','stock']
           AND jsonb_typeof(material.response_body->'catalog'->'mutation_counts'->'updated')='object'
           AND material.response_body->'catalog'->'mutation_counts'->'updated' ?& ARRAY['category','product','listing','stock']
           AND NOT EXISTS (
             SELECT 1 FROM jsonb_object_keys(material.response_body->'catalog'->'mutation_counts'->'created') key
             WHERE key NOT IN ('category','product','listing','stock')
           )
           AND NOT EXISTS (
             SELECT 1 FROM jsonb_object_keys(material.response_body->'catalog'->'mutation_counts'->'updated') key
             WHERE key NOT IN ('category','product','listing','stock')
           )
           AND (jsonb_typeof(material.response_body->'catalog'->'warnings') IN ('array','null'))
           AND NOT EXISTS (
             SELECT 1
             FROM jsonb_array_elements(CASE WHEN jsonb_typeof(material.response_body->'catalog'->'warnings')='array' THEN material.response_body->'catalog'->'warnings' ELSE '[]'::jsonb END) warning
             WHERE jsonb_typeof(warning) <> 'object'
                OR NOT (warning ?& ARRAY['code','count','detail'])
                OR EXISTS (SELECT 1 FROM jsonb_object_keys(warning) key WHERE key NOT IN ('code','count','detail'))
           )
           AND material.response_body->'catalog'->>'publish_ledger_id' = material.publish_id
           AND material.response_body->'catalog'->>'source_import_run_id' = material.receipt_run_id
           AND material.response_body->'catalog'->>'identity_binding_set_hash' = material.receipt_identity_hash
           AND material.response_body->'catalog'->>'before_hash' = material.apply_before_hash
           AND material.response_body->'catalog'->>'after_hash' = material.apply_after_hash
            AND (CASE WHEN material.response_body->'catalog'->'row_counts'->>'listing' ~ '^[0-9]+$' THEN (material.response_body->'catalog'->'row_counts'->>'listing')::integer ELSE NULL END) = material.receipt_approved_rows
            AND (CASE WHEN material.response_body->'catalog'->'mutation_counts'->'created'->>'product' ~ '^[0-9]+$' THEN (material.response_body->'catalog'->'mutation_counts'->'created'->>'product')::integer ELSE NULL END) = material.receipt_products
            AND (CASE WHEN material.response_body->'catalog'->'mutation_counts'->'updated'->>'listing' ~ '^[0-9]+$' THEN (material.response_body->'catalog'->'mutation_counts'->'updated'->>'listing')::integer ELSE NULL END) = material.receipt_listing_updated
            AND ((CASE WHEN material.response_body->'catalog'->'mutation_counts'->'created'->>'stock' ~ '^[0-9]+$' THEN (material.response_body->'catalog'->'mutation_counts'->'created'->>'stock')::integer ELSE NULL END) +
                 (CASE WHEN material.response_body->'catalog'->'mutation_counts'->'updated'->>'stock' ~ '^[0-9]+$' THEN (material.response_body->'catalog'->'mutation_counts'->'updated'->>'stock')::integer ELSE NULL END)) = material.receipt_stock
         ) AS stored_payload_valid
  FROM stored_material material
),
audit_candidates AS (
  SELECT audit.actor_id, audit.safe_new,
         apply.apply_ledger_id::text AS apply_id,
         apply.catalog_publish_ledger_id::text AS publish_id,
         apply.catalog_publish_input_hash AS input_hash,
         apply.approved_identity_binding_set_hash AS identity_hash,
         apply.apply_before_hash, apply.apply_after_hash,
         apply.approved_row_count, apply.stock_rebase_exception_count
  FROM api_audit_log audit
  CROSS JOIN scoped_run run
  LEFT JOIN selected_apply_row apply ON true
  WHERE audit.tenant_id=sqlc.arg(tenant_id)::uuid
    AND audit.target_type='catalog_import_run'
    AND audit.target_id=run.import_run_id::text
    AND audit.action='catalog_import.applied'
),
audit_stats AS (
  SELECT count(*)::bigint AS audit_count,
         bool_and(
           candidate.safe_new->>'apply_ledger_id' = candidate.apply_id
           AND candidate.safe_new->>'publish_ledger_id' = candidate.publish_id
           AND candidate.safe_new->>'catalog_publish_input_hash' = candidate.input_hash
           AND candidate.safe_new->>'identity_binding_set_hash' = candidate.identity_hash
           AND candidate.safe_new->>'before_hash' = candidate.apply_before_hash
           AND candidate.safe_new->>'after_hash' = candidate.apply_after_hash
           AND (candidate.safe_new->>'approved_row_count')::integer = candidate.approved_row_count
           AND (candidate.safe_new->>'stock_rebase_exception_count')::integer = candidate.stock_rebase_exception_count
         ) AS audit_payload_valid
  FROM audit_candidates candidate
),
actor_stats AS (
  SELECT bool_and(stored.actor_id = audit.actor_id) AS actor_agreement_valid
  FROM stored_material stored
  FULL JOIN audit_candidates audit ON true
)
SELECT
  run.import_run_id,
  run.state AS import_run_state,
  run.version AS import_run_version,
  run.preview_hash AS run_preview_hash,
  run.approved_decision_set_hash AS run_approved_decision_set_hash,
  run.provenance_hash AS run_provenance_hash,
  run.identity_binding_set_hash AS run_identity_binding_set_hash,
  run.approved_by_actor_id AS run_approved_by_actor_id,
  run.approved_at AS run_approved_at,
  evidence_stats.selected_evidence_count,
  apply_stats.selected_apply_ledger_count,
  receipt_stats.linked_receipt_count,
  evidence.approved_evidence_ref,
  evidence.approved_evidence_hash,
  evidence.approved_rows_hash AS catalog_publish_rows_hash,
  evidence.evidence_approved_by_actor_id,
  evidence.evidence_approved_at,
  evidence.evidence_identity_contract_version,
  evidence.evidence_import_run_version,
  evidence.evidence_preview_hash,
  evidence.evidence_decision_set_hash,
  evidence.evidence_provenance_hash,
  evidence.evidence_identity_binding_set_hash,
  evidence.evidence_apply_ledger_id,
  apply.apply_ledger_id,
  apply.apply_import_run_id,
  apply.apply_import_run_version,
  apply.apply_state,
  apply.apply_ledger_version,
  apply.attempt_fence_digest,
  apply.approved_preview_hash,
  apply.approved_decision_set_hash,
  apply.approved_provenance_hash,
  apply.apply_identity_contract_version,
  apply.approved_row_count,
  apply.created_product_count,
  apply.updated_listing_count,
  apply.updated_stock_count,
  apply.stock_rebase_exception_count,
  apply.approved_identity_binding_set_hash,
  apply.catalog_publish_input_hash,
  apply.apply_before_hash,
  apply.apply_after_hash,
  apply.catalog_publish_ledger_id,
  apply.apply_approved_by_actor_id,
  apply.applied_by_actor_id AS apply_applied_by_actor_id,
  apply.apply_applied_at,
  receipt.receipt_publish_ledger_id,
  receipt.receipt_apply_ledger_id,
  receipt.receipt_source_import_run_id,
  receipt.receipt_classification,
  receipt.receipt_identity_binding_set_hash,
  receipt.receipt_catalog_publish_input_hash,
  receipt.receipt_before_hash,
  receipt.receipt_after_hash,
  receipt.receipt_approved_row_count,
  receipt.receipt_product_created_count,
  receipt.receipt_listing_updated_count,
  receipt.receipt_listing_fanout_updated_count,
  receipt.receipt_stock_created_count,
  receipt.receipt_stock_updated_count,
  receipt.receipt_listing_row_count,
  receipt.receipt_stock_row_count,
  COALESCE(receipt_proof.receipt_agreement_valid, false) AS receipt_agreement_valid,
  COALESCE(stored_stats.stored_record_count, 0)::bigint AS stored_record_count,
  COALESCE(stored_stats.stored_completed_count, 0)::bigint AS stored_completed_count,
  stored_stats.stored_response_body,
  stored_stats.stored_projection_body,
  stored_stats.stored_response_hash,
  COALESCE(stored_stats.stored_payload_valid, false) AS stored_payload_valid,
  COALESCE(audit_stats.audit_count, 0)::bigint AS audit_count,
  COALESCE(audit_stats.audit_payload_valid, false) AS audit_payload_valid,
  COALESCE(actor_stats.actor_agreement_valid, false) AS actor_agreement_valid
FROM scoped_run run
CROSS JOIN evidence_stats
CROSS JOIN apply_stats
CROSS JOIN receipt_stats
LEFT JOIN selected_evidence_row evidence ON true
LEFT JOIN selected_apply_row apply ON true
LEFT JOIN selected_receipt_row receipt ON true
LEFT JOIN receipt_proof ON true
LEFT JOIN stored_stats ON true
LEFT JOIN audit_stats ON true
LEFT JOIN actor_stats ON true;

-- name: LockCatalogApplyRecoveryContext :one
SELECT apply.apply_ledger_id, apply.import_run_id, apply.apply_state, apply.version,
       apply.attempt_fence_digest, apply.approved_preview_hash,
       apply.approved_decision_set_hash, apply.approved_provenance_hash,
       apply.approved_row_count, apply.created_product_count,
       apply.updated_listing_count, apply.updated_stock_count,
       apply.stock_rebase_exception_count, apply.before_hash, apply.after_hash,
       apply.applied_at, apply.catalog_publish_ledger_id,
       apply.catalog_publish_input_hash,
       apply.applied_by_actor_id,
       apply.import_run_version AS apply_import_run_version,
       run.version AS import_run_version, run.state AS import_run_state,
       run.preview_hash, run.approved_decision_set_hash AS run_decision_set_hash,
       run.provenance_hash, run.identity_binding_set_hash,
       run.approved_by_actor_id, run.approved_at,
       approval.approved_rows_hash AS catalog_publish_rows_hash,
       receipt.publish_ledger_id, receipt.apply_ledger_id AS receipt_apply_ledger_id,
       receipt.source_import_run_id AS receipt_source_import_run_id,
       receipt.identity_binding_set_hash AS receipt_identity_binding_set_hash,
       receipt.catalog_publish_input_hash AS receipt_catalog_publish_input_hash,
       coalesce(receipt.actor_id, '')::text AS receipt_actor_id,
       coalesce(receipt.approved_by_actor_id, '')::text AS receipt_approved_by_actor_id,
       receipt.approved_at AS receipt_approved_at,
       receipt.created_at AS receipt_created_at,
       coalesce(receipt.classification, '')::text AS receipt_classification,
       coalesce(receipt.before_hash, '')::text AS receipt_before_hash,
       coalesce(receipt.after_hash, '')::text AS receipt_after_hash,
       coalesce(receipt.approved_row_count, 0)::integer AS receipt_approved_row_count,
       coalesce(receipt.category_created_count, 0)::integer AS category_created_count,
       coalesce(receipt.category_updated_count, 0)::integer AS category_updated_count,
       coalesce(receipt.product_created_count, 0)::integer AS product_created_count,
       coalesce(receipt.product_updated_count, 0)::integer AS product_updated_count,
       coalesce(receipt.listing_created_count, 0)::integer AS listing_created_count,
       coalesce(receipt.listing_updated_count, 0)::integer AS listing_updated_count,
       coalesce(receipt.listing_fanout_updated_count, 0)::integer AS listing_fanout_updated_count,
       coalesce(receipt.stock_created_count, 0)::integer AS stock_created_count,
       coalesce(receipt.stock_updated_count, 0)::integer AS stock_updated_count,
       coalesce(stored.state, '')::text AS stored_response_state,
       coalesce(stored.actor_id, '')::text AS stored_response_actor_id,
       stored.response_status AS stored_response_status,
       stored.response_body AS stored_response_body,
       coalesce(audit_fact.audit_count, 0)::bigint AS audit_count,
       coalesce(audit_fact.actor_id, '')::text AS apply_audit_actor_id,
       coalesce(audit_fact.safe_new, '{}'::jsonb)::jsonb AS apply_audit_safe_new
FROM catalog_apply_ledger apply
JOIN catalog_import_run run
  ON run.tenant_id=apply.tenant_id AND run.store_id=apply.store_id
 AND run.outlet_id=apply.outlet_id AND run.import_run_id=apply.import_run_id
JOIN catalog_publish_approval_evidence approval
  ON approval.tenant_id=apply.tenant_id AND approval.store_id=apply.store_id
 AND approval.outlet_id=apply.outlet_id
 AND approval.source_import_run_id=apply.import_run_id
 AND approval.v2_025_apply_ledger_id=apply.apply_ledger_id
 AND approval.state='approved'
LEFT JOIN LATERAL (
  SELECT candidate.*
  FROM catalog_publish_ledger candidate
  WHERE candidate.tenant_id=apply.tenant_id AND candidate.store_id=apply.store_id
    AND candidate.outlet_id=apply.outlet_id AND candidate.apply_ledger_id=apply.apply_ledger_id
  ORDER BY candidate.publish_ledger_id
  LIMIT 1
  FOR UPDATE
) receipt ON true
LEFT JOIN LATERAL (
  SELECT candidate.state, candidate.actor_id, candidate.response_status,
         COALESCE(candidate.response_body_bytes, convert_to(candidate.response_body::text, 'UTF8')) AS response_body
  FROM idempotency_record candidate
  WHERE candidate.tenant_id=apply.tenant_id
    AND candidate.scope='catalog_import.apply'
    AND candidate.resource_type='catalog_import_run'
    AND candidate.resource_id=apply.import_run_id::text
  LIMIT 1
  FOR UPDATE
) stored ON true
LEFT JOIN LATERAL (
  SELECT count(*)::bigint AS audit_count,
         min(candidate.actor_id) AS actor_id,
         min(candidate.safe_new::text)::jsonb AS safe_new
  FROM api_audit_log candidate
  WHERE candidate.tenant_id=apply.tenant_id
    AND candidate.target_type='catalog_import_run'
    AND candidate.target_id=apply.import_run_id::text
    AND candidate.action='catalog_import.applied'
) audit_fact ON true
WHERE apply.tenant_id = @tenant_id::uuid AND apply.store_id = @store_id::uuid
  AND apply.outlet_id = @outlet_id::uuid AND apply.apply_ledger_id = @apply_ledger_id::uuid
  AND apply.import_run_id = @import_run_id::uuid
-- Lateral subqueries lock any linked receipt and the original stored apply
-- response even when either fact is partial. The caller must fail closed
-- unless the complete agreement is present and exact.
FOR UPDATE OF apply, run, approval;

-- name: InsertCatalogApplyRecoveryEvidence :one
INSERT INTO catalog_apply_recovery_evidence (
  tenant_id, store_id, outlet_id, recovery_evidence_id, apply_ledger_id,
  import_run_id, prior_ledger_version, prior_import_run_version,
  prior_apply_state, classification, protected_action_audit_ref,
  protected_action_audit_digest, asserted_by_actor_id, attempt_fence_digest,
  linked_publish_ledger_id, result_fact_digest, target_apply_state
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid,
  @recovery_evidence_id::uuid, @apply_ledger_id::uuid, @import_run_id::uuid,
  @prior_ledger_version::bigint, @prior_import_run_version::bigint,
  @prior_apply_state::text, @classification::text,
  @protected_action_audit_ref::text, @protected_action_audit_digest::text,
  @asserted_by_actor_id::text, @attempt_fence_digest::text,
  sqlc.narg('linked_publish_ledger_id')::uuid,
  sqlc.narg('result_fact_digest')::text,
  @target_apply_state::text
)
RETURNING recovery_evidence_id, apply_ledger_id, classification,
          target_apply_state, statement_at;

-- name: GetCatalogApplyRecoveryEvidence :one
SELECT recovery_evidence_id, apply_ledger_id, import_run_id,
       prior_ledger_version, prior_import_run_version, prior_apply_state,
       classification, protected_action_audit_ref,
       protected_action_audit_digest, asserted_by_actor_id,
       attempt_fence_digest, linked_publish_ledger_id, result_fact_digest,
       target_apply_state, statement_at
FROM catalog_apply_recovery_evidence
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND recovery_evidence_id = @recovery_evidence_id::uuid;

-- name: ClassifyCatalogApplyFailure :one
UPDATE catalog_apply_ledger
SET apply_state = @target_apply_state::text, version=version+1,
    protected_action_audit_ref = @protected_action_audit_ref::text,
    transition_recovery_evidence_id = @recovery_evidence_id::uuid
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND apply_ledger_id = @apply_ledger_id::uuid
  AND import_run_id = @import_run_id::uuid AND apply_state='pending'
  AND @target_apply_state::text IN ('failed','repair_required')
  AND version = @expected_version::bigint AND attempt_fence_digest = @attempt_fence_digest::text
RETURNING apply_ledger_id, apply_state, version, updated_at;

-- name: RetryCatalogApply :one
UPDATE catalog_apply_ledger
SET apply_state='pending', version=version+1,
    attempt_fence_digest = @new_attempt_fence_digest::text,
    protected_action_audit_ref = @protected_action_audit_ref::text,
    transition_recovery_evidence_id = @recovery_evidence_id::uuid,
    created_product_count=NULL, updated_listing_count=NULL, updated_stock_count=NULL,
    stock_rebase_exception_count=NULL, before_hash=NULL, after_hash=NULL, applied_at=NULL,
    catalog_publish_ledger_id=NULL, catalog_publish_input_hash=NULL
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND apply_ledger_id = @apply_ledger_id::uuid
  AND import_run_id = @import_run_id::uuid
  AND apply_state IN ('failed','repair_required')
  AND version = @expected_version::bigint
  AND attempt_fence_digest = @prior_attempt_fence_digest::text
RETURNING apply_ledger_id, apply_state, version, attempt_fence_digest, updated_at;

-- name: PromoteFailedCatalogApplyToRepairRequired :one
UPDATE catalog_apply_ledger
SET apply_state='repair_required', version=version+1,
    protected_action_audit_ref = @protected_action_audit_ref::text,
    transition_recovery_evidence_id = @recovery_evidence_id::uuid
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND apply_ledger_id = @apply_ledger_id::uuid
  AND import_run_id = @import_run_id::uuid
  AND apply_state='failed'
  AND version = @expected_version::bigint
  AND attempt_fence_digest = @attempt_fence_digest::text
RETURNING apply_ledger_id, apply_state, version, attempt_fence_digest, updated_at;

-- name: RollForwardCatalogApply :one
UPDATE catalog_apply_ledger
SET apply_state='rolled_forward', version=version+1,
    attempt_fence_digest = @new_attempt_fence_digest::text,
    created_product_count = @created_product_count::integer,
    updated_listing_count = @updated_listing_count::integer,
    updated_stock_count = @updated_stock_count::integer,
    stock_rebase_exception_count = @stock_rebase_exception_count::integer,
    before_hash = @before_hash::text, after_hash = @after_hash::text,
    catalog_publish_ledger_id = @catalog_publish_ledger_id::uuid,
    catalog_publish_input_hash = @catalog_publish_input_hash::text,
    applied_at = @applied_at::timestamptz,
    protected_action_audit_ref = @protected_action_audit_ref::text,
    transition_recovery_evidence_id = @recovery_evidence_id::uuid
WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid AND apply_ledger_id = @apply_ledger_id::uuid
  AND import_run_id = @import_run_id::uuid AND apply_state='repair_required'
  AND version = @expected_version::bigint
  AND attempt_fence_digest = @prior_attempt_fence_digest::text
RETURNING apply_ledger_id, apply_state, version, attempt_fence_digest,
          before_hash, after_hash, applied_at;
