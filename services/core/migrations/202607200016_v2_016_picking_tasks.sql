-- +goose Up
CREATE TABLE picking_task (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  order_id UUID NOT NULL,
  task_id UUID NOT NULL,
  fulfilment_mode TEXT NOT NULL,
  picking_release_at TIMESTAMPTZ NOT NULL,
  state TEXT NOT NULL,
  assigned_picker_id TEXT,
  version BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT picking_task_primary_key PRIMARY KEY (tenant_id, task_id),
  CONSTRAINT picking_task_order_unique UNIQUE (tenant_id, order_id),
  CONSTRAINT picking_task_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT picking_task_fulfilment_mode_check
    CHECK (fulfilment_mode IN ('delivery', 'pickup')),
  CONSTRAINT picking_task_state_check
    CHECK (state IN (
      'available',
      'claimed',
      'picking',
      'packed',
      'ready_for_pickup',
      'collected',
      'cancelled'
    )),
  CONSTRAINT picking_task_assigned_picker_id_check
    CHECK (
      assigned_picker_id IS NULL
      OR (
        char_length(btrim(assigned_picker_id)) BETWEEN 1 AND 256
        AND assigned_picker_id = btrim(assigned_picker_id)
      )
    ),
  CONSTRAINT picking_task_version_positive_check CHECK (version >= 1),
  CONSTRAINT picking_task_timestamps_check CHECK (updated_at >= created_at)
);

-- V2-068 orderroot is not merged. Only V2-016 Plan 13's reserved
-- 202607210016 migration may add the tenant-scoped order foreign key.
CREATE INDEX picking_task_release_idx
  ON picking_task (
    tenant_id,
    store_id,
    outlet_id,
    state,
    picking_release_at,
    order_id
  );

CREATE TABLE picking_task_event (
  tenant_id UUID NOT NULL,
  task_id UUID NOT NULL,
  event_id UUID NOT NULL,
  event_type TEXT NOT NULL,
  command_sequence SMALLINT NOT NULL,
  actor_id TEXT NOT NULL,
  occurred_at TIMESTAMPTZ NOT NULL,
  result_version BIGINT NOT NULL,
  payload JSONB NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT picking_task_event_primary_key PRIMARY KEY (tenant_id, event_id),
  CONSTRAINT picking_task_event_task_fkey
    FOREIGN KEY (tenant_id, task_id)
    REFERENCES picking_task (tenant_id, task_id),
  CONSTRAINT picking_task_event_result_sequence_unique
    UNIQUE (tenant_id, task_id, result_version, command_sequence),
  CONSTRAINT picking_task_event_type_sequence_check
    CHECK (
      (event_type = 'picking.task.claimed' AND command_sequence = 1)
      OR (event_type = 'picking.task.started' AND command_sequence = 2)
      OR (event_type = 'picking.task.cancelled' AND command_sequence = 1)
    ),
  CONSTRAINT picking_task_event_actor_id_check
    CHECK (
      char_length(btrim(actor_id)) BETWEEN 1 AND 256
      AND actor_id = btrim(actor_id)
    ),
  CONSTRAINT picking_task_event_result_version_positive_check
    CHECK (result_version >= 1),
  CONSTRAINT picking_task_event_payload_object_check
    CHECK (jsonb_typeof(payload) = 'object'),
  CONSTRAINT picking_task_event_payload_size_check
    CHECK (octet_length(payload::text) <= 256),
  CONSTRAINT picking_task_event_payload_keys_check
    CHECK (
      payload - 'fulfilment_mode' = '{}'::jsonb
      AND jsonb_strip_nulls(payload) = payload
    ),
  CONSTRAINT picking_task_event_payload_values_check
    CHECK (
      (
        NOT payload ? 'fulfilment_mode'
        OR (
          jsonb_typeof(payload -> 'fulfilment_mode') = 'string'
          AND payload ->> 'fulfilment_mode' IN ('delivery', 'pickup')
        )
      )
    )
);

ALTER TABLE picking_task ENABLE ROW LEVEL SECURITY;
ALTER TABLE picking_task FORCE ROW LEVEL SECURITY;
ALTER TABLE picking_task_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE picking_task_event FORCE ROW LEVEL SECURITY;

CREATE POLICY picking_task_tenant_isolation ON picking_task
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );

CREATE POLICY picking_task_event_tenant_isolation ON picking_task_event
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );

REVOKE UPDATE, DELETE ON picking_task_event FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION prevent_picking_task_event_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'picking_task_event is append-only'
    USING ERRCODE = '23514',
          CONSTRAINT = 'picking_task_event_append_only';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER picking_task_event_append_only
  BEFORE UPDATE OR DELETE ON picking_task_event
  FOR EACH ROW
  EXECUTE FUNCTION prevent_picking_task_event_mutation();

CREATE TRIGGER picking_task_event_truncate_append_only
  BEFORE TRUNCATE ON picking_task_event
  FOR EACH STATEMENT
  EXECUTE FUNCTION prevent_picking_task_event_mutation();

-- +goose Down
DROP TRIGGER IF EXISTS picking_task_event_truncate_append_only ON picking_task_event;
DROP TRIGGER IF EXISTS picking_task_event_append_only ON picking_task_event;
DROP POLICY IF EXISTS picking_task_event_tenant_isolation ON picking_task_event;
DROP TABLE IF EXISTS picking_task_event;
DROP FUNCTION IF EXISTS prevent_picking_task_event_mutation();
DROP POLICY IF EXISTS picking_task_tenant_isolation ON picking_task;
DROP TABLE IF EXISTS picking_task;
