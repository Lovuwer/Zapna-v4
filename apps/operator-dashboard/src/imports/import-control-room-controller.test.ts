import { describe, expect, it, vi } from "vitest";
import { ImportControlRoomController } from "./import-control-room-controller";
import { IMPORT_CONTROL_ROOM_CAPABILITIES } from "../auth/operator-access";

const id = "11111111-1111-4111-8111-111111111111";
const parseId = "22222222-2222-4222-8222-222222222222";
const hash = `sha256:${"a".repeat(64)}`;
const applyCoordinate = {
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
} as const;
const repairCoordinate = {
  after_hash: hash,
  agreement: {
    apply_ledger_id: id,
    catalog_publish_input_hash: hash,
    catalog_publish_ledger_id: parseId,
    identity_binding_set_hash: hash,
    stored_response_hash: hash
  },
  apply_ledger_id: id,
  before_hash: hash,
  catalog_publish_rows_hash: hash,
  classification: "ambiguous_or_mismatch" as const,
  expected_apply_version: 3,
  expected_run_version: 11,
  recovery_evidence_id: parseId,
  recovery_fact_digest: hash
} as const;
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
const operatorSession = {
  facts: {
    actorId: "operator",
    actorType: "operator",
    tenantId: "tenant",
    deviceBindingId: "device",
    assuranceLevel: "strong",
    expiresAt: "2999-01-01T00:00:00.000Z",
    capabilities: [...IMPORT_CONTROL_ROOM_CAPABILITIES]
  },
  access: { allowed: true, role: "operator", capabilities: new Set(IMPORT_CONTROL_ROOM_CAPABILITIES) }
} as never;

function proof(action: string, expectedVersion: number) {
  return {
    opaqueProof: "opaque-one-use-proof",
    action,
    actorReference: "operator",
    scopeReference: "tenant",
    targetHash: hash,
    expectedVersion,
    expiresAt: "2999-01-01T00:00:00.000Z"
  };
}

