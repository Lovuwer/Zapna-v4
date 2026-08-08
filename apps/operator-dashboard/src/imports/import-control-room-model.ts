export const IMPORT_CONTROL_ROOM_PROJECTION_KINDS = [
  "loading",
  "empty",
  "retryable_failure",
  "quarantined",
  "uploaded",
  "scanning",
  "staged",
  "mapping",
  "validation_blocked",
  "partial_acceptance",
  "awaiting_approval",
  "applying",
  "repair_required",
  "published"
] as const;

export type ImportControlRoomProjectionKind = typeof IMPORT_CONTROL_ROOM_PROJECTION_KINDS[number];

export type ImportControlRoomProblem = {
  readonly code: string;
  readonly title: string;
  readonly retryable: boolean;
};

export type SafeImportAuditMetadata = {
  readonly action: string;
  readonly occurredAt: string;
  readonly actorRole?: "owner" | "operator";
  readonly reasonCode?: string;
};

/**
 * The browser-facing row projection is deliberately smaller than the generated
 * preview/decision DTO.  In particular, it does not carry staged-row IDs,
 * decision IDs, hashes, or expected versions.  Those values stay inside the
 * controller until the owning port has a complete server-issued mutation
 * coordinate.
 */
export type SafeImportRow = {
  readonly rowNumber: number;
  readonly decision: "accept" | "edit_accept" | "reject" | "hold";
  readonly issueCodes: readonly string[];
};

export type SafeMappingProfile = {
  readonly importKind: "stock_sheet" | "fresh_produce_sheet";
  readonly state: "candidate" | "approved" | "active" | "superseded" | "revoked" | "expired";
  readonly profileVersion: number;
  readonly stateVersion: number;
};

/**
 * Mapping suggestion coordinates and values stay private in the controller.
 * The view receives only metadata required to identify an ordinal action.
 */
export type SafeMappingSuggestion = {
  readonly ordinal: number;
  readonly suggestionType: "column_mapping" | "row_warning" | "display_name" | "category" | "pack_uom";
  readonly targetField?: "display_name" | "item_code" | "barcode" | "brand" | "category" | "pack_size" | "unit" | "mrp_paise" | "selling_price_paise" | "stock_quantity" | "tax_hints" | "active_marker" | "image_reference";
  readonly confidence: number;
  readonly reasonCode: string;
  readonly status: "suggested" | "accepted" | "edited" | "rejected" | "expired";
  readonly provider?: "none" | "fake" | "gemini";
  readonly editable: boolean;
};

type ProjectionBase = {
  readonly serverVersion: number;
  readonly previewHash?: string;
  readonly approvedDecisionSetHash?: string;
  readonly identityBindingSetHash?: string;
  readonly audit?: SafeImportAuditMetadata;
};

export type ImportControlRoomProjection =
  | (ProjectionBase & { readonly kind: "loading" })
  | (ProjectionBase & { readonly kind: "empty" })
  | (ProjectionBase & {
      readonly kind: "retryable_failure";
      readonly problem: ImportControlRoomProblem;
    })
  | (ProjectionBase & {
      readonly kind: "quarantined";
      readonly problem: ImportControlRoomProblem;
      readonly importRunId?: string;
    })
  | (ProjectionBase & {
      readonly kind: "uploaded";
      readonly uploadId: string;
    })
  | (ProjectionBase & {
      readonly kind: "scanning";
      readonly uploadId: string;
    })
  | (ProjectionBase & {
      readonly kind: "staged";
      readonly uploadId: string;
      readonly parseRunId: string;
      readonly rowCount: number;
      readonly parseRunVersion?: number;
    })
  | (ProjectionBase & {
      readonly kind: "mapping";
      readonly parseRunId: string;
      readonly mappingRunId: string;
      readonly reviewedCount: number;
      readonly suggestionCount: number;
      readonly mappingState?: string;
    })
  | (ProjectionBase & {
      readonly kind: "validation_blocked";
      readonly importRunId: string;
      readonly previewHash: string;
      readonly blockingIssueCount: number;
      readonly rowCount?: number;
    })
  | (ProjectionBase & {
      readonly kind: "partial_acceptance";
      readonly importRunId: string;
      readonly previewHash: string;
      readonly acceptedCount: number;
      readonly rejectedCount: number;
      readonly heldCount: number;
      readonly rowCount?: number;
    })
  | (ProjectionBase & {
      readonly kind: "awaiting_approval";
      readonly importRunId: string;
      readonly previewHash: string;
      readonly approvedRowCount: number;
      readonly rowCount?: number;
    })
  | (ProjectionBase & {
      readonly kind: "applying";
      readonly importRunId: string;
      readonly applyLedgerId: string;
    })
  | (ProjectionBase & {
      readonly kind: "repair_required";
      readonly importRunId: string;
      readonly applyLedgerId: string;
      readonly reasonCode: string;
    })
  | (ProjectionBase & {
      readonly kind: "published";
      readonly importRunId: string;
      readonly catalogPublishId: string;
      readonly publishedListingCount: number;
      readonly stockConfirmationCount: number;
    });

