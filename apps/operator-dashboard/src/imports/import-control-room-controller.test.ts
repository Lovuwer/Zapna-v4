import { describe, expect, it, vi } from "vitest";
import { ImportControlRoomController } from "./import-control-room-controller";
import { IMPORT_CONTROL_ROOM_CAPABILITIES } from "../auth/operator-access";

const id = "11111111-1111-4111-8111-111111111111";
const parseId = "22222222-2222-4222-8222-222222222222";
const hash = `sha256:${"a".repeat(64)}`;
const session = {
  facts: {
    actorId: "actor",
    actorType: "owner",
    tenantId: "tenant",
    deviceBindingId: "device",
    assuranceLevel: "strong",
    expiresAt: "2999-01-01T00:00:00.000Z",
    capabilities: [...IMPORT_CONTROL_ROOM_CAPABILITIES, "mapping.profile.activate", "mapping.profile.revoke"]
  },
  access: { allowed: true, role: "owner", capabilities: new Set([...IMPORT_CONTROL_ROOM_CAPABILITIES, "mapping.profile.activate", "mapping.profile.revoke"]) }
} as never;

describe("ImportControlRoomController", () => {
  it("preserves the server parse version when constructing import create", async () => {
    const createImportRun = vi.fn(async () => ({ ok: true as const, serverVersion: 4, data: { importRunId: id, state: "created" as const, version: 4 } }));
    const controller = new ImportControlRoomController({
      readParseRunSummary: async () => ({ ok: true as const, serverVersion: 7, data: { parseRunId: parseId, uploadId: id, importKind: "stock_sheet" as const, version: 7, state: "staged" as const, stagedRowCount: 1 } }),
      createImportRun,
      readImportRun: async () => ({ ok: true as const, serverVersion: 4, data: { importRunId: id, state: "created" as const, version: 4 } })
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { parseRunId: parseId, importKind: "stock_sheet" });

    await controller.refresh();
    expect(controller.snapshot().parseRunVersion).toBe(7);
    await controller.dispatch({ type: "create_import_run", stockMutationMode: "catalog_only" });
    expect(createImportRun).toHaveBeenCalledWith(expect.objectContaining({ parseRunId: parseId, parseRunVersion: 7, stockMutationMode: "catalog_only" }));
    expect(controller.snapshot().projection.kind).toBe("quarantined");
  });

  it("keeps opaque apply coordinates out of the safe model and fails closed without a coordinator", async () => {
    const apply = {
      apply_ledger_id: id,
      approval_evidence_hash: hash,
      approved_decision_set_hash: hash,
      approved_rows_hash: hash,
      catalog_publish_rows_hash: hash,
      expected_apply_version: 2,
      expected_run_version: 9,
      identity_binding_set_hash: hash,
      preview_hash: hash,
      provenance_hash: hash
    };
    const controller = new ImportControlRoomController({
      readImportRun: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "approved" as const, version: 9, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply } } }),
      readImportPreview: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } })
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.refresh();
    expect(controller.snapshot().projection.kind).toBe("awaiting_approval");
    expect(JSON.stringify(controller.snapshot())).not.toContain("approval_evidence_hash");
    expect(controller.snapshot().actions).not.toContain("apply_import_run");
    expect(controller.snapshot().ownerHandoff?.action).toBe("catalog_import_approve");
  });
});
