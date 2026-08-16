-- +goose Up
CREATE TABLE public.customer_cart (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  cart_id UUID NOT NULL,
  customer_actor_id TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'active',
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, cart_id),
  CONSTRAINT customer_cart_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT customer_cart_actor_not_blank CHECK (btrim(customer_actor_id) <> ''),
  CONSTRAINT customer_cart_state_valid CHECK (state IN ('active', 'ordered')),
  CONSTRAINT customer_cart_version_positive CHECK (version > 0)
);

CREATE UNIQUE INDEX customer_cart_one_active_per_customer
  ON public.customer_cart (tenant_id, customer_actor_id)
  WHERE state = 'active';

CREATE TABLE public.customer_cart_line (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  cart_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  quantity INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, cart_id, listing_id),
  CONSTRAINT customer_cart_line_cart_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, cart_id)
    REFERENCES public.customer_cart (tenant_id, store_id, outlet_id, cart_id),
  CONSTRAINT customer_cart_line_listing_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id)
    REFERENCES public.listing (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT customer_cart_line_quantity_positive CHECK (quantity > 0)
);

CREATE TABLE public.checkout_quote (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  quote_id UUID NOT NULL,
  customer_actor_id TEXT NOT NULL,
  cart_id UUID NOT NULL,
  cart_version BIGINT NOT NULL,
  address_id UUID NOT NULL,
  address_version BIGINT NOT NULL,
  address_snapshot JSONB NOT NULL,
  serviceability_version BIGINT NOT NULL,
  window_slot_id UUID NOT NULL,
  window_snapshot JSONB NOT NULL,
  commercial_configuration_version BIGINT NOT NULL,
  lines_snapshot JSONB NOT NULL,
  subtotal_paise BIGINT NOT NULL,
  delivery_fee_paise BIGINT NOT NULL,
  total_paise BIGINT NOT NULL,
  payment_method TEXT NOT NULL,
  canonical_payload_hash TEXT NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, quote_id),
  CONSTRAINT checkout_quote_cart_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, cart_id)
    REFERENCES public.customer_cart (tenant_id, store_id, outlet_id, cart_id),
  CONSTRAINT checkout_quote_window_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, window_slot_id)
    REFERENCES public.fulfilment_window_slot (tenant_id, store_id, outlet_id, slot_id),
  CONSTRAINT checkout_quote_actor_not_blank CHECK (btrim(customer_actor_id) <> ''),
  CONSTRAINT checkout_quote_versions_positive CHECK (
    cart_version > 0
    AND address_version > 0
    AND serviceability_version > 0
    AND commercial_configuration_version > 0
  ),
  CONSTRAINT checkout_quote_snapshots_object CHECK (
    jsonb_typeof(address_snapshot) = 'object'
    AND jsonb_typeof(window_snapshot) = 'object'
    AND jsonb_typeof(lines_snapshot) = 'array'
  ),
  CONSTRAINT checkout_quote_money_nonnegative CHECK (
    subtotal_paise >= 0
    AND delivery_fee_paise >= 0
    AND total_paise >= 0
    AND total_paise = subtotal_paise + delivery_fee_paise
  ),
  CONSTRAINT checkout_quote_cod_only CHECK (payment_method = 'cod'),
  CONSTRAINT checkout_quote_hash_shape
    CHECK (canonical_payload_hash ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT checkout_quote_expiry_after_creation CHECK (expires_at > created_at)
);

