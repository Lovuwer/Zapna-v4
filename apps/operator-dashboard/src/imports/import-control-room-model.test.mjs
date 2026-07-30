import assert from "node:assert/strict";
import { test } from "node:test";
import {
  IMPORT_CONTROL_ROOM_PROJECTION_KINDS,
  toImportControlRoomProjection
} from "./import-control-room-model.ts";

const knownProjectionFixtures = [
  { state: "loading", version: 1 },
  { state: "empty", version: 2 },
  {
    state: "retryable_failure",
    version: 3,
    problem: { code: "provider.unavailable", title: "Provider unavailable", retryable: true }
  },
  { state: "scanning", version: 4, upload_id: "upload-1", progress_label: "Security scan queued" },
  { state: "staged", version: 5, upload_id: "upload-1", parse_run_id: "parse-1", row_count: 12 },
  { state: "mapping", version: 6, parse_run_id: "parse-1", mapping_run_id: "mapping-1", reviewed_count: 2, suggestion_count: 5 },
  {
    state: "validation_blocked",
    version: 7,
    import_run_id: "import-1",
    preview_hash: "preview-hash-1",
    blocking_issue_count: 2
  },
  {
    state: "partial_acceptance",
    version: 8,
    import_run_id: "import-1",
    preview_hash: "preview-hash-2",
    accepted_count: 7,
    rejected_count: 2,
    held_count: 1
  },
  {
    state: "awaiting_approval",
    version: 9,
    import_run_id: "import-1",
    preview_hash: "preview-hash-3",
    approved_row_count: 7
  },
  { state: "applying", version: 10, import_run_id: "import-1", apply_ledger_id: "ledger-1" },
  {
    state: "repair_required",
    version: 11,
    import_run_id: "import-1",
    apply_ledger_id: "ledger-1",
    reason_code: "apply.observation_unknown"
  },
  {
    state: "published",
    version: 12,
    import_run_id: "import-1",
    catalog_publish_id: "publish-1",
    published_listing_count: 7,
    stock_confirmation_count: 7
  }
];

test("projection mapper accepts every closed backend-owned import state", () => {
  const mappedKinds = knownProjectionFixtures.map((fixture) => toImportControlRoomProjection(fixture).kind);
  assert.deepEqual(mappedKinds, IMPORT_CONTROL_ROOM_PROJECTION_KINDS);
});

test("projection mapper fails closed for unknown server enum members", () => {
  assert.deepEqual(toImportControlRoomProjection({
    state: "future_success_state",
    version: 98,
    catalog_publish_id: "must-not-be-trusted"
  }), {
    kind: "retryable_failure",
    serverVersion: 98,
    problem: {
      code: "contract.incompatible",
      title: "The server returned an unsupported import state.",
      retryable: false
    }
  });
});

test("projection mapper retains safe opaque evidence and drops sensitive source material", () => {
  const projection = toImportControlRoomProjection({
    state: "staged",
    version: 5,
    upload_id: "upload-1",
    parse_run_id: "parse-1",
    row_count: 12,
    projection_hash: "safe-projection-hash",
    audit: {
      action: "parse.completed",
      occurred_at: "2026-07-30T10:00:00.000Z",
      actor_role: "operator",
      reason_code: "parse.valid"
    },
    raw_upload: "unsafe raw bytes",
    prompt: "unsafe provider prompt",
    response: "unsafe provider response",
    signed_url: "https://object.invalid/signed",
    secret: "unsafe secret",
    rows: [{ customer_phone: "+919999999999" }]
  });

  assert.equal(projection.kind, "staged");
  assert.equal(projection.projectionHash, "safe-projection-hash");
  assert.deepEqual(projection.audit, {
    action: "parse.completed",
    occurredAt: "2026-07-30T10:00:00.000Z",
    actorRole: "operator",
    reasonCode: "parse.valid"
  });
  const serialized = JSON.stringify(projection);
  for (const forbidden of ["raw_upload", "prompt", "response", "signed_url", "secret", "customer_phone", "+919999999999"]) {
    assert.equal(serialized.includes(forbidden), false, forbidden);
  }
});

test("malformed projections become the same bounded incompatible-contract failure", () => {
  for (const malformed of [null, [], {}, { state: "staged" }, { state: "staged", version: -1 }]) {
    const projection = toImportControlRoomProjection(malformed);
    assert.equal(projection.kind, "retryable_failure");
    assert.equal(projection.problem.code, "contract.incompatible");
    assert.equal(projection.problem.retryable, false);
  }
});
