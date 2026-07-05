-- +goose Up
CREATE TABLE IF NOT EXISTS auth_security_event (
  event_id UUID PRIMARY KEY,
  schema_version TEXT NOT NULL,
  event_name TEXT NOT NULL,
  tenant_id UUID,
  actor_id UUID,
  session_id TEXT,
  device_binding_id UUID,
  phone_hmac BYTEA,
  ip_hash BYTEA,
  action_key TEXT,
  target_hash TEXT,
  case_id UUID,
  request_id UUID NOT NULL,
  idempotency_record_ref_hash BYTEA,
  result TEXT NOT NULL,
  reason_code TEXT NOT NULL,
  risk_level TEXT NOT NULL,
  safe_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT auth_security_event_schema_version_check CHECK (schema_version = 'auth-security-event-v1'),
  CONSTRAINT auth_security_event_name_check CHECK (event_name IN (
    'auth.otp.requested',
    'auth.otp.verified',
    'auth.otp.failed',
    'auth.identity_adapter.accepted',
    'auth.identity_adapter.denied',
    'auth.identity_adapter.reconciled',
    'auth.step_up.challenge_created',
    'auth.step_up.proof_verified',
    'auth.step_up.denied',
    'auth.step_up.consumed',
    'auth.two_person.requested',
    'auth.two_person.approved',
    'auth.support_recovery.opened',
    'auth.support_recovery.executed',
    'auth.support_recovery.rolled_back',
    'auth.raw_phone_accessed',
    'auth.registry.changed'
  )),
  CONSTRAINT auth_security_event_phone_hmac_len_check CHECK (phone_hmac IS NULL OR octet_length(phone_hmac) = 32),
  CONSTRAINT auth_security_event_phone_hmac_nonzero_check CHECK (phone_hmac IS NULL OR phone_hmac <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_security_event_ip_hash_len_check CHECK (ip_hash IS NULL OR octet_length(ip_hash) = 32),
  CONSTRAINT auth_security_event_ip_hash_nonzero_check CHECK (ip_hash IS NULL OR ip_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_security_event_idempotency_ref_len_check CHECK (idempotency_record_ref_hash IS NULL OR octet_length(idempotency_record_ref_hash) = 32),
  CONSTRAINT auth_security_event_idempotency_ref_nonzero_check CHECK (idempotency_record_ref_hash IS NULL OR idempotency_record_ref_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_security_event_reason_code_check CHECK (reason_code IN (
    'none',
    'rate_limit_phone',
    'rate_limit_ip',
    'rate_limit_device',
    'rate_limit_actor_action',
    'invalid_phone',
    'unsupported_client',
    'provider_timeout',
    'provider_5xx',
    'audit_write_failed',
    'otp_wrong',
    'otp_expired',
    'otp_max_attempts',
    'phone_blocklisted',
    'dpdp_phone_lock',
    'sim_swap_risk',
    'recycled_number_risk',
    'provider_unknown',
    'manual_monitoring',
    'device_binding_failed',
    'session_missing',
    'session_expired',
    'session_revoked',
    'kratos_unavailable',
    'identity_ambiguous',
    'assurance_downgraded',
    'reauth_required',
    'registry_missing',
    'registry_disabled',
    'capability_denied',
    'case_required',
    'target_not_owned',
    'target_mismatch',
    'nonce_mismatch',
    'token_consumed',
    'token_expired',
    'same_actor_denied',
    'two_person_required',
    'support_recovery_not_approved',
    'redis_unavailable',
    'kms_unavailable'
  )),
  CONSTRAINT auth_security_event_result_check CHECK (result IN (
    'requested',
    'accepted',
    'denied',
    'reconciled',
    'created',
    'verified',
    'failed',
    'consumed',
    'approved',
    'opened',
    'executed',
    'rolled_back',
    'changed',
    'suppressed',
    'queued',
    'sent'
  )),
  CONSTRAINT auth_security_event_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'high', 'critical')),
  CONSTRAINT auth_security_event_safe_payload_object_check CHECK (jsonb_typeof(safe_payload) = 'object')
);

ALTER TABLE auth_security_event
  ADD COLUMN IF NOT EXISTS safe_payload JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE auth_security_event
  ADD COLUMN IF NOT EXISTS event_id UUID,
  ADD COLUMN IF NOT EXISTS schema_version TEXT,
  ADD COLUMN IF NOT EXISTS event_name TEXT,
  ADD COLUMN IF NOT EXISTS tenant_id UUID,
  ADD COLUMN IF NOT EXISTS actor_id UUID,
  ADD COLUMN IF NOT EXISTS session_id TEXT,
  ADD COLUMN IF NOT EXISTS device_binding_id UUID,
  ADD COLUMN IF NOT EXISTS phone_hmac BYTEA,
  ADD COLUMN IF NOT EXISTS ip_hash BYTEA,
  ADD COLUMN IF NOT EXISTS action_key TEXT,
  ADD COLUMN IF NOT EXISTS target_hash TEXT,
  ADD COLUMN IF NOT EXISTS case_id UUID,
  ADD COLUMN IF NOT EXISTS request_id UUID,
  ADD COLUMN IF NOT EXISTS idempotency_record_ref_hash BYTEA,
  ADD COLUMN IF NOT EXISTS result TEXT,
  ADD COLUMN IF NOT EXISTS reason_code TEXT,
  ADD COLUMN IF NOT EXISTS risk_level TEXT,
  ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT now();

ALTER TABLE auth_security_event
  ALTER COLUMN event_id SET NOT NULL,
  ALTER COLUMN schema_version SET NOT NULL,
  ALTER COLUMN event_name SET NOT NULL,
  ALTER COLUMN request_id SET NOT NULL,
  ALTER COLUMN result SET NOT NULL,
  ALTER COLUMN reason_code SET NOT NULL,
  ALTER COLUMN risk_level SET NOT NULL,
  ALTER COLUMN safe_payload SET NOT NULL,
  ALTER COLUMN safe_payload SET DEFAULT '{}'::jsonb,
  ALTER COLUMN created_at SET NOT NULL,
  ALTER COLUMN created_at SET DEFAULT now();

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conrelid = 'auth_security_event'::regclass
      AND contype = 'p'
  ) THEN
    ALTER TABLE auth_security_event
      ADD CONSTRAINT auth_security_event_pkey PRIMARY KEY (event_id);
  END IF;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_security_event_normalized_payload_key(value TEXT)