CREATE TABLE public.commerce_order (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  order_id UUID NOT NULL,
  order_number TEXT NOT NULL,
  customer_actor_id TEXT NOT NULL,
  quote_id UUID NOT NULL,
  status TEXT NOT NULL,
  payment_method TEXT NOT NULL,
  subtotal_paise BIGINT NOT NULL,
  delivery_fee_paise BIGINT NOT NULL,
  total_paise BIGINT NOT NULL,
  cod_due_paise BIGINT NOT NULL,
  address_id UUID NOT NULL,
  address_version BIGINT NOT NULL,
  address_snapshot JSONB NOT NULL,
  window_slot_id UUID NOT NULL,
  window_snapshot JSONB NOT NULL,
  serviceability_version BIGINT NOT NULL,
  commercial_configuration_version BIGINT NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  admitted_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT commerce_order_tenant_order_unique UNIQUE (tenant_id, order_id),
  CONSTRAINT commerce_order_number_unique UNIQUE (tenant_id, order_number),
  CONSTRAINT commerce_order_quote_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, quote_id)
    REFERENCES public.checkout_quote (tenant_id, store_id, outlet_id, quote_id),
  CONSTRAINT commerce_order_window_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, window_slot_id)
    REFERENCES public.fulfilment_window_slot (tenant_id, store_id, outlet_id, slot_id),
  CONSTRAINT commerce_order_actor_not_blank CHECK (btrim(customer_actor_id) <> ''),
  CONSTRAINT commerce_order_number_not_blank CHECK (btrim(order_number) <> ''),
  CONSTRAINT commerce_order_status_valid CHECK (
    status IN (
      'confirmed',
      'scheduled',
      'picking',
      'packed',
      'rider_claimed',
      'out_for_delivery',
      'delivered',
      'cancelled',
      'delivery_failed'
    )
  ),
  CONSTRAINT commerce_order_cod_only CHECK (payment_method = 'cod'),
  CONSTRAINT commerce_order_money_nonnegative CHECK (
    subtotal_paise >= 0
    AND delivery_fee_paise >= 0
    AND total_paise >= 0
    AND cod_due_paise >= 0
    AND total_paise = subtotal_paise + delivery_fee_paise
    AND cod_due_paise <= total_paise
  ),
  CONSTRAINT commerce_order_versions_positive CHECK (
    address_version > 0
    AND serviceability_version > 0
    AND commercial_configuration_version > 0
    AND version > 0
  ),
  CONSTRAINT commerce_order_snapshots_object CHECK (
    jsonb_typeof(address_snapshot) = 'object'
    AND jsonb_typeof(window_snapshot) = 'object'
  )
);

CREATE TABLE public.commerce_order_line (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  order_id UUID NOT NULL,
  order_line_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  product_id UUID NOT NULL,
  approved_name TEXT NOT NULL,
  pack_snapshot JSONB NOT NULL,
  quantity INTEGER NOT NULL,
  unit_price_paise BIGINT NOT NULL,
  line_total_paise BIGINT NOT NULL,
  state TEXT NOT NULL DEFAULT 'reserved',
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, order_id, order_line_id),
  CONSTRAINT commerce_order_line_order_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, order_id)
    REFERENCES public.commerce_order (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT commerce_order_line_listing_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id)
    REFERENCES public.listing (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT commerce_order_line_name_not_blank CHECK (btrim(approved_name) <> ''),
  CONSTRAINT commerce_order_line_pack_object CHECK (jsonb_typeof(pack_snapshot) = 'object'),
  CONSTRAINT commerce_order_line_quantity_positive CHECK (quantity > 0),
  CONSTRAINT commerce_order_line_money_exact CHECK (
    unit_price_paise >= 0
    AND line_total_paise = unit_price_paise * quantity
  ),
  CONSTRAINT commerce_order_line_state_valid
    CHECK (state IN ('reserved', 'picked', 'unavailable', 'released', 'fulfilled')),
  CONSTRAINT commerce_order_line_version_positive CHECK (version > 0)
);

CREATE TABLE public.stock_commitment (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  commitment_id UUID NOT NULL,
  order_id UUID NOT NULL,
  order_line_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  quantity INTEGER NOT NULL,
  state TEXT NOT NULL,
  settled_at TIMESTAMPTZ,
  settlement_reason TEXT,
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, commitment_id),
  CONSTRAINT stock_commitment_order_line_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, order_id, order_line_id)
    REFERENCES public.commerce_order_line (
      tenant_id,
      store_id,
      outlet_id,
      order_id,
      order_line_id
    ),
  CONSTRAINT stock_commitment_listing_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id)
    REFERENCES public.listing_stock_account (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT stock_commitment_order_line_unique
    UNIQUE (tenant_id, store_id, outlet_id, order_id, order_line_id),
  CONSTRAINT stock_commitment_quantity_positive CHECK (quantity > 0),
  CONSTRAINT stock_commitment_state_valid
    CHECK (state IN ('reserved', 'fulfilled', 'unavailable', 'released')),
  CONSTRAINT stock_commitment_settlement_consistent CHECK (
    (state = 'reserved' AND settled_at IS NULL AND settlement_reason IS NULL)
    OR
    (
      state <> 'reserved'
      AND settled_at IS NOT NULL
      AND settlement_reason IS NOT NULL
      AND btrim(settlement_reason) <> ''
    )
  ),
  CONSTRAINT stock_commitment_version_positive CHECK (version > 0)
);

