-- +goose Up
ALTER TABLE api_compatibility_observation
  ADD COLUMN IF NOT EXISTS observation_id TEXT;

UPDATE api_compatibility_observation
SET observation_id = 'obs_' || md5(ctid::text || bucket_start::text || created_at::text || clock_timestamp()::text || random()::text)
WHERE observation_id IS NULL OR btrim(observation_id) = '';

ALTER TABLE api_compatibility_observation
  ALTER COLUMN observation_id SET DEFAULT ('obs_' || md5(clock_timestamp()::text || random()::text || txid_current()::text)),
  ALTER COLUMN observation_id SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS api_compatibility_observation_observation_id_idx
  ON api_compatibility_observation (observation_id);

-- +goose Down
DROP INDEX IF EXISTS api_compatibility_observation_observation_id_idx;

ALTER TABLE api_compatibility_observation
  ALTER COLUMN observation_id DROP NOT NULL,
  ALTER COLUMN observation_id DROP DEFAULT;
