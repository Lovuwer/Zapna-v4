-- +goose Up
CREATE TABLE commerce_configuration_revision (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, version BIGINT NOT NULL,
  minimum_order_subtotal_paise BIGINT NOT NULL, delivery_fee_paise BIGINT NOT NULL,
  free_delivery_subtotal_threshold_paise BIGINT NOT NULL, effective_at TIMESTAMPTZ NOT NULL,
  created_by_actor_id TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, version),
  CONSTRAINT commerce_configuration_revision_outlet_fkey FOREIGN KEY (tenant_id,store_id,outlet_id) REFERENCES outlet(tenant_id,store_id,outlet_id),
  CONSTRAINT commerce_configuration_revision_version_positive CHECK (version > 0),
  CONSTRAINT commerce_configuration_revision_minimum_positive CHECK (minimum_order_subtotal_paise > 0),
  CONSTRAINT commerce_configuration_revision_fee_nonnegative CHECK (delivery_fee_paise >= 0),
  CONSTRAINT commerce_configuration_revision_threshold_valid CHECK (free_delivery_subtotal_threshold_paise >= minimum_order_subtotal_paise)
);
CREATE INDEX commerce_configuration_revision_effective_idx ON commerce_configuration_revision
  (tenant_id,store_id,outlet_id,effective_at DESC,version DESC);

CREATE TABLE customer_cart (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, cart_id UUID NOT NULL,
  customer_id UUID NOT NULL, version BIGINT NOT NULL DEFAULT 1, reconciled_facts_sha256 BYTEA NOT NULL, closed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,cart_id), UNIQUE (tenant_id,store_id,outlet_id,cart_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,cart_id),
  CONSTRAINT customer_cart_outlet_fkey FOREIGN KEY (tenant_id,store_id,outlet_id) REFERENCES outlet(tenant_id,store_id,outlet_id),
  CONSTRAINT customer_cart_version_positive CHECK (version > 0),
  CONSTRAINT customer_cart_reconciled_digest_exact CHECK (octet_length(reconciled_facts_sha256) = 32)
);
CREATE UNIQUE INDEX customer_cart_one_active_idx ON customer_cart(tenant_id,customer_id,store_id,outlet_id) WHERE closed_at IS NULL;
CREATE TABLE customer_cart_line (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, cart_id UUID NOT NULL, listing_id UUID NOT NULL,
  quantity_whole_packs BIGINT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,cart_id,listing_id),
  CONSTRAINT customer_cart_line_cart_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,cart_id) REFERENCES customer_cart(tenant_id,store_id,outlet_id,cart_id),
  CONSTRAINT customer_cart_line_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT customer_cart_line_quantity_positive CHECK (quantity_whole_packs > 0)
);

