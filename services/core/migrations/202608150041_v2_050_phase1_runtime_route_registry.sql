-- +goose Up
-- V2-050 guarded, expand-only registry projection for Phase 1 runtime routes
-- introduced after the prior owner/operator seed. Production startup compares
-- this authority to the exact compiled runtime inventory and fails closed.

INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed,
  kill_switch_allowed, mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  ('00000000-0000-0000-0000-000000050331', '00000000-0000-0000-0000-000000050101', '/v1/customer/cart', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050332', '00000000-0000-0000-0000-000000050101', '/v1/customer/cart', 'PUT', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050333', '00000000-0000-0000-0000-000000050101', '/v1/customer/fulfilment-windows', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050334', '00000000-0000-0000-0000-000000050101', '/v1/customer/checkout/preview', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050335', '00000000-0000-0000-0000-000000050102', '/v1/operator/fulfilment-window-templates', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050336', '00000000-0000-0000-0000-000000050102', '/v1/operator/fulfilment-window-templates', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050337', '00000000-0000-0000-0000-000000050101', '/v1/customer/addresses/selected', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050338', '00000000-0000-0000-0000-000000050101', '/v1/customer/addresses/confirm', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050339', '00000000-0000-0000-0000-000000050101', '/v1/customer/locations/autocomplete', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050340', '00000000-0000-0000-0000-000000050101', '/v1/customer/locations/place-details', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050341', '00000000-0000-0000-0000-000000050101', '/v1/customer/locations/reverse-geocode', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050342', '00000000-0000-0000-0000-000000050102', '/v1/operator/store-settings', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050343', '00000000-0000-0000-0000-000000050102', '/v1/operator/store-settings', 'PUT', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050344', '00000000-0000-0000-0000-000000050102', '/v1/operator/serviceability/policy', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050345', '00000000-0000-0000-0000-000000050102', '/v1/operator/serviceability/policy', 'PUT', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050346', '00000000-0000-0000-0000-000000050101', '/v1/customer/orders', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050347', '00000000-0000-0000-0000-000000050101', '/v1/customer/orders', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050348', '00000000-0000-0000-0000-000000050102', '/v1/operator/orders', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050349', '00000000-0000-0000-0000-000000050114', '/v1/picker/tasks', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050350', '00000000-0000-0000-0000-000000050115', '/v1/rider/delivery-tasks', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050351', '00000000-0000-0000-0000-000000050114', '/v1/picker/orders/{order_id}/actions', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050352', '00000000-0000-0000-0000-000000050115', '/v1/rider/orders/{order_id}/actions', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050353', '00000000-0000-0000-0000-000000050102', '/v1/operator/catalog/listings', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050354', '00000000-0000-0000-0000-000000050102', '/v1/operator/catalog/listings/{listing_id}/primary-image', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050355', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}/review-batches', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050356', '00000000-0000-0000-0000-000000050105', '/v1/auth/step-up/totp/enrollments', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050357', '00000000-0000-0000-0000-000000050105', '/v1/auth/step-up/totp/enrollments/{enrollment_id}/confirm', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050358', '00000000-0000-0000-0000-000000050105', '/v1/auth/step-up/challenges/{challenge_id}/totp-evidence', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb)
ON CONFLICT (route_pattern, method, api_major) DO NOTHING;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    WITH expected (
      route_version_id, namespace_id, route_pattern, method,
      idempotency_required, force_upgrade_allowed, kill_switch_allowed
    ) AS (
      VALUES
        ('00000000-0000-0000-0000-000000050331'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/cart', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050332'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/cart', 'PUT', true, false, false),
        ('00000000-0000-0000-0000-000000050333'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/fulfilment-windows', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050334'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/checkout/preview', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050335'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/fulfilment-window-templates', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050336'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/fulfilment-window-templates', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050337'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/addresses/selected', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050338'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/addresses/confirm', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050339'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/locations/autocomplete', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050340'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/locations/place-details', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050341'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/locations/reverse-geocode', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050342'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/store-settings', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050343'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/store-settings', 'PUT', true, false, false),
        ('00000000-0000-0000-0000-000000050344'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/serviceability/policy', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050345'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/serviceability/policy', 'PUT', true, false, false),
        ('00000000-0000-0000-0000-000000050346'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/orders', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050347'::uuid, '00000000-0000-0000-0000-000000050101'::uuid, '/v1/customer/orders', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050348'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/orders', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050349'::uuid, '00000000-0000-0000-0000-000000050114'::uuid, '/v1/picker/tasks', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050350'::uuid, '00000000-0000-0000-0000-000000050115'::uuid, '/v1/rider/delivery-tasks', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050351'::uuid, '00000000-0000-0000-0000-000000050114'::uuid, '/v1/picker/orders/{order_id}/actions', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050352'::uuid, '00000000-0000-0000-0000-000000050115'::uuid, '/v1/rider/orders/{order_id}/actions', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050353'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/catalog/listings', 'GET', false, false, false),
        ('00000000-0000-0000-0000-000000050354'::uuid, '00000000-0000-0000-0000-000000050102'::uuid, '/v1/operator/catalog/listings/{listing_id}/primary-image', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050355'::uuid, '00000000-0000-0000-0000-000000050117'::uuid, '/v1/catalog-import/runs/{import_run_id}/review-batches', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050356'::uuid, '00000000-0000-0000-0000-000000050105'::uuid, '/v1/auth/step-up/totp/enrollments', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050357'::uuid, '00000000-0000-0000-0000-000000050105'::uuid, '/v1/auth/step-up/totp/enrollments/{enrollment_id}/confirm', 'POST', true, false, false),
        ('00000000-0000-0000-0000-000000050358'::uuid, '00000000-0000-0000-0000-000000050105'::uuid, '/v1/auth/step-up/challenges/{challenge_id}/totp-evidence', 'POST', true, false, false)
    )
    SELECT 1
    FROM expected
    LEFT JOIN api_route_version AS actual
      ON actual.route_pattern = expected.route_pattern
     AND actual.method = expected.method
     AND actual.api_major = 1
    WHERE actual.route_version_id IS DISTINCT FROM expected.route_version_id
       OR actual.namespace_id IS DISTINCT FROM expected.namespace_id
       OR actual.schema_version <> '1.0.0'
       OR actual.status <> 'active'
       OR actual.auth_class <> 'bearer'
       OR actual.idempotency_required IS DISTINCT FROM expected.idempotency_required
       OR actual.force_upgrade_allowed IS DISTINCT FROM expected.force_upgrade_allowed
       OR actual.kill_switch_allowed IS DISTINCT FROM expected.kill_switch_allowed
       OR actual.mobile_impact_matrix <> '{}'::jsonb
       OR actual.sunset_gate_evidence <> '{}'::jsonb
  ) THEN
    RAISE EXCEPTION 'V2-050 Phase 1 runtime route registry conflict';
  END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only route registry evidence is intentionally retained.
