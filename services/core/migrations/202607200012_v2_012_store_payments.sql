-- +goose Up
CREATE TABLE public.store_payment_provider_config (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  config_id UUID NOT NULL,
  provider TEXT NOT NULL,
  environment TEXT NOT NULL,
  provider_account_ref TEXT NOT NULL,
  key_id TEXT NOT NULL,
  key_secret_ref TEXT NOT NULL,
  webhook_secret_ref TEXT NOT NULL,
  webhook_binding TEXT NOT NULL,
  state TEXT NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  activated_at TIMESTAMPTZ,
  retired_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, config_id),
  CONSTRAINT store_payment_provider_config_account_key
    UNIQUE (tenant_id, store_id, config_id, provider, provider_account_ref),
  CONSTRAINT store_payment_provider_config_store_fkey
    FOREIGN KEY (tenant_id, store_id) REFERENCES public.store (tenant_id, store_id),
  CONSTRAINT store_payment_provider_config_provider_check CHECK (provider = 'razorpay'),
  CONSTRAINT store_payment_provider_config_environment_check CHECK (environment IN ('test', 'live')),
  CONSTRAINT store_payment_provider_config_state_check CHECK (state IN ('draft', 'active', 'retired')),
  CONSTRAINT store_payment_provider_config_version_check CHECK (version >= 1),
  CONSTRAINT store_payment_provider_config_account_ref_check
    CHECK (provider_account_ref ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,255}$'),
  CONSTRAINT store_payment_provider_config_key_id_check
    CHECK (key_id ~ '^rzp_(test|live)_[A-Za-z0-9]{3,200}$'),
  CONSTRAINT store_payment_provider_config_key_mode_check
    CHECK ((environment = 'test' AND key_id LIKE 'rzp_test_%') OR (environment = 'live' AND key_id LIKE 'rzp_live_%')),
  CONSTRAINT store_payment_provider_config_key_secret_ref_check
    CHECK (key_secret_ref ~ '^env://[A-Z][A-Z0-9_]{2,127}$'),
  CONSTRAINT store_payment_provider_config_webhook_secret_ref_check
    CHECK (webhook_secret_ref ~ '^env://[A-Z][A-Z0-9_]{2,127}$'),
  CONSTRAINT store_payment_provider_config_webhook_binding_check
    CHECK (webhook_binding ~ '^wh_[A-Za-z0-9_-]{20,120}$')
);

CREATE UNIQUE INDEX store_payment_provider_config_one_active_idx
  ON public.store_payment_provider_config (tenant_id, store_id, provider, environment)
  WHERE state = 'active';
CREATE UNIQUE INDEX store_payment_provider_config_webhook_binding_idx
  ON public.store_payment_provider_config (provider, webhook_binding);