CREATE TABLE checkout_quote (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, quote_id UUID NOT NULL,
  cart_id UUID NOT NULL, customer_id UUID NOT NULL, version BIGINT NOT NULL DEFAULT 1, cart_version BIGINT NOT NULL,
  customer_context_version BIGINT NOT NULL, commercial_revision BIGINT NOT NULL,
  fulfilment_mode TEXT NOT NULL, slot_id UUID NOT NULL, slot_version BIGINT NOT NULL,
  subtotal_paise BIGINT NOT NULL, minimum_subtotal_paise BIGINT NOT NULL, minimum_met BOOLEAN NOT NULL,
  delivery_fee_paise BIGINT NOT NULL, free_delivery_threshold_paise BIGINT NOT NULL, total_paise BIGINT NOT NULL,
  blockers JSONB NOT NULL DEFAULT '[]'::jsonb, payment_methods JSONB NOT NULL DEFAULT '[]'::jsonb,
  expires_at TIMESTAMPTZ NOT NULL, consumed_at TIMESTAMPTZ, consumed_order_id UUID,
  superseded_at TIMESTAMPTZ, superseded_by_quote_id UUID, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,cart_id,quote_id),
  CONSTRAINT checkout_quote_cart_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,cart_id) REFERENCES customer_cart(tenant_id,store_id,outlet_id,customer_id,cart_id),
  CONSTRAINT checkout_quote_version_positive CHECK (version > 0 AND cart_version > 0 AND customer_context_version > 0 AND commercial_revision > 0 AND slot_version > 0),
  CONSTRAINT checkout_quote_mode_check CHECK (fulfilment_mode IN ('delivery','pickup')),
  CONSTRAINT checkout_quote_money_nonnegative CHECK (subtotal_paise >= 0 AND minimum_subtotal_paise > 0 AND delivery_fee_paise >= 0 AND free_delivery_threshold_paise >= minimum_subtotal_paise AND total_paise >= 0),
  CONSTRAINT checkout_quote_terminal_once CHECK (NOT (consumed_at IS NOT NULL AND superseded_at IS NOT NULL)),
  CONSTRAINT checkout_quote_consumed_pair CHECK ((consumed_at IS NULL) = (consumed_order_id IS NULL)),
  CONSTRAINT checkout_quote_superseded_pair CHECK ((superseded_at IS NULL) = (superseded_by_quote_id IS NULL))
);
CREATE UNIQUE INDEX checkout_quote_one_current_per_cart_idx ON checkout_quote(tenant_id,cart_id) WHERE consumed_at IS NULL AND superseded_at IS NULL;
CREATE TABLE checkout_quote_line (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, quote_id UUID NOT NULL, listing_id UUID NOT NULL,
  display_name TEXT NOT NULL, pack_display TEXT NOT NULL, quantity_whole_packs BIGINT NOT NULL,
  selling_price_paise BIGINT NOT NULL, mrp_paise BIGINT, line_subtotal_paise BIGINT NOT NULL,
  catalog_version BIGINT NOT NULL, stock_version BIGINT NOT NULL,
  PRIMARY KEY (tenant_id,quote_id,listing_id),
  CONSTRAINT checkout_quote_line_quote_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,quote_id) REFERENCES checkout_quote(tenant_id,store_id,outlet_id,quote_id),
  CONSTRAINT checkout_quote_line_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT checkout_quote_line_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT checkout_quote_line_money_valid CHECK (selling_price_paise >= 0 AND (mrp_paise IS NULL OR mrp_paise >= selling_price_paise) AND line_subtotal_paise >= 0),
  CONSTRAINT checkout_quote_line_versions_positive CHECK (catalog_version > 0 AND stock_version > 0)
);