CREATE TABLE public.order_status_event (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  event_id UUID NOT NULL,
  order_id UUID NOT NULL,
  from_status TEXT,
  to_status TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  reason_code TEXT,
  idempotency_key_hash TEXT NOT NULL,
  occurred_at TIMESTAMPTZ NOT NULL,
  metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
  PRIMARY KEY (tenant_id, store_id, outlet_id, event_id),
  CONSTRAINT order_status_event_order_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, order_id)
    REFERENCES public.commerce_order (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT order_status_event_actor_not_blank CHECK (btrim(actor_id) <> ''),
  CONSTRAINT order_status_event_hash_shape
    CHECK (idempotency_key_hash ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT order_status_event_metadata_object CHECK (jsonb_typeof(metadata) = 'object')
);

ALTER TABLE public.fulfilment_window_booking
  ADD CONSTRAINT fulfilment_window_booking_order_fk
  FOREIGN KEY (tenant_id, store_id, outlet_id, order_id)
  REFERENCES public.commerce_order (tenant_id, store_id, outlet_id, order_id);

ALTER TABLE public.customer_cart ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.customer_cart FORCE ROW LEVEL SECURITY;
ALTER TABLE public.customer_cart_line ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.customer_cart_line FORCE ROW LEVEL SECURITY;
ALTER TABLE public.checkout_quote ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.checkout_quote FORCE ROW LEVEL SECURITY;
ALTER TABLE public.commerce_order ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.commerce_order FORCE ROW LEVEL SECURITY;
ALTER TABLE public.commerce_order_line ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.commerce_order_line FORCE ROW LEVEL SECURITY;
ALTER TABLE public.stock_commitment ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.stock_commitment FORCE ROW LEVEL SECURITY;
ALTER TABLE public.order_status_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.order_status_event FORCE ROW LEVEL SECURITY;

CREATE POLICY customer_cart_tenant_isolation ON public.customer_cart
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY customer_cart_line_tenant_isolation ON public.customer_cart_line
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY checkout_quote_tenant_isolation ON public.checkout_quote
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY commerce_order_tenant_isolation ON public.commerce_order
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY commerce_order_line_tenant_isolation ON public.commerce_order_line
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY stock_commitment_tenant_isolation ON public.stock_commitment
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY order_status_event_tenant_isolation ON public.order_status_event
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);

REVOKE ALL ON TABLE public.customer_cart,
  public.customer_cart_line,
  public.checkout_quote,
  public.commerce_order,
  public.commerce_order_line,
  public.stock_commitment,
  public.order_status_event
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

GRANT SELECT, INSERT, UPDATE ON TABLE public.customer_cart TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.customer_cart_line TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.checkout_quote TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.commerce_order TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.commerce_order_line TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.stock_commitment TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.order_status_event TO zapna_core_runtime;
GRANT SELECT ON TABLE public.listing, public.product,
  public.commerce_configuration_revision
  TO zapna_core_runtime;
GRANT SELECT, UPDATE ON TABLE public.stock_snapshot TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.fulfilment_window_template TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.fulfilment_window_slot TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.fulfilment_window_booking TO zapna_core_runtime;
GRANT INSERT ON TABLE public.fulfilment_window_event TO zapna_core_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_admit_cod_order(
  p_tenant_id UUID,
  p_customer_actor_id TEXT,
  p_quote_id UUID,
  p_order_id UUID,
  p_booking_id UUID,
  p_event_id UUID,
  p_request_hash TEXT,
  p_admitted_at TIMESTAMPTZ
)
RETURNS TABLE (
  admitted_order_id UUID,
  admitted_order_number TEXT,
  admitted_status TEXT,
  admitted_subtotal_paise BIGINT,
  admitted_delivery_fee_paise BIGINT,
  admitted_total_paise BIGINT,
  admitted_cod_due_paise BIGINT
)
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
DECLARE
  quote_row public.checkout_quote%ROWTYPE;
  cart_row public.customer_cart%ROWTYPE;
  slot_row public.fulfilment_window_slot%ROWTYPE;
  configuration_row public.commerce_configuration_revision%ROWTYPE;
  line_row RECORD;
  line_count INTEGER;
  expected_subtotal BIGINT;
  expected_delivery_fee BIGINT;
  expected_lines_snapshot JSONB;
  expected_window_snapshot JSONB;
  order_number_value TEXT;
  order_line_id_value UUID;
  account_available_after BIGINT;
