-- name: InsertSourceTruthGuardrailEvent :one
INSERT INTO source_truth_guardrail_event (
  event_id, tenant_id, store_id, outlet_id, source_spec, guardrail_code,
  result, safe_ref, audit_event_id, created_at
)
VALUES (
  @event_id, @tenant_id, @store_id, @outlet_id, @source_spec, @guardrail_code,
  @result, @safe_ref, @audit_event_id, @created_at
)
RETURNING event_id, tenant_id, store_id, outlet_id, source_spec, guardrail_code,
  result, safe_ref, audit_event_id, created_at;

-- name: ListSourceTruthGuardrailEvents :many
SELECT event_id, tenant_id, store_id, outlet_id, source_spec, guardrail_code,
  result, safe_ref, audit_event_id, created_at
FROM source_truth_guardrail_event
WHERE store_id = @store_id
  AND outlet_id = @outlet_id
  AND (@safe_ref::text = '' OR safe_ref = @safe_ref)
  AND created_at >= @created_since
  AND created_at < @created_before
ORDER BY created_at DESC
LIMIT @limit_count;

-- name: LatestSourceTruthGuardrailAuthorityEvent :one
SELECT event_id, tenant_id, store_id, outlet_id, source_spec, guardrail_code,
  result, safe_ref, audit_event_id, created_at
FROM source_truth_guardrail_event
WHERE store_id = @store_id
  AND outlet_id = @outlet_id
  AND created_at < @created_before
  AND (
    source_spec IN ('V2-029', 'V2-033', 'V2-035')
    OR (source_spec = 'V2-025' AND guardrail_code = 'guardrail.approval_required_before_apply')
    OR (
      source_spec = 'V2-024'
      AND guardrail_code = 'guardrail.published_catalog_required_for_checkout'
      AND result = 'passed'
    )
  )
ORDER BY created_at DESC
LIMIT 1;

-- name: HasActiveSourceTruthGuardrailSupportCaseScope :one
SELECT EXISTS (
  SELECT 1
  FROM source_truth_guardrail_support_case_scope
  WHERE support_case_id = @support_case_id::uuid
    AND store_id = @store_id::uuid
    AND outlet_id = @outlet_id::uuid
    AND status = 'active'
    AND expires_at > @now_at
    AND source_truth_guardrail_support_case_authorizes_target(
      @support_case_id::uuid,
      @store_id::uuid,
      @outlet_id::uuid,
      @now_at
    )
)::bool;
