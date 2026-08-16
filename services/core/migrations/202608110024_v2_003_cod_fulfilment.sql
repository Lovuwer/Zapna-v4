-- +goose Up
CREATE TABLE public.picking_task (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  task_id UUID NOT NULL,
  order_id UUID NOT NULL,
  state TEXT NOT NULL DEFAULT 'available',
  picker_actor_id TEXT,
  version BIGINT NOT NULL DEFAULT 1,
  available_at TIMESTAMPTZ NOT NULL,
  claimed_at TIMESTAMPTZ,
  packed_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, task_id),
  CONSTRAINT picking_task_order_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, order_id)
    REFERENCES public.commerce_order (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT picking_task_one_per_order
    UNIQUE (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT picking_task_state_valid
    CHECK (state IN ('available', 'claimed', 'packed', 'cancelled')),
  CONSTRAINT picking_task_actor_consistent CHECK (
    (state IN ('available', 'cancelled') AND picker_actor_id IS NULL)
    OR
    (
      state IN ('claimed', 'packed')
      AND picker_actor_id IS NOT NULL
      AND btrim(picker_actor_id) <> ''
      AND claimed_at IS NOT NULL
    )
  ),
  CONSTRAINT picking_task_packed_consistent
    CHECK ((state = 'packed') = (packed_at IS NOT NULL)),
  CONSTRAINT picking_task_version_positive CHECK (version > 0)
);

CREATE TABLE public.delivery_task (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  task_id UUID NOT NULL,
  order_id UUID NOT NULL,
  state TEXT NOT NULL DEFAULT 'available',
  rider_actor_id TEXT,
  cod_due_paise BIGINT NOT NULL,
  cod_collected_paise BIGINT NOT NULL DEFAULT 0,
  failure_reason TEXT,
  version BIGINT NOT NULL DEFAULT 1,
  available_at TIMESTAMPTZ NOT NULL,
  claimed_at TIMESTAMPTZ,
  picked_up_at TIMESTAMPTZ,
  out_for_delivery_at TIMESTAMPTZ,
  delivered_at TIMESTAMPTZ,
  failed_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, task_id),
  CONSTRAINT delivery_task_order_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, order_id)
    REFERENCES public.commerce_order (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT delivery_task_one_per_order
    UNIQUE (tenant_id, store_id, outlet_id, order_id),
  CONSTRAINT delivery_task_state_valid CHECK (
    state IN (
      'available',
      'claimed',
      'picked_up',
      'out_for_delivery',
      'delivered',
      'failed'
    )
  ),
  CONSTRAINT delivery_task_cod_valid CHECK (
    cod_due_paise >= 0
    AND cod_collected_paise >= 0
    AND cod_collected_paise <= cod_due_paise
  ),
  CONSTRAINT delivery_task_actor_consistent CHECK (
    (state = 'available' AND rider_actor_id IS NULL)
    OR
    (
      state <> 'available'
      AND rider_actor_id IS NOT NULL
      AND btrim(rider_actor_id) <> ''
      AND claimed_at IS NOT NULL
    )
  ),
  CONSTRAINT delivery_task_failure_consistent CHECK (
    (
      state <> 'failed'
      AND failure_reason IS NULL
      AND failed_at IS NULL
    )
    OR
    (
      state = 'failed'
      AND failure_reason IN (
        'customer_unavailable',
        'address_unreachable',
        'customer_refused'
      )
      AND failed_at IS NOT NULL
    )
  ),
  CONSTRAINT delivery_task_delivered_consistent
    CHECK ((state = 'delivered') = (delivered_at IS NOT NULL)),
  CONSTRAINT delivery_task_version_positive CHECK (version > 0)
);

CREATE UNIQUE INDEX order_status_event_request_once
  ON public.order_status_event (
    tenant_id,
    store_id,
    outlet_id,
    order_id,
    idempotency_key_hash
  );

ALTER TABLE public.picking_task ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.picking_task FORCE ROW LEVEL SECURITY;
ALTER TABLE public.delivery_task ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.delivery_task FORCE ROW LEVEL SECURITY;

CREATE POLICY picking_task_tenant_isolation ON public.picking_task
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);
CREATE POLICY delivery_task_tenant_isolation ON public.delivery_task
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);