BEGIN
  IF p_tenant_id IS NULL
    OR p_customer_actor_id IS NULL
    OR btrim(p_customer_actor_id) = ''
    OR p_quote_id IS NULL
    OR p_order_id IS NULL
    OR p_booking_id IS NULL
    OR p_event_id IS NULL
    OR p_request_hash !~ '^sha256:[0-9a-f]{64}$'
    OR p_admitted_at IS NULL
    OR p_admitted_at > statement_timestamp()
    OR p_tenant_id IS DISTINCT FROM
      NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR p_customer_actor_id IS DISTINCT FROM
      NULLIF(current_setting('app.actor_id', true), '')
  THEN
    RAISE EXCEPTION 'order.admission_unauthorized' USING ERRCODE = '42501';
  END IF;

  SELECT quote.*
    INTO quote_row
    FROM public.checkout_quote AS quote
    WHERE quote.tenant_id = p_tenant_id
      AND quote.quote_id = p_quote_id
      AND quote.customer_actor_id = p_customer_actor_id
    ;
  IF NOT FOUND
    OR quote_row.payment_method <> 'cod'
    OR quote_row.expires_at <= p_admitted_at
  THEN
    RAISE EXCEPTION 'order.quote_stale' USING ERRCODE = 'P0001';
  END IF;

  SELECT cart.*
    INTO cart_row
    FROM public.customer_cart AS cart
    WHERE cart.tenant_id = quote_row.tenant_id
      AND cart.store_id = quote_row.store_id
      AND cart.outlet_id = quote_row.outlet_id
      AND cart.cart_id = quote_row.cart_id
      AND cart.customer_actor_id = p_customer_actor_id
    FOR UPDATE;
  IF NOT FOUND
    OR cart_row.state <> 'active'
    OR cart_row.version <> quote_row.cart_version
  THEN
    RAISE EXCEPTION 'order.cart_changed' USING ERRCODE = 'P0001';
  END IF;

  SELECT slot.*
    INTO slot_row
    FROM public.fulfilment_window_slot AS slot
    WHERE slot.tenant_id = quote_row.tenant_id
      AND slot.store_id = quote_row.store_id
      AND slot.outlet_id = quote_row.outlet_id
      AND slot.slot_id = quote_row.window_slot_id
    FOR UPDATE;
  IF NOT FOUND
    OR slot_row.mode <> 'delivery'
    OR slot_row.state <> 'open'
    OR slot_row.cutoff_at <= p_admitted_at
    OR slot_row.starts_at <= p_admitted_at
    OR slot_row.booked_count >= slot_row.capacity
  THEN
    RAISE EXCEPTION 'order.window_unavailable' USING ERRCODE = 'P0001';
  END IF;

  expected_window_snapshot := jsonb_build_object(
    'slot_id', slot_row.slot_id,
    'starts_at', slot_row.starts_at,
    'ends_at', slot_row.ends_at,
    'mode', slot_row.mode,
    'version', slot_row.version
  );
  IF quote_row.window_snapshot IS DISTINCT FROM expected_window_snapshot
  THEN
    RAISE EXCEPTION 'order.window_unavailable' USING ERRCODE = 'P0001';
  END IF;

  SELECT configuration.*
    INTO configuration_row
    FROM public.commerce_configuration_revision AS configuration
    WHERE configuration.tenant_id = quote_row.tenant_id
      AND configuration.store_id = quote_row.store_id
      AND configuration.outlet_id = quote_row.outlet_id
    ORDER BY configuration.version DESC
    LIMIT 1;
  IF NOT FOUND
    OR configuration_row.version <> quote_row.commercial_configuration_version
  THEN
    RAISE EXCEPTION 'order.quote_stale' USING ERRCODE = 'P0001';
  END IF;

  -- Lock every mutable product fact in one stable listing order before any
  -- stock or order write. This makes mixed-line admission all-or-nothing and
  -- prevents opposite cart line orders from deadlocking.
  PERFORM cart_line.listing_id
    FROM public.customer_cart_line AS cart_line
    JOIN public.listing AS listing
      ON listing.tenant_id = cart_line.tenant_id
      AND listing.store_id = cart_line.store_id
      AND listing.outlet_id = cart_line.outlet_id
      AND listing.listing_id = cart_line.listing_id
    JOIN public.product AS product
      ON product.tenant_id = listing.tenant_id
      AND product.store_id = listing.store_id
      AND product.outlet_id = listing.outlet_id
      AND product.product_id = listing.product_id
    JOIN public.listing_stock_account AS account
      ON account.tenant_id = listing.tenant_id
      AND account.store_id = listing.store_id
      AND account.outlet_id = listing.outlet_id
      AND account.listing_id = listing.listing_id
    JOIN public.stock_snapshot AS snapshot
      ON snapshot.tenant_id = listing.tenant_id
      AND snapshot.store_id = listing.store_id
      AND snapshot.outlet_id = listing.outlet_id
      AND snapshot.listing_id = listing.listing_id
    WHERE cart_line.tenant_id = cart_row.tenant_id
      AND cart_line.store_id = cart_row.store_id
      AND cart_line.outlet_id = cart_row.outlet_id
      AND cart_line.cart_id = cart_row.cart_id
    ORDER BY cart_line.listing_id
    FOR UPDATE OF account, snapshot;

  SELECT
    count(*)::INTEGER,
    COALESCE(sum(listing.selling_price_paise::BIGINT * cart_line.quantity), 0),
    COALESCE(
      jsonb_agg(
        jsonb_build_object(
          'listing_id', listing.listing_id,
          'product_id', product.product_id,
          'approved_name', product.display_name,
          'pack_size', product.pack_size,
          'unit_of_measure', product.unit_of_measure,
          'listing_version', listing.version,
          'stock_version', snapshot.version,
          'unit_price_paise', listing.selling_price_paise,
          'quantity', cart_line.quantity,
          'line_total_paise', listing.selling_price_paise::BIGINT * cart_line.quantity
        )
        ORDER BY listing.listing_id
      ),
      '[]'::JSONB
    )
    INTO line_count, expected_subtotal, expected_lines_snapshot
    FROM public.customer_cart_line AS cart_line
    JOIN public.listing AS listing
      ON listing.tenant_id = cart_line.tenant_id
      AND listing.store_id = cart_line.store_id
      AND listing.outlet_id = cart_line.outlet_id
      AND listing.listing_id = cart_line.listing_id
    JOIN public.product AS product
      ON product.tenant_id = listing.tenant_id
      AND product.store_id = listing.store_id
      AND product.outlet_id = listing.outlet_id
      AND product.product_id = listing.product_id
    JOIN public.listing_stock_account AS account
      ON account.tenant_id = listing.tenant_id
      AND account.store_id = listing.store_id
      AND account.outlet_id = listing.outlet_id
      AND account.listing_id = listing.listing_id
    JOIN public.stock_snapshot AS snapshot
      ON snapshot.tenant_id = listing.tenant_id
      AND snapshot.store_id = listing.store_id
      AND snapshot.outlet_id = listing.outlet_id
      AND snapshot.listing_id = listing.listing_id
    WHERE cart_line.tenant_id = cart_row.tenant_id
      AND cart_line.store_id = cart_row.store_id
      AND cart_line.outlet_id = cart_row.outlet_id
      AND cart_line.cart_id = cart_row.cart_id;

  IF line_count = 0
    OR EXISTS (
      SELECT 1
      FROM public.customer_cart_line AS cart_line
      JOIN public.listing AS listing
        ON listing.tenant_id = cart_line.tenant_id
        AND listing.store_id = cart_line.store_id
        AND listing.outlet_id = cart_line.outlet_id
        AND listing.listing_id = cart_line.listing_id
      JOIN public.product AS product
        ON product.tenant_id = listing.tenant_id
        AND product.store_id = listing.store_id
        AND product.outlet_id = listing.outlet_id
        AND product.product_id = listing.product_id
      JOIN public.listing_stock_account AS account
        ON account.tenant_id = listing.tenant_id
        AND account.store_id = listing.store_id
        AND account.outlet_id = listing.outlet_id
        AND account.listing_id = listing.listing_id
      WHERE cart_line.tenant_id = cart_row.tenant_id
        AND cart_line.store_id = cart_row.store_id
        AND cart_line.outlet_id = cart_row.outlet_id
        AND cart_line.cart_id = cart_row.cart_id
        AND (
          listing.status <> 'published'
          OR NOT listing.is_orderable
          OR listing.primary_image_state <> 'ready'
          OR listing.selling_price_paise IS NULL
          OR product.status <> 'published'
          OR product.image_upload_id IS NULL
          OR account.online_suppressed_at IS NOT NULL
        )
    )
    OR quote_row.lines_snapshot IS DISTINCT FROM expected_lines_snapshot
  THEN
    RAISE EXCEPTION 'order.catalog_changed' USING ERRCODE = 'P0001';
  END IF;

  IF EXISTS (
    SELECT 1
    FROM public.customer_cart_line AS cart_line
    JOIN public.listing_stock_account AS account
      ON account.tenant_id = cart_line.tenant_id
      AND account.store_id = cart_line.store_id
      AND account.outlet_id = cart_line.outlet_id
      AND account.listing_id = cart_line.listing_id
    WHERE cart_line.tenant_id = cart_row.tenant_id
      AND cart_line.store_id = cart_row.store_id
      AND cart_line.outlet_id = cart_row.outlet_id
      AND cart_line.cart_id = cart_row.cart_id
      AND account.available_to_sell < cart_line.quantity
  )
  THEN
    RAISE EXCEPTION 'order.insufficient_stock' USING ERRCODE = 'P0001';
  END IF;

  expected_delivery_fee := CASE
    WHEN expected_subtotal >= configuration_row.free_delivery_subtotal_threshold_paise
      THEN 0
    ELSE configuration_row.delivery_fee_paise
  END;
  IF expected_subtotal < configuration_row.minimum_order_subtotal_paise
    OR quote_row.subtotal_paise <> expected_subtotal
    OR quote_row.delivery_fee_paise <> expected_delivery_fee
    OR quote_row.total_paise <> expected_subtotal + expected_delivery_fee
  THEN
    RAISE EXCEPTION 'order.quote_stale' USING ERRCODE = 'P0001';
  END IF;

  order_number_value := 'ZP-' || left(replace(p_order_id::TEXT, '-', ''), 12);
  INSERT INTO public.commerce_order (
    tenant_id, store_id, outlet_id, order_id, order_number,
    customer_actor_id, quote_id, status, payment_method,
    subtotal_paise, delivery_fee_paise, total_paise, cod_due_paise,
    address_id, address_version, address_snapshot,
    window_slot_id, window_snapshot, serviceability_version,
    commercial_configuration_version, version, admitted_at, updated_at
  )
  VALUES (
    quote_row.tenant_id, quote_row.store_id, quote_row.outlet_id,
    p_order_id, order_number_value, p_customer_actor_id, quote_row.quote_id,
    'confirmed', 'cod', quote_row.subtotal_paise,
    quote_row.delivery_fee_paise, quote_row.total_paise, quote_row.total_paise,
    quote_row.address_id, quote_row.address_version, quote_row.address_snapshot,
    quote_row.window_slot_id, quote_row.window_snapshot,
    quote_row.serviceability_version,
    quote_row.commercial_configuration_version, 1, p_admitted_at, p_admitted_at
  );

  FOR line_row IN
    SELECT
      cart_line.listing_id,
      cart_line.quantity,
      listing.product_id,
      listing.selling_price_paise::BIGINT AS unit_price_paise,
      product.display_name,
      product.pack_size,
      product.unit_of_measure
    FROM public.customer_cart_line AS cart_line
    JOIN public.listing AS listing
      ON listing.tenant_id = cart_line.tenant_id
      AND listing.store_id = cart_line.store_id
      AND listing.outlet_id = cart_line.outlet_id
      AND listing.listing_id = cart_line.listing_id
    JOIN public.product AS product
      ON product.tenant_id = listing.tenant_id
      AND product.store_id = listing.store_id
      AND product.outlet_id = listing.outlet_id
      AND product.product_id = listing.product_id
    WHERE cart_line.tenant_id = cart_row.tenant_id
      AND cart_line.store_id = cart_row.store_id
      AND cart_line.outlet_id = cart_row.outlet_id
      AND cart_line.cart_id = cart_row.cart_id
    ORDER BY cart_line.listing_id
  LOOP
    order_line_id_value := gen_random_uuid();
    INSERT INTO public.commerce_order_line (
      tenant_id, store_id, outlet_id, order_id, order_line_id,
      listing_id, product_id, approved_name, pack_snapshot, quantity,
      unit_price_paise, line_total_paise, state, version,
      created_at, updated_at
    )
    VALUES (
      quote_row.tenant_id, quote_row.store_id, quote_row.outlet_id,
      p_order_id, order_line_id_value, line_row.listing_id,
      line_row.product_id, line_row.display_name,
      jsonb_build_object(
        'pack_size', line_row.pack_size,
        'unit_of_measure', line_row.unit_of_measure
      ),
      line_row.quantity, line_row.unit_price_paise,
      line_row.unit_price_paise * line_row.quantity,
      'reserved', 1, p_admitted_at, p_admitted_at
    );

    UPDATE public.listing_stock_account AS account
      SET active_unfulfilled_commitments =
            account.active_unfulfilled_commitments + line_row.quantity,
          available_to_sell = GREATEST(
            account.imported_on_hand
              - (account.active_unfulfilled_commitments + line_row.quantity)
              - account.fulfilled_consumption_after_source_observed_at,
            0
          ),
          version = account.version + 1,
          updated_at = p_admitted_at
      WHERE account.tenant_id = quote_row.tenant_id
        AND account.store_id = quote_row.store_id
        AND account.outlet_id = quote_row.outlet_id
        AND account.listing_id = line_row.listing_id
        AND account.available_to_sell >= line_row.quantity
      RETURNING account.available_to_sell INTO account_available_after;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.insufficient_stock' USING ERRCODE = 'P0001';
    END IF;

    UPDATE public.stock_snapshot AS snapshot
      SET quantity_available = account_available_after::TEXT || '.000',
          stock_state = CASE
            WHEN account_available_after > 0 THEN 'in_stock'
            ELSE 'out_of_stock'
          END,
          version = snapshot.version + 1,
          freshness_at = p_admitted_at,
          updated_at = p_admitted_at
      WHERE snapshot.tenant_id = quote_row.tenant_id
        AND snapshot.store_id = quote_row.store_id
        AND snapshot.outlet_id = quote_row.outlet_id
        AND snapshot.listing_id = line_row.listing_id;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.catalog_changed' USING ERRCODE = 'P0001';
    END IF;

    INSERT INTO public.stock_commitment (
      tenant_id, store_id, outlet_id, commitment_id, order_id,
      order_line_id, listing_id, quantity, state, version,
      created_at, updated_at
    )
    VALUES (
      quote_row.tenant_id, quote_row.store_id, quote_row.outlet_id,
      gen_random_uuid(), p_order_id, order_line_id_value,
      line_row.listing_id, line_row.quantity, 'reserved', 1,
      p_admitted_at, p_admitted_at
    );
  END LOOP;

  UPDATE public.fulfilment_window_slot AS slot
    SET booked_count = slot.booked_count + 1,
        version = slot.version + 1
    WHERE slot.tenant_id = quote_row.tenant_id
      AND slot.store_id = quote_row.store_id
      AND slot.outlet_id = quote_row.outlet_id
      AND slot.slot_id = quote_row.window_slot_id
      AND slot.state = 'open'
      AND slot.booked_count < slot.capacity;
  IF NOT FOUND
  THEN
    RAISE EXCEPTION 'order.window_unavailable' USING ERRCODE = 'P0001';
  END IF;

  INSERT INTO public.fulfilment_window_booking (
    booking_id, tenant_id, store_id, outlet_id, order_id, slot_id,
    snapshot, state, version, booked_at
  )
  VALUES (
    p_booking_id, quote_row.tenant_id, quote_row.store_id,
    quote_row.outlet_id, p_order_id, quote_row.window_slot_id,
    quote_row.window_snapshot, 'active', 1, p_admitted_at
  );

  INSERT INTO public.order_status_event (
    tenant_id, store_id, outlet_id, event_id, order_id,
    from_status, to_status, actor_id, idempotency_key_hash,
    occurred_at, metadata
  )
  VALUES (
    quote_row.tenant_id, quote_row.store_id, quote_row.outlet_id,
    p_event_id, p_order_id, NULL, 'confirmed', p_customer_actor_id,
    p_request_hash, p_admitted_at, '{}'::JSONB
  );

  INSERT INTO public.fulfilment_window_event (
    event_id, tenant_id, store_id, outlet_id, subject_type, subject_id,
    event_type, actor_type, actor_id, correlation_id, metadata, created_at
  )
  VALUES (
    gen_random_uuid(), quote_row.tenant_id, quote_row.store_id,
    quote_row.outlet_id, 'booking', p_booking_id, 'booking',
    'customer', p_customer_actor_id, p_order_id, '{}'::JSONB, p_admitted_at
  );

  UPDATE public.customer_cart AS cart
    SET state = 'ordered',
        version = cart.version + 1,
        updated_at = p_admitted_at
    WHERE cart.tenant_id = cart_row.tenant_id
      AND cart.store_id = cart_row.store_id
      AND cart.outlet_id = cart_row.outlet_id
      AND cart.cart_id = cart_row.cart_id
      AND cart.state = 'active'
      AND cart.version = cart_row.version;
  IF NOT FOUND
  THEN
    RAISE EXCEPTION 'order.cart_changed' USING ERRCODE = 'P0001';
  END IF;

  RETURN QUERY SELECT
    p_order_id,
    order_number_value,
    'confirmed'::TEXT,
    quote_row.subtotal_paise,
    quote_row.delivery_fee_paise,
    quote_row.total_paise,
    quote_row.total_paise;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_068_admit_cod_order(
  UUID, TEXT, UUID, UUID, UUID, UUID, TEXT, TIMESTAMPTZ
) FROM PUBLIC, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_068_admit_cod_order(
  UUID, TEXT, UUID, UUID, UUID, UUID, TEXT, TIMESTAMPTZ
) TO zapna_core_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_reject_immutable_row_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
BEGIN
  RAISE EXCEPTION '% rows are immutable', TG_TABLE_NAME
    USING ERRCODE = '23514';
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_protect_order_identity()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
    OR NEW.store_id IS DISTINCT FROM OLD.store_id
    OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
    OR NEW.order_id IS DISTINCT FROM OLD.order_id
    OR NEW.order_number IS DISTINCT FROM OLD.order_number
    OR NEW.customer_actor_id IS DISTINCT FROM OLD.customer_actor_id
    OR NEW.quote_id IS DISTINCT FROM OLD.quote_id
    OR NEW.payment_method IS DISTINCT FROM OLD.payment_method
    OR NEW.subtotal_paise IS DISTINCT FROM OLD.subtotal_paise
    OR NEW.delivery_fee_paise IS DISTINCT FROM OLD.delivery_fee_paise
    OR NEW.total_paise IS DISTINCT FROM OLD.total_paise
    OR NEW.address_id IS DISTINCT FROM OLD.address_id
    OR NEW.address_version IS DISTINCT FROM OLD.address_version
    OR NEW.address_snapshot IS DISTINCT FROM OLD.address_snapshot
    OR NEW.window_slot_id IS DISTINCT FROM OLD.window_slot_id
    OR NEW.window_snapshot IS DISTINCT FROM OLD.window_snapshot
    OR NEW.serviceability_version IS DISTINCT FROM OLD.serviceability_version
    OR NEW.commercial_configuration_version IS DISTINCT FROM OLD.commercial_configuration_version
    OR NEW.admitted_at IS DISTINCT FROM OLD.admitted_at
  THEN
    RAISE EXCEPTION 'commerce_order identity and snapshot facts are immutable'
      USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_protect_order_line_snapshot()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
    OR NEW.store_id IS DISTINCT FROM OLD.store_id
    OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
    OR NEW.order_id IS DISTINCT FROM OLD.order_id
    OR NEW.order_line_id IS DISTINCT FROM OLD.order_line_id
    OR NEW.listing_id IS DISTINCT FROM OLD.listing_id
    OR NEW.product_id IS DISTINCT FROM OLD.product_id
    OR NEW.approved_name IS DISTINCT FROM OLD.approved_name
    OR NEW.pack_snapshot IS DISTINCT FROM OLD.pack_snapshot
    OR NEW.quantity IS DISTINCT FROM OLD.quantity
    OR NEW.unit_price_paise IS DISTINCT FROM OLD.unit_price_paise
    OR NEW.line_total_paise IS DISTINCT FROM OLD.line_total_paise
    OR NEW.created_at IS DISTINCT FROM OLD.created_at
  THEN
    RAISE EXCEPTION 'commerce_order_line snapshot facts are immutable'
      USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_protect_stock_commitment_identity()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
    OR NEW.store_id IS DISTINCT FROM OLD.store_id
    OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
    OR NEW.commitment_id IS DISTINCT FROM OLD.commitment_id
    OR NEW.order_id IS DISTINCT FROM OLD.order_id
    OR NEW.order_line_id IS DISTINCT FROM OLD.order_line_id
    OR NEW.listing_id IS DISTINCT FROM OLD.listing_id
    OR NEW.quantity IS DISTINCT FROM OLD.quantity
    OR NEW.created_at IS DISTINCT FROM OLD.created_at
  THEN
    RAISE EXCEPTION 'stock_commitment identity facts are immutable'
      USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER checkout_quote_snapshot_immutable
  BEFORE UPDATE OR DELETE ON public.checkout_quote
  FOR EACH ROW EXECUTE FUNCTION public.v2_068_reject_immutable_row_mutation();