CREATE TABLE order_root (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, order_id UUID NOT NULL,
  customer_id UUID NOT NULL, quote_id UUID NOT NULL, version BIGINT NOT NULL, legal_state TEXT NOT NULL,
  payment_state TEXT NOT NULL, refund_state TEXT NOT NULL, payment_mode TEXT NOT NULL, fulfilment_mode TEXT NOT NULL, slot_id UUID NOT NULL,
  subtotal_paise BIGINT NOT NULL, delivery_fee_paise BIGINT NOT NULL, total_paise BIGINT NOT NULL,
  amount_due_paise BIGINT NOT NULL, captured_paise BIGINT NOT NULL DEFAULT 0, allocated_refund_paise BIGINT NOT NULL DEFAULT 0, refunded_paise BIGINT NOT NULL DEFAULT 0,
  payment_expires_at TIMESTAMPTZ, first_picked_at TIMESTAMPTZ, cod_collected_at TIMESTAMPTZ, pickup_payment_received_at TIMESTAMPTZ,
  picking_release_at TIMESTAMPTZ NOT NULL, picker_task_exists BOOLEAN NOT NULL, window_booked BOOLEAN NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,order_id), UNIQUE (tenant_id,store_id,outlet_id,order_id), UNIQUE (tenant_id,quote_id), UNIQUE (tenant_id,store_id,outlet_id,customer_id,quote_id,order_id),
  CONSTRAINT order_root_quote_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,quote_id) REFERENCES checkout_quote(tenant_id,store_id,outlet_id,customer_id,quote_id),
  CONSTRAINT order_root_version_positive CHECK (version > 0),
  CONSTRAINT order_root_legal_state_check CHECK (legal_state IN ('awaiting_payment','confirmed','scheduled','picking','packed','rider_accepted','out_for_delivery','ready_for_pickup','delivered','collected','payment_expired','cancelled','delivery_failed','unable_to_fulfil')),
  CONSTRAINT order_root_payment_state_check CHECK (payment_state IN ('not_required','awaiting_capture','captured','failed')),
  CONSTRAINT order_root_refund_state_check CHECK (refund_state IN ('none','refund_pending','refunded','refund_failed')),
  CONSTRAINT order_root_payment_mode_check CHECK (payment_mode IN ('razorpay','cod','pay_at_pickup')),
  CONSTRAINT order_root_fulfilment_mode_check CHECK (fulfilment_mode IN ('delivery','pickup')),
  CONSTRAINT order_root_money_nonnegative CHECK (subtotal_paise >= 0 AND delivery_fee_paise >= 0 AND total_paise >= 0 AND amount_due_paise >= 0 AND captured_paise >= 0 AND allocated_refund_paise >= 0 AND refunded_paise >= 0),
  CONSTRAINT order_root_refund_amounts_ordered CHECK (refunded_paise <= allocated_refund_paise AND allocated_refund_paise <= captured_paise),
  CONSTRAINT order_root_expiry_required CHECK (legal_state <> 'awaiting_payment' OR payment_expires_at IS NOT NULL)
);
CREATE INDEX order_root_customer_created_idx ON order_root(tenant_id,customer_id,created_at DESC,order_id DESC);
CREATE INDEX order_root_due_payment_expiry_idx ON order_root(tenant_id,payment_expires_at,order_id) WHERE legal_state='awaiting_payment' AND payment_expires_at IS NOT NULL;
CREATE TABLE order_line (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, order_id UUID NOT NULL, line_id UUID NOT NULL, listing_id UUID NOT NULL,
  display_name TEXT NOT NULL, pack_display TEXT NOT NULL, quantity_whole_packs BIGINT NOT NULL,
  selling_price_paise BIGINT NOT NULL, mrp_paise BIGINT, line_subtotal_paise BIGINT NOT NULL, line_state TEXT NOT NULL, revision BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (tenant_id,order_id,line_id), UNIQUE (tenant_id,order_id,listing_id), UNIQUE (tenant_id,store_id,outlet_id,order_id,listing_id),
  CONSTRAINT order_line_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,order_id),
  CONSTRAINT order_line_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT order_line_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT order_line_money_valid CHECK (selling_price_paise >= 0 AND (mrp_paise IS NULL OR mrp_paise >= selling_price_paise) AND line_subtotal_paise >= 0),
  CONSTRAINT order_line_revision_positive CHECK (revision > 0),
  CONSTRAINT order_line_state_check CHECK (line_state IN ('pending','picked','unavailable'))
);
ALTER TABLE checkout_quote ADD CONSTRAINT checkout_quote_superseded_quote_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,cart_id,superseded_by_quote_id) REFERENCES checkout_quote(tenant_id,store_id,outlet_id,customer_id,cart_id,quote_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE checkout_quote ADD CONSTRAINT checkout_quote_consumed_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,customer_id,quote_id,consumed_order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,customer_id,quote_id,order_id);
CREATE TABLE order_applied_fact (
  tenant_id UUID NOT NULL, order_id UUID NOT NULL, source_fact_id TEXT NOT NULL, producer TEXT NOT NULL, fact_type TEXT NOT NULL,
  source_aggregate_id TEXT NOT NULL, source_version BIGINT NOT NULL, fact_fingerprint_sha256 TEXT NOT NULL,
  expected_order_version BIGINT NOT NULL, resulting_order_version BIGINT NOT NULL, applied_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id,producer,source_fact_id),
  CONSTRAINT order_applied_fact_order_identity_key UNIQUE (tenant_id,order_id,producer,source_fact_id),
  CONSTRAINT order_applied_fact_order_fkey FOREIGN KEY (tenant_id,order_id) REFERENCES order_root(tenant_id,order_id),
  CONSTRAINT order_applied_fact_versions_valid CHECK (source_version > 0 AND expected_order_version > 0 AND resulting_order_version >= expected_order_version),
  CONSTRAINT order_applied_fact_fingerprint_check CHECK (fact_fingerprint_sha256 ~ '^[0-9a-f]{64}$')
);
CREATE TABLE order_timeline_event (
  tenant_id UUID NOT NULL, order_id UUID NOT NULL, event_id UUID NOT NULL, order_version BIGINT NOT NULL, transition_ordinal SMALLINT NOT NULL,
  fact_kind TEXT NOT NULL, previous_state TEXT, next_state TEXT NOT NULL, reason TEXT NOT NULL, source_producer TEXT NOT NULL, source_fact_id TEXT NOT NULL, occurred_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id,order_id,event_id), UNIQUE (tenant_id,order_id,source_producer,source_fact_id,transition_ordinal),
  CONSTRAINT order_timeline_event_order_fkey FOREIGN KEY (tenant_id,order_id) REFERENCES order_root(tenant_id,order_id),
  CONSTRAINT order_timeline_event_fact_fkey FOREIGN KEY (tenant_id,order_id,source_producer,source_fact_id) REFERENCES order_applied_fact(tenant_id,order_id,producer,source_fact_id),
  CONSTRAINT order_timeline_event_version_positive CHECK (order_version > 0 AND transition_ordinal > 0),
  CONSTRAINT order_timeline_event_previous_state_check CHECK (previous_state IS NULL OR previous_state IN ('awaiting_payment','confirmed','scheduled','picking','packed','rider_accepted','out_for_delivery','ready_for_pickup','delivered','collected','payment_expired','cancelled','delivery_failed','unable_to_fulfil')),
  CONSTRAINT order_timeline_event_next_state_check CHECK (next_state IN ('awaiting_payment','confirmed','scheduled','picking','packed','rider_accepted','out_for_delivery','ready_for_pickup','delivered','collected','payment_expired','cancelled','delivery_failed','unable_to_fulfil'))
);

