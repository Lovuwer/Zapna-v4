-- +goose Up

ALTER TABLE api_compatibility_observation
  ADD COLUMN IF NOT EXISTS distinct_install_hll_cardinality BIGINT NOT NULL DEFAULT 0;

ALTER TABLE api_compatibility_observation
  DROP CONSTRAINT IF EXISTS api_compatibility_observation_privacy_threshold_check;

ALTER TABLE api_compatibility_observation
  ADD CONSTRAINT api_compatibility_observation_privacy_threshold_check CHECK (
    (privacy_threshold_met = false AND distinct_install_count_rounded IS NULL)
    OR (
      privacy_threshold_met = true
      AND distinct_install_hll_cardinality >= 50
      AND distinct_install_count_rounded >= 50
    )
  );

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION validate_api_compatibility_observation_window()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  window_seconds BIGINT;
  current_complete_window_end TIMESTAMPTZ;
BEGIN
  window_seconds := NEW.bucket_duration_minutes * 60;
  current_complete_window_end := to_timestamp(floor(extract(epoch FROM now()) / window_seconds) * window_seconds);

  IF NEW.bucket_duration_minutes <= 0 OR 1440 % NEW.bucket_duration_minutes <> 0 THEN
    RAISE EXCEPTION 'compatibility observation window duration must divide a UTC day'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  IF mod(extract(epoch FROM NEW.source_window_start)::BIGINT, window_seconds) <> 0 THEN
    RAISE EXCEPTION 'compatibility observation source_window_start must align to bucket duration'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  IF NEW.source_window_end <> NEW.source_window_start + (NEW.bucket_duration_minutes * interval '1 minute') THEN
    RAISE EXCEPTION 'compatibility observation source_window_end must match bucket duration'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  IF NEW.source_window_end > current_complete_window_end THEN
    RAISE EXCEPTION 'compatibility observation cannot include the current partial UTC window'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS api_compatibility_observation_complete_utc_day_check ON api_compatibility_observation;
DROP TRIGGER IF EXISTS api_compatibility_observation_complete_window_check ON api_compatibility_observation;
CREATE TRIGGER api_compatibility_observation_complete_window_check
  BEFORE INSERT OR UPDATE ON api_compatibility_observation
  FOR EACH ROW
  EXECUTE FUNCTION validate_api_compatibility_observation_window();

-- +goose Down

DROP TRIGGER IF EXISTS api_compatibility_observation_complete_window_check ON api_compatibility_observation;

ALTER TABLE api_compatibility_observation
  DROP CONSTRAINT IF EXISTS api_compatibility_observation_privacy_threshold_check;

ALTER TABLE api_compatibility_observation
  ADD CONSTRAINT api_compatibility_observation_privacy_threshold_check CHECK (
    (privacy_threshold_met = false AND distinct_install_count_rounded IS NULL)
    OR (privacy_threshold_met = true AND distinct_install_count_rounded >= 50)
  );
