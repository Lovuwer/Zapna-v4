"use client";

import { useSearchParams } from "next/navigation";
import type { SafeImportControlRoomModel } from "./import-control-room-controller";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import { ImportControlRoomView } from "./import-control-room-view";

const hashA = `sha256:${"a".repeat(64)}`;
const hashB = `sha256:${"b".repeat(64)}`;
const importRunId = "0199a7b2-32a1-7000-8000-000000000001";

const projections: Record<string, ImportControlRoomProjection> = {
  empty: { kind: "empty", serverVersion: 0 },
  scanning: { kind: "scanning", serverVersion: 2, uploadId: "upload-fresh-produce-20260803" },
  staged: { kind: "staged", serverVersion: 4, uploadId: "upload-fresh-produce-20260803", parseRunId: "parse-fresh-produce-20260803", rowCount: 184, parseRunVersion: 3 },
  mapping: { kind: "mapping", serverVersion: 7, parseRunId: "parse-fresh-produce-20260803", mappingRunId: "mapping-fresh-produce-20260803", reviewedCount: 5, suggestionCount: 7 },
  validation_blocked: { kind: "validation_blocked", serverVersion: 9, importRunId, previewHash: hashA, blockingIssueCount: 3, rowCount: 184 },
  partial_acceptance: { kind: "partial_acceptance", serverVersion: 11, importRunId, previewHash: hashA, approvedDecisionSetHash: hashB, acceptedCount: 178, rejectedCount: 4, heldCount: 2, rowCount: 184 },
  awaiting_approval: { kind: "awaiting_approval", serverVersion: 13, importRunId, previewHash: hashA, approvedDecisionSetHash: hashB, approvedRowCount: 178, rowCount: 184 },
  applying: { kind: "applying", serverVersion: 14, importRunId, applyLedgerId: "apply-ledger-20260803" },
  repair_required: { kind: "repair_required", serverVersion: 15, importRunId, applyLedgerId: "apply-ledger-20260803", reasonCode: "stock_rebase_retry_required" },
  published: { kind: "published", serverVersion: 16, importRunId, catalogPublishId: "catalog-publish-20260803", publishedListingCount: 178, stockConfirmationCount: 176 }
};

export function ImportControlRoomDesignReview() {
  const requested = useSearchParams().get("state") ?? "published";
  const projection = projections[requested] ?? projections.published!;
  const model: SafeImportControlRoomModel = {
    projection,
    tenantLabel: "Zapna Test Market",
    storeLabel: "Indiranagar Market",
    outletLabel: "100 Feet Road",
    deviceEpoch: "review-device-1",
    ...(requested === "mapping"
      ? { profile: { importKind: "fresh_produce_sheet" as const, state: "candidate" as const, profileVersion: 3, stateVersion: 5 } }
      : {}),
    ...(requested === "partial_acceptance"
      ? { rows: [
          { rowNumber: 17, decision: "accept" as const, issueCodes: [] },
          { rowNumber: 43, decision: "hold" as const, issueCodes: ["missing_unit"] },
          { rowNumber: 79, decision: "reject" as const, issueCodes: ["invalid_price"] }
        ] }
      : {}),
    actions: actionsFor(requested),
    busy: requested === "applying"
  };
  return <ImportControlRoomView model={model} onIntent={() => {}} />;
}

function actionsFor(state: string): SafeImportControlRoomModel["actions"] {
  switch (state) {
    case "empty": return ["upload"];
    case "staged": return ["refresh", "start_mapping"];
    case "mapping": return ["refresh", "create_mapping_profile"];
    case "partial_acceptance": return ["refresh", "record_row_decision", "approve_import_run"];
    case "awaiting_approval": return ["refresh", "apply_import_run"];
    case "repair_required": return ["refresh", "repair_import_run"];
    default: return ["refresh"];
  }
}