CREATE TABLE listing_stock_account (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, listing_id UUID NOT NULL,
  imported_on_hand BIGINT NOT NULL DEFAULT 0, active_unfulfilled_commitments BIGINT NOT NULL DEFAULT 0,
  fulfilled_consumption_after_observation BIGINT NOT NULL DEFAULT 0, available_to_sell BIGINT NOT NULL DEFAULT 0,
  source_observed_at TIMESTAMPTZ, source_provenance TEXT, source_version BIGINT,
  online_suppressed_at TIMESTAMPTZ, online_suppression_reason TEXT, online_suppression_source_producer TEXT, online_suppression_source_fact_id TEXT,
  version BIGINT NOT NULL DEFAULT 1, updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT listing_stock_account_listing_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT listing_stock_account_counts_nonnegative CHECK (imported_on_hand >= 0 AND active_unfulfilled_commitments >= 0 AND fulfilled_consumption_after_observation >= 0 AND available_to_sell >= 0),
  CONSTRAINT listing_stock_account_version_positive CHECK (version > 0),
  CONSTRAINT listing_stock_account_source_complete CHECK ((source_observed_at IS NULL AND source_provenance IS NULL AND source_version IS NULL) OR (source_observed_at IS NOT NULL AND source_provenance IS NOT NULL AND source_version > 0)),
  CONSTRAINT listing_stock_account_suppression_complete CHECK ((online_suppressed_at IS NULL AND online_suppression_reason IS NULL AND online_suppression_source_producer IS NULL AND online_suppression_source_fact_id IS NULL) OR (online_suppressed_at IS NOT NULL AND online_suppression_reason = 'picker_unavailable' AND online_suppression_source_producer IS NOT NULL AND online_suppression_source_fact_id IS NOT NULL)),
  UNIQUE (tenant_id,online_suppression_source_producer,online_suppression_source_fact_id)
);
CREATE TABLE stock_commitment_group (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, commitment_group_id UUID NOT NULL, order_id UUID NOT NULL,
  state TEXT NOT NULL, released_at TIMESTAMPTZ, release_source_producer TEXT, release_source_fact_id TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,commitment_group_id), UNIQUE (tenant_id,store_id,outlet_id,commitment_group_id), UNIQUE (tenant_id,store_id,outlet_id,commitment_group_id,order_id), UNIQUE (tenant_id,order_id),
  CONSTRAINT stock_commitment_group_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,order_id),
  CONSTRAINT stock_commitment_group_state_check CHECK (state IN ('active','released','consumed')),
  CONSTRAINT stock_commitment_group_release_pair CHECK ((state='released' AND released_at IS NOT NULL AND release_source_producer IS NOT NULL AND release_source_fact_id IS NOT NULL) OR (state IN ('active','consumed') AND released_at IS NULL AND release_source_producer IS NULL AND release_source_fact_id IS NULL))
);
CREATE TABLE stock_commitment (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, commitment_group_id UUID NOT NULL, order_id UUID NOT NULL, listing_id UUID NOT NULL,
  quantity_whole_packs BIGINT NOT NULL, state TEXT NOT NULL, terminal_source_producer TEXT, terminal_source_fact_id TEXT,
  PRIMARY KEY (tenant_id,commitment_group_id,listing_id),
  CONSTRAINT stock_commitment_group_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,commitment_group_id,order_id) REFERENCES stock_commitment_group(tenant_id,store_id,outlet_id,commitment_group_id,order_id),
  CONSTRAINT stock_commitment_account_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing_stock_account(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT stock_commitment_order_line_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id,listing_id) REFERENCES order_line(tenant_id,store_id,outlet_id,order_id,listing_id),
  CONSTRAINT stock_commitment_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT stock_commitment_state_check CHECK (state IN ('active','released','consumed')),
  CONSTRAINT stock_commitment_terminal_fact_check CHECK ((state='active' AND terminal_source_producer IS NULL AND terminal_source_fact_id IS NULL) OR (state IN ('released','consumed') AND terminal_source_producer IS NOT NULL AND terminal_source_fact_id IS NOT NULL))
);
CREATE TABLE stock_consumption_ledger (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, ledger_id UUID NOT NULL,
  order_id UUID NOT NULL, listing_id UUID NOT NULL, source_producer TEXT NOT NULL, source_fact_id TEXT NOT NULL, effect_kind TEXT NOT NULL,
  quantity_whole_packs BIGINT NOT NULL, occurred_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id,ledger_id), UNIQUE (tenant_id,order_id,listing_id,source_producer,source_fact_id,effect_kind),
  CONSTRAINT stock_consumption_ledger_order_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id) REFERENCES order_root(tenant_id,store_id,outlet_id,order_id),
  CONSTRAINT stock_consumption_ledger_account_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing_stock_account(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT stock_consumption_ledger_order_line_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,order_id,listing_id) REFERENCES order_line(tenant_id,store_id,outlet_id,order_id,listing_id),
  CONSTRAINT stock_consumption_ledger_quantity_positive CHECK (quantity_whole_packs > 0),
  CONSTRAINT stock_consumption_ledger_effect_check CHECK (effect_kind = 'consume')
);
CREATE INDEX stock_consumption_ledger_rebase_idx ON stock_consumption_ledger(tenant_id,store_id,outlet_id,listing_id,occurred_at);
CREATE TABLE stock_overcommitment_exception (
  tenant_id UUID NOT NULL, store_id UUID NOT NULL, outlet_id UUID NOT NULL, exception_id UUID NOT NULL, listing_id UUID NOT NULL,
  source_fact_id TEXT NOT NULL, imported_on_hand BIGINT NOT NULL, active_commitments BIGINT NOT NULL, consumption_after_observation BIGINT NOT NULL,
  detected_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY (tenant_id,exception_id), UNIQUE (tenant_id,store_id,outlet_id,listing_id,source_fact_id),
  CONSTRAINT stock_overcommitment_exception_account_fkey FOREIGN KEY (tenant_id,store_id,outlet_id,listing_id) REFERENCES listing_stock_account(tenant_id,store_id,outlet_id,listing_id),
  CONSTRAINT stock_overcommitment_exception_counts_nonnegative CHECK (imported_on_hand >= 0 AND active_commitments >= 0 AND consumption_after_observation >= 0)
);
CREATE TABLE order_root_outbox_event (
  tenant_id UUID NOT NULL, event_id UUID NOT NULL, aggregate_id UUID NOT NULL, aggregate_version BIGINT NOT NULL,
  fact_type TEXT NOT NULL, payload BYTEA NOT NULL, payload_sha256 TEXT GENERATED ALWAYS AS (encode(sha256(payload),'hex')) STORED, state TEXT NOT NULL DEFAULT 'queued',
  attempt_count INTEGER NOT NULL DEFAULT 0, next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(), claim_owner TEXT, claim_expires_at TIMESTAMPTZ,
  last_error_code TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), published_at TIMESTAMPTZ,
  PRIMARY KEY (tenant_id,event_id), UNIQUE (tenant_id,aggregate_id,aggregate_version,fact_type),
  CONSTRAINT order_root_outbox_aggregate_fkey FOREIGN KEY (tenant_id,aggregate_id) REFERENCES order_root(tenant_id,order_id),
  CONSTRAINT order_root_outbox_version_positive CHECK (aggregate_version > 0),
  CONSTRAINT order_root_outbox_state_check CHECK (state IN ('queued','claimed','published')),
  CONSTRAINT order_root_outbox_attempt_nonnegative CHECK (attempt_count >= 0),
  CONSTRAINT order_root_outbox_error_code_check CHECK (last_error_code IS NULL OR last_error_code IN ('publish_failed','context_cancelled','dependency_unready')),
  CONSTRAINT order_root_outbox_state_fields CHECK ((state='queued' AND claim_owner IS NULL AND claim_expires_at IS NULL AND published_at IS NULL) OR (state='claimed' AND claim_owner IS NOT NULL AND claim_expires_at IS NOT NULL AND published_at IS NULL) OR (state='published' AND claim_owner IS NULL AND claim_expires_at IS NULL AND published_at IS NOT NULL)),
  CONSTRAINT order_root_outbox_fact_type_check CHECK (fact_type IN ('orderroot.payment_initiation.authorize.v1','orderroot.picking_task.cancel.v1','orderroot.completion.emit.v1')),
  CONSTRAINT order_root_outbox_payload_nonempty CHECK (octet_length(payload) > 0),
  CONSTRAINT order_root_outbox_payload_object_check CHECK (jsonb_typeof(convert_from(payload,'UTF8')::jsonb) = 'object')
);
CREATE INDEX order_root_outbox_due_queued_idx ON order_root_outbox_event(tenant_id,next_attempt_at,created_at,event_id) WHERE state='queued';
CREATE INDEX order_root_outbox_due_claimed_idx ON order_root_outbox_event(tenant_id,claim_expires_at,created_at,event_id) WHERE state='claimed';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_lock_commercial_revision(p_tenant_id UUID,p_store_id UUID,p_outlet_id UUID) RETURNS void
LANGUAGE plpgsql SECURITY INVOKER SET search_path = pg_catalog, public AS $$
DECLARE configured_tenant_id UUID;
BEGIN
  configured_tenant_id := nullif(current_setting('app.tenant_id',true),'')::uuid;
  IF configured_tenant_id IS NULL OR configured_tenant_id <> p_tenant_id OR NOT pg_has_role(session_user,'zapna_core_runtime','MEMBER') THEN
    RAISE EXCEPTION 'runtime role and exact tenant context required for commercial revision lock' USING ERRCODE='42501';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended(p_tenant_id::text || ':' || p_store_id::text || ':' || p_outlet_id::text,68039));
