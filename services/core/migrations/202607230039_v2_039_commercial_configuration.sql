-- +goose Up
CREATE TABLE public.commerce_configuration_revision (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  version bigint NOT NULL,
  minimum_order_subtotal_paise bigint NOT NULL,
  delivery_fee_paise bigint NOT NULL,
  free_delivery_subtotal_threshold_paise bigint NOT NULL,
  created_by_actor_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT commerce_configuration_revision_pkey
    PRIMARY KEY (tenant_id, store_id, outlet_id, version),
  CONSTRAINT commerce_configuration_revision_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT commerce_configuration_revision_version_positive
    CHECK (version > 0),
  CONSTRAINT commerce_configuration_revision_minimum_positive
    CHECK (minimum_order_subtotal_paise > 0),
  CONSTRAINT commerce_configuration_revision_delivery_fee_nonnegative
    CHECK (delivery_fee_paise >= 0),
  CONSTRAINT commerce_configuration_revision_threshold_valid
    CHECK (
      free_delivery_subtotal_threshold_paise >= minimum_order_subtotal_paise
    ),
  CONSTRAINT commerce_configuration_revision_actor_valid
    CHECK (
      btrim(created_by_actor_id) <> ''
      AND octet_length(created_by_actor_id) <= 256
    )
);

ALTER TABLE public.commerce_configuration_revision ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.commerce_configuration_revision FORCE ROW LEVEL SECURITY;

CREATE POLICY commerce_configuration_revision_tenant_isolation
  ON public.commerce_configuration_revision
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );

REVOKE ALL PRIVILEGES ON TABLE public.commerce_configuration_revision FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.commerce_configuration_revision TO zapna_core_runtime;
REVOKE UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER
  ON TABLE public.commerce_configuration_revision
  FROM zapna_core_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'V2-039 commercial revisions are immutable'
    USING ERRCODE = '23514';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER v2_039_commerce_configuration_revision_immutable
  BEFORE UPDATE OR DELETE ON public.commerce_configuration_revision
  FOR EACH ROW
  EXECUTE FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation();

REVOKE ALL PRIVILEGES
  ON FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation()
  FROM PUBLIC;
REVOKE ALL PRIVILEGES
  ON FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation()
  FROM zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  RAISE EXCEPTION 'V2-039 commercial revisions require a reviewed forward repair'
    USING ERRCODE = '55000';
END;
$$;
-- +goose StatementEnd