type UnknownRecord = Readonly<Record<string, unknown>>;

export function toImportControlRoomProjection(input: unknown): ImportControlRoomProjection {
  if (!isRecord(input)) return incompatibleProjection(0);
  const serverVersion = nonNegativeInteger(input.version);
  if (serverVersion === undefined) return incompatibleProjection(0);
  if (!validateRunSummaryHashes(input)) return incompatibleProjection(serverVersion);

  const common = commonProjection(input, serverVersion);
  switch (input.state) {
    case "loading":
      return { ...common, kind: "loading" };
    case "empty":
      return { ...common, kind: "empty" };
    case "retryable_failure": {
      const problem = safeProblem(input.problem);
      return problem ? { ...common, kind: "retryable_failure", problem } : incompatibleProjection(serverVersion);
    }
    case "uploaded": {
      const uploadId = nonEmptyString(input.upload_id);
      return uploadId ? { ...common, kind: "uploaded", uploadId } : incompatibleProjection(serverVersion);
    }
    case "scanning": {
      const uploadId = nonEmptyString(input.upload_id);
      return uploadId ? { ...common, kind: "scanning", uploadId } : incompatibleProjection(serverVersion);
    }
    case "staged": {
      const uploadId = nonEmptyString(input.upload_id);
      const parseRunId = nonEmptyString(input.parse_run_id);
      const rowCount = nonNegativeInteger(input.row_count);
      return uploadId && parseRunId && rowCount !== undefined
        ? { ...common, kind: "staged", uploadId, parseRunId, rowCount }
        : incompatibleProjection(serverVersion);
    }
    case "mapping": {
      const parseRunId = nonEmptyString(input.parse_run_id);
      const mappingRunId = nonEmptyString(input.mapping_run_id);
      const reviewedCount = nonNegativeInteger(input.reviewed_count);
      const suggestionCount = nonNegativeInteger(input.suggestion_count);
      return parseRunId && mappingRunId && reviewedCount !== undefined && suggestionCount !== undefined
        ? { ...common, kind: "mapping", parseRunId, mappingRunId, reviewedCount, suggestionCount }
        : incompatibleProjection(serverVersion);
    }
    case "validation_blocked": {
      const importRunId = nonEmptyString(input.import_run_id);
      const previewHash = nonEmptyString(input.preview_hash);
      const blockingIssueCount = nonNegativeInteger(input.blocking_issue_count);
      return importRunId && previewHash && blockingIssueCount !== undefined
        ? { ...common, kind: "validation_blocked", importRunId, previewHash, blockingIssueCount }
        : incompatibleProjection(serverVersion);
    }
    case "partial_acceptance": {
      const importRunId = nonEmptyString(input.import_run_id);
      const previewHash = nonEmptyString(input.preview_hash);
      const acceptedCount = nonNegativeInteger(input.accepted_count);
      const rejectedCount = nonNegativeInteger(input.rejected_count);
      const heldCount = nonNegativeInteger(input.held_count);
      return importRunId && previewHash && acceptedCount !== undefined && rejectedCount !== undefined && heldCount !== undefined
        ? { ...common, kind: "partial_acceptance", importRunId, previewHash, acceptedCount, rejectedCount, heldCount }
        : incompatibleProjection(serverVersion);
    }
    case "awaiting_approval": {
      const importRunId = nonEmptyString(input.import_run_id);
      const previewHash = nonEmptyString(input.preview_hash);
      const approvedRowCount = nonNegativeInteger(input.approved_row_count);
      return importRunId && previewHash && approvedRowCount !== undefined
        ? { ...common, kind: "awaiting_approval", importRunId, previewHash, approvedRowCount }
        : incompatibleProjection(serverVersion);
    }
    case "applying": {
      const importRunId = nonEmptyString(input.import_run_id);
      const applyLedgerId = nonEmptyString(input.apply_ledger_id);
      return importRunId && applyLedgerId
        ? { ...common, kind: "applying", importRunId, applyLedgerId }
        : incompatibleProjection(serverVersion);
    }
    case "repair_required": {
      const importRunId = nonEmptyString(input.import_run_id);
      const applyLedgerId = nonEmptyString(input.apply_ledger_id);
      const reasonCode = nonEmptyString(input.reason_code);
      return importRunId && applyLedgerId && reasonCode
        ? { ...common, kind: "repair_required", importRunId, applyLedgerId, reasonCode }
        : incompatibleProjection(serverVersion);
    }
    case "published": {
      const importRunId = nonEmptyString(input.import_run_id);
      const catalogPublishId = nonEmptyString(input.catalog_publish_id);
      const publishedListingCount = nonNegativeInteger(input.published_listing_count);
      const stockConfirmationCount = nonNegativeInteger(input.stock_confirmation_count);
      return importRunId && catalogPublishId && publishedListingCount !== undefined && stockConfirmationCount !== undefined
        ? { ...common, kind: "published", importRunId, catalogPublishId, publishedListingCount, stockConfirmationCount }
        : incompatibleProjection(serverVersion);
    }
    default:
      return incompatibleProjection(serverVersion);
  }
}

