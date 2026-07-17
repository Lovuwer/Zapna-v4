-- +goose Up
UPDATE api_route_version
SET status = 'archived',
    deprecated_at = COALESCE(deprecated_at, TIMESTAMPTZ '2026-07-18 00:00:00+00'),
    sunset_at = COALESCE(sunset_at, TIMESTAMPTZ '2027-01-14 00:00:00+00'),
    sunset_gate_evidence = sunset_gate_evidence || jsonb_build_object(
      'scope', 'unreleased_internal_boundary_correction',
      'owner', 'V2-029 Plan 12 Task 6',
      'replacement_route', '/v1/internal/uploads/variant-origin/{variant_ref}'
    ),
    replacement_route = '/v1/internal/uploads/variant-origin/{variant_ref}',
    expected_version = expected_version + 1,
    updated_at = now()
WHERE route_version_id = '00000000-0000-0000-0000-000000029209'
  AND route_pattern = '/v1/internal/uploads/variant-authorize/{variant_ref}'
  AND method = 'GET'
  AND status <> 'archived';

-- +goose Down
-- Archived route-registry evidence is intentionally retained.