RETURNS TEXT
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT trim(BOTH '_' FROM regexp_replace(
    lower(regexp_replace(
      regexp_replace(coalesce(value, ''), '([A-Z]+)([A-Z][a-z])', '\1_\2', 'g'),
      '([a-z0-9])([A-Z])',
      '\1_\2',
      'g'
    )),
    '[^a-z0-9]+',
    '_',
    'g'
  ));
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_security_event_payload_text_is_safe(value TEXT)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT coalesce(btrim(value), '') = ''
    OR NOT (
      value ~* $re$\ybearer\s+[a-z0-9._~+/=-]+$re$
      OR value ~* $re$\yset-cookie\s*:$re$
      OR value ~* $re$\ycookie\s*:\s*[^\r\n]*=$re$
      OR value ~* $re$\y[a-z0-9_-]+\s*=[^;]+;\s*(path|domain|expires|max-age|secure|httponly|samesite)\y$re$
      OR value ~* $re$\yotp\y\s*[:=]?\s*[0-9]{4,8}$re$
      OR value ~* $re$\+91[-\s.]*[6-9][0-9][-\s.]*[0-9][-\s.]*[0-9][-\s.]*[0-9][-\s.]*[0-9][-\s.]*[0-9][-\s.]*[0-9][-\s.]*[0-9][-\s.]*[0-9]\y$re$
      OR value ~* $re$\y([0-9]{1,3}\.){3}[0-9]{1,3}\y$re$
      OR value ~* $re$(^|[^0-9a-f:])[0-9a-f]{1,4}:[0-9a-f:]*:[0-9a-f:]*:[0-9a-f:]*($|[^0-9a-f:])$re$
      OR value ~* $re$\y[0-9]{10}\y$re$
      OR (value !~* $re$[a-z]$re$ AND regexp_replace(value, '[\s().-]', '', 'g') ~ $re$^\+?(91)?[6-9][0-9]{9}$re$)
      OR value ~* $re$\yrazorpay_(payment|order|signature|secret|key)_[a-z0-9]+$re$
      OR value ~* $re$-----BEGIN [A-Z ]*PRIVATE KEY-----$re$
      OR value ~* $re$\y(address|street|pincode|postal_code)\y\s*[:=]$re$
      OR value ~* $re$\y(street|road|lane|apartment|flat|house|bengaluru|bangalore|mumbai|delhi|kolkata|chennai|hyderabad|pune)\y.*\y[0-9]{6}\y$re$
      OR value ~* $re$\y(mozilla|applewebkit|chrome|safari|firefox|edg|opr|dalvik|okhttp|cfnetwork)/[0-9]$re$
    );
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_security_event_payload_key_is_code_like(value TEXT)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  WITH normalized AS (
    SELECT auth_security_event_normalized_payload_key(value) AS key
  )
  SELECT key IN ('code', 'verification_code', 'verificationcode', 'sms_code', 'smscode', 'pass_code', 'passcode', 'pin')
    OR key ~ $re$(^|_)(code|pin)($|_)$re$
  FROM normalized;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_security_event_payload_key_is_safe(value TEXT)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  WITH normalized AS (
    SELECT btrim(coalesce(value, '')) AS raw_key,
           auth_security_event_normalized_payload_key(value) AS key
  )
  SELECT auth_security_event_payload_text_is_safe(value)
    AND key NOT IN (
      'access_token',
      'apikey',
      'authkey',
      'attestation_object',
      'attestationobject',
      'authenticator_data',
      'authenticatordata',
      'bearertoken',
      'client_data_json',
      'clientdatajson',
      'clienttoken',
      'cookieheader',
      'fulladdress',
      'fullipaddress',
      'fulluseragent',
      'full_user_agent',
      'id_token',
      'idempotencyrecordrefhash',
      'ipaddress',
      'kratos_identity_id',
      'kratos_session_id',
      'kratosidentityid',
      'kratossessionid',
      'phonehmac',
      'phonenumber',
      'privatekey',
      'one_time_password',
      'onetimepassword',
      'otpcode',
      'providerapikey',
      'providerpayload',
      'providerrequest',
      'providerresponse',
      'providersecret',
      'raw_kratos_identity_id',
      'raw_kratos_session_id',
      'rawip',
      'rawkratosidentityid',
      'rawkratossessionid',
      'rawotp',
      'rawphone',
      'rawrequest',
      'raw_request_body',
      'rawrequestbody',
      'rawresponse',
      'raw_response_body',
      'rawresponsebody',
      'rawtoken',
      'rawuseragent',
      'refreshtoken',
      'requestbody',
      'requestuseragent',
      'responsebody',
      'sessioncookie',
      'sessiontoken',
      'set_cookie',
      'setcookie',
      'token',
      'totp',
      'totpcode',
      'totp_uri',
      'totpuri',
      'totpsecret',
      'ua',
      'useragent',
      'user_agent',
      'web_authn',
      'webauthn',
      'webauthnpayload'
    )
    AND NOT (
      raw_key NOT IN ('phone_hmac', 'ip_hash', 'idempotency_record_ref_hash')
      AND key IN ('phone_hmac', 'ip_hash', 'idempotency_record_ref_hash')
    )
    AND (
      raw_key IN ('phone_hmac', 'ip_hash', 'idempotency_record_ref_hash')
      OR (
        key !~ $re$(^|_)(token|raw_token|refresh_token|bearer_token|session_token|client_token|session_cookie|set_cookie|cookie|cookies|cookie_header)($|_)$re$
        AND key !~ $re$(^|_)(provider_secret|private_key|provider_payload|provider_request|provider_response|webauthn_payload|totp_secret)($|_)$re$
        AND key !~ $re$(^|_)(raw_phone|phone|phone_number|ip_address|raw_ip|full_ip_address)($|_)$re$
        AND key !~ $re$(^|_)(raw_user_agent|request_user_agent|user_agent|full_user_agent)($|_)$re$
        AND key !~ $re$(^|_)(raw_otp|otp|otp_code|totp_code)($|_)$re$
        AND key !~ $re$(^|_)(raw_request|raw_response|request_body|response_body)($|_)$re$
        AND key !~ $re$(^|_)(address|address_line|full_address|pincode|pin_code|postal_code|postcode)($|_)$re$
        AND key !~ $re$(^|_)(api_key|auth_key|authkey|secret|provider_api_key)($|_)$re$
      )
    )
  FROM normalized;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_security_event_hash_prefix_value_is_safe(key_value TEXT, payload_value JSONB)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  WITH normalized AS (
    SELECT auth_security_event_normalized_payload_key(key_value) AS key,
           CASE WHEN jsonb_typeof(payload_value) = 'string' THEN payload_value #>> '{}' ELSE NULL END AS text_value
  )
  SELECT key NOT IN ('kratos_identity_id_hash_prefix', 'kratos_session_id_hash_prefix')
    OR (
      text_value IS NOT NULL
      AND (
        text_value = 'unavailable'
        OR text_value ~ $re$^hmac-sha256:[0-9a-f]{12}$re$
      )
    )
  FROM normalized;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  WITH RECURSIVE nodes(key, value) AS (
    SELECT key, value
    FROM jsonb_each(CASE WHEN jsonb_typeof(payload) = 'object' THEN payload ELSE '{}'::jsonb END)
    UNION ALL
    SELECT child.key, child.value
    FROM nodes node
    CROSS JOIN LATERAL (
      SELECT key, value
      FROM jsonb_each(CASE WHEN jsonb_typeof(node.value) = 'object' THEN node.value ELSE '{}'::jsonb END)
      UNION ALL
      SELECT NULL::TEXT AS key, value
      FROM jsonb_array_elements(CASE WHEN jsonb_typeof(node.value) = 'array' THEN node.value ELSE '[]'::jsonb END)
    ) child
  )
  SELECT jsonb_typeof(payload) = 'object'
    AND NOT EXISTS (
      SELECT 1
      FROM nodes
      WHERE (key IS NOT NULL AND NOT auth_security_event_payload_key_is_safe(key))
         OR (key IS NOT NULL AND NOT auth_security_event_hash_prefix_value_is_safe(key, value))
         OR (
           key IS NOT NULL
           AND auth_security_event_payload_key_is_code_like(key)
           AND jsonb_typeof(value) IN ('string', 'number')
           AND (value #>> '{}') ~ $re$^\s*[0-9]{4,8}\s*$re$
         )
         OR (jsonb_typeof(value) IN ('string', 'number') AND NOT auth_security_event_payload_text_is_safe(value #>> '{}'))
         OR jsonb_typeof(value) NOT IN ('object', 'array', 'string', 'number', 'boolean', 'null')
    );
$$;
-- +goose StatementEnd

ALTER TABLE auth_security_event DISABLE ROW LEVEL SECURITY;

DROP TRIGGER IF EXISTS auth_security_event_append_only ON auth_security_event;

UPDATE auth_security_event
SET safe_payload = jsonb_build_object(
  'event_id', event_id::text,
  'request_id', request_id::text,
  'outcome', result,
  'reason_code', reason_code,
  'risk_level', risk_level,
  'payload_repaired', true,
  'repair_reason', 'unsafe_payload_redacted'
)
WHERE NOT auth_security_event_safe_payload_is_safe(safe_payload);

ALTER TABLE auth_security_event
  DROP CONSTRAINT IF EXISTS auth_security_event_schema_version_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_name_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_phone_hmac_len_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_phone_hmac_nonzero_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_ip_hash_len_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_ip_hash_nonzero_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_idempotency_ref_len_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_idempotency_ref_nonzero_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_reason_code_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_result_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_risk_level_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_safe_payload_object_check,
  DROP CONSTRAINT IF EXISTS auth_security_event_safe_payload_safe_check;

ALTER TABLE auth_security_event
  ADD CONSTRAINT auth_security_event_schema_version_check CHECK (schema_version = 'auth-security-event-v1'),
  ADD CONSTRAINT auth_security_event_name_check CHECK (event_name IN (
    'auth.otp.requested',
    'auth.otp.verified',
    'auth.otp.failed',
    'auth.identity_adapter.accepted',
    'auth.identity_adapter.denied',
    'auth.identity_adapter.reconciled',
    'auth.step_up.challenge_created',
    'auth.step_up.proof_verified',
    'auth.step_up.denied',
    'auth.step_up.consumed',
    'auth.two_person.requested',
    'auth.two_person.approved',
    'auth.support_recovery.opened',
    'auth.support_recovery.executed',
    'auth.support_recovery.rolled_back',
    'auth.raw_phone_accessed',
    'auth.registry.changed'
  )),
  ADD CONSTRAINT auth_security_event_phone_hmac_len_check CHECK (phone_hmac IS NULL OR octet_length(phone_hmac) = 32),
  ADD CONSTRAINT auth_security_event_phone_hmac_nonzero_check CHECK (phone_hmac IS NULL OR phone_hmac <> decode(repeat('00', 32), 'hex')),
  ADD CONSTRAINT auth_security_event_ip_hash_len_check CHECK (ip_hash IS NULL OR octet_length(ip_hash) = 32),
  ADD CONSTRAINT auth_security_event_ip_hash_nonzero_check CHECK (ip_hash IS NULL OR ip_hash <> decode(repeat('00', 32), 'hex')),
  ADD CONSTRAINT auth_security_event_idempotency_ref_len_check CHECK (idempotency_record_ref_hash IS NULL OR octet_length(idempotency_record_ref_hash) = 32),
  ADD CONSTRAINT auth_security_event_idempotency_ref_nonzero_check CHECK (idempotency_record_ref_hash IS NULL OR idempotency_record_ref_hash <> decode(repeat('00', 32), 'hex')),
  ADD CONSTRAINT auth_security_event_reason_code_check CHECK (reason_code IN (
    'none',
    'rate_limit_phone',
    'rate_limit_ip',
    'rate_limit_device',
    'rate_limit_actor_action',
    'invalid_phone',
    'unsupported_client',
    'provider_timeout',
    'provider_5xx',
    'audit_write_failed',
    'otp_wrong',
    'otp_expired',
    'otp_max_attempts',
    'phone_blocklisted',
    'dpdp_phone_lock',
    'sim_swap_risk',
    'recycled_number_risk',
    'provider_unknown',
    'manual_monitoring',
    'device_binding_failed',
    'session_missing',
    'session_expired',
    'session_revoked',
    'kratos_unavailable',
    'identity_ambiguous',
    'assurance_downgraded',
    'reauth_required',
    'registry_missing',
    'registry_disabled',
    'capability_denied',
    'case_required',
    'target_not_owned',
    'target_mismatch',
    'nonce_mismatch',
    'token_consumed',
    'token_expired',
    'same_actor_denied',
    'two_person_required',
    'support_recovery_not_approved',
    'redis_unavailable',
    'kms_unavailable'
  )),
  ADD CONSTRAINT auth_security_event_result_check CHECK (result IN (
    'requested',
    'accepted',
    'denied',
    'reconciled',
    'created',
    'verified',
    'failed',
    'consumed',
    'approved',
    'opened',
    'executed',
    'rolled_back',
    'changed',
    'suppressed',
    'queued',
    'sent'
  )),
  ADD CONSTRAINT auth_security_event_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'high', 'critical')),
  ADD CONSTRAINT auth_security_event_safe_payload_object_check CHECK (jsonb_typeof(safe_payload) = 'object'),
  ADD CONSTRAINT auth_security_event_safe_payload_safe_check CHECK (auth_security_event_safe_payload_is_safe(safe_payload));

CREATE INDEX IF NOT EXISTS auth_security_event_created_at_idx
  ON auth_security_event (created_at DESC);

CREATE INDEX IF NOT EXISTS auth_security_event_event_name_idx
  ON auth_security_event (event_name);

CREATE INDEX IF NOT EXISTS auth_security_event_actor_id_idx
  ON auth_security_event (actor_id)
  WHERE actor_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_security_event_tenant_id_idx
  ON auth_security_event (tenant_id)
  WHERE tenant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_security_event_action_key_idx
  ON auth_security_event (action_key)
  WHERE action_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_security_event_case_id_idx
  ON auth_security_event (case_id)
  WHERE case_id IS NOT NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_auth_security_event_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'auth_security_event_append_only'
      USING ERRCODE = 'check_violation';
  END IF;
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'auth_security_event_append_only'
      USING ERRCODE = 'check_violation';
  END IF;
  RAISE EXCEPTION 'auth_security_event_append_only'
    USING ERRCODE = 'check_violation';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_security_event_append_only ON auth_security_event;
CREATE TRIGGER auth_security_event_append_only
  BEFORE UPDATE OR DELETE ON auth_security_event
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_security_event_mutation();

ALTER TABLE auth_security_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_security_event FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_security_event_tenant_isolation ON auth_security_event;
CREATE POLICY auth_security_event_tenant_isolation ON auth_security_event
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  );

-- +goose Down
-- Expand-only auth security event migration. Table and evidence rows are intentionally preserved.