REVOKE ALL ON TABLE public.picking_task, public.delivery_task
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT SELECT, INSERT, UPDATE ON TABLE public.picking_task TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.delivery_task TO zapna_core_runtime;

INSERT INTO public.picking_task (
  tenant_id,
  store_id,
  outlet_id,
  task_id,
  order_id,
  state,
  picker_actor_id,
  version,
  available_at,
  claimed_at,
  packed_at,
  updated_at
)
SELECT
  orders.tenant_id,
  orders.store_id,
  orders.outlet_id,
  gen_random_uuid(),
  orders.order_id,
  'available',
  NULL,
  1,
  orders.admitted_at,
  NULL,
  NULL,
  orders.updated_at
FROM public.commerce_order AS orders
WHERE orders.status IN ('confirmed', 'scheduled')
ON CONFLICT (tenant_id, store_id, outlet_id, order_id) DO NOTHING;

-- +goose StatementBegin
CREATE FUNCTION public.v2_003_apply_fulfilment_action(
  p_tenant_id UUID,
  p_actor_id TEXT,
  p_actor_type TEXT,
  p_order_id UUID,
  p_action TEXT,
  p_order_line_id UUID,
  p_cod_paise BIGINT,
  p_failure_reason TEXT,
  p_event_id UUID,
  p_request_hash TEXT,
  p_occurred_at TIMESTAMPTZ
)
RETURNS TABLE (
  resulting_order_id UUID,
  resulting_order_number TEXT,
  resulting_order_status TEXT,
  resulting_cod_due_paise BIGINT,
  resulting_cod_collected_paise BIGINT,
  resulting_task_state TEXT,
  resulting_version BIGINT
)
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
DECLARE
  order_row public.commerce_order%ROWTYPE;
  line_row public.commerce_order_line%ROWTYPE;
  commitment_row public.stock_commitment%ROWTYPE;
  picker_row public.picking_task%ROWTYPE;
  delivery_row public.delivery_task%ROWTYPE;
  previous_status TEXT;
  unavailable_line_total BIGINT;
  remaining_reserved INTEGER;
  picked_count INTEGER;
  account_available_after BIGINT;
  replay_task_state TEXT;
