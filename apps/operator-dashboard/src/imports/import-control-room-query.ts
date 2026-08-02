"use client";

import { useQuery, type QueryKey } from "@tanstack/react-query";
import { toImportControlRoomProjection, type ImportControlRoomProjection } from "./import-control-room-model";
import type { createImportControlRoomAdapter, PublishedConfirmation } from "./import-control-room-adapter";
import type { OperatorSession } from "../auth/operator-session-bootstrap";

type ImportAdapter = ReturnType<typeof createImportControlRoomAdapter>;

export type ImportControlRoomQueryInput = Readonly<{
  adapter?: ImportAdapter;
  session?: OperatorSession;
  tenantId?: string;
  storeId?: string;
  outletId?: string;
  deviceEpoch?: string;
  uploadId?: string;
  parseRunId?: string;
  mappingRunId?: string;
  importRunId?: string;
}>;

export function importControlRoomQueryKey(input: ImportControlRoomQueryInput | string | undefined): QueryKey {
  if (typeof input === "string" || input === undefined) {
    return ["operator-import-control-room", input ?? "empty"];
  }
  return [
    "operator-import-control-room",
    input.tenantId ?? "tenant-unavailable",
    input.storeId ?? "store-unavailable",
    input.outletId ?? "outlet-unavailable",
    input.deviceEpoch ?? "device-unavailable",
    input.uploadId ?? "upload-unavailable",
    input.parseRunId ?? "parse-unavailable",
    input.mappingRunId ?? "mapping-unavailable",
    input.importRunId ?? "import-unavailable"
  ];
}

export function useImportControlRoomQuery(input: ImportControlRoomQueryInput) {
  return useQuery<ImportControlRoomProjection>({
    queryKey: importControlRoomQueryKey(input),
    enabled: Boolean(input.adapter && input.session),
    queryFn: ({ signal }) => loadImportControlRoomProjection(input, signal),
    placeholderData: input.importRunId ? undefined : {
      kind: "empty",
      serverVersion: 0
    }
  });
}

export async function loadImportControlRoomProjection(input: ImportControlRoomQueryInput, signal?: AbortSignal): Promise<ImportControlRoomProjection> {
  if (!input.adapter || !input.session) return { kind: "retryable_failure", serverVersion: 0, problem: { code: "auth.identity_session_invalid", title: "The operator session is not ready.", retryable: true } };
  if (!input.importRunId) return { kind: "empty", serverVersion: 0 };
  const result = await input.adapter.readImportRun({ importRunId: input.importRunId, signal });
  if (!result.ok) return { kind: "retryable_failure", serverVersion: result.serverVersion ?? 0, problem: result.problem };
  const base: Record<string, unknown> = { version: result.data.version, import_run_state: result.data.state };
  if (result.data.previewHash) base.preview_hash = result.data.previewHash;
  if (result.data.approvedDecisionSetHash) base.approved_decision_set_hash = result.data.approvedDecisionSetHash;
  if (result.data.identityBindingSetHash) base.identity_binding_set_hash = result.data.identityBindingSetHash;
  if (result.data.state === "applied" || result.data.state === "apply_failed" || result.data.state === "repair_required" || result.data.state === "approval_revoked") {
    const confirmation = await input.adapter.readPublishedImportConfirmation({ importRunId: input.importRunId, signal });
    if (confirmation.ok) return projectionFromConfirmation(base, confirmation.data);
    return quarantineImportRun(base, input.importRunId, confirmation.problem);
  }
  return toImportControlRoomProjection(base);
}

function projectionFromConfirmation(base: Record<string, unknown>, confirmation: PublishedConfirmation): ImportControlRoomProjection {
  if (confirmation.confirmationState === "confirmed" && confirmation.catalogPublishLedgerId) {
    const counts = confirmation.counts;
    const publishedListingCount = counts?.observed_current_listings;
    const stockConfirmationCount = counts?.observed_current_stock;
    if (publishedListingCount === undefined || stockConfirmationCount === undefined) {
      return quarantineImportRun(base, confirmation.importRunId, {
        code: "contract.confirmation_counts_missing",
        title: "Published confirmation is incomplete.",
        retryable: false
      });
    }
    return {
      kind: "published",
      serverVersion: confirmation.version,
      importRunId: confirmation.importRunId,
      catalogPublishId: confirmation.catalogPublishLedgerId,
      publishedListingCount,
      stockConfirmationCount,
      ...copySafeHashes(base)
    };
  }
  if (confirmation.confirmationState === "repair_required" || confirmation.confirmationState === "failed") {
    return {
      kind: "repair_required",
      serverVersion: confirmation.version,
      importRunId: confirmation.importRunId,
      applyLedgerId: confirmation.applyLedgerId ?? "unavailable",
      reasonCode: confirmation.confirmationState
    };
  }
  if (confirmation.confirmationState === "pending") {
    return { kind: "applying", serverVersion: confirmation.version, importRunId: confirmation.importRunId, applyLedgerId: confirmation.applyLedgerId ?? "pending" };
  }
  return toImportControlRoomProjection({ ...base, version: confirmation.version, import_run_state: confirmation.importRunState });
}

function quarantineImportRun(
  base: Record<string, unknown>,
  importRunId: string,
  problem: { code: string; title: string; retryable: boolean }
): ImportControlRoomProjection {
  return {
    kind: "quarantined",
    serverVersion: typeof base.version === "number" ? base.version : 0,
    importRunId,
    problem,
    ...copySafeHashes(base)
  };
}

function copySafeHashes(base: Record<string, unknown>) {
  return {
    ...(typeof base.preview_hash === "string" ? { previewHash: base.preview_hash } : {}),
    ...(typeof base.approved_decision_set_hash === "string" ? { approvedDecisionSetHash: base.approved_decision_set_hash } : {}),
    ...(typeof base.identity_binding_set_hash === "string" ? { identityBindingSetHash: base.identity_binding_set_hash } : {})
  };
}
