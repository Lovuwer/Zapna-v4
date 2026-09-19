import type { CatalogPublicationMappingProfile, CatalogPublicationPreparedRow } from "./catalog-publication-preparation.js";
import {
  ImportModuleConflict,
  ImportModuleNotFound,
  InvalidImportSelection,
  type ImportModule,
  type PilotAuthorityProvider,
} from "./import-snapshot.js";
import type { SourceSkuMappingProfile } from "./source-sku-materialization.js";

export type SnapshotPublicationProblem = Readonly<{
  statusCode: 403 | 404 | 409 | 422 | 503;
  code: string;
  title: string;
}>;

export type SnapshotPublicationLoadResult =
  | Readonly<{ ok: true; rows: readonly CatalogPublicationPreparedRow[] }>
  | Readonly<{ ok: false; problem: SnapshotPublicationProblem }>;

export async function loadImportSnapshotPublicationRows(
  importModule: ImportModule,
  authorityProvider: PilotAuthorityProvider,
  profile: CatalogPublicationMappingProfile,
  input: Readonly<{
    storeId: string;
    outletId: string;
    importSnapshotId: string;
    importSnapshotVersion: number;
  }>,
): Promise<SnapshotPublicationLoadResult> {
  const snapshotProfile = asSnapshotProfile(profile);
  if (
    !snapshotProfile ||
    snapshotProfile.importSnapshot.snapshotId !== input.importSnapshotId ||
    snapshotProfile.importSnapshot.version !== input.importSnapshotVersion
  ) {
    return failure(409, "mapping.profile_snapshot_mismatch", "The confirmed Mapping Profile belongs to a different Import Snapshot revision.");
  }

  let authority;
  try {
    authority = await authorityProvider();
  } catch {
    authority = null;
  }
  if (!authority) {
    return failure(503, "catalog.import_snapshot_authority_unavailable", "The server-owned pilot store context is unavailable.");
  }
  if (authority.storeId !== input.storeId || authority.outletId !== input.outletId) {
    return failure(403, "auth.scope_forbidden", "This Import Snapshot belongs to a different store or outlet.");
  }

  try {
    const materialized = await importModule.materializeSourceSkus({
      authority,
      snapshotId: input.importSnapshotId,
      expectedVersion: input.importSnapshotVersion,
      mappingProfile: snapshotProfile,
    });
    return {
      ok: true,
      rows: materialized.rows.map((row) => ({
        sourceRowNumber: row.sourceRowNumber,
        sourceProductIdentity: row.sourceFacts.sourceProductIdentity,
        itemCode: row.normalized.itemCode,
        barcode: row.normalized.barcode,
        sourceName: row.normalized.rawName,
        brand: row.presentationEvidence.brand,
        rawName: row.sourceFacts.rawName,
        rawCategory: row.presentationEvidence.category,
        rawMrp: row.sourceFacts.mrp,
        rawSellingPrice: row.sourceFacts.sellingPrice,
        rawStock: row.sourceFacts.stock,
        mrpPaise: row.normalized.mrpPaise,
        sellingPricePaise: row.normalized.sellingPricePaise,
        stockQuantity: row.normalized.stockQuantity,
        onlineStockQuantity: row.normalized.onlineStockQuantity,
        errors: row.errors,
        warnings: row.warnings,
      })),
    };
  } catch (error) {
    if (error instanceof ImportModuleNotFound) {
      return failure(404, "import_snapshot.not_found", "The Import Snapshot was not found for this store and outlet.");
    }
    if (error instanceof ImportModuleConflict) {
      return failure(409, error.code, error.message);
    }
    if (error instanceof InvalidImportSelection) {
      return failure(422, error.code, error.message);
    }
    return failure(503, "catalog.import_snapshot_unavailable", "The durable Import Snapshot could not be materialized for catalog publication.");
  }
}

function asSnapshotProfile(
  profile: CatalogPublicationMappingProfile,
): (CatalogPublicationMappingProfile & SourceSkuMappingProfile) | null {
  const candidate = profile as CatalogPublicationMappingProfile & Partial<SourceSkuMappingProfile>;
  if (
    candidate.profileVersion !== 1 ||
    candidate.confirmationState !== "human_confirmed" ||
    !candidate.importSnapshot ||
    typeof candidate.importSnapshot.snapshotId !== "string" ||
    !candidate.importSnapshot.snapshotId ||
    !Number.isSafeInteger(candidate.importSnapshot.version) ||
    candidate.importSnapshot.version < 1
  ) return null;
  return candidate as CatalogPublicationMappingProfile & SourceSkuMappingProfile;
}

function failure(
  statusCode: SnapshotPublicationProblem["statusCode"],
  code: string,
  title: string,
): Readonly<{ ok: false; problem: SnapshotPublicationProblem }> {
  return { ok: false, problem: { statusCode, code, title } };
}
