import assert from "node:assert/strict";
import { test } from "node:test";
import {
  IMPORT_CONTROL_ROOM_PROJECTION_KINDS,
  toImportControlRoomProjection
} from "./import-control-room-model.ts";

const hashA = `sha256:${"a".repeat(64)}`;
const hashB = `sha256:${"b".repeat(64)}`;
const hashC = `sha256:${"c".repeat(64)}`;

const knownProjectionFixtures = [
  { state: "loading", version: 1 },
  { state: "empty", version: 2 },
  {
    state: "retryable_failure",
    version: 3,
    problem: { code: "provider.unavailable", title: "Provider unavailable", retryable: true }
  },
  {
    state: "quarantined",
    version: 3,
    problem: { code: "contract.incompatible", title: "Unsupported backend facts", retryable: false }
  },
  { state: "uploaded", version: 3, upload_id: "upload-1" },
  { state: "scanning", version: 4, upload_id: "upload-1", progress_label: "Security scan queued" },
  { state: "staged", version: 5, upload_id: "upload-1", parse_run_id: "parse-1", row_count: 12 },
  { state: "mapping", version: 6, parse_run_id: "parse-1", mapping_run_id: "mapping-1", reviewed_count: 2, suggestion_count: 5 },
  {
    state: "validation_blocked",
    version: 7,
    import_run_id: "import-1",
    preview_hash: hashA,
    blocking_issue_count: 2
  },
  {
    state: "partial_acceptance",
    version: 8,
    import_run_id: "import-1",
    preview_hash: hashB,
    accepted_count: 7,
    rejected_count: 2,
    held_count: 1
  },
  {
    state: "awaiting_approval",
    version: 9,
    import_run_id: "import-1",
    preview_hash: hashC,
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
    kind: "quarantined",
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
    preview_hash: hashA,
    identity_binding_set_hash: hashB,
    approved_decision_set_hash: hashC,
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
  assert.equal(projection.previewHash, hashA);
  assert.equal(projection.approvedDecisionSetHash, hashC);
  assert.equal(projection.identityBindingSetHash, hashB);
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

test("run-summary boundary preserves named hashes and enforces the Plan 08 matrix", () => {
  const preApproval = toImportControlRoomProjection({
    state: "mapping",
    import_run_state: "review_in_progress",
    version: 6,
    parse_run_id: "parse-1",
    mapping_run_id: "mapping-1",
    reviewed_count: 2,
    suggestion_count: 5,
    preview_hash: hashA,
    identity_binding_set_hash: hashB
  });
  assert.equal(preApproval.kind, "mapping");
  assert.equal(preApproval.previewHash, hashA);
  assert.equal(preApproval.identityBindingSetHash, hashB);

  const approved = toImportControlRoomProjection({
    state: "awaiting_approval",
    import_run_state: "approved",
    version: 7,
    import_run_id: "import-1",
    preview_hash: hashA,
    approved_decision_set_hash: hashB,
    identity_binding_set_hash: hashC,
    approved_row_count: 7
  });
  assert.equal(approved.kind, "awaiting_approval");
  assert.equal(approved.previewHash, hashA);
  assert.equal(approved.approvedDecisionSetHash, hashB);
  assert.equal(approved.identityBindingSetHash, hashC);

  const invalid = [
    { state: "mapping", import_run_state: "created", version: 6, parse_run_id: "parse-1", mapping_run_id: "mapping-1", reviewed_count: 2, suggestion_count: 5, preview_hash: hashA },
    { state: "mapping", import_run_state: "preview_ready", version: 6, parse_run_id: "parse-1", mapping_run_id: "mapping-1", reviewed_count: 2, suggestion_count: 5 },
    { state: "awaiting_approval", import_run_state: "approved", version: 7, import_run_id: "import-1", preview_hash: hashA, approved_decision_set_hash: hashB, approved_row_count: 7 },
    { state: "awaiting_approval", import_run_state: "approved", version: 7, import_run_id: "import-1", preview_hash: hashA, approved_decision_set_hash: hashB, identity_binding_set_hash: "sha256:ABC", approved_row_count: 7 },
    { state: "awaiting_approval", import_run_state: "approved", version: 0, import_run_id: "import-1", preview_hash: hashA, approved_decision_set_hash: hashB, identity_binding_set_hash: hashC, approved_row_count: 7 }
  ];
  for (const fixture of invalid) {
    assert.equal(toImportControlRoomProjection(fixture).problem?.code, "contract.incompatible");
  }
});

test("malformed projections become the same bounded incompatible-contract failure", () => {
  for (const malformed of [null, [], {}, { state: "staged" }, { state: "staged", version: -1 }]) {
    const projection = toImportControlRoomProjection(malformed);
    assert.equal(projection.kind, "quarantined");
    assert.equal(projection.problem.code, "contract.incompatible");
    assert.equal(projection.problem.retryable, false);
  }
});