describe("ImportControlRoomController", () => {
  it("validates an active trusted mapping profile without reading redacted staged rows", async () => {
    const mappingProfileId = "33333333-3333-4333-8333-333333333333";
    const profile = {
      mappingProfileId,
      parseRunId: parseId,
      importKind: "stock_sheet" as const,
      profileVersion: 5,
      fieldMap: { display_name: "column:1" },
      createdFromRunId: id,
      state: "approved" as const,
      stateVersion: 8,
      createdAt: "2026-08-03T00:00:00.000Z",
      updatedAt: "2026-08-03T00:00:00.000Z"
    };
    const listParseRows = vi.fn(async () => ({
      ok: false as const,
      serverVersion: 11,
      problem: { code: "import.rows_redacted", title: "Staged rows are intentionally unavailable.", retryable: false }
    }));
    const validateImportRun = vi.fn(async () => ({
      ok: true as const,
      serverVersion: 12,
      data: { importRunId: id, state: "preview_ready" as const, version: 12 }
    }));
    let createdImportRunId = "";
    const createImportRun = vi.fn(async ({ importRunId }: { importRunId: string }) => {
      createdImportRunId = importRunId;
      return { ok: true as const, serverVersion: 11, data: { importRunId, state: "created" as const, version: 11 } };
    });
    const readImportRun = vi.fn(async ({ importRunId }: { importRunId: string }) => validateImportRun.mock.calls.length === 0
      ? { ok: true as const, serverVersion: 11, data: { importRunId, state: "created" as const, version: 11 } }
      : { ok: true as const, serverVersion: 12, data: { importRunId, state: "preview_ready" as const, version: 12, previewHash: hash } });
    const controller = new ImportControlRoomController({
      readMappingRun: async () => ({ ok: true as const, serverVersion: 7, data: { mappingRunId: id, parseRunId: parseId, importKind: "stock_sheet" as const, state: "review_ready" as const } }),
      listMappingSuggestions: async () => ({ ok: true as const, serverVersion: 7, data: { items: [], nextCursor: undefined } }),
      createMappingProfile: async () => ({ ok: true as const, serverVersion: 8, data: { profile } }),
      activateMappingProfile: async () => ({ ok: true as const, serverVersion: 9, data: { profile: { ...profile, state: "active" as const, stateVersion: 9 } } }),
      createImportRun,
      readImportRun,
      readImportPreview: async () => ({ ok: true as const, serverVersion: 12, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } }),
      listParseRows,
      validateImportRun
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { mappingRunId: id, parseRunId: parseId, parseRunVersion: 7, importKind: "stock_sheet" },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });

    await controller.refresh();
    await controller.dispatch({ type: "create_mapping_profile" });
    await controller.dispatch({ type: "activate_mapping_profile" });
    await controller.dispatch({ type: "create_import_run", stockMutationMode: "catalog_only" });
    await controller.dispatch({ type: "validate_import_run" });

    expect(listParseRows).not.toHaveBeenCalled();
    expect(validateImportRun).toHaveBeenCalledTimes(1);
    expect(validateImportRun).toHaveBeenCalledWith(expect.objectContaining({
      importRunId: createdImportRunId,
      body: {
        expected_run_version: 11,
        parse_run_id: parseId,
        parse_run_version: 7,
        mapping_profile: { profile_id: mappingProfileId, version: 5 },
        preview_source: "trusted_mapping_profile",
        rows: [],
        stock_mutation_mode: "catalog_only"
      }
    }));
    const serialized = JSON.stringify({ model: controller.snapshot(), request: validateImportRun.mock.calls });
    for (const privateMaterial of ["column:1", "normalizedValues", "raw_values", "source_ref"]) {
      expect(serialized).not.toContain(privateMaterial);
    }
  });

  it("restores trusted validation coordinates for a retained created import without reading staged rows", async () => {
    const mappingProfileId = "33333333-3333-4333-8333-333333333333";
    const trustedImportRun = {
      importRunId: id,
      state: "created" as const,
      version: 11,
      parseRunId: parseId,
      parseRunVersion: 7,
      mappingProfile: { profile_id: mappingProfileId, version: 5 },
      stockMutationMode: "apply_stock" as const
    };
    const profile = {
      mappingProfileId,
      parseRunId: parseId,
      importKind: "stock_sheet" as const,
      profileVersion: 5,
      fieldMap: {
        display_name: "column:1",
        selling_price_paise: "column:2",
        stock_quantity: "column:3"
      },
      createdFromRunId: id,
      state: "active" as const,
      stateVersion: 9,
      createdAt: "2026-08-03T00:00:00.000Z",
      updatedAt: "2026-08-03T00:00:00.000Z"
    };
    const listParseRows = vi.fn();
    const readMappingProfile = vi.fn(async () => ({ ok: true as const, serverVersion: 9, data: { profile } }));
    const readImportRun = vi.fn()
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 11, data: trustedImportRun })
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 12, data: { ...trustedImportRun, version: 12 } });
    const validateImportRun = vi.fn(async () => ({
      ok: true as const,
      serverVersion: 12,
      data: { importRunId: id, state: "created" as const, version: 12 }
    }));
    const controller = new ImportControlRoomController({
      readImportRun,
      readMappingProfile,
      listParseRows,
      validateImportRun
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.refresh();
    await controller.dispatch({ type: "validate_import_run" });

    expect(readMappingProfile).toHaveBeenCalledWith(expect.objectContaining({ mappingProfileId }));
    expect(listParseRows).not.toHaveBeenCalled();
    expect(validateImportRun).toHaveBeenCalledWith(expect.objectContaining({
      importRunId: id,
      body: {
        expected_run_version: 11,
        parse_run_id: parseId,
        parse_run_version: 7,
        mapping_profile: { profile_id: mappingProfileId, version: 5 },
        preview_source: "trusted_mapping_profile",
        rows: [],
        stock_mutation_mode: "apply_stock"
      }
    }));
  });

  it("uses persisted publication authority for an applied import when its mapping profile is revoked", async () => {
    const mappingProfileId = "33333333-3333-4333-8333-333333333333";
    const readMappingProfile = vi.fn(async () => ({
      ok: true as const,
      serverVersion: 10,
      data: {
        profile: {
          mappingProfileId,
          parseRunId: parseId,
          importKind: "stock_sheet" as const,
          profileVersion: 5,
          fieldMap: {
            display_name: "column:1",
            selling_price_paise: "column:2",
            stock_quantity: "column:3"
          },
          createdFromRunId: id,
          state: "revoked" as const,
          stateVersion: 10,
          createdAt: "2026-08-03T00:00:00.000Z",
          updatedAt: "2026-08-03T00:00:00.000Z"
        }
      }
    }));
    const controller = new ImportControlRoomController({
      readImportRun: async () => ({
        ok: true as const,
        serverVersion: 9,
        data: {
          importRunId: id,
          state: "applied" as const,
          version: 9,
          parseRunId: parseId,
          parseRunVersion: 7,
          mappingProfile: { profile_id: mappingProfileId, version: 5 },
          stockMutationMode: "apply_stock" as const,
          previewHash: hash,
          approvedDecisionSetHash: hash,
          identityBindingSetHash: hash
        }
      }),
      readMappingProfile,
      readPublishedImportConfirmation: async () => ({
        ok: true as const,
        serverVersion: 10,
        data: {
          importRunId: id,
          importRunState: "applied" as const,
          applyState: "applied" as const,
          confirmationState: "confirmed" as const,
          projectionState: "current" as const,
          version: 10,
          applyLedgerId: parseId,
          catalogPublishLedgerId: id,
          counts: { observed_current_listings: 2, observed_current_stock: 3 }
        }
      })
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.refresh();

    expect(readMappingProfile).not.toHaveBeenCalled();
    expect(controller.snapshot().projection).toMatchObject({
      kind: "published",
      serverVersion: 10,
      importRunId: id,
      catalogPublishId: id,
      publishedListingCount: 2,
      stockConfirmationCount: 3
    });
  });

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
    const controller = new ImportControlRoomController({
      readImportRun: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "approved" as const, version: 9, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply: applyCoordinate } } }),
      readImportPreview: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } })
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", { importRunId: id });

    await controller.refresh();
    expect(controller.snapshot().projection.kind).toBe("awaiting_approval");
    expect(JSON.stringify(controller.snapshot())).not.toContain("approval_evidence_hash");
    expect(controller.snapshot().actions).not.toContain("apply_import_run");
    expect(controller.snapshot().protectedHandoff).toEqual(expect.objectContaining({
      action: "catalog_import_apply",
      title: expect.stringContaining("authorized operator")
    }));

    const protectedController = new ImportControlRoomController({
      readImportRun: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "approved" as const, version: 9, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply: applyCoordinate } } }),
      readImportPreview: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } })
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { importRunId: id },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });
    await protectedController.refresh();
    expect(protectedController.snapshot().actions).toContain("apply_import_run");
    expect(protectedController.snapshot().actions).not.toContain("approve_import_run");
  });

  it("lets an explicitly capable operator approve, apply, and repair with fresh protected proofs", async () => {
    const approveImportRun = vi.fn(async () => ({ ok: true as const, serverVersion: 10, data: { importRunId: id, state: "approved" as const, version: 10 } }));
    const approveReads = vi.fn()
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "preview_ready" as const, version: 9, previewHash: hash } })
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 10, data: { importRunId: id, state: "approved" as const, version: 10, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply: { ...applyCoordinate, expected_run_version: 10 } } } });
    const approvalController = new ImportControlRoomController({
      readImportRun: approveReads,
      readImportPreview: async () => ({ ok: true as const, serverVersion: 10, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } }),
      approveImportRun
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { importRunId: id },
      approvalInputSource: async ({ expectedRunVersion, expectedPreviewHash }) => ({
        approval_evidence_ref: "opaque-approval-evidence",
        expected_preview_hash: expectedPreviewHash,
        expected_run_version: expectedRunVersion
      }),
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });

    await approvalController.refresh();
    expect(approvalController.snapshot().actions).toContain("approve_import_run");
    await approvalController.dispatch({ type: "approve_import_run" });
    expect(approveImportRun).toHaveBeenCalledWith(expect.objectContaining({
      importRunId: id,
      expectedVersion: 9,
      stepUpProof: expect.objectContaining({ action: "catalog_import_approve", expectedVersion: 9 })
    }));
    expect(approvalController.snapshot().actions).toContain("apply_import_run");

    const applyImportRun = vi.fn(async () => ({ ok: true as const, serverVersion: 10, data: { importRunId: id, state: "applying" as const, version: 10 } }));
    const applyReads = vi.fn()
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 9, data: { importRunId: id, state: "approved" as const, version: 9, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply: applyCoordinate } } })
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 10, data: { importRunId: id, state: "applying" as const, version: 10, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply: { ...applyCoordinate, expected_run_version: 10 } } } });
    const applyController = new ImportControlRoomController({
      readImportRun: applyReads,
      readImportPreview: async () => ({ ok: true as const, serverVersion: 9, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } }),
      applyImportRun
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { importRunId: id },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });

    await applyController.refresh();
    expect(applyController.snapshot().actions).toContain("apply_import_run");
    await applyController.dispatch({ type: "apply_import_run" });
    expect(applyImportRun).toHaveBeenCalledWith(expect.objectContaining({
      importRunId: id,
      expectedVersion: 9,
      stepUpProof: expect.objectContaining({ action: "catalog_import_apply", expectedVersion: 9 })
    }));

    const repairImportRun = vi.fn(async () => ({ ok: true as const, serverVersion: 12, data: { importRunId: id, state: "approved" as const, version: 12 } }));
    const repairReads = vi.fn()
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 11, data: { importRunId: id, state: "repair_required" as const, version: 11, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { repair: repairCoordinate } } })
      .mockResolvedValueOnce({ ok: true as const, serverVersion: 12, data: { importRunId: id, state: "approved" as const, version: 12, previewHash: hash, approvedDecisionSetHash: hash, identityBindingSetHash: hash, actionCoordinates: { apply: { ...applyCoordinate, expected_run_version: 12 } } } });
    const repairController = new ImportControlRoomController({
      readImportRun: repairReads,
      readImportPreview: async () => ({ ok: true as const, serverVersion: 12, data: { importRunId: id, previewHash: hash, items: [], nextCursor: undefined } }),
      repairImportRun
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { importRunId: id },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });

    await repairController.refresh();
    expect(repairController.snapshot().actions).toContain("repair_import_run");
    await repairController.dispatch({ type: "repair_import_run", command: "retry_apply" });
    expect(repairImportRun).toHaveBeenCalledWith(expect.objectContaining({
      importRunId: id,
      expectedVersion: 11,
      stepUpProof: expect.objectContaining({ action: "catalog_import_repair", expectedVersion: 11 })
    }));
  });

  it("keeps mapping-profile activation owner-only for an operator session", async () => {
    const createMappingProfile = vi.fn(async () => ({
      ok: true as const,
      serverVersion: 3,
      data: {
        profile: {
          mappingProfileId: id,
          parseRunId: parseId,
          importKind: "stock_sheet" as const,
          profileVersion: 1,
          fieldMap: { display_name: "column:1" },
          createdFromRunId: id,
          state: "candidate" as const,
          stateVersion: 1,
          createdAt: "2026-08-03T00:00:00.000Z",
          updatedAt: "2026-08-03T00:00:00.000Z"
        }
      }
    }));
    const controller = new ImportControlRoomController({
      readMappingRun: async () => ({ ok: true as const, serverVersion: 2, data: { mappingRunId: id, parseRunId: parseId, importKind: "stock_sheet" as const, state: "review_ready" as const } }),
      listMappingSuggestions: async () => ({ ok: true as const, serverVersion: 2, data: { items: [], nextCursor: undefined } }),
      createMappingProfile
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { mappingRunId: id, parseRunId: parseId, importKind: "stock_sheet" },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });

    await controller.refresh();
    await controller.dispatch({ type: "create_mapping_profile" });
    expect(controller.snapshot().actions).not.toContain("activate_mapping_profile");
    expect(controller.snapshot().protectedHandoff).toEqual(expect.objectContaining({
      action: "mapping_profile_activate",
      title: expect.stringContaining("owner")
    }));
  });

  it("accepts a created mapping profile whose ID differs from its mapping run", async () => {
    const mappingRunId = id;
    const mappingProfileId = "66666666-6666-4666-8666-666666666666";
    const controller = new ImportControlRoomController({
      readMappingRun: async () => ({
        ok: true as const,
        serverVersion: 2,
        data: {
          mappingRunId,
          parseRunId: parseId,
          importKind: "stock_sheet" as const,
          state: "review_ready" as const
        }
      }),
      listMappingSuggestions: async () => ({
        ok: true as const,
        serverVersion: 2,
        data: { items: [], nextCursor: undefined }
      }),
      createMappingProfile: async () => ({
        ok: true as const,
        serverVersion: 1,
        data: {
          profile: {
            mappingProfileId,
            parseRunId: parseId,
            importKind: "stock_sheet" as const,
            profileVersion: 1,
            fieldMap: {
              display_name: "column:1",
              selling_price_paise: "column:2",
              stock_quantity: "column:3"
            },
            createdFromRunId: mappingRunId,
            state: "approved" as const,
            stateVersion: 1,
            createdAt: "2026-08-03T00:00:00.123456Z",
            updatedAt: "2026-08-03T00:00:00.123456Z"
          }
        }
      })
    } as never, operatorSession, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { mappingRunId, parseRunId: parseId, importKind: "stock_sheet" },
      stepUpCoordinator: async ({ actionKey, expectedVersion }) => proof(actionKey, expectedVersion)
    });

    await controller.refresh();
    await controller.dispatch({ type: "create_mapping_profile" });

    expect(controller.snapshot().projection.kind).not.toBe("quarantined");
    expect(controller.snapshot().protectedHandoff?.action).toBe("mapping_profile_activate");
  });

  it("reviews paged mapping suggestions with private IDs and versions while exposing only safe metadata", async () => {
    const mappingRunId = id;
    const suggestionId = "33333333-3333-4333-8333-333333333333";
    const secondSuggestionId = "44444444-4444-4444-8444-444444444444";
    const sourceRowId = "55555555-5555-4555-8555-555555555555";
    let reviewed = false;
    const listMappingSuggestions = vi.fn(async ({ cursor }: { cursor?: string }) => {
      if (cursor === "page-2") {
        return {
          ok: true as const,
          serverVersion: 7,
          data: {
            items: [{
              mappingRunId,
              suggestionId: secondSuggestionId,
              suggestionType: "column_mapping" as const,
              sourceRef: "column:1",
              targetField: "display_name" as const,
              confidence: 100,
              reasonCode: "header_dictionary_exact_v1",
              status: "accepted" as const,
              provider: "none" as const,
              version: 2
            }],
            nextCursor: undefined
          }
        };
      }
      return {
        ok: true as const,
        serverVersion: 7,
        data: {
          items: [{
            mappingRunId,
            suggestionId,
            suggestionType: "category" as const,
            sourceRef: `row:${sourceRowId}`,
            targetField: "category" as const,
            suggestedValue: "private suggested category",
            confidence: 91,
            reasonCode: "provider_normalized_value_v1",
            status: reviewed ? "edited" as const : "suggested" as const,
            provider: "gemini" as const,
            version: reviewed ? 5 : 4
          }],
          nextCursor: "page-2"
        }
      };
    });
    const writeMappingDecision = vi.fn(async () => {
      reviewed = true;
      return {
        ok: true as const,
        serverVersion: 8,
        data: { mappingRunId, parseRunId: parseId, importKind: "stock_sheet" as const, state: "review_ready" as const }
      };
    });
    const controller = new ImportControlRoomController({
      readMappingRun: async () => ({ ok: true as const, serverVersion: 7, data: { mappingRunId, parseRunId: parseId, importKind: "stock_sheet" as const, state: "review_ready" as const } }),
      listMappingSuggestions,
      writeMappingDecision
    } as never, session, { storeId: "store", outletId: "outlet" }, "device", {
      initial: { mappingRunId, parseRunId: parseId, importKind: "stock_sheet" }
    });

    await controller.refresh();
    expect(listMappingSuggestions).toHaveBeenCalledWith(expect.objectContaining({ cursor: "page-2" }));
    expect(controller.snapshot().actions).toContain("review_mapping_suggestion");
    expect(controller.snapshot().actions).not.toContain("create_mapping_profile");
    expect(controller.snapshot().suggestions).toEqual([
      expect.objectContaining({ ordinal: 1, suggestionType: "category", targetField: "category", editable: true, status: "suggested" }),
      expect.objectContaining({ ordinal: 2, suggestionType: "column_mapping", targetField: "display_name", editable: false, status: "accepted" })
    ]);
    const safeJSON = JSON.stringify(controller.snapshot());
    for (const privateMaterial of [suggestionId, secondSuggestionId, sourceRowId, "private suggested category", "suggestionId", "sourceRef", "suggestedValue"]) {
      expect(safeJSON).not.toContain(privateMaterial);
    }

    await controller.dispatch({ type: "review_mapping_suggestion", suggestionIndex: 0, decision: "edit", editedValue: "  Produce  " });
    expect(writeMappingDecision).toHaveBeenCalledWith(expect.objectContaining({
      mappingRunId,
      suggestionId,
      expectedVersion: 4,
      decision: { kind: "edit", targetField: "category", editedValue: "Produce" }
    }));
    expect(controller.snapshot().actions).not.toContain("review_mapping_suggestion");
    expect(controller.snapshot().actions).toContain("create_mapping_profile");
  });

  it("fails closed on repeated mapping cursors and duplicate suggestion IDs", async () => {
    const suggestion = {
      mappingRunId: id,
      suggestionId: parseId,
      suggestionType: "column_mapping" as const,
      sourceRef: "column:1",
      targetField: "display_name" as const,
      confidence: 100,
      reasonCode: "header_dictionary_exact_v1",
      status: "suggested" as const,
      provider: "none" as const,
      version: 1
    };
    for (const page of [
      { items: [], nextCursor: "repeat" },
      { items: [suggestion, suggestion], nextCursor: undefined }
    ]) {
      const listMappingSuggestions = vi.fn(async () => ({ ok: true as const, serverVersion: 1, data: page }));
      const controller = new ImportControlRoomController({
        readMappingRun: async () => ({ ok: true as const, serverVersion: 1, data: { mappingRunId: id, parseRunId: parseId, importKind: "stock_sheet" as const, state: "review_ready" as const } }),
        listMappingSuggestions
      } as never, session, { storeId: "store", outletId: "outlet" }, "device", {
        initial: { mappingRunId: id, parseRunId: parseId, importKind: "stock_sheet" }
      });
      await controller.refresh();
      expect(controller.snapshot().projection.kind).toBe("quarantined");
      expect(controller.snapshot().suggestions).toEqual([]);
    }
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
