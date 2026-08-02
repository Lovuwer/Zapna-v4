"use client";

import { useQuery, type QueryKey } from "@tanstack/react-query";
import { toImportControlRoomProjection, type ImportControlRoomProjection } from "./import-control-room-model";
import type { createImportControlRoomAdapter, PublishedConfirmation } from "./import-control-room-adapter";
import type { OperatorSession } from "../auth/operator-session-bootstrap";

type ImportAdapter = ReturnType<typeof createImportControlRoomAdapter>;

export type ImportControlRoomQueryInput = Readonly<{
  adapter?: ImportAdapter;
  session?: OperatorSession;
  importRunId?: string;
}>;

export function importControlRoomQueryKey(importRunId?: string): QueryKey {
  return ["operator-import-control-room", importRunId ?? "empty"];
}

export function useImportControlRoomQuery(input: ImportControlRoomQueryInput) {
  return useQuery<ImportControlRoomProjection>({
    queryKey: importControlRoomQueryKey(input.importRunId),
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
  }
  return toImportControlRoomProjection(base);
}

function projectionFromConfirmation(base: Record<string, unknown>, confirmation: PublishedConfirmation): ImportControlRoomProjection {
  if (confirmation.confirmationState === "confirmed" && confirmation.catalogPublishLedgerId) {
    const counts = confirmation.counts;
    return {
      kind: "published",
      serverVersion: confirmation.version,
      importRunId: confirmation.importRunId,
      catalogPublishId: confirmation.catalogPublishLedgerId,
      publishedListingCount: counts?.observed_current_listings ?? counts?.expected_published_listings ?? 0,
      stockConfirmationCount: counts?.observed_current_stock ?? counts?.expected_published_stock ?? 0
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
