import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { importControlRoomQueryKey, loadImportControlRoomProjection } from "./import-control-room-query";
import { toImportControlRoomProjection } from "./import-control-room-model";
import { createImportControlRoomAdapter } from "./import-control-room-adapter";
import { ImportControlRoomController } from "./import-control-room-controller";
import { IMPORT_CONTROL_ROOM_CAPABILITIES } from "../auth/operator-access";

const hashA = `sha256:${"a".repeat(64)}`;
const hashB = `sha256:${"b".repeat(64)}`;
const hashC = `sha256:${"c".repeat(64)}`;

const profileProjection = {
  mapping_profile_id: "11111111-1111-4111-8111-111111111111",
  parse_run_id: "22222222-2222-4222-8222-222222222222",
  import_kind: "stock_sheet" as const,
  profile_version: 3,
  field_map: {
    display_name: "column:1",
    selling_price_paise: "column:2",
    stock_quantity: "column:3"
  },
  created_from_run_id: "33333333-3333-4333-8333-333333333333",
  state: "active" as const,
  state_version: 8,
  created_at: "2026-08-01T10:00:00.000Z",
  updated_at: "2026-08-01T10:01:00.000Z"
};

describe("design-interface repair reproductions", () => {
  it("keeps the React view behind a safe deep-module interface", () => {
    const view = readFileSync(resolve(process.cwd(), "src/imports/import-control-room-view.tsx"), "utf8");
    const route = readFileSync(resolve(process.cwd(), "src/imports/import-control-room-route.tsx"), "utf8");

    expect(view).not.toContain("ImportControlRoomPort");
    expect(view).not.toContain("OperatorSession");
    expect(view).not.toContain("expectedVersion: 0");
    expect(view).not.toContain("pilot / current");
    expect(route).not.toContain("async () => null");
    expect(route).not.toContain(["__ZAPNA_DEVICE_BINDING", "PROOF__"].join("_"));
    expect(route).toContain("__ZAPNA_OPERATOR_IMPORT_HOST__");
  });

  it("partitions safe query state by tenant, store, outlet, device epoch, and resources", () => {
    expect(importControlRoomQueryKey({
      tenantId: "tenant-1",
      storeId: "store-1",
      outletId: "outlet-1",
      deviceEpoch: "device-epoch-1",
      uploadId: "upload-1",
      parseRunId: "parse-1",
      mappingRunId: "mapping-1",
      importRunId: "import-1"
    } as never)).toEqual([
      "operator-import-control-room",
      "tenant-1",
      "store-1",
      "outlet-1",
      "device-epoch-1",
      "upload-1",
      "parse-1",
      "mapping-1",
      "import-1"
    ]);
  });

  it("uses the server-issued public decision ID instead of aliasing the staged row ID", async () => {
    const importRunId = "11111111-1111-4111-8111-111111111111";
    const stagedRowId = "22222222-2222-4222-8222-222222222222";
    const decisionId = "33333333-3333-4333-8333-333333333333";
    let previewRunVersion = 7;
    let actionRunVersion = 7;
    let rowDecisionVersion = 2;
    let actionDecisionVersion = 2;
    const adapter = createImportControlRoomAdapter({
      readImportPreview: async () => ({
        ok: true,
        status: 200,
        data: {
          import_run_id: importRunId,
          run_version: previewRunVersion,
          preview_hash: hashA,
          approved_decision_set_hash: hashB,
          page: { has_more: false, limit: 1, next_cursor: "", sort: "row" },
          summary: {
            accepted: 0, duplicate_candidates: 0, inactive_rows: 0,
            missing_price: 0, missing_stock: 0, needs_review: 1,
            price_above_mrp: 0, rejected: 0, suspicious_unit: 0, unsafe_image: 0
          },
          rows: [{
            coordinate: {
              staged_row_id: stagedRowId,
              source_row_number: 4,
              source_sheet_name: "Sheet1",
              row_sha256: hashC
            },
            candidate: { fields: {} },
            decision: "hold",
            decision_version: rowDecisionVersion,
            issues: []
          }]
        }
      }),
      readImportRowActionCoordinate: async () => ({
        ok: true,
        status: 200,
        data: {
          decision_id: decisionId,
          import_run_id: importRunId,
          staged_row_id: stagedRowId,
          run_version: actionRunVersion,
          decision_version: actionDecisionVersion
        }
      })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const result = await adapter.readImportPreview({ importRunId, pageSize: 1 });
    expect(result.ok).toBe(true);
    if (result.ok) expect(result.data.items[0]?.decisionId).toBe(decisionId);
    expect(decisionId).not.toBe(stagedRowId);

    previewRunVersion = 6;
    const stale = await adapter.readImportPreview({ importRunId, pageSize: 1 });
    expect(stale.ok).toBe(false);
    if (!stale.ok) expect(stale.problem.code).toBe("contract.incompatible");

    previewRunVersion = 0;
    actionRunVersion = 0;
    rowDecisionVersion = 0;
    actionDecisionVersion = 0;
    const zero = await adapter.readImportPreview({ importRunId, pageSize: 1 });
    expect(zero.ok).toBe(false);
    if (!zero.ok) expect(zero.problem.code).toBe("contract.incompatible");
  });

  it("quarantines additive states instead of exposing upload or retry actions", () => {
    const projection = toImportControlRoomProjection({
      version: 7,
      state: "future_backend_state"
    });

    expect(projection.kind).toBe("quarantined");
  });

  it("rejects a configured commercial projection at reserved version zero", async () => {
    const adapter = createImportControlRoomAdapter({
      readCurrentCommercialConfiguration: async () => ({
        ok: true,
        status: 200,
        data: {
          configured: true,
          version: 0,
          minimum_order_subtotal_paise: 10000,
          delivery_fee_paise: 2500,
          free_delivery_subtotal_threshold_paise: 25000
        }
      })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const result = await adapter.readCurrentCommercialFacts({});
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem.code).toBe("contract.incompatible");
  });

  it("rejects monetary fields and malformed configured flags in the unconfigured commercial projection", async () => {
    for (const data of [
      { configured: false, version: 0, minimum_order_subtotal_paise: 1 },
      { configured: false, version: 0, minimum_order_subtotal_paise: undefined },
      { configured: undefined, version: 0 }
    ]) {
      const adapter = createImportControlRoomAdapter({
        readCurrentCommercialConfiguration: async () => ({ ok: true, status: 200, data })
      } as never, {
        scope: { storeId: "store", outletId: "outlet" },
        uploadStorageOrigins: new Set()
      });
      const result = await adapter.readCurrentCommercialFacts({});
      expect(result.ok).toBe(false);
      if (!result.ok) expect(result.problem.code).toBe("contract.incompatible");
    }
  });

  it("preserves mapping-profile versions and fails closed on malformed profile projections", async () => {
    let response = { profile: profileProjection };
    const adapter = createImportControlRoomAdapter({
      readMappingProfile: async () => ({ ok: true, status: 200, data: response }),
      activateMappingProfile: async () => ({ ok: true, status: 200, data: response }),
      revokeMappingProfile: async () => ({ ok: true, status: 200, data: response }),
      createMappingProfile: async () => ({ ok: true, status: 201, data: response })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const read = await adapter.readMappingProfile({ mappingProfileId: profileProjection.mapping_profile_id });
    expect(read.ok).toBe(true);
    if (read.ok) {
      expect(read.serverVersion).toBe(8);
      expect(read.data.profile.profileVersion).toBe(3);
      expect(read.data.profile.stateVersion).toBe(8);
      expect(read.data.profile.importKind).toBe("stock_sheet");
    }

    for (const malformed of [
      { ...profileProjection, mapping_profile_id: "not-a-uuid" },
      { ...profileProjection, state: "future_state" },
      { ...profileProjection, profile_version: 0 },
      { ...profileProjection, state_version: Number.MAX_SAFE_INTEGER + 1 },
      { ...profileProjection, field_map: { publish: "column:1" } },
      { ...profileProjection, field_map: { display_name: "raw:value" } }
    ]) {
      response = { profile: malformed } as never;
      const invalid = await adapter.readMappingProfile({ mappingProfileId: profileProjection.mapping_profile_id });
      expect(invalid.ok).toBe(false);
      if (!invalid.ok) expect(invalid.problem.code).toBe("contract.incompatible");
    }
  });

  it("preserves private mapping suggestion coordinates and rejects malformed generated projections", async () => {
    const mappingRunId = "11111111-1111-4111-8111-111111111111";
    const suggestionId = "22222222-2222-4222-8222-222222222222";
    const sourceRowId = "33333333-3333-4333-8333-333333333333";
    let suggestion = {
      confidence: 91,
      mapping_run_id: mappingRunId,
      provider_key: "gemini" as const,
      provider_result_hash: hashA,
      reason_code: "provider_normalized_value_v1" as const,
      review_state: "suggested" as const,
      source_ref: `row:${sourceRowId}`,
      suggested_value: "Fresh category",
      suggestion_id: suggestionId,
      suggestion_type: "category" as const,
      target_field: "category" as const,
      version: 4
    };
    const adapter = createImportControlRoomAdapter({
      listMappingSuggestions: async () => ({
        ok: true,
        status: 200,
        data: {
          page: { has_more: false, limit: 100, next_cursor: "", sort: "suggestion" },
          run_version: 7,
          suggestions: [suggestion]
        }
      })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const valid = await adapter.listMappingSuggestions({ mappingRunId, pageSize: 100 });
    expect(valid.ok).toBe(true);
    if (valid.ok) {
      expect(valid.serverVersion).toBe(7);
      expect(valid.data.items[0]).toEqual(expect.objectContaining({
        mappingRunId,
        suggestionId,
        version: 4,
        targetField: "category"
      }));
      expect(JSON.stringify(valid.data.items[0])).not.toContain("provider_result_hash");
    }

    for (const malformed of [
      { ...suggestion, mapping_run_id: sourceRowId },
      { ...suggestion, suggestion_id: "not-a-uuid" },
      { ...suggestion, version: 0 },
      { ...suggestion, confidence: 101 },
      { ...suggestion, target_field: "publish" },
      { ...suggestion, provider_result_hash: undefined },
      { ...suggestion, source_ref: "raw:secret" },
      { ...suggestion, reason_code: "future_reason" }
    ]) {
      suggestion = malformed as never;
      const invalid = await adapter.listMappingSuggestions({ mappingRunId, pageSize: 100 });
      expect(invalid.ok).toBe(false);
      if (!invalid.ok) expect(invalid.problem.code).toBe("contract.incompatible");
    }
  });

  it("requires a positive parse-run version and returns it as the server version", async () => {
    let response = {
      parse_run_id: "11111111-1111-4111-8111-111111111111",
      upload_id: "22222222-2222-4222-8222-222222222222",
      import_kind: "stock_sheet" as const,
      state: "staged" as const,
      version: 4
    };
    const adapter = createImportControlRoomAdapter({
      readParseRun: async () => ({ ok: true, status: 200, data: response }),
      createParseRun: async () => ({ ok: true, status: 201, data: response })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });
    for (const valid of [
      await adapter.readParseRunSummary({ parseRunId: response.parse_run_id }),
      await adapter.createParseRun({ uploadId: response.upload_id, importKind: "stock_sheet", idempotencyKey: "parse-create-1" })
    ]) {
      expect(valid.ok).toBe(true);
      if (valid.ok) expect(valid.data.version).toBe(4);
    }
    for (const version of [undefined, 0, -1, Number.MAX_SAFE_INTEGER + 1]) {
      response = { ...response, version } as never;
      for (const invalid of [
        await adapter.readParseRunSummary({ parseRunId: response.parse_run_id }),
        await adapter.createParseRun({ uploadId: response.upload_id, importKind: "stock_sheet", idempotencyKey: "parse-create-1" })
      ]) {
        expect(invalid.ok).toBe(false);
        if (!invalid.ok) expect(invalid.problem.code).toBe("contract.incompatible");
      }
    }
  });

  it("rejects a malformed commercial activation response", async () => {
    const adapter = createImportControlRoomAdapter({
      activateCommercialConfiguration: async () => ({
        ok: true,
        status: 200,
        data: {
          version: 0,
          minimum_order_subtotal_paise: 10000,
          delivery_fee_paise: 2500,
          free_delivery_subtotal_threshold_paise: 25000
        }
      })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const result = await adapter.activateCommercialConfiguration({
      idempotencyKey: "key-1",
      expectedVersion: 0,
      stepUpProof: {
        opaqueProof: "proof",
        action: "commercial_configuration_activate",
        actorReference: "actor-1",
        scopeReference: "tenant-1/store-1/outlet-1",
        targetHash: hashA,
        expectedVersion: 0,
        expiresAt: "2999-01-01T00:00:00.000Z"
      },
      minimumOrderSubtotalPaise: 10000,
      deliveryFeePaise: 2500,
      freeDeliverySubtotalThresholdPaise: 25000
    });
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem.code).toBe("contract.incompatible");
  });

  it("rejects duplicate public decision IDs across preview rows", async () => {
    const importRunId = "11111111-1111-4111-8111-111111111111";
    const duplicateDecisionId = "33333333-3333-4333-8333-333333333333";
    const rows = [
      ["22222222-2222-4222-8222-222222222222", 4],
      ["44444444-4444-4444-8444-444444444444", 5]
    ] as const;
    const adapter = createImportControlRoomAdapter({
      readImportPreview: async () => ({
        ok: true,
        status: 200,
        data: {
          import_run_id: importRunId,
          run_version: 7,
          preview_hash: hashA,
          approved_decision_set_hash: hashB,
          page: { has_more: false, limit: 2, next_cursor: "", sort: "row" },
          summary: {
            accepted: 0, duplicate_candidates: 0, inactive_rows: 0,
            missing_price: 0, missing_stock: 0, needs_review: 2,
            price_above_mrp: 0, rejected: 0, suspicious_unit: 0, unsafe_image: 0
          },
          rows: rows.map(([stagedRowId, rowNumber]) => ({
            coordinate: {
              staged_row_id: stagedRowId,
              source_row_number: rowNumber,
              source_sheet_name: "Sheet1",
              row_sha256: hashC
            },
            candidate: { fields: {} },
            decision: "hold" as const,
            decision_version: 2,
            issues: []
          }))
        }
      }),
      readImportRowActionCoordinate: async (input: { stagedRowId: string }) => ({
        ok: true,
        status: 200,
        data: {
          decision_id: duplicateDecisionId,
          import_run_id: importRunId,
          staged_row_id: input.stagedRowId,
          run_version: 7,
          decision_version: 2
        }
      })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const result = await adapter.readImportPreview({ importRunId, pageSize: 2 });
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem.code).toBe("contract.incompatible");
  });

  it("fails closed for additive upload and mapping run states", async () => {
    let uploadRead = 0;
    const adapter = createImportControlRoomAdapter({
      readUploadMetadata: async () => {
        uploadRead += 1;
        return {
          ok: true,
          status: 200,
          data: uploadRead === 1
            ? {
                state: "future_upload_state",
                scan_state: "clean",
                processing_state: "complete"
              }
            : {
                state: "ready",
                scan_state: "infected",
                processing_state: "complete"
              }
        };
      },
      readMappingRun: async () => ({
        ok: true,
        status: 200,
        data: {
          mapping_run_id: "11111111-1111-4111-8111-111111111111",
          parse_run_id: "22222222-2222-4222-8222-222222222222",
          import_kind: "stock_sheet",
          state: "future_mapping_state",
          state_version: 1
        }
      })
    } as never, {
      scope: { storeId: "store", outletId: "outlet" },
      uploadStorageOrigins: new Set()
    });

    const upload = await adapter.readUploadMetadata({ uploadId: "upload-1" });
    expect(upload.ok).toBe(false);
    if (!upload.ok) expect(upload.problem.code).toBe("contract.incompatible");
    const unsafeReady = await adapter.readUploadMetadata({ uploadId: "upload-1" });
    expect(unsafeReady.ok).toBe(false);
    if (!unsafeReady.ok) expect(unsafeReady.problem.code).toBe("contract.incompatible");
    const mapping = await adapter.readMappingRun({ mappingRunId: "mapping-1" });
    expect(mapping.ok).toBe(false);
    if (!mapping.ok) expect(mapping.problem.code).toBe("contract.incompatible");
  });

  it("allows restore reads but never exposes parse from quarantine", async () => {
    const session = {
      facts: {
        actorId: "actor-1",
        actorType: "operator",
        tenantId: "tenant-1",
        deviceBindingId: "device-1",
        assuranceLevel: "strong",
        expiresAt: "2999-01-01T00:00:00.000Z",
        capabilities: [...IMPORT_CONTROL_ROOM_CAPABILITIES]
      },
      access: {
        allowed: true,
        role: "operator",
        capabilities: new Set(IMPORT_CONTROL_ROOM_CAPABILITIES)
      }
    } as never;
    let restoreReads = 0;
    const restore = new ImportControlRoomController({
      readImportRun: async () => {
        restoreReads += 1;
        return {
          ok: true,
          serverVersion: 4,
          data: {
            importRunId: "import-1",
            state: "created",
            version: 4
          }
        };
      }
    } as never, session, { storeId: "store-1", outletId: "outlet-1" }, "device-epoch-1", {
      importRunId: "import-1"
    });
    expect(restore.snapshot().actions).toContain("refresh");
    await restore.dispatch({ type: "refresh" });
    expect(restoreReads).toBe(1);

    let readCount = 0;
    const upload = new ImportControlRoomController({
      readUploadMetadata: async () => {
        readCount += 1;
        return readCount === 1
          ? { ok: true, serverVersion: 0, data: { uploadId: "upload-1", state: "ready" } }
          : {
              ok: false,
              serverVersion: 0,
              problem: {
                code: "contract.incompatible",
                title: "Unsupported upload state.",
                retryable: false
              }
            };
      }
    } as never, session, { storeId: "store-1", outletId: "outlet-1" }, "device-epoch-1", {
      uploadId: "upload-1",
      importKind: "stock_sheet"
    });
    await upload.dispatch({ type: "refresh" });
    expect(upload.snapshot().projection.kind).toBe("uploaded");
    expect(upload.snapshot().actions).toContain("start_parse");
    await upload.dispatch({ type: "refresh" });
    expect(upload.snapshot().projection.kind).toBe("quarantined");
    expect(upload.snapshot().actions).not.toContain("start_parse");
  });

  it("does not replace durable failed apply state when confirmation is unavailable", async () => {
    const projection = await loadImportControlRoomProjection({
      adapter: {
        readImportRun: async () => ({
          ok: true,
          data: {
            importRunId: "import-1",
            state: "apply_failed",
            version: 8,
            previewHash: hashA,
            approvedDecisionSetHash: hashB,
            identityBindingSetHash: hashC
          },
          serverVersion: 8
        }),
        readPublishedImportConfirmation: async () => ({
          ok: false,
          problem: {
            code: "system.dependency_unready",
            title: "Confirmation unavailable.",
            retryable: true
          },
          serverVersion: 8
        })
      } as never,
      session: {} as never,
      importRunId: "import-1"
    });

    expect(projection.kind).toBe("quarantined");
    expect(projection.serverVersion).toBe(8);
    expect("importRunId" in projection && projection.importRunId).toBe("import-1");
  });

  it("never turns absent confirmed counts into observed zero", async () => {
    const projection = await loadImportControlRoomProjection({
      adapter: {
        readImportRun: async () => ({
          ok: true,
          data: {
            importRunId: "import-1",
            state: "applied",
            version: 9,
            previewHash: hashA,
            approvedDecisionSetHash: hashB,
            identityBindingSetHash: hashC
          },
          serverVersion: 9
        }),
        readPublishedImportConfirmation: async () => ({
          ok: true,
          data: {
            importRunId: "import-1",
            importRunState: "applied",
            applyState: "applied",
            confirmationState: "confirmed",
            projectionState: "current",
            version: 9,
            applyLedgerId: "apply-1",
            catalogPublishLedgerId: "publish-1"
          },
          serverVersion: 9
        })
      } as never,
      session: {} as never,
      importRunId: "import-1"
    });

    expect(projection.kind).toBe("quarantined");
    expect(JSON.stringify(projection)).not.toContain('"publishedListingCount":0');
    expect(JSON.stringify(projection)).not.toContain('"stockConfirmationCount":0');
  });
});
