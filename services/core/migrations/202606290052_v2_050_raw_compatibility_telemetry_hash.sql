-- +goose Up
-- Scrub any local/staging database that applied the first draft of the raw
-- telemetry migration before install identifiers were hash-only.
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = 'api_raw_compatibility_observation'
      AND column_name = 'install_id'
  ) AND NOT EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = 'api_raw_compatibility_observation'
      AND column_name = 'install_id_hash'
  ) THEN
    ALTER TABLE api_raw_compatibility_observation
      RENAME COLUMN install_id TO install_id_hash;
  ELSIF EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = 'api_raw_compatibility_observation'
      AND column_name = 'install_id'
  ) AND EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = 'api_raw_compatibility_observation'
      AND column_name = 'install_id_hash'
  ) THEN
    UPDATE api_raw_compatibility_observation
    SET install_id_hash = NULL
    WHERE install_id_hash IS NULL
       OR install_id_hash !~ '^sha256:[0-9a-f]{64}$';

    ALTER TABLE api_raw_compatibility_observation
      DROP COLUMN install_id;
  END IF;
END;
$$;
-- +goose StatementEnd

UPDATE api_raw_compatibility_observation
SET install_id_hash = NULL
WHERE install_id_hash IS NOT NULL
  AND install_id_hash !~ '^sha256:[0-9a-f]{64}$';

ALTER TABLE api_raw_compatibility_observation
  DROP CONSTRAINT IF EXISTS api_raw_compatibility_observation_install_hash_check;

ALTER TABLE api_raw_compatibility_observation
  ADD CONSTRAINT api_raw_compatibility_observation_install_hash_check CHECK (
    install_id_hash IS NULL OR install_id_hash ~ '^sha256:[0-9a-f]{64}$'
  );

-- +goose Down
ALTER TABLE api_raw_compatibility_observation
  DROP CONSTRAINT IF EXISTS api_raw_compatibility_observation_install_hash_check;