BEGIN
  IF p_tenant_id IS NULL
    OR p_actor_id IS NULL
    OR btrim(p_actor_id) = ''
    OR p_order_id IS NULL
    OR p_action NOT IN (
      'picker_claim',
      'line_picked',
      'line_unavailable',
      'pack',
      'rider_claim',
      'rider_pickup',
      'out_for_delivery',
      'cod_collected',
      'delivered',
      'delivery_failed'
    )
    OR p_event_id IS NULL
    OR p_request_hash !~ '^sha256:[0-9a-f]{64}$'
    OR p_occurred_at IS NULL
    OR p_occurred_at > statement_timestamp()
    OR p_tenant_id IS DISTINCT FROM
      NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR p_actor_id IS DISTINCT FROM
      NULLIF(current_setting('app.actor_id', true), '')
    OR (
      p_action IN ('picker_claim', 'line_picked', 'line_unavailable', 'pack')
      AND p_actor_type <> 'picker'
    )
    OR (
      p_action IN (
        'rider_claim',
        'rider_pickup',
        'out_for_delivery',
        'cod_collected',
        'delivered',
        'delivery_failed'
      )
      AND p_actor_type <> 'rider'
    )
  THEN
    RAISE EXCEPTION 'order.lifecycle_unauthorized' USING ERRCODE = '42501';
  END IF;

  SELECT orders.*
    INTO order_row
    FROM public.commerce_order AS orders
    WHERE orders.tenant_id = p_tenant_id
      AND orders.order_id = p_order_id
    FOR UPDATE;
  IF NOT FOUND
  THEN
    RAISE EXCEPTION 'order.lifecycle_not_found' USING ERRCODE = 'P0002';
  END IF;

  IF EXISTS (
    SELECT 1
    FROM public.order_status_event AS event
    WHERE event.tenant_id = order_row.tenant_id
      AND event.store_id = order_row.store_id
      AND event.outlet_id = order_row.outlet_id
      AND event.order_id = order_row.order_id
      AND event.idempotency_key_hash = p_request_hash
  )
  THEN
    SELECT COALESCE(
      (
        SELECT task.state
        FROM public.delivery_task AS task
        WHERE task.tenant_id = order_row.tenant_id
          AND task.store_id = order_row.store_id
          AND task.outlet_id = order_row.outlet_id
          AND task.order_id = order_row.order_id
      ),
      (
        SELECT task.state
        FROM public.picking_task AS task
        WHERE task.tenant_id = order_row.tenant_id
          AND task.store_id = order_row.store_id
          AND task.outlet_id = order_row.outlet_id
          AND task.order_id = order_row.order_id
      ),
      ''
    )
    INTO replay_task_state;
    RETURN QUERY SELECT
      order_row.order_id,
      order_row.order_number,
      order_row.status,
      order_row.cod_due_paise,
      COALESCE(
        (
          SELECT task.cod_collected_paise
          FROM public.delivery_task AS task
          WHERE task.tenant_id = order_row.tenant_id
            AND task.store_id = order_row.store_id
            AND task.outlet_id = order_row.outlet_id
            AND task.order_id = order_row.order_id
        ),
        0
      ),
      replay_task_state,
      order_row.version;
    RETURN;
  END IF;

  previous_status := order_row.status;

  IF p_action = 'picker_claim'
  THEN
    SELECT task.*
      INTO picker_row
      FROM public.picking_task AS task
      JOIN public.fulfilment_window_slot AS slot
        ON slot.tenant_id = task.tenant_id
        AND slot.store_id = task.store_id
        AND slot.outlet_id = task.outlet_id
        AND slot.slot_id = order_row.window_slot_id
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'available'
        AND order_row.status IN ('confirmed', 'scheduled')
        AND slot.picking_release_at <= p_occurred_at
      FOR UPDATE OF task;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;

    UPDATE public.picking_task AS task
      SET state = 'claimed',
          picker_actor_id = p_actor_id,
          claimed_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = picker_row.tenant_id
        AND task.store_id = picker_row.store_id
        AND task.outlet_id = picker_row.outlet_id
        AND task.task_id = picker_row.task_id;
    UPDATE public.commerce_order AS orders
      SET status = 'picking',
          version = orders.version + 1,
          updated_at = p_occurred_at
      WHERE orders.tenant_id = order_row.tenant_id
        AND orders.store_id = order_row.store_id
        AND orders.outlet_id = order_row.outlet_id
        AND orders.order_id = order_row.order_id;

  ELSIF p_action IN ('line_picked', 'line_unavailable')
  THEN
    SELECT task.*
      INTO picker_row
      FROM public.picking_task AS task
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'claimed'
        AND task.picker_actor_id = p_actor_id
        AND order_row.status = 'picking'
      FOR UPDATE;
    IF NOT FOUND OR p_order_line_id IS NULL
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;

    SELECT line.*
      INTO line_row
      FROM public.commerce_order_line AS line
      WHERE line.tenant_id = order_row.tenant_id
        AND line.store_id = order_row.store_id
        AND line.outlet_id = order_row.outlet_id
        AND line.order_id = order_row.order_id
        AND line.order_line_id = p_order_line_id
        AND line.state = 'reserved'
      FOR UPDATE;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_line_missing' USING ERRCODE = 'P0002';
    END IF;

    IF p_action = 'line_picked'
    THEN
      UPDATE public.commerce_order_line AS line
        SET state = 'picked',
            version = line.version + 1,
            updated_at = p_occurred_at
        WHERE line.tenant_id = line_row.tenant_id
          AND line.store_id = line_row.store_id
          AND line.outlet_id = line_row.outlet_id
          AND line.order_id = line_row.order_id
          AND line.order_line_id = line_row.order_line_id;
    ELSE
      SELECT commitment.*
        INTO commitment_row
        FROM public.stock_commitment AS commitment
        WHERE commitment.tenant_id = line_row.tenant_id
          AND commitment.store_id = line_row.store_id
          AND commitment.outlet_id = line_row.outlet_id
          AND commitment.order_id = line_row.order_id
          AND commitment.order_line_id = line_row.order_line_id
          AND commitment.state = 'reserved'
        FOR UPDATE;
      IF NOT FOUND
      THEN
        RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
      END IF;

      UPDATE public.commerce_order_line AS line
        SET state = 'unavailable',
            version = line.version + 1,
            updated_at = p_occurred_at
        WHERE line.tenant_id = line_row.tenant_id
          AND line.store_id = line_row.store_id
          AND line.outlet_id = line_row.outlet_id
          AND line.order_id = line_row.order_id
          AND line.order_line_id = line_row.order_line_id;
      UPDATE public.stock_commitment AS commitment
        SET state = 'unavailable',
            settled_at = p_occurred_at,
            settlement_reason = 'picker_unavailable',
            version = commitment.version + 1,
            updated_at = p_occurred_at
        WHERE commitment.tenant_id = commitment_row.tenant_id
          AND commitment.store_id = commitment_row.store_id
          AND commitment.outlet_id = commitment_row.outlet_id
          AND commitment.commitment_id = commitment_row.commitment_id;

      UPDATE public.listing_stock_account AS account
        SET active_unfulfilled_commitments =
              account.active_unfulfilled_commitments - commitment_row.quantity,
            available_to_sell = GREATEST(
              account.imported_on_hand
                - (account.active_unfulfilled_commitments - commitment_row.quantity)
                - account.fulfilled_consumption_after_source_observed_at,
              0
            ),
            online_suppressed_at = p_occurred_at,
            online_suppression_reason = 'picker_unavailable',
            online_suppression_source_producer = 'orderroot',
            online_suppression_source_fact_id =
              'order:' || order_row.order_id::TEXT || ':line:' || line_row.order_line_id::TEXT,
            version = account.version + 1,
            updated_at = p_occurred_at
        WHERE account.tenant_id = line_row.tenant_id
          AND account.store_id = line_row.store_id
          AND account.outlet_id = line_row.outlet_id
          AND account.listing_id = line_row.listing_id
          AND account.active_unfulfilled_commitments >= commitment_row.quantity
        RETURNING account.available_to_sell INTO account_available_after;
      IF NOT FOUND
      THEN
        RAISE EXCEPTION 'order.lifecycle_stock_inconsistent' USING ERRCODE = '23514';
      END IF;

      UPDATE public.stock_snapshot AS snapshot
        SET quantity_available = '0.000',
            stock_state = 'out_of_stock',
            version = snapshot.version + 1,
            freshness_at = p_occurred_at,
            updated_at = p_occurred_at
        WHERE snapshot.tenant_id = line_row.tenant_id
          AND snapshot.store_id = line_row.store_id
          AND snapshot.outlet_id = line_row.outlet_id
          AND snapshot.listing_id = line_row.listing_id;

      unavailable_line_total := line_row.line_total_paise;
      SELECT
        count(*) FILTER (WHERE line.state = 'reserved'),
        count(*) FILTER (WHERE line.state = 'picked')
      INTO remaining_reserved, picked_count
      FROM public.commerce_order_line AS line
      WHERE line.tenant_id = order_row.tenant_id
        AND line.store_id = order_row.store_id
        AND line.outlet_id = order_row.outlet_id
        AND line.order_id = order_row.order_id;

      IF remaining_reserved = 0 AND picked_count = 0
      THEN
        UPDATE public.commerce_order AS orders
          SET status = 'cancelled',
              subtotal_paise = 0,
              delivery_fee_paise = 0,
              total_paise = 0,
              cod_due_paise = 0,
              version = orders.version + 1,
              updated_at = p_occurred_at
          WHERE orders.tenant_id = order_row.tenant_id
            AND orders.store_id = order_row.store_id
            AND orders.outlet_id = order_row.outlet_id
            AND orders.order_id = order_row.order_id;
        UPDATE public.picking_task AS task
          SET state = 'cancelled',
              picker_actor_id = NULL,
              version = task.version + 1,
              updated_at = p_occurred_at
          WHERE task.tenant_id = picker_row.tenant_id
            AND task.store_id = picker_row.store_id
            AND task.outlet_id = picker_row.outlet_id
            AND task.task_id = picker_row.task_id;
        UPDATE public.fulfilment_window_booking AS booking
          SET state = 'released',
              version = booking.version + 1,
              released_at = p_occurred_at,
              release_reason = 'all_lines_unavailable'
          WHERE booking.tenant_id = order_row.tenant_id
            AND booking.store_id = order_row.store_id
            AND booking.outlet_id = order_row.outlet_id
            AND booking.order_id = order_row.order_id
            AND booking.state = 'active';
        IF FOUND
        THEN
          UPDATE public.fulfilment_window_slot AS slot
            SET booked_count = slot.booked_count - 1,
                version = slot.version + 1
            WHERE slot.tenant_id = order_row.tenant_id
              AND slot.store_id = order_row.store_id
              AND slot.outlet_id = order_row.outlet_id
              AND slot.slot_id = order_row.window_slot_id
              AND slot.booked_count > 0;
        END IF;
      ELSE
        UPDATE public.commerce_order AS orders
          SET subtotal_paise = orders.subtotal_paise - unavailable_line_total,
              total_paise = orders.total_paise - unavailable_line_total,
              cod_due_paise = orders.cod_due_paise - unavailable_line_total,
              version = orders.version + 1,
              updated_at = p_occurred_at
          WHERE orders.tenant_id = order_row.tenant_id
            AND orders.store_id = order_row.store_id
            AND orders.outlet_id = order_row.outlet_id
            AND orders.order_id = order_row.order_id
            AND orders.subtotal_paise >= unavailable_line_total
            AND orders.total_paise >= unavailable_line_total
            AND orders.cod_due_paise >= unavailable_line_total;
      END IF;
    END IF;

  ELSIF p_action = 'pack'
  THEN
    SELECT task.*
      INTO picker_row
      FROM public.picking_task AS task
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'claimed'
        AND task.picker_actor_id = p_actor_id
        AND order_row.status = 'picking'
      FOR UPDATE;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;
    SELECT
      count(*) FILTER (WHERE line.state = 'reserved'),
      count(*) FILTER (WHERE line.state = 'picked')
    INTO remaining_reserved, picked_count
    FROM public.commerce_order_line AS line
    WHERE line.tenant_id = order_row.tenant_id
      AND line.store_id = order_row.store_id
      AND line.outlet_id = order_row.outlet_id
      AND line.order_id = order_row.order_id;
    IF remaining_reserved <> 0 OR picked_count = 0
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;

    UPDATE public.picking_task AS task
      SET state = 'packed',
          packed_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = picker_row.tenant_id
        AND task.store_id = picker_row.store_id
        AND task.outlet_id = picker_row.outlet_id
        AND task.task_id = picker_row.task_id;
    UPDATE public.commerce_order AS orders
      SET status = 'packed',
          version = orders.version + 1,
          updated_at = p_occurred_at
      WHERE orders.tenant_id = order_row.tenant_id
        AND orders.store_id = order_row.store_id
        AND orders.outlet_id = order_row.outlet_id
        AND orders.order_id = order_row.order_id;
    INSERT INTO public.delivery_task (
      tenant_id, store_id, outlet_id, task_id, order_id, state,
      cod_due_paise, cod_collected_paise, version, available_at, updated_at
    )
    VALUES (
      order_row.tenant_id, order_row.store_id, order_row.outlet_id,
      gen_random_uuid(), order_row.order_id, 'available',
      (
        SELECT orders.cod_due_paise
        FROM public.commerce_order AS orders
        WHERE orders.tenant_id = order_row.tenant_id
          AND orders.store_id = order_row.store_id
          AND orders.outlet_id = order_row.outlet_id
          AND orders.order_id = order_row.order_id
      ),
      0, 1, p_occurred_at, p_occurred_at
    );

  ELSIF p_action = 'rider_claim'
  THEN
    SELECT task.*
      INTO delivery_row
      FROM public.delivery_task AS task
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'available'
        AND order_row.status = 'packed'
      FOR UPDATE;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;
    UPDATE public.delivery_task AS task
      SET state = 'claimed',
          rider_actor_id = p_actor_id,
          claimed_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = delivery_row.tenant_id
        AND task.store_id = delivery_row.store_id
        AND task.outlet_id = delivery_row.outlet_id
        AND task.task_id = delivery_row.task_id;
    UPDATE public.commerce_order AS orders
      SET status = 'rider_claimed',
          version = orders.version + 1,
          updated_at = p_occurred_at
      WHERE orders.tenant_id = order_row.tenant_id
        AND orders.store_id = order_row.store_id
        AND orders.outlet_id = order_row.outlet_id
        AND orders.order_id = order_row.order_id;

  ELSIF p_action = 'rider_pickup'
  THEN
    UPDATE public.delivery_task AS task
      SET state = 'picked_up',
          picked_up_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'claimed'
        AND task.rider_actor_id = p_actor_id
        AND order_row.status = 'rider_claimed';
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;

  ELSIF p_action = 'out_for_delivery'
  THEN
    UPDATE public.delivery_task AS task
      SET state = 'out_for_delivery',
          out_for_delivery_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'picked_up'
        AND task.rider_actor_id = p_actor_id
        AND order_row.status = 'rider_claimed';
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;
    UPDATE public.commerce_order AS orders
      SET status = 'out_for_delivery',
          version = orders.version + 1,
          updated_at = p_occurred_at
      WHERE orders.tenant_id = order_row.tenant_id
        AND orders.store_id = order_row.store_id
        AND orders.outlet_id = order_row.outlet_id
        AND orders.order_id = order_row.order_id;

  ELSIF p_action = 'cod_collected'
  THEN
    UPDATE public.delivery_task AS task
      SET cod_collected_paise = p_cod_paise,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'out_for_delivery'
        AND task.rider_actor_id = p_actor_id
        AND p_cod_paise = task.cod_due_paise
        AND p_cod_paise = order_row.cod_due_paise;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_cod_mismatch' USING ERRCODE = 'P0001';
    END IF;

  ELSIF p_action = 'delivered'
  THEN
    SELECT task.*
      INTO delivery_row
      FROM public.delivery_task AS task
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'out_for_delivery'
        AND task.rider_actor_id = p_actor_id
        AND task.cod_collected_paise = task.cod_due_paise
        AND task.cod_due_paise = order_row.cod_due_paise
        AND order_row.status = 'out_for_delivery'
      FOR UPDATE;
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_cod_required' USING ERRCODE = 'P0001';
    END IF;

    FOR commitment_row IN
      SELECT commitment.*
      FROM public.stock_commitment AS commitment
      WHERE commitment.tenant_id = order_row.tenant_id
        AND commitment.store_id = order_row.store_id
        AND commitment.outlet_id = order_row.outlet_id
        AND commitment.order_id = order_row.order_id
        AND commitment.state = 'reserved'
      ORDER BY commitment.listing_id
      FOR UPDATE
    LOOP
      UPDATE public.listing_stock_account AS account
        SET active_unfulfilled_commitments =
              account.active_unfulfilled_commitments - commitment_row.quantity,
            fulfilled_consumption_after_source_observed_at =
              account.fulfilled_consumption_after_source_observed_at
                + commitment_row.quantity,
            available_to_sell = GREATEST(
              account.imported_on_hand
                - (account.active_unfulfilled_commitments - commitment_row.quantity)
                - (
                  account.fulfilled_consumption_after_source_observed_at
                    + commitment_row.quantity
                ),
              0
            ),
            version = account.version + 1,
            updated_at = p_occurred_at
        WHERE account.tenant_id = commitment_row.tenant_id
          AND account.store_id = commitment_row.store_id
          AND account.outlet_id = commitment_row.outlet_id
          AND account.listing_id = commitment_row.listing_id
          AND account.active_unfulfilled_commitments >= commitment_row.quantity;
      IF NOT FOUND
      THEN
        RAISE EXCEPTION 'order.lifecycle_stock_inconsistent' USING ERRCODE = '23514';
      END IF;

      UPDATE public.stock_commitment AS commitment
        SET state = 'fulfilled',
            settled_at = p_occurred_at,
            settlement_reason = 'delivered',
            version = commitment.version + 1,
            updated_at = p_occurred_at
        WHERE commitment.tenant_id = commitment_row.tenant_id
          AND commitment.store_id = commitment_row.store_id
          AND commitment.outlet_id = commitment_row.outlet_id
          AND commitment.commitment_id = commitment_row.commitment_id;
      UPDATE public.commerce_order_line AS line
        SET state = 'fulfilled',
            version = line.version + 1,
            updated_at = p_occurred_at
        WHERE line.tenant_id = commitment_row.tenant_id
          AND line.store_id = commitment_row.store_id
          AND line.outlet_id = commitment_row.outlet_id
          AND line.order_id = commitment_row.order_id
          AND line.order_line_id = commitment_row.order_line_id
          AND line.state = 'picked';
    END LOOP;

    UPDATE public.delivery_task AS task
      SET state = 'delivered',
          delivered_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = delivery_row.tenant_id
        AND task.store_id = delivery_row.store_id
        AND task.outlet_id = delivery_row.outlet_id
        AND task.task_id = delivery_row.task_id;
    UPDATE public.commerce_order AS orders
      SET status = 'delivered',
          version = orders.version + 1,
          updated_at = p_occurred_at
      WHERE orders.tenant_id = order_row.tenant_id
        AND orders.store_id = order_row.store_id
        AND orders.outlet_id = order_row.outlet_id
        AND orders.order_id = order_row.order_id;

  ELSIF p_action = 'delivery_failed'
  THEN
    UPDATE public.delivery_task AS task
      SET state = 'failed',
          failure_reason = p_failure_reason,
          failed_at = p_occurred_at,
          version = task.version + 1,
          updated_at = p_occurred_at
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
        AND task.state = 'out_for_delivery'
        AND task.rider_actor_id = p_actor_id
        AND p_failure_reason IN (
          'customer_unavailable',
          'address_unreachable',
          'customer_refused'
        )
        AND order_row.status = 'out_for_delivery';
    IF NOT FOUND
    THEN
      RAISE EXCEPTION 'order.lifecycle_invalid_transition' USING ERRCODE = 'P0001';
    END IF;
    UPDATE public.commerce_order AS orders
      SET status = 'delivery_failed',
          version = orders.version + 1,
          updated_at = p_occurred_at
      WHERE orders.tenant_id = order_row.tenant_id
        AND orders.store_id = order_row.store_id
        AND orders.outlet_id = order_row.outlet_id
        AND orders.order_id = order_row.order_id;
  END IF;

  SELECT orders.*
    INTO order_row
    FROM public.commerce_order AS orders
    WHERE orders.tenant_id = p_tenant_id
      AND orders.order_id = p_order_id;

  INSERT INTO public.order_status_event (
    tenant_id, store_id, outlet_id, event_id, order_id,
    from_status, to_status, actor_id, reason_code,
    idempotency_key_hash, occurred_at, metadata
  )
  VALUES (
    order_row.tenant_id, order_row.store_id, order_row.outlet_id,
    p_event_id, order_row.order_id, previous_status, order_row.status,
    p_actor_id, NULLIF(p_failure_reason, ''), p_request_hash,
    p_occurred_at, jsonb_build_object(
      'action', p_action,
      'order_line_id', p_order_line_id
    )
  );

  SELECT COALESCE(
    (
      SELECT task.state
      FROM public.delivery_task AS task
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
    ),
    (
      SELECT task.state
      FROM public.picking_task AS task
      WHERE task.tenant_id = order_row.tenant_id
        AND task.store_id = order_row.store_id
        AND task.outlet_id = order_row.outlet_id
        AND task.order_id = order_row.order_id
    ),
    ''
  )
  INTO replay_task_state;

  RETURN QUERY SELECT
    order_row.order_id,
    order_row.order_number,
    order_row.status,
    order_row.cod_due_paise,
    COALESCE(
      (
        SELECT task.cod_collected_paise
        FROM public.delivery_task AS task
        WHERE task.tenant_id = order_row.tenant_id
          AND task.store_id = order_row.store_id
          AND task.outlet_id = order_row.outlet_id
          AND task.order_id = order_row.order_id
      ),
      0
    ),
    replay_task_state,
    order_row.version;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_003_apply_fulfilment_action(
  UUID, TEXT, TEXT, UUID, TEXT, UUID, BIGINT, TEXT, UUID, TEXT, TIMESTAMPTZ
) FROM PUBLIC, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_003_apply_fulfilment_action(
  UUID, TEXT, TEXT, UUID, TEXT, UUID, BIGINT, TEXT, UUID, TEXT, TIMESTAMPTZ
) TO zapna_core_runtime;

-- +goose Down
REVOKE ALL ON FUNCTION public.v2_003_apply_fulfilment_action(
  UUID, TEXT, TEXT, UUID, TEXT, UUID, BIGINT, TEXT, UUID, TEXT, TIMESTAMPTZ
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
DROP FUNCTION IF EXISTS public.v2_003_apply_fulfilment_action(
  UUID, TEXT, TEXT, UUID, TEXT, UUID, BIGINT, TEXT, UUID, TEXT, TIMESTAMPTZ
);
DROP INDEX IF EXISTS public.order_status_event_request_once;
DROP TABLE IF EXISTS public.delivery_task;
DROP TABLE IF EXISTS public.picking_task;