CREATE TABLE public.razorpay_payment_attempt (
  attempt_id UUID NOT NULL,
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  order_id UUID NOT NULL,
  config_id UUID NOT NULL,
  provider TEXT NOT NULL,
  provider_account_ref TEXT NOT NULL,
  amount_paise BIGINT NOT NULL,
  captured_paise BIGINT NOT NULL DEFAULT 0,
  currency TEXT NOT NULL,
  receipt TEXT NOT NULL,
  provider_order_ref TEXT,
  provider_payment_ref TEXT,
  state TEXT NOT NULL,
  verification_source TEXT,
  expires_at TIMESTAMPTZ NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  reconcile_available_at TIMESTAMPTZ,
  reconcile_attempts INTEGER NOT NULL DEFAULT 0,
  reconcile_lease_owner TEXT,
  reconcile_lease_expires_at TIMESTAMPTZ,
  reconcile_last_error_code TEXT,
  reconcile_version BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, attempt_id),
  CONSTRAINT razorpay_payment_attempt_config_fkey
    FOREIGN KEY (tenant_id, store_id, config_id, provider, provider_account_ref)
    REFERENCES public.store_payment_provider_config (
      tenant_id, store_id, config_id, provider, provider_account_ref
    ),
  CONSTRAINT razorpay_payment_attempt_provider_check CHECK (provider = 'razorpay'),
  CONSTRAINT razorpay_payment_attempt_money_check
    CHECK (amount_paise > 0 AND captured_paise >= 0 AND captured_paise <= amount_paise),
  CONSTRAINT razorpay_payment_attempt_currency_check CHECK (currency = 'INR'),
  CONSTRAINT razorpay_payment_attempt_receipt_check CHECK (receipt ~ '^zpn_[0-9a-f]{32}$'),
  CONSTRAINT razorpay_payment_attempt_state_check CHECK (
    state IN (
      'provider_order_submitted', 'provider_order_created', 'checkout_pending',
      'provider_order_unknown', 'verified_paid', 'verified_failed', 'expired', 'manual_review'
    )
  ),
  CONSTRAINT razorpay_payment_attempt_paid_amount_check
    CHECK (state <> 'verified_paid' OR captured_paise = amount_paise),
  CONSTRAINT razorpay_payment_attempt_provider_order_ref_check
    CHECK (
      provider_order_ref IS NULL
      OR provider_order_ref ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,255}$'
    ),
  CONSTRAINT razorpay_payment_attempt_provider_payment_ref_check
    CHECK (
      provider_payment_ref IS NULL
      OR provider_payment_ref ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,255}$'
    ),
  CONSTRAINT razorpay_payment_attempt_verification_source_check
    CHECK (
      verification_source IS NULL
      OR verification_source IN ('callback', 'webhook', 'reconciliation')
    ),
  CONSTRAINT razorpay_payment_attempt_version_check CHECK (version >= 1 AND reconcile_version >= 0),
  CONSTRAINT razorpay_payment_attempt_reconcile_attempts_check
    CHECK (reconcile_attempts BETWEEN 0 AND 100),
  CONSTRAINT razorpay_payment_attempt_lease_shape_check CHECK (
    (reconcile_lease_owner IS NULL AND reconcile_lease_expires_at IS NULL)
    OR (reconcile_lease_owner IS NOT NULL AND reconcile_lease_expires_at IS NOT NULL)
  ),
  CONSTRAINT razorpay_payment_attempt_error_code_check CHECK (
    reconcile_last_error_code IS NULL
    OR reconcile_last_error_code IN (
      'payment.provider_outcome_unknown',
      'payment.provider_fact_mismatch',
      'payment.manual_review',
      'provider.timeout',
      'provider.transport',
      'provider.rate_limited',
      'provider.http_5xx',
      'provider.malformed_response',
      'fact.dispatch_retry'
    )
  )
);

CREATE UNIQUE INDEX razorpay_payment_attempt_logical_order_idx
  ON public.razorpay_payment_attempt (tenant_id, order_id, provider);
CREATE UNIQUE INDEX razorpay_payment_attempt_fact_scope_idx
  ON public.razorpay_payment_attempt (
    tenant_id, store_id, order_id, attempt_id, provider_account_ref
  );
CREATE UNIQUE INDEX razorpay_payment_attempt_receipt_idx
  ON public.razorpay_payment_attempt (provider, provider_account_ref, receipt);
CREATE UNIQUE INDEX razorpay_payment_attempt_provider_order_idx
  ON public.razorpay_payment_attempt (provider, provider_account_ref, provider_order_ref)
  WHERE provider_order_ref IS NOT NULL;
CREATE UNIQUE INDEX razorpay_payment_attempt_provider_payment_idx
  ON public.razorpay_payment_attempt (provider, provider_account_ref, provider_payment_ref)
  WHERE provider_payment_ref IS NOT NULL;
CREATE INDEX razorpay_payment_attempt_reconcile_idx
  ON public.razorpay_payment_attempt (tenant_id, reconcile_available_at, attempt_id)
  WHERE reconcile_available_at IS NOT NULL;

