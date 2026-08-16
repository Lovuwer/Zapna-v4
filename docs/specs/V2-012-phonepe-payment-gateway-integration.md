spec_id: V2-012
title: PhonePe Payment Provider Tombstone
status: Retired; no active or planned Phase 1 authority
production_readiness: Not applicable
updated_at: 2026-08-10

# V2-012: PhonePe Payment Provider — Retired

PhonePe is not a Zapna Phase 1 provider. Phase 1 uses COD. If prepaid payments
are later activated, `docs/specs/V2-012-razorpay-full-integration.md` is the
only currently permitted provider contract.

No PhonePe route, schema, table, client, worker, credential, webhook, dashboard
control, or compatibility alias may be added. Old requests fail with
`payment_provider_retired`; they are never silently routed to another provider.
Existing historical code may be removed when safe but is not a launch task.
