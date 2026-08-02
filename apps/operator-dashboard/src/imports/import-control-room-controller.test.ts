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
    expect(controller.snapshot().ownerHandoff?.action).toBe("catalog_import_apply");

    const protectedController = new ImportControlRoomController({
      readImportRun: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "approved" as const, version: 9, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply } } }),
      readImportPreview: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } })
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { importRunId: id },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => ({
        opaqueProof: "opaque-one-use-proof",
        action: actionKey,
        actorReference: "actor",
        scopeReference: "tenant",
        targetHash: hash,
        expectedVersion,
        expiresAt: "2999-01-01T00:00:00.000Z"
      })
    });
    await protectedController.refresh();
    expect(protectedController.snapshot().actions).toContain("apply_import_run");
    expect(protectedController.snapshot().actions).not.toContain("approve_import_run");
  });

  it("rejects stale or cross-run published confirmation", async () => {
    const otherRunId = "33333333-3333-4333-8333-333333333333";
    const controller = new ImportControlRoomController({
      readImportRun: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "applied" as const, version: 9, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash } }),
      readPublishedImportConfirmation: async () => ({
        ok: true as const,
        serverVersion: 8,
        data: {
          importRunId: otherRunId,
          importRunState: "applied",
          applyState: "applied",
          confirmationState: "confirmed",
          projectionState: "current",
          version: 8,
          applyLedgerId: id,
          catalogPublishLedgerId: parseId,
          counts: { observed_current_listings: 2, observed_current_stock: 2 }
        }
      })
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.refresh();
    const projection = controller.snapshot().projection;
    expect(projection.kind).toBe("quarantined");
    expect(projection.serverVersion).toBe(9);
    if (projection.kind === "quarantined") {
      expect(projection.problem.code).toBe("contract.incompatible");
    }
  });

  it("keeps a newer published confirmation monotonic across stale run refreshes", async () => {
    const readConfirmation = vi.fn(async () => ({
      ok: true as const,
      serverVersion: 10,
      data: {
        importRunId: id,
        importRunState: "applied" as const,
        applyState: "applied" as const,
        confirmationState: "confirmed" as const,
        projectionState: "current" as const,
        version: 10,
        applyLedgerId: id,
        catalogPublishLedgerId: parseId,
        counts: { observed_current_listings: 2, observed_current_stock: 2 }
      }
    }));
    const controller = new ImportControlRoomController({
      readImportRun: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "applied" as const, version: 9 } }),
      readPublishedImportConfirmation: readConfirmation
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.refresh();
    expect(controller.snapshot().projection.kind).toBe("published");
    expect(controller.snapshot().projection.serverVersion).toBe(10);
    await controller.dispatch({ type: "refresh" });
    const snapshot = controller.snapshot();
    expect(snapshot.busy).toBe(false);
    expect(snapshot.projection.kind).toBe("published");
    expect(snapshot.projection.serverVersion).toBe(10);
    expect(readConfirmation).toHaveBeenCalledTimes(1);
  });

  it("clears busy after a stale parse refresh without regressing the current projection", async () => {
    const readParseRunSummary = vi.fn()
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 10, data: { parseRunId: parseId, uploadId: id, importKind: "stock_sheet" as const, version: 10, state: "staged" as const, stagedRowCount: 1 } })
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 9, data: { parseRunId: parseId, uploadId: id, importKind: "stock_sheet" as const, version: 9, state: "staged" as const, stagedRowCount: 1 } });
    const controller = new ImportControlRoomController({ readParseRunSummary } as never, session, { storeId: "store", outletId: "outlet" }, "device", { parseRunId: parseId });

    await controller.refresh();
    expect(controller.snapshot().projection.serverVersion).toBe(10);
    await controller.dispatch({ type: "refresh" });
    const snapshot = controller.snapshot();
    expect(snapshot.busy).toBe(false);
    expect(snapshot.projection.serverVersion).toBe(10);
    expect(snapshot.projection.kind).toBe("staged");
  });

  it("fences a delayed refresh response after disposal", async () => {
    let resolveRead!: (value: any) => void;
    const readImportRun = vi.fn(() => new Promise<any>((resolve) => {
      resolveRead = resolve;
    }));
    const readImportPreview = vi.fn(async () => ({
      ok: true as const,
      serverVersion: 9,
      data: { importRunId: id, previewHash: hash, items: [] }
    }));
    const controller = new ImportControlRoomController({ readImportRun, readImportPreview } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });
    const listener = vi.fn();
    controller.subscribe(listener);

    const refresh = controller.refresh();
    expect(readImportRun).toHaveBeenCalledTimes(1);
    const listenerCallsBeforeDispose = listener.mock.calls.length;
    controller.dispose();
    const snapshotAfterDispose = controller.snapshot();

    resolveRead({
      ok: true,
      serverVersion: 9,
      data: {
        importRunId: id,
        state: "approved",
        version: 9,
        previewHash: hash,
        approvedDecisionSetHash: hash,
        identityBindingSetHash: hash,
        actionCoordinates: {
          apply: {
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
          }
        }
      }
    });
    await refresh;

    expect(listener).toHaveBeenCalledTimes(listenerCallsBeforeDispose);
    expect(controller.snapshot()).toEqual(snapshotAfterDispose);
    expect(readImportPreview).not.toHaveBeenCalled();
    const privateState = controller as unknown as { preview?: unknown; actionCoordinates?: unknown };
    expect(privateState.preview).toBeUndefined();
    expect(privateState.actionCoordinates).toBeUndefined();
  });

  it("does not leave refresh dispatch busy after a post-generation port failure", async () => {
    const controller = new ImportControlRoomController({
      readImportRun: async () => { throw new Error("transient read failure"); }
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.dispatch({ type: "refresh" });

    const snapshot = controller.snapshot();
    expect(snapshot.busy).toBe(false);
    expect(snapshot.projection.kind).toBe("quarantined");
    if (snapshot.projection.kind === "quarantined") {
      expect(snapshot.projection.problem.code).toBe("system.dependency_unready");
    }
  });
});
