-- +goose Up
REVOKE UPDATE ON TABLE public.auth_otp_verified_handoff
  FROM PUBLIC, zapna_core_runtime;
GRANT UPDATE (
  session_id,
  assurance_level,
  risk_level,
  verified_at,
  expires_at
) ON TABLE public.auth_otp_verified_handoff
  TO zapna_core_runtime;

-- +goose Down
REVOKE UPDATE ON TABLE public.auth_otp_verified_handoff
  FROM zapna_core_runtime;