END $$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_reject_quote_business_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.consumed_at IS NOT NULL OR OLD.superseded_at IS NOT NULL THEN
    RAISE EXCEPTION 'checkout_quote terminal state is immutable' USING ERRCODE='23514',CONSTRAINT='checkout_quote_terminal_immutable';
  END IF;
  IF (to_jsonb(NEW)-ARRAY['consumed_at','consumed_order_id','superseded_at','superseded_by_quote_id']) IS DISTINCT FROM
     (to_jsonb(OLD)-ARRAY['consumed_at','consumed_order_id','superseded_at','superseded_by_quote_id']) THEN
    RAISE EXCEPTION 'checkout_quote business fields are immutable' USING ERRCODE='23514',CONSTRAINT='checkout_quote_immutable';
  END IF;
  IF NOT (((NEW.consumed_at IS NOT NULL AND NEW.consumed_order_id IS NOT NULL) AND NEW.superseded_at IS NULL AND NEW.superseded_by_quote_id IS NULL)
       OR ((NEW.superseded_at IS NOT NULL AND NEW.superseded_by_quote_id IS NOT NULL) AND NEW.consumed_at IS NULL AND NEW.consumed_order_id IS NULL)) THEN
    RAISE EXCEPTION 'checkout_quote requires one null-to-terminal transition' USING ERRCODE='23514',CONSTRAINT='checkout_quote_terminal_transition';
  END IF;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER checkout_quote_immutable BEFORE UPDATE ON checkout_quote FOR EACH ROW EXECUTE FUNCTION orderroot_reject_quote_business_update();
