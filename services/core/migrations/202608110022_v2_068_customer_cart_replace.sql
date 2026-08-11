-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.v2_068_replace_customer_cart(
  p_tenant_id UUID,
  p_customer_actor_id TEXT,
  p_store_id UUID,
  p_outlet_id UUID,
  p_new_cart_id UUID,
  p_expected_version BIGINT,
  p_lines JSONB,
  p_updated_at TIMESTAMPTZ
)
RETURNS TABLE (
  replaced_cart_id UUID,
  replaced_version BIGINT
)
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
DECLARE
  cart_row public.customer_cart%ROWTYPE;
  next_version BIGINT;
  line_count INTEGER;
BEGIN
  IF p_tenant_id IS NULL
    OR p_customer_actor_id IS NULL
    OR btrim(p_customer_actor_id) = ''
    OR p_store_id IS NULL
    OR p_outlet_id IS NULL
    OR p_new_cart_id IS NULL
    OR p_expected_version < 0
    OR p_lines IS NULL
    OR jsonb_typeof(p_lines) <> 'array'
    OR p_updated_at IS NULL
    OR p_updated_at > statement_timestamp()
    OR p_tenant_id IS DISTINCT FROM
      NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR p_customer_actor_id IS DISTINCT FROM
      NULLIF(current_setting('app.actor_id', true), '')
  THEN
    RAISE EXCEPTION 'cart.unauthorized' USING ERRCODE = '42501';
  END IF;

  line_count := jsonb_array_length(p_lines);
  IF line_count > 99
    OR EXISTS (
      SELECT 1
      FROM jsonb_to_recordset(p_lines) AS requested(listing_id UUID, quantity INTEGER)
      WHERE requested.listing_id IS NULL
        OR requested.quantity < 1
        OR requested.quantity > 99
    )
    OR (
      SELECT count(DISTINCT requested.listing_id)
      FROM jsonb_to_recordset(p_lines) AS requested(listing_id UUID, quantity INTEGER)
    ) <> line_count
  THEN
    RAISE EXCEPTION 'cart.catalog_changed' USING ERRCODE = 'P0001';
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM public.store
    JOIN public.outlet
      ON outlet.tenant_id = store.tenant_id
      AND outlet.store_id = store.store_id
    WHERE store.tenant_id = p_tenant_id
      AND store.store_id = p_store_id
      AND outlet.outlet_id = p_outlet_id
      AND store.status = 'active'
      AND outlet.status = 'active'
  )
  THEN
    RAISE EXCEPTION 'cart.catalog_changed' USING ERRCODE = 'P0001';
  END IF;

  SELECT cart.*
    INTO cart_row
    FROM public.customer_cart AS cart
    WHERE cart.tenant_id = p_tenant_id
      AND cart.customer_actor_id = p_customer_actor_id
      AND cart.state = 'active'
    FOR UPDATE;

  IF FOUND
  THEN
    IF cart_row.store_id <> p_store_id
      OR cart_row.outlet_id <> p_outlet_id
      OR cart_row.version <> p_expected_version
    THEN
      RAISE EXCEPTION 'cart.version_conflict' USING ERRCODE = 'P0001';
    END IF;
    next_version := cart_row.version + 1;
  ELSE
    IF p_expected_version <> 0
    THEN
      RAISE EXCEPTION 'cart.version_conflict' USING ERRCODE = 'P0001';
    END IF;
    INSERT INTO public.customer_cart (
      tenant_id, store_id, outlet_id, cart_id, customer_actor_id,
      state, version, created_at, updated_at
    )
    VALUES (
      p_tenant_id, p_store_id, p_outlet_id, p_new_cart_id,
      p_customer_actor_id, 'active', 1, p_updated_at, p_updated_at
    );
    cart_row.tenant_id := p_tenant_id;
    cart_row.store_id := p_store_id;
    cart_row.outlet_id := p_outlet_id;
    cart_row.cart_id := p_new_cart_id;
    next_version := 1;
  END IF;

  IF (
    SELECT count(*)
    FROM jsonb_to_recordset(p_lines) AS requested(listing_id UUID, quantity INTEGER)
    JOIN public.listing
      ON listing.tenant_id = p_tenant_id
      AND listing.store_id = p_store_id
      AND listing.outlet_id = p_outlet_id
      AND listing.listing_id = requested.listing_id
    JOIN public.product
      ON product.tenant_id = listing.tenant_id
      AND product.store_id = listing.store_id
      AND product.outlet_id = listing.outlet_id
      AND product.product_id = listing.product_id
    JOIN public.listing_stock_account AS account
      ON account.tenant_id = listing.tenant_id
      AND account.store_id = listing.store_id
      AND account.outlet_id = listing.outlet_id
      AND account.listing_id = listing.listing_id
    JOIN public.stock_snapshot AS stock
      ON stock.tenant_id = listing.tenant_id
      AND stock.store_id = listing.store_id
      AND stock.outlet_id = listing.outlet_id
      AND stock.listing_id = listing.listing_id
    WHERE listing.status = 'published'
      AND listing.is_orderable
      AND listing.primary_image_state = 'ready'
      AND listing.selling_price_paise IS NOT NULL
      AND product.status = 'published'
      AND product.image_upload_id IS NOT NULL
      AND account.online_suppressed_at IS NULL
  ) <> line_count
  THEN
    RAISE EXCEPTION 'cart.catalog_changed' USING ERRCODE = 'P0001';
  END IF;

  IF EXISTS (
    SELECT 1
    FROM jsonb_to_recordset(p_lines) AS requested(listing_id UUID, quantity INTEGER)
    JOIN public.listing_stock_account AS account
      ON account.tenant_id = p_tenant_id
      AND account.store_id = p_store_id
      AND account.outlet_id = p_outlet_id
      AND account.listing_id = requested.listing_id
    WHERE account.available_to_sell < requested.quantity
  )
  THEN
    RAISE EXCEPTION 'cart.stock_changed' USING ERRCODE = 'P0001';
  END IF;

  DELETE FROM public.customer_cart_line
    WHERE tenant_id = cart_row.tenant_id
      AND store_id = cart_row.store_id
      AND outlet_id = cart_row.outlet_id
      AND cart_id = cart_row.cart_id;

  INSERT INTO public.customer_cart_line (
    tenant_id, store_id, outlet_id, cart_id, listing_id, quantity,
    created_at, updated_at
  )
  SELECT
    p_tenant_id, p_store_id, p_outlet_id, cart_row.cart_id,
    requested.listing_id, requested.quantity, p_updated_at, p_updated_at
  FROM jsonb_to_recordset(p_lines) AS requested(listing_id UUID, quantity INTEGER);

  IF next_version > 1
  THEN
    UPDATE public.customer_cart
      SET version = next_version,
          updated_at = p_updated_at
      WHERE tenant_id = cart_row.tenant_id
        AND store_id = cart_row.store_id
        AND outlet_id = cart_row.outlet_id
        AND cart_id = cart_row.cart_id
        AND state = 'active'
        AND version = p_expected_version;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'cart.version_conflict' USING ERRCODE = 'P0001';
    END IF;
  END IF;

  RETURN QUERY SELECT cart_row.cart_id, next_version;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_068_replace_customer_cart(
  UUID, TEXT, UUID, UUID, UUID, BIGINT, JSONB, TIMESTAMPTZ
) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.v2_068_replace_customer_cart(
  UUID, TEXT, UUID, UUID, UUID, BIGINT, JSONB, TIMESTAMPTZ
) TO zapna_core_runtime;

-- +goose Down
DROP FUNCTION IF EXISTS public.v2_068_replace_customer_cart(
  UUID, TEXT, UUID, UUID, UUID, BIGINT, JSONB, TIMESTAMPTZ
);
