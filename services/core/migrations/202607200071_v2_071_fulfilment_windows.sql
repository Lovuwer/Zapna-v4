-- +goose Up
-- Migration: 202607200071_v2_071_fulfilment_windows
CREATE TABLE public.fulfilment_window_template (
  template_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  version bigint NOT NULL,
  mode text NOT NULL,
  local_start_minute smallint NOT NULL,
  duration_minutes smallint NOT NULL DEFAULT 120,
  capacity integer NOT NULL,
  preparation_lead_minutes integer NOT NULL DEFAULT 60,
  effective_from date NOT NULL,
  effective_to date,
  state text NOT NULL,
  audit_reference uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT fulfilment_window_template_version_positive CHECK (version > 0),
  CONSTRAINT fulfilment_window_template_mode_valid CHECK (mode IN ('delivery', 'pickup')),
  CONSTRAINT fulfilment_window_template_local_start_valid
    CHECK (local_start_minute BETWEEN 0 AND 1320),
  CONSTRAINT fulfilment_window_template_duration_two_hours CHECK (duration_minutes = 120),
  CONSTRAINT fulfilment_window_template_capacity_nonnegative CHECK (capacity >= 0),
  CONSTRAINT fulfilment_window_template_preparation_lead_nonnegative
    CHECK (preparation_lead_minutes >= 0),
  CONSTRAINT fulfilment_window_template_effective_range_valid
    CHECK (effective_to IS NULL OR effective_to >= effective_from),
  CONSTRAINT fulfilment_window_template_state_valid CHECK (state IN ('enabled', 'disabled')),
  CONSTRAINT fulfilment_window_template_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT fulfilment_window_template_scope_version_unique
    UNIQUE (tenant_id, store_id, outlet_id, template_id, version),
  CONSTRAINT fulfilment_window_template_stream_version_unique
    UNIQUE (tenant_id, store_id, outlet_id, mode, effective_from, version)
);

CREATE TABLE public.fulfilment_window_slot (
  slot_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  template_id uuid NOT NULL,
  template_version bigint NOT NULL,
  local_service_date date NOT NULL,
  starts_at timestamptz NOT NULL,
  ends_at timestamptz NOT NULL,
  mode text NOT NULL,
  capacity integer NOT NULL,
  booked_count integer NOT NULL DEFAULT 0,
  cutoff_at timestamptz NOT NULL,
  picking_release_at timestamptz NOT NULL,
  state text NOT NULL,
  version bigint NOT NULL,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT fulfilment_window_slot_mode_valid CHECK (mode IN ('delivery', 'pickup')),
  CONSTRAINT fulfilment_window_slot_capacity_nonnegative CHECK (capacity >= 0),
  CONSTRAINT fulfilment_window_slot_counter_within_capacity
    CHECK (booked_count >= 0 AND booked_count <= capacity),
  CONSTRAINT fulfilment_window_slot_duration_two_hours
    CHECK (ends_at = starts_at + interval '2 hours'),
  CONSTRAINT fulfilment_window_slot_cutoff_before_start CHECK (cutoff_at <= starts_at),
  CONSTRAINT fulfilment_window_slot_release_before_start CHECK (picking_release_at <= starts_at),
  CONSTRAINT fulfilment_window_slot_state_valid CHECK (state IN ('open', 'closed', 'disabled')),
  CONSTRAINT fulfilment_window_slot_version_positive CHECK (version > 0),
  CONSTRAINT fulfilment_window_slot_natural_key_unique
    UNIQUE (tenant_id, store_id, outlet_id, local_service_date, starts_at, mode),
  CONSTRAINT fulfilment_window_slot_scope_id_unique
    UNIQUE (tenant_id, store_id, outlet_id, slot_id),
  CONSTRAINT fulfilment_window_slot_template_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, template_id, template_version)
    REFERENCES public.fulfilment_window_template (tenant_id, store_id, outlet_id, template_id, version)
);

CREATE TABLE public.fulfilment_window_booking (
  booking_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  order_id uuid NOT NULL,
  slot_id uuid NOT NULL,
  snapshot jsonb NOT NULL,
  state text NOT NULL,
  version bigint NOT NULL,
  booked_at timestamptz NOT NULL,
  released_at timestamptz,
  release_reason text,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT fulfilment_window_booking_snapshot_object CHECK (jsonb_typeof(snapshot) = 'object'),
  CONSTRAINT fulfilment_window_booking_state_valid CHECK (state IN ('active', 'released')),
  CONSTRAINT fulfilment_window_booking_version_positive CHECK (version > 0),
  CONSTRAINT fulfilment_window_booking_release_consistent CHECK (
    (state = 'active' AND released_at IS NULL AND release_reason IS NULL) OR
    (
      state = 'released'
      AND released_at IS NOT NULL
      AND release_reason IS NOT NULL
      AND release_reason IN (
        'payment_expired',
        'customer_cancelled_pre_pick',
        'all_lines_unavailable'
      )
    )
  ),
  CONSTRAINT fulfilment_window_booking_tenant_order_unique UNIQUE (tenant_id, order_id),
  CONSTRAINT fulfilment_window_booking_slot_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, slot_id)
    REFERENCES public.fulfilment_window_slot (tenant_id, store_id, outlet_id, slot_id)
);