CREATE TRIGGER commerce_order_identity_immutable
  BEFORE UPDATE ON public.commerce_order
  FOR EACH ROW EXECUTE FUNCTION public.v2_068_protect_order_identity();
CREATE TRIGGER commerce_order_line_snapshot_immutable
  BEFORE UPDATE ON public.commerce_order_line
  FOR EACH ROW EXECUTE FUNCTION public.v2_068_protect_order_line_snapshot();
CREATE TRIGGER stock_commitment_identity_immutable
  BEFORE UPDATE ON public.stock_commitment
  FOR EACH ROW EXECUTE FUNCTION public.v2_068_protect_stock_commitment_identity();
CREATE TRIGGER order_status_event_append_only
  BEFORE UPDATE OR DELETE ON public.order_status_event
  FOR EACH ROW EXECUTE FUNCTION public.v2_068_reject_immutable_row_mutation();

REVOKE ALL ON FUNCTION public.v2_068_reject_immutable_row_mutation()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON FUNCTION public.v2_068_protect_order_identity()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON FUNCTION public.v2_068_protect_order_line_snapshot()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON FUNCTION public.v2_068_protect_stock_commitment_identity()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

-- +goose Down
-- Expand-only V2-068 order admission history is preserved.
-- Any rollback or repair requires a new reviewed forward migration.