CREATE OR REPLACE FUNCTION orderroot_reject_all_update() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'row is immutable' USING ERRCODE='23514',CONSTRAINT='orderroot_immutable_row'; END $$;
CREATE TRIGGER commerce_configuration_revision_immutable BEFORE UPDATE OR DELETE ON commerce_configuration_revision FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER checkout_quote_line_immutable BEFORE UPDATE OR DELETE ON checkout_quote_line FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER checkout_quote_no_delete BEFORE DELETE ON checkout_quote FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER stock_consumption_ledger_immutable BEFORE UPDATE OR DELETE ON stock_consumption_ledger FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER stock_overcommitment_exception_immutable BEFORE UPDATE OR DELETE ON stock_overcommitment_exception FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER order_applied_fact_immutable BEFORE UPDATE OR DELETE ON order_applied_fact FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
CREATE TRIGGER order_timeline_event_immutable BEFORE UPDATE OR DELETE ON order_timeline_event FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_guard_root_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['version','legal_state','payment_state','refund_state','amount_due_paise','captured_paise','allocated_refund_paise','refunded_paise','first_picked_at','cod_collected_at','pickup_payment_received_at','picker_task_exists','window_booked','updated_at']) IS DISTINCT FROM
     (to_jsonb(OLD)-ARRAY['version','legal_state','payment_state','refund_state','amount_due_paise','captured_paise','allocated_refund_paise','refunded_paise','first_picked_at','cod_collected_at','pickup_payment_received_at','picker_task_exists','window_booked','updated_at']) OR NEW.version<>OLD.version+1 THEN
    RAISE EXCEPTION 'order root frozen fields are immutable' USING ERRCODE='23514',CONSTRAINT='order_root_frozen_immutable';
  END IF; RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER order_root_guarded_update BEFORE UPDATE ON order_root FOR EACH ROW EXECUTE FUNCTION orderroot_guard_root_update();