function commonProjection(input: UnknownRecord, serverVersion: number): ProjectionBase {
  const previewHash = presentCanonicalHash(input, "preview_hash");
  const approvedDecisionSetHash = presentCanonicalHash(input, "approved_decision_set_hash");
  const identityBindingSetHash = presentCanonicalHash(input, "identity_binding_set_hash");
  const audit = safeAudit(input.audit);
  return {
    serverVersion,
    ...(previewHash ? { previewHash } : {}),
    ...(approvedDecisionSetHash ? { approvedDecisionSetHash } : {}),
    ...(identityBindingSetHash ? { identityBindingSetHash } : {}),
    ...(audit ? { audit } : {})
  };
}

function validateRunSummaryHashes(input: UnknownRecord): boolean {
  const state = input.import_run_state;
  if (state === undefined) {
    return validOptionalHash(input, "preview_hash") &&
      validOptionalHash(input, "approved_decision_set_hash") &&
      validOptionalHash(input, "identity_binding_set_hash");
  }
  if (typeof state !== "string" || !importRunStates.has(state as ImportRunState)) return false;
  if (!positiveInteger(input.version)) return false;

  const preview = hashPresence(input, "preview_hash");
  const approved = hashPresence(input, "approved_decision_set_hash");
  const identity = hashPresence(input, "identity_binding_set_hash");
  switch (state as ImportRunState) {
    case "created":
    case "validating":
    case "validation_failed":
    case "cancelled":
    case "superseded":
      return preview === "absent" && approved === "absent" && identity === "absent";
    case "preview_ready":
    case "review_in_progress":
    case "approval_revoked":
      return preview === "valid" && approved === "absent" && (identity === "absent" || identity === "valid");
    case "approved":
    case "applying":
    case "applied":
    case "apply_failed":
    case "repair_required":
      return preview === "valid" && approved === "valid" && identity === "valid";
  }
  return false;
}

type ImportRunState =
  | "created"
  | "validating"
  | "preview_ready"
  | "review_in_progress"
  | "approved"
  | "applying"
  | "applied"
  | "validation_failed"
  | "approval_revoked"
  | "apply_failed"
  | "repair_required"
  | "cancelled"
  | "superseded";

const importRunStates = new Set<ImportRunState>([
  "created",
  "validating",
  "preview_ready",
  "review_in_progress",
  "approved",
  "applying",
  "applied",
  "validation_failed",
  "approval_revoked",
  "apply_failed",
  "repair_required",
  "cancelled",
  "superseded"
]);

function validOptionalHash(input: UnknownRecord, key: string): boolean {
  return !Object.prototype.hasOwnProperty.call(input, key) || hashPresence(input, key) === "valid";
}

function hashPresence(input: UnknownRecord, key: string): "absent" | "valid" | "invalid" {
  if (!Object.prototype.hasOwnProperty.call(input, key)) return "absent";
  return typeof input[key] === "string" && /^sha256:[0-9a-f]{64}$/.test(input[key] as string)
    ? "valid"
    : "invalid";
}

function presentCanonicalHash(input: UnknownRecord, key: string): string | undefined {
  return hashPresence(input, key) === "valid" ? input[key] as string : undefined;
}

function positiveInteger(input: unknown): input is number {
  return typeof input === "number" && Number.isSafeInteger(input) && input > 0;
}

function incompatibleProjection(serverVersion: number): ImportControlRoomProjection {
  return {
    kind: "quarantined",
    serverVersion,
    problem: {
      code: "contract.incompatible",
      title: "The server returned an unsupported import state.",
      retryable: false
    }
  };
}

function safeProblem(input: unknown): ImportControlRoomProblem | undefined {
  if (!isRecord(input)) return undefined;
  const code = nonEmptyString(input.code);
  const title = nonEmptyString(input.title);
  return code && title && typeof input.retryable === "boolean"
    ? { code, title, retryable: input.retryable }
    : undefined;
}

function safeAudit(input: unknown): SafeImportAuditMetadata | undefined {
  if (!isRecord(input)) return undefined;
  const action = nonEmptyString(input.action);
  const occurredAt = nonEmptyString(input.occurred_at);
  if (!action || !occurredAt) return undefined;
  const actorRole = input.actor_role === "owner" || input.actor_role === "operator" ? input.actor_role : undefined;
  const reasonCode = nonEmptyString(input.reason_code);
  return {
    action,
    occurredAt,
    ...(actorRole ? { actorRole } : {}),
    ...(reasonCode ? { reasonCode } : {})
  };
}

function isRecord(input: unknown): input is UnknownRecord {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function nonEmptyString(input: unknown): string | undefined {
  return typeof input === "string" && input.trim() !== "" ? input : undefined;
}

function nonNegativeInteger(input: unknown): number | undefined {
  return typeof input === "number" && Number.isSafeInteger(input) && input >= 0 ? input : undefined;
}