CREATE TABLE public.fulfilment_window_event (
  event_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  subject_type text NOT NULL,
  subject_id uuid NOT NULL,
  event_type text NOT NULL,
  reason_code text,
  actor_type text NOT NULL,
  actor_id text NOT NULL,
  correlation_id uuid NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT fulfilment_window_event_subject_type_valid
    CHECK (subject_type IN ('template', 'slot', 'booking')),
  CONSTRAINT fulfilment_window_event_type_valid
    CHECK (event_type IN ('configuration', 'booking', 'release', 'closure', 'recovery')),
  CONSTRAINT fulfilment_window_event_metadata_object CHECK (jsonb_typeof(metadata) = 'object'),
  CONSTRAINT fulfilment_window_event_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id)
);

ALTER TABLE public.fulfilment_window_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_template FORCE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_slot ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_slot FORCE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_booking ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_booking FORCE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.fulfilment_window_event FORCE ROW LEVEL SECURITY;

CREATE POLICY fulfilment_window_template_tenant_isolation ON public.fulfilment_window_template
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY fulfilment_window_slot_tenant_isolation ON public.fulfilment_window_slot
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY fulfilment_window_booking_tenant_isolation ON public.fulfilment_window_booking
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY fulfilment_window_event_tenant_isolation ON public.fulfilment_window_event
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

REVOKE UPDATE, DELETE ON public.fulfilment_window_event FROM PUBLIC;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.prevent_fulfilment_window_template_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'fulfilment_window_template rows are immutable'
    USING ERRCODE = '23514',
          CONSTRAINT = 'fulfilment_window_template_immutable';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS fulfilment_window_template_immutable ON public.fulfilment_window_template;
CREATE TRIGGER fulfilment_window_template_immutable
  BEFORE UPDATE OR DELETE ON public.fulfilment_window_template
  FOR EACH ROW EXECUTE FUNCTION public.prevent_fulfilment_window_template_mutation();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.prevent_fulfilment_window_booking_snapshot_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
    OR NEW.store_id IS DISTINCT FROM OLD.store_id
    OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
    OR NEW.order_id IS DISTINCT FROM OLD.order_id
    OR NEW.slot_id IS DISTINCT FROM OLD.slot_id
    OR NEW.snapshot IS DISTINCT FROM OLD.snapshot
    OR NEW.booked_at IS DISTINCT FROM OLD.booked_at
    OR NEW.created_at IS DISTINCT FROM OLD.created_at
  THEN
    RAISE EXCEPTION 'fulfilment_window_booking snapshot facts are immutable'
      USING ERRCODE = '23514',
            CONSTRAINT = 'fulfilment_window_booking_snapshot_immutable';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS fulfilment_window_booking_snapshot_immutable ON public.fulfilment_window_booking;
CREATE TRIGGER fulfilment_window_booking_snapshot_immutable
  BEFORE UPDATE ON public.fulfilment_window_booking
  FOR EACH ROW EXECUTE FUNCTION public.prevent_fulfilment_window_booking_snapshot_mutation();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.prevent_fulfilment_window_event_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'fulfilment_window_event rows are append-only'
    USING ERRCODE = '23514',
          CONSTRAINT = 'fulfilment_window_event_append_only';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS fulfilment_window_event_append_only ON public.fulfilment_window_event;
CREATE TRIGGER fulfilment_window_event_append_only
  BEFORE UPDATE OR DELETE ON public.fulfilment_window_event
  FOR EACH ROW EXECUTE FUNCTION public.prevent_fulfilment_window_event_mutation();

-- +goose Down
DROP TRIGGER IF EXISTS fulfilment_window_event_append_only ON public.fulfilment_window_event;
DROP FUNCTION IF EXISTS public.prevent_fulfilment_window_event_mutation();
DROP TRIGGER IF EXISTS fulfilment_window_booking_snapshot_immutable ON public.fulfilment_window_booking;
DROP FUNCTION IF EXISTS public.prevent_fulfilment_window_booking_snapshot_mutation();
DROP TRIGGER IF EXISTS fulfilment_window_template_immutable ON public.fulfilment_window_template;
DROP FUNCTION IF EXISTS public.prevent_fulfilment_window_template_mutation();
DROP TABLE public.fulfilment_window_event;
DROP TABLE public.fulfilment_window_booking;
DROP TABLE public.fulfilment_window_slot;
DROP TABLE public.fulfilment_window_template;