CREATE TRIGGER order_root_no_delete BEFORE DELETE ON order_root FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_guard_line_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['line_state','revision']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['line_state','revision']) OR NEW.revision<>OLD.revision+1 THEN
    RAISE EXCEPTION 'order line frozen fields are immutable' USING ERRCODE='23514',CONSTRAINT='order_line_frozen_immutable';
  END IF; RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER order_line_guarded_update BEFORE UPDATE ON order_line FOR EACH ROW EXECUTE FUNCTION orderroot_guard_line_update();
CREATE TRIGGER order_line_no_delete BEFORE DELETE ON order_line FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_guard_cart_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.closed_at IS NOT NULL OR (to_jsonb(NEW)-ARRAY['version','reconciled_facts_sha256','closed_at','updated_at']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['version','reconciled_facts_sha256','closed_at','updated_at']) OR NEW.version <> OLD.version+1 THEN
    RAISE EXCEPTION 'cart terminal/business fields are immutable' USING ERRCODE='23514',CONSTRAINT='customer_cart_guarded_update';
  END IF; RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER customer_cart_guarded_update BEFORE UPDATE ON customer_cart FOR EACH ROW EXECUTE FUNCTION orderroot_guard_cart_update();
CREATE TRIGGER customer_cart_no_delete BEFORE DELETE ON customer_cart FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_reject_closed_cart_line() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
DECLARE c UUID; t UUID; k UUID; BEGIN
  IF TG_OP='DELETE' THEN t:=OLD.tenant_id; k:=OLD.cart_id; ELSE t:=NEW.tenant_id; k:=NEW.cart_id; END IF;
  SELECT cart_id INTO c FROM public.customer_cart WHERE tenant_id=t AND cart_id=k AND closed_at IS NULL;
  IF c IS NULL THEN RAISE EXCEPTION 'closed cart lines are immutable' USING ERRCODE='23514',CONSTRAINT='customer_cart_line_parent_open'; END IF;
  IF TG_OP='DELETE' THEN RETURN OLD; ELSE RETURN NEW; END IF;
END $$;
-- +goose StatementEnd
CREATE TRIGGER customer_cart_line_parent_open BEFORE INSERT OR UPDATE OR DELETE ON customer_cart_line FOR EACH ROW EXECUTE FUNCTION orderroot_reject_closed_cart_line();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_guard_outbox_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['payload_sha256','state','attempt_count','next_attempt_at','claim_owner','claim_expires_at','last_error_code','published_at']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['payload_sha256','state','attempt_count','next_attempt_at','claim_owner','claim_expires_at','last_error_code','published_at'])
     OR OLD.state='published' OR NOT ((OLD.state='queued' AND NEW.state='claimed' AND NEW.attempt_count=OLD.attempt_count) OR (OLD.state='claimed' AND NEW.state IN ('claimed','published') AND NEW.attempt_count=OLD.attempt_count) OR (OLD.state='claimed' AND NEW.state='queued' AND NEW.attempt_count=OLD.attempt_count+1)) THEN
    RAISE EXCEPTION 'outbox identity or state transition is invalid' USING ERRCODE='23514',CONSTRAINT='order_root_outbox_guarded_update';
  END IF; RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER order_root_outbox_guarded_update BEFORE UPDATE ON order_root_outbox_event FOR EACH ROW EXECUTE FUNCTION orderroot_guard_outbox_update();
CREATE TRIGGER order_root_outbox_no_delete BEFORE DELETE ON order_root_outbox_event FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_guard_commitment_group_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['state','released_at','release_source_producer','release_source_fact_id']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['state','released_at','release_source_producer','release_source_fact_id']) OR OLD.state<>'active' OR NEW.state NOT IN ('released','consumed') THEN
    RAISE EXCEPTION 'commitment group transition is invalid' USING ERRCODE='23514',CONSTRAINT='stock_commitment_group_guarded_update';
  END IF; RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER stock_commitment_group_guarded_update BEFORE UPDATE ON stock_commitment_group FOR EACH ROW EXECUTE FUNCTION orderroot_guard_commitment_group_update();