CREATE TABLE public.store_payment_fact_outbox (
  fact_id UUID NOT NULL,
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  order_id UUID NOT NULL,
  payment_attempt_id UUID NOT NULL,
  refund_attempt_id UUID,
  provider_account_ref TEXT NOT NULL,
  provider_object_ref TEXT,
  fact_type TEXT NOT NULL,
  outcome_identity TEXT NOT NULL,
  amount_paise BIGINT NOT NULL,
  currency TEXT,
  aggregate_version BIGINT NOT NULL,
  idempotency_key TEXT NOT NULL,
  available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  attempts INTEGER NOT NULL DEFAULT 0,
  lease_owner TEXT,
  lease_expires_at TIMESTAMPTZ,
  last_error_code TEXT,
  delivered_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, fact_id),
  CONSTRAINT store_payment_fact_outbox_attempt_fkey
    FOREIGN KEY (
      tenant_id, store_id, order_id, payment_attempt_id, provider_account_ref
    )
    REFERENCES public.razorpay_payment_attempt (
      tenant_id, store_id, order_id, attempt_id, provider_account_ref
    ),
  CONSTRAINT store_payment_fact_outbox_fact_type_check
    CHECK (fact_type ~ '^[a-z][a-z0-9_]{1,63}$'),
  CONSTRAINT store_payment_fact_outbox_outcome_identity_check
    CHECK (outcome_identity ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT store_payment_fact_outbox_idempotency_key_check
    CHECK (idempotency_key ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT store_payment_fact_outbox_money_check
    CHECK (amount_paise >= 0 AND (currency IS NULL OR currency = 'INR')),
  CONSTRAINT store_payment_fact_outbox_version_check
    CHECK (aggregate_version >= 1 AND attempts BETWEEN 0 AND 100),
  CONSTRAINT store_payment_fact_outbox_provider_object_ref_check
    CHECK (
      provider_object_ref IS NULL
      OR provider_object_ref ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,255}$'
    ),
  CONSTRAINT store_payment_fact_outbox_lease_shape_check CHECK (
    (lease_owner IS NULL AND lease_expires_at IS NULL)
    OR (lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL)
  ),
  CONSTRAINT store_payment_fact_outbox_error_code_check CHECK (
    last_error_code IS NULL
    OR last_error_code IN (
      'payment.provider_outcome_unknown',
      'payment.provider_fact_mismatch',
      'payment.manual_review',
      'provider.timeout',
      'provider.transport',
      'provider.rate_limited',
      'provider.http_5xx',
      'provider.malformed_response',
      'fact.dispatch_retry'
    )
  )
);

CREATE UNIQUE INDEX store_payment_fact_outbox_outcome_idx
  ON public.store_payment_fact_outbox (tenant_id, outcome_identity);
CREATE INDEX store_payment_fact_outbox_claim_idx
  ON public.store_payment_fact_outbox (tenant_id, available_at, fact_id)
  WHERE delivered_at IS NULL;

ALTER TABLE public.store_payment_provider_config ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.store_payment_provider_config FORCE ROW LEVEL SECURITY;
ALTER TABLE public.razorpay_payment_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.razorpay_payment_attempt FORCE ROW LEVEL SECURITY;
ALTER TABLE public.store_payment_fact_outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.store_payment_fact_outbox FORCE ROW LEVEL SECURITY;

CREATE POLICY store_payment_provider_config_tenant_isolation ON public.store_payment_provider_config
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY razorpay_payment_attempt_tenant_isolation ON public.razorpay_payment_attempt
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY store_payment_fact_outbox_tenant_isolation ON public.store_payment_fact_outbox
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

REVOKE ALL ON TABLE public.store_payment_provider_config FROM PUBLIC;
REVOKE ALL ON TABLE public.razorpay_payment_attempt FROM PUBLIC;
REVOKE ALL ON TABLE public.store_payment_fact_outbox FROM PUBLIC;

-- +goose Down
-- The migration owner must temporarily stop forcing owner RLS so the refusal
-- check can see every durable row. If the check raises, Goose rolls this change
-- back with the rest of the transactional migration.
ALTER TABLE public.store_payment_provider_config NO FORCE ROW LEVEL SECURITY;
ALTER TABLE public.razorpay_payment_attempt NO FORCE ROW LEVEL SECURITY;
ALTER TABLE public.store_payment_fact_outbox NO FORCE ROW LEVEL SECURITY;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM public.store_payment_fact_outbox)
    OR EXISTS (SELECT 1 FROM public.razorpay_payment_attempt)
    OR EXISTS (SELECT 1 FROM public.store_payment_provider_config) THEN
    RAISE EXCEPTION 'V2-012 durable payment evidence exists; refusing destructive down migration';
  END IF;
END
$$;

DROP TABLE public.store_payment_fact_outbox;
DROP TABLE public.razorpay_payment_attempt;
DROP TABLE public.store_payment_provider_config;
