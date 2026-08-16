-- +goose Up
-- V2-068 COD admission reserves a V2-071 delivery window and the later
-- fulfilment lifecycle releases or completes that booking. The Phase 1
-- runtime remains constrained by the table's forced tenant RLS policy.
GRANT SELECT, INSERT, UPDATE
  ON TABLE public.fulfilment_window_booking
  TO zapna_core_runtime;

-- +goose Down
-- Forward-only authority repair. Reverting this grant would make order
-- admission and fulfilment unavailable for the runtime role.