CREATE TRIGGER stock_commitment_group_no_delete BEFORE DELETE ON stock_commitment_group FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION orderroot_guard_commitment_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (to_jsonb(NEW)-ARRAY['state','terminal_source_producer','terminal_source_fact_id']) IS DISTINCT FROM (to_jsonb(OLD)-ARRAY['state','terminal_source_producer','terminal_source_fact_id']) OR OLD.state<>'active' OR NEW.state NOT IN ('released','consumed') THEN
    RAISE EXCEPTION 'commitment transition is invalid' USING ERRCODE='23514',CONSTRAINT='stock_commitment_guarded_update';
  END IF; RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER stock_commitment_guarded_update BEFORE UPDATE ON stock_commitment FOR EACH ROW EXECUTE FUNCTION orderroot_guard_commitment_update();
CREATE TRIGGER stock_commitment_no_delete BEFORE DELETE ON stock_commitment FOR EACH ROW EXECUTE FUNCTION orderroot_reject_all_update();

INSERT INTO listing_stock_account(tenant_id,store_id,outlet_id,listing_id,imported_on_hand,available_to_sell,version)
SELECT tenant_id,store_id,outlet_id,listing_id,0,0,1 FROM stock_snapshot
ON CONFLICT (tenant_id,store_id,outlet_id,listing_id) DO NOTHING;
CREATE VIEW orderroot_catalog_stock_projection WITH (security_invoker=true) AS
SELECT tenant_id,store_id,outlet_id,listing_id,
  CASE WHEN online_suppressed_at IS NOT NULL OR source_observed_at IS NULL OR source_provenance IS NULL THEN '0.000'
       ELSE available_to_sell::text || '.000' END AS quantity_available,
  version AS stock_version
FROM listing_stock_account;

REVOKE ALL ON public.commerce_configuration_revision, public.customer_cart, public.customer_cart_line, public.checkout_quote, public.checkout_quote_line, public.order_root, public.order_line, public.order_applied_fact, public.order_timeline_event, public.listing_stock_account, public.stock_commitment_group, public.stock_commitment, public.stock_consumption_ledger, public.stock_overcommitment_exception, public.order_root_outbox_event FROM PUBLIC, zapna_core_runtime;
GRANT SELECT,INSERT ON public.commerce_configuration_revision, public.checkout_quote_line, public.order_applied_fact, public.order_timeline_event, public.stock_consumption_ledger, public.stock_overcommitment_exception TO zapna_core_runtime;
GRANT SELECT,INSERT,UPDATE ON public.customer_cart, public.checkout_quote, public.order_root, public.order_line, public.listing_stock_account, public.stock_commitment_group, public.stock_commitment, public.order_root_outbox_event TO zapna_core_runtime;
GRANT SELECT,INSERT,UPDATE,DELETE ON public.customer_cart_line TO zapna_core_runtime;
REVOKE ALL ON public.orderroot_catalog_stock_projection FROM PUBLIC, zapna_core_runtime;
GRANT SELECT ON public.orderroot_catalog_stock_projection TO zapna_core_runtime;

REVOKE ALL ON FUNCTION public.orderroot_lock_commercial_revision(UUID,UUID,UUID), public.orderroot_reject_quote_business_update(), public.orderroot_reject_all_update(), public.orderroot_guard_root_update(), public.orderroot_guard_line_update(), public.orderroot_guard_cart_update(), public.orderroot_reject_closed_cart_line(), public.orderroot_guard_outbox_update(), public.orderroot_guard_commitment_group_update(), public.orderroot_guard_commitment_update() FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.orderroot_lock_commercial_revision(UUID,UUID,UUID) TO zapna_core_runtime;

-- +goose StatementBegin
DO $rls$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['commerce_configuration_revision','customer_cart','customer_cart_line','checkout_quote','checkout_quote_line','order_root','order_line','order_applied_fact','order_timeline_event','listing_stock_account','stock_commitment_group','stock_commitment','stock_consumption_ledger','stock_overcommitment_exception','order_root_outbox_event'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY',t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY',t);
    EXECUTE format('CREATE POLICY %I ON %I USING (tenant_id = nullif(current_setting(''app.tenant_id'',true),'''')::uuid) WITH CHECK (tenant_id = nullif(current_setting(''app.tenant_id'',true),'''')::uuid)',t||'_tenant_isolation',t);
  END LOOP;
END $rls$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'V2-068 order-root schema is expand-only; use a reviewed forward repair'; END $$;
-- +goose StatementEnd
