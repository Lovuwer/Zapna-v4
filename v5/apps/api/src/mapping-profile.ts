import { randomUUID } from "node:crypto";
import type { FastifyInstance } from "fastify";
import type { CatalogMappingProposalRecord, CatalogState } from "./catalog-state.js";
import { readCatalogEnrichmentSessionState, registerCatalogEnrichmentRoutes } from "./catalog-enrichment.js";
import { registerCatalogImportReviewRoutes } from "./catalog-import-review.js";
import { registerCatalogPublicationRoutes } from "./catalog-publication.js";
import {
  ImportModuleConflict,
  ImportModuleNotFound,
  InvalidImportSelection,
  type ImportMappingInput,
  type ImportModule,
  type PilotAuthority,
  type PilotAuthorityProvider,
} from "./import-snapshot.js";
import type { GtinReferenceLookup } from "./open-food-facts-reference.js";
import {
  bindCurrentSourceColumns,
  hasStrongCommerceTypeDrift,
  hasStrongIdentityDrift,
  sourceHeaderIdentity,
} from "./source-column-shape.js";
import { registerSourceSkuPreviewRoutes } from "./source-sku-preview.js";

const ALLOWED_TARGET_SCHEMA = [
  "display_name",
  "item_code",
  "barcode",
  "brand",
  "category",
  "pack_size",
  "unit",
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
  "tax_hints",
  "active_marker",
  "image_reference",
] as const;

const MAX_MAPPING_SAMPLE_ROWS = 100;
const IMPORT_MAPPING_SAMPLE_ROWS = 50;
const IMPORT_IDENTITY_SAMPLE_ROWS = 20;

type MappingTargetField = (typeof ALLOWED_TARGET_SCHEMA)[number];
type ValueShape = "empty" | "integer-like" | "decimal-like" | "barcode-like" | "text" | "mixed";

type MappingProfileProposalRequest = Readonly<{
  aiSampleDisclosureAcknowledged?: unknown;
  importSnapshotId?: unknown;
  importSnapshotVersion?: unknown;
  parseRunId?: unknown;
  parseRunVersion?: unknown;
  sheetName?: unknown;
  headerRowNumber?: unknown;
  headers?: unknown;
  rows?: unknown;
  sourceProductIdentity?: unknown;
}>;

type MappingDraftRequest = MappingProfileProposalRequest;

type MappingProfileConfirmationRequest = Readonly<{
  proposalId?: unknown;
  humanConfirmed?: unknown;
  mappings?: unknown;
}>;

type MappingProfileParams = Readonly<{
  storeId: string;
  outletId: string;
}>;

type MappingProfileReadParams = MappingProfileParams & Readonly<{
  mappingProfileId: string;
}>;

type OwnerImportSessionQuery = Readonly<{
  parseRunId?: string;
  parseRunVersion?: string;
  importSnapshotId?: string;
  importSnapshotVersion?: string;
}>;

type ImportSnapshotMappingQuery = Readonly<{
  importSnapshotId?: string;
  importSnapshotVersion?: string;
}>;

type SourceProductIdentityRecommendation = Readonly<{
  sourceHeader: string | null;
  recommendation: string;
  explanation: string;
  example: string;
}>;

type ColumnEvidence = Readonly<{
  sourceHeader: string;
  examples: readonly string[];
  populatedCount: number;
  uniqueCount: number;
  valueShape: ValueShape;
}>;

type DeterministicMapping = Readonly<{
  sourceHeader: string;
  targetField: MappingTargetField | null;
  confidence: number;
  explanation: string;
}>;

type ProviderMapping = Readonly<{
  sourceHeader: string;
  targetField: MappingTargetField | null;
  confidence: number;
  explanation: string;
}>;

type SourceShape = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
}>;

type ImportSnapshotBinding = Readonly<{
  snapshotId: string;
  version: number;
  sourceShapeHash: string;
}>;

type ProposalRecord = Readonly<{
  proposalId: string;
  storeId: string;
  outletId: string;
  parseRunId: string | null;
  parseRunVersion: number | null;
  importSnapshot?: ImportSnapshotBinding | null;
  sourceShape: SourceShape;
  headers: readonly string[];
  response: MappingProfileProposalResponse;
}>;

type MappingProfileProposalResponse = Readonly<{
  proposalId: string;
  mappingRows: readonly Readonly<{
    sourceHeader: string;
    examples: readonly string[];
    valueShape: ValueShape;
    populatedCount: number;
    uniqueCount: number;
    suggestedField: MappingTargetField | null;
    confidence: number;
    explanation: string;
    providerSuggestedField: MappingTargetField | null;
    providerExplanation: string | null;
    providerConfidence: number | null;
    needsReview: boolean;
    canIgnore: boolean;
  }>[];
  sourceProductIdentity: Readonly<{
    sourceHeader: string;
    recommendedSourceHeader: string | null;
    recommendation: string;
    explanation: string;
    example: string;
  }>;
}>;

type ConfirmedMapping = Readonly<{
  sourceHeader: string;
  targetField: MappingTargetField | null;
  ignored: boolean;
}>;

type ConfirmedMappingProfile = Readonly<{
  mappingProfileId: string;
  profileVersion: 1;
  confirmationState: "human_confirmed";
  importSnapshot?: ImportSnapshotBinding;
  sourceShape: SourceShape;
  sourceProductIdentity: Readonly<{
    sourceHeader: string;
    mappedFact: "item_code" | "barcode" | "source_field";
  }>;
  mappings: readonly ConfirmedMapping[];
}>;

type ProfileRecord = Readonly<{
  storeId: string;
  outletId: string;
  proposalId: string;
  profile: ConfirmedMappingProfile;
}>;

type ParsedProposalInput = Readonly<{
  parseRunId: string | null;
  parseRunVersion: number | null;
  importSnapshot: ImportSnapshotBinding | null;
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  rows: readonly (readonly string[])[];
  sourceProductIdentity: string;
}>;

type MappingDraft = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  rows: readonly (readonly string[])[];
  sourceProductIdentity: string;
}>;

type ParsedConfirmationInput = Readonly<{
  sourceProductIdentity: string;
  mappings: readonly ConfirmedMapping[];
}>;

const HEADER_ALIASES = new Map<string, MappingTargetField>([
  ["itmcode", "item_code"],
  ["itemcode", "item_code"],
  ["productcode", "item_code"],
  ["sku", "item_code"],
  ["itmdesc", "display_name"],
  ["itemdesc", "display_name"],
  ["itemdescription", "display_name"],
  ["itemname", "display_name"],
  ["productname", "display_name"],
  ["name", "display_name"],
  ["nrprice", "selling_price_paise"],
  ["sellingprice", "selling_price_paise"],
  ["saleprice", "selling_price_paise"],
  ["maxprice", "mrp_paise"],
  ["mrp", "mrp_paise"],
  ["balqty", "stock_quantity"],
  ["balanceqty", "stock_quantity"],
  ["closingstock", "stock_quantity"],
  ["stockquantity", "stock_quantity"],
  ["stock", "stock_quantity"],
  ["grpcode", "category"],
  ["group", "category"],
  ["category", "category"],
  ["barcode", "barcode"],
  ["ean", "barcode"],
  ["gtin", "barcode"],
  ["brand", "brand"],
  ["packsize", "pack_size"],
  ["unit", "unit"],
  ["uom", "unit"],
]);

const NUMERIC_TARGETS = new Set<MappingTargetField>([
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
]);

export function registerMappingProfileRoutes(
  app: FastifyInstance,
  catalogState: CatalogState,
  gtinReferenceLookup?: GtinReferenceLookup,
  importModule?: ImportModule,
  authorityProvider?: PilotAuthorityProvider,
): void {
  const readProfileRecord = async (mappingProfileId: string): Promise<ProfileRecord | null> => {
    const persisted = await catalogState.readMappingProfile(mappingProfileId);
    if (!persisted || !isConfirmedMappingProfile(persisted.profile)) return null;
    return {
      storeId: persisted.storeId,
      outletId: persisted.outletId,
      proposalId: persisted.proposalId,
      profile: persisted.profile,
    };
  };
  const getProfile = async ({ mappingProfileId, storeId, outletId }: { mappingProfileId: string; storeId: string; outletId: string }) => {
    const record = await readProfileRecord(mappingProfileId);
    if (!record || record.storeId !== storeId || record.outletId !== outletId) return null;
    return record.profile;
  };
  const readProposalRecord = async (proposalId: string): Promise<ProposalRecord | null> => {
    const persisted = await catalogState.readMappingProposal(proposalId);
    return persisted ? proposalRecordFromCatalog(persisted) : null;
  };

  app.post<{ Params: MappingProfileParams; Body: MappingDraftRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/owner-import-session/mapping-draft",
    async (request, reply) => {
      const parsed = parseProposalInput(request.body);
      if (!parsed || parsed.parseRunId === null || parsed.parseRunVersion === null) {
        return reply.code(400).send({
          code: "mapping.invalid_sample",
          title: "Choose and upload a valid inventory table before saving mapping progress.",
        });
      }
      const draft = mappingDraftFromParsed(parsed);
      const current = await catalogState.readOwnerImportSession(
        request.params.storeId,
        request.params.outletId,
        parsed.parseRunId,
        parsed.parseRunVersion,
      );
      if (current?.mappingProposalId || current?.mappingProfileId) {
        return reply.code(409).send({
          code: "mapping.review_already_started",
          title: "Mapping review already started for this staged import. Refresh to continue it.",
        });
      }
      if (current?.mappingDraft !== null && current?.mappingDraft !== undefined) {
        const existing = parseStoredMappingDraft(current.mappingDraft);
        if (!existing) {
          return reply.code(503).send({
            code: "catalog.owner_import_session_inconsistent",
            title: "The saved mapping setup is incomplete. Refresh or retry the detected table step.",
          });
        }
        if (JSON.stringify(existing) !== JSON.stringify(draft)) {
          return reply.code(409).send({
            code: "mapping.parse_coordinates_changed",
            title: "The saved detected-table choice changed for this staged import. Refresh before continuing.",
          });
        }
        return reply.code(200).send(existing);
      }
      await catalogState.updateOwnerImportSession({
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        parseRunId: parsed.parseRunId,
        parseRunVersion: parsed.parseRunVersion,
        mappingDraft: draft,
      });
      return reply.code(201).send(draft);
    },
  );

  app.post<{ Params: MappingProfileParams; Body: MappingProfileProposalRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profile-proposals",
    async (request, reply) => {
      const resolved = await resolveProposalInput(
        request.body,
        request.params,
        importModule,
        authorityProvider,
      );
      if (!resolved.ok) {
        return reply.code(resolved.statusCode).send({
          code: resolved.code,
          title: resolved.title,
        });
      }
      const parsed = resolved.input;

      const duplicate = duplicateNormalizedHeader(parsed.headers);
      if (duplicate) {
        return reply.code(422).send({
          code: "mapping.duplicate_normalized_header",
          title: `Two source columns normalize to the same name (${duplicate}). Choose distinct columns before continuing.`,
        });
      }

      if (parsed.parseRunId !== null && parsed.parseRunVersion !== null) {
        const existingSession = await catalogState.readOwnerImportSession(
          request.params.storeId,
          request.params.outletId,
          parsed.parseRunId,
          parsed.parseRunVersion,
        );
        if (existingSession?.mappingProfileId) {
          const existingProfile = await readProfileRecord(existingSession.mappingProfileId);
          if (
            existingProfile &&
            existingProfile.storeId === request.params.storeId &&
            existingProfile.outletId === request.params.outletId &&
            profileMatchesSample(existingProfile.profile, parsed)
          ) {
            return reply.code(200).send({ reusedMappingProfile: existingProfile.profile });
          }
        }
        if (existingSession?.mappingProposalId) {
          const existingProposal = await readProposalRecord(existingSession.mappingProposalId);
          if (
            existingProposal &&
            existingProposal.storeId === request.params.storeId &&
            existingProposal.outletId === request.params.outletId &&
            proposalMatchesSample(existingProposal, parsed)
          ) {
            return reply.code(200).send(existingProposal.response);
          }
          return reply.code(409).send({
            code: "mapping.parse_coordinates_changed",
            title: "The staged import changed while mapping was being reviewed. Refresh before continuing.",
          });
        }

        const persistedProposal = await catalogState.readMappingProposalByParseCoordinates(
          request.params.storeId,
          request.params.outletId,
          parsed.parseRunId,
          parsed.parseRunVersion,
        );
        if (persistedProposal) {
          const winner = proposalRecordFromCatalog(persistedProposal);
          if (winner && proposalMatchesSample(winner, parsed)) {
            await catalogState.updateOwnerImportSession({
              storeId: request.params.storeId,
              outletId: request.params.outletId,
              parseRunId: parsed.parseRunId,
              parseRunVersion: parsed.parseRunVersion,
              mappingDraft: null,
              mappingProposalId: winner.proposalId,
            });
            return reply.code(200).send(winner.response);
          }
          return reply.code(409).send({
            code: "mapping.parse_coordinates_changed",
            title: "The staged import changed while mapping was being reviewed. Refresh before continuing.",
          });
        }
      }

      const reusableProfiles = await catalogState.readMappingProfiles(request.params.storeId, request.params.outletId);
      for (const persisted of reusableProfiles) {
        if (!isConfirmedMappingProfile(persisted.profile) || !profileMatchesSample(persisted.profile, parsed)) continue;
        if (parsed.parseRunId !== null && parsed.parseRunVersion !== null) {
          await catalogState.updateOwnerImportSession({
            storeId: request.params.storeId,
            outletId: request.params.outletId,
            parseRunId: parsed.parseRunId,
            parseRunVersion: parsed.parseRunVersion,
            mappingDraft: null,
            mappingProposalId: null,
            mappingProfileId: persisted.mappingProfileId,
          });
        }
        return reply.code(200).send({ reusedMappingProfile: persisted.profile });
      }

      if (request.body?.aiSampleDisclosureAcknowledged !== true) {
        return reply.code(400).send({
          code: "mapping.ai_disclosure_required",
          title: "Review the AI-assisted setup disclosure before continuing.",
        });
      }

      const evidence = parsed.headers.map((sourceHeader, columnIndex) =>
        columnEvidence(sourceHeader, columnIndex, parsed.rows),
      );
      const deterministicMappings = evidence.map(deterministicMapping);

      let providerMappings: readonly ProviderMapping[];
      try {
        providerMappings = await reviewWithGemini({
          sheetMetadata: {
            sheetName: parsed.sheetName,
            headerRowNumber: parsed.headerRowNumber,
          },
          headers: parsed.headers,
          representativeRows: representativeRows(parsed.headers, parsed.rows),
          columnStats: evidence,
          deterministicProposal: deterministicMappings,
          allowedTargetSchema: ALLOWED_TARGET_SCHEMA,
        });
      } catch (error) {
        const problem = providerProblem(error);
        return reply.code(problem.statusCode).send({ code: problem.code, title: problem.title });
      }

      const providerByHeader = new Map(providerMappings.map((mapping) => [mapping.sourceHeader, mapping]));
      const mappingRows = evidence.map((column, index) => {
        const deterministic = deterministicMappings[index];
        if (!deterministic) throw new Error("mapping evidence lost alignment");
        const provider = providerByHeader.get(column.sourceHeader);
        return {
          sourceHeader: column.sourceHeader,
          examples: column.examples,
          valueShape: column.valueShape,
          populatedCount: column.populatedCount,
          uniqueCount: column.uniqueCount,
          suggestedField: deterministic.targetField,
          confidence: deterministic.confidence,
          explanation: deterministic.explanation,
          providerSuggestedField: provider?.targetField ?? null,
          providerExplanation: provider?.explanation ?? null,
          providerConfidence: provider?.confidence ?? null,
          needsReview:
            deterministic.targetField === null ||
            (provider !== undefined && provider.targetField !== deterministic.targetField),
          canIgnore: true,
        };
      });

      const itemCodeEvidence = evidence.find((column, index) => {
        const deterministic = deterministicMappings[index];
        return deterministic?.targetField === "item_code" &&
          column.populatedCount > 0 &&
          column.uniqueCount === column.populatedCount;
      });

      const proposalId = randomUUID();
      const sourceShape: SourceShape = {
        sheetName: parsed.sheetName,
        headerRowNumber: parsed.headerRowNumber,
        headers: parsed.headers,
      };
      const response: MappingProfileProposalResponse = {
        proposalId,
        mappingRows,
        sourceProductIdentity: {
          sourceHeader: parsed.sourceProductIdentity,
          recommendedSourceHeader: itemCodeEvidence?.sourceHeader ?? null,
          recommendation: parsed.sourceProductIdentity === itemCodeEvidence?.sourceHeader ? "Confirmed: Item Code" : `Confirmed: ${parsed.sourceProductIdentity}`,
          explanation: "Zapna uses this to recognize the same product the next time you upload inventory.",
          example: itemCodeEvidence
            ? `If Coca-Cola has item code ${itemCodeEvidence.examples[0] ?? "100482"} every time your software exports it, choose Item Code.`
            : "Choose a column whose value stays the same for the same sellable product across exports.",
        },
      };
      const proposal: ProposalRecord = {
        proposalId,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        parseRunId: parsed.parseRunId,
        parseRunVersion: parsed.parseRunVersion,
        importSnapshot: parsed.importSnapshot,
        sourceShape,
        headers: parsed.headers,
        response,
      };
      try {
        await catalogState.saveMappingProposal({
          proposalId,
          storeId: request.params.storeId,
          outletId: request.params.outletId,
          parseRunId: parsed.parseRunId,
          parseRunVersion: parsed.parseRunVersion,
          proposal,
        });
        if (parsed.parseRunId !== null && parsed.parseRunVersion !== null) {
          await catalogState.updateOwnerImportSession({
            storeId: request.params.storeId,
            outletId: request.params.outletId,
            parseRunId: parsed.parseRunId,
            parseRunVersion: parsed.parseRunVersion,
            mappingDraft: null,
            mappingProposalId: proposalId,
          });
        }
      } catch {
        if (parsed.parseRunId !== null && parsed.parseRunVersion !== null) {
          const persistedWinner = await catalogState.readMappingProposalByParseCoordinates(
            request.params.storeId,
            request.params.outletId,
            parsed.parseRunId,
            parsed.parseRunVersion,
          );
          const winner = persistedWinner ? proposalRecordFromCatalog(persistedWinner) : null;
          if (winner && proposalMatchesSample(winner, parsed)) {
            try {
              await catalogState.updateOwnerImportSession({
                storeId: request.params.storeId,
                outletId: request.params.outletId,
                parseRunId: parsed.parseRunId,
                parseRunVersion: parsed.parseRunVersion,
                mappingDraft: null,
                mappingProposalId: winner.proposalId,
              });
              return reply.code(200).send(winner.response);
            } catch {
              // Keep the request failed until the durable session pointer can be repaired.
            }
          }
        }
        return reply.code(503).send({
          code: "mapping.persistence_unavailable",
          title: "The reviewed mapping could not be saved. Try again before confirming it.",
        });
      }

      return reply.code(201).send(response);
    },
  );

  app.post<{ Params: MappingProfileParams; Body: MappingProfileConfirmationRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profiles",
    async (request, reply) => {
      if (request.body?.humanConfirmed !== true) {
        return reply.code(400).send({
          code: "mapping.human_confirmation_required",
          title: "Confirm the reviewed mapping before saving it.",
        });
      }

      if (typeof request.body.proposalId !== "string") {
        return reply.code(400).send({
          code: "mapping.invalid_confirmation",
          title: "The mapping confirmation is incomplete.",
        });
      }

      const proposal = await readProposalRecord(request.body.proposalId);
      if (!proposal || proposal.storeId !== request.params.storeId || proposal.outletId !== request.params.outletId) {
        return reply.code(404).send({
          code: "mapping.proposal_not_found",
          title: "The reviewed mapping proposal was not found for this store and outlet.",
        });
      }

      const parsed = parseConfirmationInput(request.body, proposal);
      if (!parsed) {
        return reply.code(400).send({
          code: "mapping.invalid_confirmation",
          title: "Review every source column before saving the confirmed mapping.",
        });
      }

      const existingProfile = await catalogState.readMappingProfileByProposal(
        request.params.storeId,
        request.params.outletId,
        proposal.proposalId,
      );
      if (existingProfile) {
        const existingRecord = await readProfileRecord(existingProfile.mappingProfileId);
        if (!existingRecord) {
          return reply.code(503).send({
            code: "mapping.persistence_unavailable",
            title: "The saved mapping profile is not usable. Refresh before continuing.",
          });
        }
        if (!confirmationMatchesProfile(parsed, existingRecord.profile)) {
          return reply.code(409).send({
            code: "mapping.confirmation_conflict",
            title: "This mapping proposal was already confirmed with different choices. Refresh before continuing.",
          });
        }
        if (proposal.parseRunId !== null && proposal.parseRunVersion !== null) {
          await catalogState.updateOwnerImportSession({
            storeId: request.params.storeId,
            outletId: request.params.outletId,
            parseRunId: proposal.parseRunId,
            parseRunVersion: proposal.parseRunVersion,
            mappingDraft: null,
            mappingProposalId: proposal.proposalId,
            mappingProfileId: existingProfile.mappingProfileId,
          });
        }
        return reply.code(200).send(existingRecord.profile);
      }

      const identityDecision = parsed.mappings.find(
        (mapping) => mapping.sourceHeader === parsed.sourceProductIdentity,
      );
      if (!identityDecision) {
        return reply.code(400).send({
          code: "mapping.invalid_source_product_identity",
          title: "Choose a stable source column as the product identifier.",
        });
      }
      const mappedFact = identityDecision.targetField === "item_code"
        ? "item_code"
        : identityDecision.targetField === "barcode"
          ? "barcode"
          : "source_field";

      const mappingProfileId = randomUUID();
      const profile: ConfirmedMappingProfile = {
        mappingProfileId,
        profileVersion: 1,
        confirmationState: "human_confirmed",
        ...(proposal.importSnapshot ? { importSnapshot: proposal.importSnapshot } : {}),
        sourceShape: proposal.sourceShape,
        sourceProductIdentity: {
          sourceHeader: parsed.sourceProductIdentity,
          mappedFact,
        },
        mappings: parsed.mappings,
      };
      const record: ProfileRecord = {
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        proposalId: proposal.proposalId,
        profile,
      };
      try {
        await catalogState.saveMappingProfile({
          mappingProfileId,
          ...record,
        });
      } catch {
        const winner = await catalogState.readMappingProfileByProposal(
          request.params.storeId,
          request.params.outletId,
          proposal.proposalId,
        );
        if (winner) {
          const winnerRecord = await readProfileRecord(winner.mappingProfileId);
          if (!winnerRecord) {
            return reply.code(503).send({
              code: "mapping.persistence_unavailable",
              title: "The winning saved mapping profile is not usable. Refresh before continuing.",
            });
          }
          if (!confirmationMatchesProfile(parsed, winnerRecord.profile)) {
            return reply.code(409).send({
              code: "mapping.confirmation_conflict",
              title: "This mapping proposal was already confirmed with different choices. Refresh before continuing.",
            });
          }
          if (proposal.parseRunId !== null && proposal.parseRunVersion !== null) {
            await catalogState.updateOwnerImportSession({
              storeId: request.params.storeId,
              outletId: request.params.outletId,
              parseRunId: proposal.parseRunId,
              parseRunVersion: proposal.parseRunVersion,
              mappingDraft: null,
              mappingProposalId: proposal.proposalId,
              mappingProfileId: winner.mappingProfileId,
            });
          }
          return reply.code(200).send(winnerRecord.profile);
        }
        return reply.code(503).send({
          code: "mapping.persistence_unavailable",
          title: "The confirmed mapping could not be saved. No recurring sync was enabled.",
        });
      }
      if (proposal.parseRunId !== null && proposal.parseRunVersion !== null) {
        try {
          await catalogState.updateOwnerImportSession({
            storeId: request.params.storeId,
            outletId: request.params.outletId,
            parseRunId: proposal.parseRunId,
            parseRunVersion: proposal.parseRunVersion,
            mappingDraft: null,
            mappingProposalId: proposal.proposalId,
            mappingProfileId,
          });
        } catch {
          return reply.code(503).send({
            code: "mapping.persistence_unavailable",
            title: "The confirmed mapping was saved, but its import-session resume marker could not be updated. Retry the confirmation to repair it.",
          });
        }
      }

      return reply.code(201).send(profile);
    },
  );

  app.get<{ Params: MappingProfileReadParams }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profiles/:mappingProfileId",
    async (request, reply) => {
      const record = await readProfileRecord(request.params.mappingProfileId);
      if (!record || record.storeId !== request.params.storeId || record.outletId !== request.params.outletId) {
        return reply.code(404).send({
          code: "mapping.profile_not_found",
          title: "The mapping profile was not found for this store and outlet.",
        });
      }
      return reply.send(record.profile);
    },
  );

  app.get<{
    Params: MappingProfileParams;
    Querystring: ImportSnapshotMappingQuery;
  }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/import-snapshot-mapping",
    async (request, reply) => {
      const snapshotId = request.query.importSnapshotId?.trim() ?? "";
      const snapshotVersion = parsePositiveInteger(request.query.importSnapshotVersion);
      if (!snapshotId || snapshotVersion === null) {
        return reply.code(400).send({
          code: "mapping.import_snapshot_required",
          title: "Use the current Import Snapshot revision to resume mapping review.",
        });
      }
      if (!importModule || !authorityProvider) {
        return reply.code(503).send({
          code: "mapping.import_snapshot_unavailable",
          title: "Durable inventory mapping state is unavailable.",
        });
      }
      const authority = await readPilotAuthority(authorityProvider);
      if (!authority) {
        return reply.code(503).send({
          code: "mapping.import_snapshot_authority_unavailable",
          title: "The server-owned pilot store context is unavailable.",
        });
      }
      if (authority.storeId !== request.params.storeId || authority.outletId !== request.params.outletId) {
        return reply.code(403).send({
          code: "auth.scope_forbidden",
          title: "This Import Snapshot belongs to a different store or outlet.",
        });
      }

      const snapshot = await importModule.read({ authority, snapshotId });
      if (!snapshot) {
        return reply.code(404).send({
          code: "import_snapshot.not_found",
          title: "The Import Snapshot was not found for this store and outlet.",
        });
      }
      if (snapshot.version !== snapshotVersion) {
        return reply.code(409).send({
          code: "import_snapshot.version_conflict",
          title: "The Import Snapshot changed. Refresh before resuming mapping review.",
        });
      }
      if (snapshot.state !== "ready_for_mapping" || !snapshot.selection) {
        return reply.code(409).send({
          code: "mapping.table_selection_required",
          title: "Confirm the inventory table before resuming mapping review.",
        });
      }

      let sourceProductIdentityRecommendation: SourceProductIdentityRecommendation;
      try {
        const mappingInput = await importModule.readMappingInput({
          authority,
          snapshotId,
          expectedVersion: snapshotVersion,
          maxRows: IMPORT_IDENTITY_SAMPLE_ROWS,
        });
        sourceProductIdentityRecommendation = recommendSourceProductIdentity(mappingInput);
      } catch (error) {
        if (error instanceof ImportModuleNotFound) {
          return reply.code(404).send({
            code: "import_snapshot.not_found",
            title: "The current Import Snapshot was not found for this store and outlet.",
          });
        }
        if (error instanceof ImportModuleConflict) {
          return reply.code(409).send({ code: error.code, title: error.message });
        }
        if (error instanceof InvalidImportSelection) {
          return reply.code(422).send({ code: error.code, title: error.message });
        }
        throw error;
      }

      const session = await catalogState.readOwnerImportSession(
        request.params.storeId,
        request.params.outletId,
        snapshotId,
        snapshotVersion,
      );
      if (!session) {
        return reply.send({
          importSnapshotId: snapshotId,
          importSnapshotVersion: snapshotVersion,
          sourceProductIdentityRecommendation,
          mappingProposal: null,
          mappingProfile: null,
        });
      }

      const proposal = session.mappingProposalId
        ? await readProposalRecord(session.mappingProposalId)
        : null;
      const profileRecord = session.mappingProfileId
        ? await readProfileRecord(session.mappingProfileId)
        : null;
      const expectedBinding: ImportSnapshotBinding = {
        snapshotId,
        version: snapshotVersion,
        sourceShapeHash: snapshot.selection.sourceShapeHash,
      };
      if (
        (proposal && !sameImportSnapshotBinding(proposal.importSnapshot ?? null, expectedBinding)) ||
        (profileRecord && !sameImportSnapshotBinding(profileRecord.profile.importSnapshot ?? null, expectedBinding))
      ) {
        return reply.code(409).send({
          code: "mapping.profile_snapshot_mismatch",
          title: "Saved mapping state does not belong to this Import Snapshot revision.",
        });
      }
      return reply.send({
        importSnapshotId: snapshotId,
        importSnapshotVersion: snapshotVersion,
        sourceProductIdentityRecommendation,
        mappingProposal: proposal?.response ?? null,
        mappingProfile: profileRecord?.profile ?? null,
      });
    },
  );

  app.get<{ Params: MappingProfileParams; Querystring: OwnerImportSessionQuery }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/owner-import-session",
    async (request, reply) => {
      const importSnapshotId = typeof request.query.importSnapshotId === "string" ? request.query.importSnapshotId.trim() : "";
      const importSnapshotVersion = typeof request.query.importSnapshotVersion === "string" && /^\d+$/.test(request.query.importSnapshotVersion)
        ? Number(request.query.importSnapshotVersion)
        : NaN;
      const legacyParseRunId = typeof request.query.parseRunId === "string" ? request.query.parseRunId.trim() : "";
      const legacyParseRunVersion = typeof request.query.parseRunVersion === "string" && /^\d+$/.test(request.query.parseRunVersion)
        ? Number(request.query.parseRunVersion)
        : NaN;
      const hasSnapshotCoordinates = importSnapshotId.length > 0 || Number.isSafeInteger(importSnapshotVersion);
      const hasLegacyCoordinates = legacyParseRunId.length > 0 || Number.isSafeInteger(legacyParseRunVersion);
      const parseRunId = hasSnapshotCoordinates ? importSnapshotId : legacyParseRunId;
      const parseRunVersion = hasSnapshotCoordinates ? importSnapshotVersion : legacyParseRunVersion;
      if (
        (hasSnapshotCoordinates && hasLegacyCoordinates) ||
        !parseRunId ||
        !Number.isSafeInteger(parseRunVersion) ||
        parseRunVersion < 1
      ) {
        return reply.code(400).send({
          code: "catalog.owner_import_session_coordinates_invalid",
          title: "Choose a valid saved import before resuming catalog setup.",
        });
      }

      const session = await catalogState.readOwnerImportSession(
        request.params.storeId,
        request.params.outletId,
        parseRunId,
        parseRunVersion,
      );
      if (!session) {
        return reply.code(404).send({
          code: "catalog.owner_import_session_not_found",
          title: "No saved catalog setup exists for this import yet.",
        });
      }

      const mappingDraft = session.mappingDraft === null ? null : parseStoredMappingDraft(session.mappingDraft);
      if (session.mappingDraft !== null && !mappingDraft) {
        return reply.code(503).send({
          code: "catalog.owner_import_session_inconsistent",
          title: "The saved detected-table setup is incomplete. Refresh or retry the last completed step.",
        });
      }

      const mappingProposal = session.mappingProposalId
        ? await readProposalRecord(session.mappingProposalId)
        : null;
      const mappingProfile = session.mappingProfileId
        ? await readProfileRecord(session.mappingProfileId)
        : null;
      if (
        (session.mappingProposalId && (!mappingProposal || mappingProposal.storeId !== request.params.storeId || mappingProposal.outletId !== request.params.outletId)) ||
        (session.mappingProfileId && (!mappingProfile || mappingProfile.storeId !== request.params.storeId || mappingProfile.outletId !== request.params.outletId))
      ) {
        return reply.code(503).send({
          code: "catalog.owner_import_session_inconsistent",
          title: "The saved catalog setup is incomplete. Refresh or retry the last completed step.",
        });
      }

      const enrichment = await readCatalogEnrichmentSessionState(catalogState, session);
      if (
        enrichment.proposalPointerBroken ||
        enrichment.reviewPointerBroken ||
        enrichment.progressStateBroken
      ) {
        return reply.code(503).send({
          code: "catalog.owner_import_session_inconsistent",
          title: "The saved catalog review is incomplete. Refresh or retry the last completed step.",
        });
      }

      let currentImportId;
      try {
        currentImportId = await catalogState.readLatestAppliedCatalogImportId(
          request.params.storeId,
          request.params.outletId,
        );
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "The last applied customer catalog could not be read while restoring setup progress.",
        });
      }

      return reply.send({
        importSnapshotId: session.parseRunId,
        importSnapshotVersion: session.parseRunVersion,
        parseRunId: session.parseRunId,
        parseRunVersion: session.parseRunVersion,
        mappingDraft,
        mappingProposal: mappingProposal?.response ?? null,
        mappingProfile: mappingProfile?.profile ?? null,
        enrichmentProposal: enrichment.proposal,
        enrichmentReview: enrichment.review,
        enrichmentProgress: enrichment.progress,
        currentPublication: currentImportId ? { importId: currentImportId } : null,
      });
    },
  );

  registerSourceSkuPreviewRoutes(app, getProfile, importModule, authorityProvider);
  const getEnrichmentReview = registerCatalogEnrichmentRoutes(
    app,
    getProfile,
    catalogState,
    gtinReferenceLookup,
    importModule,
    authorityProvider,
  );
  registerCatalogPublicationRoutes(
    app,
    getProfile,
    catalogState,
    getEnrichmentReview,
    importModule,
    authorityProvider,
  );
  registerCatalogImportReviewRoutes(
    app,
    getProfile,
    catalogState,
    getEnrichmentReview,
    importModule,
    authorityProvider,
  );
}

function recommendSourceProductIdentity(
  input: ImportMappingInput,
): SourceProductIdentityRecommendation {
  const rows = input.sampleRows.map((row) => row.values);
  const evidence = input.sourceShape.headers.map((sourceHeader, columnIndex) =>
    columnEvidence(sourceHeader, columnIndex, rows)
  );
  const mappings = evidence.map(deterministicMapping);
  const qualifies = (
    column: ColumnEvidence,
    index: number,
    target: "item_code" | "barcode",
  ): boolean =>
    mappings[index]?.targetField === target &&
    column.populatedCount > 0 &&
    column.uniqueCount === column.populatedCount;
  const itemCodeCandidate = evidence.find((column, index) =>
    qualifies(column, index, "item_code")
  );
  const barcodeCandidate = evidence.find((column, index) =>
    qualifies(column, index, "barcode")
  );
  const candidate = itemCodeCandidate ?? barcodeCandidate;
  if (!candidate) {
    return {
      sourceHeader: null,
      recommendation: "Choose a stable product identifier",
      explanation: "No safe Item Code or barcode recommendation was found. Choose a source column whose value stays the same for the same sellable product across exports.",
      example: "Use a value copied from your store software; Zapna will not invent one.",
    };
  }
  const label = candidate === itemCodeCandidate ? "Item Code" : "Barcode / GTIN";
  return {
    sourceHeader: candidate.sourceHeader,
    recommendation: `Recommended: ${label}`,
    explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
    example: `Example from this export: ${candidate.examples[0] ?? ""}`,
  };
}

function isConfirmedMappingProfile(value: unknown): value is ConfirmedMappingProfile {
  if (!isRecord(value) || typeof value.mappingProfileId !== "string" || value.profileVersion !== 1 || value.confirmationState !== "human_confirmed") return false;
  if (!isRecord(value.sourceShape) || typeof value.sourceShape.sheetName !== "string" || !Number.isSafeInteger(value.sourceShape.headerRowNumber) || !Array.isArray(value.sourceShape.headers)) return false;
  if (!value.sourceShape.headers.every((header) => typeof header === "string")) return false;
  if (!isRecord(value.sourceProductIdentity) || typeof value.sourceProductIdentity.sourceHeader !== "string") return false;
  if (!["item_code", "barcode", "source_field"].includes(String(value.sourceProductIdentity.mappedFact))) return false;
  if (!Array.isArray(value.mappings)) return false;
  if (value.importSnapshot !== undefined && !isImportSnapshotBinding(value.importSnapshot)) return false;
  return value.mappings.every((mapping) => isRecord(mapping) && typeof mapping.sourceHeader === "string" &&
    (mapping.targetField === null || typeof mapping.targetField === "string") && typeof mapping.ignored === "boolean");
}

type ProposalInputResolution =
  | Readonly<{ ok: true; input: ParsedProposalInput }>
  | Readonly<{
      ok: false;
      statusCode: 400 | 403 | 404 | 409 | 422 | 503;
      code: string;
      title: string;
    }>;

async function resolveProposalInput(
  input: MappingProfileProposalRequest,
  scope: MappingProfileParams,
  importModule: ImportModule | undefined,
  authorityProvider: PilotAuthorityProvider | undefined,
): Promise<ProposalInputResolution> {
  const hasSnapshotId = input.importSnapshotId !== undefined;
  const hasSnapshotVersion = input.importSnapshotVersion !== undefined;
  if (!hasSnapshotId && !hasSnapshotVersion) {
    const parsed = parseProposalInput(input);
    return parsed
      ? { ok: true, input: parsed }
      : {
          ok: false,
          statusCode: 400,
          code: "mapping.invalid_sample",
          title: "Choose a valid inventory table before reviewing its mapping.",
        };
  }
  if (
    !hasSnapshotId ||
    !hasSnapshotVersion ||
    typeof input.importSnapshotId !== "string" ||
    input.importSnapshotId.trim().length === 0 ||
    typeof input.importSnapshotVersion !== "number" ||
    !Number.isSafeInteger(input.importSnapshotVersion) ||
    input.importSnapshotVersion < 1 ||
    typeof input.sourceProductIdentity !== "string" ||
    input.sourceProductIdentity.trim().length === 0
  ) {
    return {
      ok: false,
      statusCode: 400,
      code: "mapping.import_snapshot_required",
      title: "Use the current Import Snapshot and choose its Source Product Identity before reviewing mapping.",
    };
  }
  if (!importModule || !authorityProvider) {
    return {
      ok: false,
      statusCode: 503,
      code: "mapping.import_snapshot_unavailable",
      title: "Durable inventory mapping input is unavailable.",
    };
  }

  const authority = await readPilotAuthority(authorityProvider);
  if (!authority) {
    return {
      ok: false,
      statusCode: 503,
      code: "mapping.import_snapshot_authority_unavailable",
      title: "The server-owned pilot store context is unavailable.",
    };
  }
  if (authority.storeId !== scope.storeId || authority.outletId !== scope.outletId) {
    return {
      ok: false,
      statusCode: 403,
      code: "auth.scope_forbidden",
      title: "This Import Snapshot belongs to a different store or outlet.",
    };
  }

  try {
    const mappingInput = await importModule.readMappingInput({
      authority,
      snapshotId: input.importSnapshotId.trim(),
      expectedVersion: input.importSnapshotVersion,
      maxRows: IMPORT_MAPPING_SAMPLE_ROWS,
    });
    const sourceProductIdentity = input.sourceProductIdentity.trim();
    if (!mappingInput.sourceShape.headers.includes(sourceProductIdentity)) {
      return {
        ok: false,
        statusCode: 422,
        code: "mapping.invalid_source_product_identity",
        title: "Choose the product identifier from the server-detected source columns.",
      };
    }
    if (mappingInput.sampleRows.length === 0) {
      return {
        ok: false,
        statusCode: 422,
        code: "mapping.no_valid_source_rows",
        title: "The selected source table has no parse-valid product rows available for mapping review.",
      };
    }
    return {
      ok: true,
      input: {
        parseRunId: mappingInput.snapshotId,
        parseRunVersion: mappingInput.version,
        importSnapshot: {
          snapshotId: mappingInput.snapshotId,
          version: mappingInput.version,
          sourceShapeHash: mappingInput.sourceShape.sourceShapeHash,
        },
        sheetName: mappingInput.sourceShape.sheetName,
        headerRowNumber: mappingInput.sourceShape.headerRowNumber,
        headers: mappingInput.sourceShape.headers,
        rows: mappingInput.sampleRows.map((row) => row.values),
        sourceProductIdentity,
      },
    };
  } catch (error) {
    if (error instanceof ImportModuleNotFound) {
      return {
        ok: false,
        statusCode: 404,
        code: "import_snapshot.not_found",
        title: "The current Import Snapshot was not found for this store and outlet.",
      };
    }
    if (error instanceof ImportModuleConflict) {
      return {
        ok: false,
        statusCode: 409,
        code: error.code,
        title: error.message,
      };
    }
    if (error instanceof InvalidImportSelection) {
      return {
        ok: false,
        statusCode: 422,
        code: error.code,
        title: error.message,
      };
    }
    throw error;
  }
}

async function readPilotAuthority(
  provider: PilotAuthorityProvider,
): Promise<PilotAuthority | null> {
  try {
    return await provider();
  } catch {
    return null;
  }
}

function parseProposalInput(input: MappingProfileProposalRequest): ParsedProposalInput | null {
  if (typeof input.sheetName !== "string" || input.sheetName.trim().length === 0) return null;
  if (typeof input.headerRowNumber !== "number" || !Number.isInteger(input.headerRowNumber) || input.headerRowNumber < 1) return null;
  if (!Array.isArray(input.headers) || input.headers.length === 0 || input.headers.length > 128) return null;
  if (!input.headers.every((header) => typeof header === "string" && header.trim().length > 0)) return null;
  if (!Array.isArray(input.rows) || input.rows.length === 0 || input.rows.length > MAX_MAPPING_SAMPLE_ROWS) return null;

  const hasParseRunId = input.parseRunId !== undefined;
  const hasParseRunVersion = input.parseRunVersion !== undefined;
  if (hasParseRunId !== hasParseRunVersion) return null;
  let parseRunId: string | null = null;
  let parseRunVersion: number | null = null;
  if (hasParseRunId && hasParseRunVersion) {
    if (typeof input.parseRunId !== "string" || input.parseRunId.trim().length === 0) return null;
    if (typeof input.parseRunVersion !== "number" || !Number.isSafeInteger(input.parseRunVersion) || input.parseRunVersion < 1) return null;
    parseRunId = input.parseRunId.trim();
    parseRunVersion = input.parseRunVersion;
  }

  const headers = input.headers.map((header) => String(header).trim());
  if (typeof input.sourceProductIdentity !== "string") return null;
  const sourceProductIdentity = input.sourceProductIdentity.trim();
  if (!headers.includes(sourceProductIdentity)) return null;
  const rows: string[][] = [];
  for (const rawRow of input.rows) {
    if (!Array.isArray(rawRow) || rawRow.length > headers.length) return null;
    const row: string[] = [];
    for (let columnIndex = 0; columnIndex < headers.length; columnIndex += 1) {
      const rawValue = rawRow[columnIndex];
      if (rawValue === undefined || rawValue === null) row.push("");
      else if (typeof rawValue === "string" || typeof rawValue === "number" || typeof rawValue === "boolean") {
        row.push(String(rawValue).trim());
      } else return null;
    }
    rows.push(row);
  }

  return {
    parseRunId,
    parseRunVersion,
    importSnapshot: null,
    sheetName: input.sheetName.trim(),
    headerRowNumber: input.headerRowNumber,
    headers,
    rows,
    sourceProductIdentity,
  };
}

function mappingDraftFromParsed(input: ParsedProposalInput): MappingDraft {
  return {
    sheetName: input.sheetName,
    headerRowNumber: input.headerRowNumber,
    headers: input.headers,
    rows: input.rows,
    sourceProductIdentity: input.sourceProductIdentity,
  };
}

function parseStoredMappingDraft(input: unknown): MappingDraft | null {
  if (!isRecord(input)) return null;
  const parsed = parseProposalInput(input as MappingProfileProposalRequest);
  return parsed ? mappingDraftFromParsed(parsed) : null;
}

function proposalRecordFromCatalog(record: CatalogMappingProposalRecord): ProposalRecord | null {
  if (!isRecord(record.proposal) || !isProposalRecord(record.proposal)) return null;
  if (
    record.proposal.proposalId !== record.proposalId ||
    record.proposal.storeId !== record.storeId ||
    record.proposal.outletId !== record.outletId ||
    record.proposal.parseRunId !== record.parseRunId ||
    record.proposal.parseRunVersion !== record.parseRunVersion
  ) return null;
  return record.proposal;
}

function isProposalRecord(value: Record<string, unknown>): value is ProposalRecord {
  if (typeof value.proposalId !== "string" || typeof value.storeId !== "string" || typeof value.outletId !== "string") return false;
  const parseRunId = value.parseRunId;
  const parseRunVersion = value.parseRunVersion;
  if (!((parseRunId === null && parseRunVersion === null) ||
    (typeof parseRunId === "string" && parseRunId.length > 0 && typeof parseRunVersion === "number" && Number.isSafeInteger(parseRunVersion) && parseRunVersion > 0))) return false;
  if (!isSourceShape(value.sourceShape) || !Array.isArray(value.headers) || !value.headers.every((header) => typeof header === "string")) return false;
  if (value.importSnapshot !== undefined && value.importSnapshot !== null && !isImportSnapshotBinding(value.importSnapshot)) return false;
  if (!isMappingProposalResponse(value.response) || value.response.proposalId !== value.proposalId) return false;
  return sameHeaders(value.sourceShape.headers, value.headers);
}

function isSourceShape(value: unknown): value is SourceShape {
  return isRecord(value) &&
    typeof value.sheetName === "string" && value.sheetName.length > 0 &&
    typeof value.headerRowNumber === "number" && Number.isSafeInteger(value.headerRowNumber) && value.headerRowNumber > 0 &&
    Array.isArray(value.headers) && value.headers.length > 0 && value.headers.every((header) => typeof header === "string" && header.length > 0);
}

function isImportSnapshotBinding(value: unknown): value is ImportSnapshotBinding {
  return isRecord(value) &&
    typeof value.snapshotId === "string" && value.snapshotId.length > 0 &&
    typeof value.version === "number" && Number.isSafeInteger(value.version) && value.version > 0 &&
    typeof value.sourceShapeHash === "string" && /^sha256:[0-9a-f]{64}$/.test(value.sourceShapeHash);
}

function isMappingProposalResponse(value: unknown): value is MappingProfileProposalResponse {
  if (!isRecord(value) || typeof value.proposalId !== "string" || !Array.isArray(value.mappingRows) || !isRecord(value.sourceProductIdentity)) return false;
  if (
    typeof value.sourceProductIdentity.sourceHeader !== "string" || value.sourceProductIdentity.sourceHeader.length === 0 ||
    !((value.sourceProductIdentity.recommendedSourceHeader === null) || typeof value.sourceProductIdentity.recommendedSourceHeader === "string") ||
    typeof value.sourceProductIdentity.recommendation !== "string" ||
    typeof value.sourceProductIdentity.explanation !== "string" ||
    typeof value.sourceProductIdentity.example !== "string"
  ) return false;
  return value.mappingRows.every((row) => isRecord(row) &&
    typeof row.sourceHeader === "string" &&
    Array.isArray(row.examples) && row.examples.every((example) => typeof example === "string") &&
    typeof row.valueShape === "string" &&
    typeof row.populatedCount === "number" && Number.isSafeInteger(row.populatedCount) && row.populatedCount >= 0 &&
    typeof row.uniqueCount === "number" && Number.isSafeInteger(row.uniqueCount) && row.uniqueCount >= 0 &&
    (row.suggestedField === null || typeof row.suggestedField === "string") &&
    typeof row.confidence === "number" && Number.isFinite(row.confidence) &&
    typeof row.explanation === "string" &&
    (row.providerSuggestedField === null || typeof row.providerSuggestedField === "string") &&
    (row.providerExplanation === null || typeof row.providerExplanation === "string") &&
    (row.providerConfidence === null || (typeof row.providerConfidence === "number" && Number.isFinite(row.providerConfidence))) &&
    typeof row.needsReview === "boolean" &&
    typeof row.canIgnore === "boolean");
}

function proposalMatchesSample(proposal: ProposalRecord, sample: ParsedProposalInput): boolean {
  return sameImportSnapshotBinding(proposal.importSnapshot ?? null, sample.importSnapshot) &&
    proposal.sourceShape.sheetName === sample.sheetName &&
    proposal.sourceShape.headerRowNumber === sample.headerRowNumber &&
    sameHeaders(proposal.sourceShape.headers, sample.headers) &&
    proposal.response.sourceProductIdentity.sourceHeader === sample.sourceProductIdentity;
}

function sameHeaders(left: readonly string[], right: readonly string[]): boolean {
  return left.length === right.length && left.every((header, index) =>
    sourceHeaderIdentity(header) === sourceHeaderIdentity(right[index] ?? ""));
}

function profileMatchesSample(profile: ConfirmedMappingProfile, sample: ParsedProposalInput): boolean {
  if (sample.importSnapshot !== null && !sameImportSnapshotBinding(profile.importSnapshot ?? null, sample.importSnapshot)) return false;
  if (profile.sourceShape.sheetName !== sample.sheetName || profile.sourceShape.headerRowNumber !== sample.headerRowNumber) return false;
  if (sourceHeaderIdentity(profile.sourceProductIdentity.sourceHeader) !== sourceHeaderIdentity(sample.sourceProductIdentity)) return false;
  const relevantSavedHeaders = [...new Set([
    profile.sourceProductIdentity.sourceHeader,
    ...profile.mappings.filter((mapping) => !mapping.ignored && mapping.targetField !== null).map((mapping) => mapping.sourceHeader),
  ])];
  const binding = bindCurrentSourceColumns(profile.sourceShape.headers, relevantSavedHeaders, sample.headers);
  if (!binding.ok) return false;

  const rows = sample.rows.map((row) => ({
    values: binding.profileColumnIndexes.map((index) => index < 0 ? "" : row[index] ?? ""),
  }));
  return !hasStrongCommerceTypeDrift(profile, rows) && !hasStrongIdentityDrift(profile, rows);
}

function sameImportSnapshotBinding(
  left: ImportSnapshotBinding | null,
  right: ImportSnapshotBinding | null,
): boolean {
  if (left === null || right === null) return left === right;
  return left.snapshotId === right.snapshotId &&
    left.version === right.version &&
    left.sourceShapeHash === right.sourceShapeHash;
}

function parseConfirmationInput(
  input: MappingProfileConfirmationRequest,
  proposal: ProposalRecord,
): ParsedConfirmationInput | null {
  const sourceProductIdentity = proposal.response.sourceProductIdentity.sourceHeader;
  if (!proposal.headers.includes(sourceProductIdentity)) return null;
  if (!Array.isArray(input.mappings) || input.mappings.length !== proposal.headers.length) return null;

  const allowedTargets = new Set<string>(ALLOWED_TARGET_SCHEMA);
  const sourceDecisions = new Map<string, MappingTargetField | null>();
  const usedTargets = new Set<MappingTargetField>();

  for (const rawDecision of input.mappings) {
    if (!isRecord(rawDecision) || typeof rawDecision.sourceHeader !== "string") return null;
    if (!proposal.headers.includes(rawDecision.sourceHeader) || sourceDecisions.has(rawDecision.sourceHeader)) return null;
    if (rawDecision.targetField !== null &&
      (typeof rawDecision.targetField !== "string" || !allowedTargets.has(rawDecision.targetField))) return null;
    const targetField = rawDecision.targetField as MappingTargetField | null;
    if (targetField !== null && usedTargets.has(targetField)) return null;
    sourceDecisions.set(rawDecision.sourceHeader, targetField);
    if (targetField !== null) usedTargets.add(targetField);
  }

  if (sourceDecisions.size !== proposal.headers.length) return null;
  const mappings = proposal.headers.map((sourceHeader) => {
    const targetField = sourceDecisions.get(sourceHeader);
    if (targetField === undefined) throw new Error("confirmed mapping lost source decision");
    return {
      sourceHeader,
      targetField,
      ignored: targetField === null && sourceHeader !== sourceProductIdentity,
    } satisfies ConfirmedMapping;
  });
  return {
    sourceProductIdentity,
    mappings,
  };
}

function confirmationMatchesProfile(
  confirmation: ParsedConfirmationInput,
  profile: ConfirmedMappingProfile,
): boolean {
  if (confirmation.sourceProductIdentity !== profile.sourceProductIdentity.sourceHeader) return false;
  if (confirmation.mappings.length !== profile.mappings.length) return false;
  return confirmation.mappings.every((mapping, index) => {
    const persisted = profile.mappings[index];
    return persisted?.sourceHeader === mapping.sourceHeader &&
      persisted.targetField === mapping.targetField &&
      persisted.ignored === mapping.ignored;
  });
}

function normalizeHeader(header: string): string {
  return sourceHeaderIdentity(header);
}

function duplicateNormalizedHeader(headers: readonly string[]): string | null {
  const seen = new Map<string, string>();
  for (const header of headers) {
    const normalized = normalizeHeader(header);
    const first = seen.get(normalized);
    if (first) return first;
    seen.set(normalized, header);
  }
  return null;
}

function columnEvidence(
  sourceHeader: string,
  columnIndex: number,
  rows: readonly (readonly string[])[],
): ColumnEvidence {
  const populated = rows
    .map((row) => row[columnIndex]?.trim() ?? "")
    .filter((value) => value.length > 0);
  const examples = [...new Set(populated)].slice(0, 3);
  return {
    sourceHeader,
    examples,
    populatedCount: populated.length,
    uniqueCount: new Set(populated).size,
    valueShape: classifyValueShape(populated),
  };
}

function classifyValueShape(values: readonly string[]): ValueShape {
  if (values.length === 0) return "empty";
  if (values.every((value) => /^\d{8,14}$/.test(value))) return "barcode-like";
  if (values.every((value) => /^[+-]?\d+$/.test(value))) return "integer-like";
  if (values.every((value) => /^[+-]?(?:\d+\.\d+|\d+)$/.test(value))) return "decimal-like";
  if (values.every((value) => /[A-Za-z]/.test(value))) return "text";
  return "mixed";
}

function deterministicMapping(evidence: ColumnEvidence): DeterministicMapping {
  const normalized = normalizeHeader(evidence.sourceHeader);
  const targetField = HEADER_ALIASES.get(normalized) ?? null;

  if (normalized === "rate") {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0,
      explanation: "RATE is ambiguous; choose what this column means after reviewing its examples.",
    };
  }

  if (!targetField) {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0,
      explanation: "No safe automatic meaning was found for this column. You can map it or ignore it.",
    };
  }

  if (NUMERIC_TARGETS.has(targetField) && !isNumericShape(evidence.valueShape)) {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0.35,
      explanation: "The header suggests a numeric field, but the sample values do not consistently look numeric.",
    };
  }

  if (targetField === "barcode" && evidence.valueShape !== "barcode-like") {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0.35,
      explanation: "The header suggests a barcode, but the sample values do not consistently look barcode-like.",
    };
  }

  return {
    sourceHeader: evidence.sourceHeader,
    targetField,
    confidence: 0.98,
    explanation: mappingExplanation(targetField, evidence),
  };
}

function mappingExplanation(targetField: MappingTargetField, evidence: ColumnEvidence): string {
  const evidenceText = `${evidence.populatedCount} populated sample value${evidence.populatedCount === 1 ? "" : "s"} look ${evidence.valueShape}`;
  switch (targetField) {
    case "item_code": return `The header matches an item code and ${evidenceText}.`;
    case "display_name": return `The header matches a product name and ${evidenceText}.`;
    case "selling_price_paise": return `The header matches the selling price and ${evidenceText}.`;
    case "mrp_paise": return `The header matches MRP and ${evidenceText}.`;
    case "stock_quantity": return `The header matches current stock and ${evidenceText}.`;
    case "category": return `The header matches a source category and ${evidenceText}.`;
    case "barcode": return `The header matches a barcode and ${evidenceText}.`;
    default: return `The header and sample values support ${targetField.replaceAll("_", " ")}.`;
  }
}

function isNumericShape(shape: ValueShape): boolean {
  return shape === "integer-like" || shape === "decimal-like";
}

function representativeRows(
  headers: readonly string[],
  rows: readonly (readonly string[])[],
): readonly Readonly<Record<string, string>>[] {
  return rows.slice(0, 5).map((row) => Object.fromEntries(
    headers.map((header, columnIndex) => [header, row[columnIndex] ?? ""]),
  ));
}

async function reviewWithGemini(providerInput: Readonly<Record<string, unknown>>): Promise<readonly ProviderMapping[]> {
  const apiKey = process.env.GEMINI_API_KEY?.trim();
  const model = process.env.GEMINI_MODEL?.trim();
  if (!apiKey || !model) {
    throw new MappingProviderError(
      503,
      "mapping.provider_unconfigured",
      "AI-assisted mapping review is not configured.",
    );
  }

  const response = await fetch(
    `https://generativelanguage.googleapis.com/v1beta/models/${encodeURIComponent(model)}:generateContent`,
    {
      method: "POST",
      headers: {
        "content-type": "application/json",
        "x-goog-api-key": apiKey,
      },
      body: JSON.stringify({
        systemInstruction: {
          parts: [{
            text: "Independently review the deterministic supermarket inventory column mapping. Return JSON with mappings [{sourceHeader,targetField,confidence,explanation}] and uncertainties. Use only the supplied allowed target schema. Do not invent source columns.",
          }],
        },
        contents: [{
          role: "user",
          parts: [{ text: JSON.stringify(providerInput) }],
        }],
        generationConfig: {
          responseMimeType: "application/json",
          responseSchema: mappingProviderResponseSchema(providerInput),
        },
      }),
    },
  );

  if (!response.ok) {
    throw new MappingProviderError(
      502,
      "mapping.provider_failed",
      "AI-assisted mapping review did not complete.",
    );
  }

  const responseBody = await response.json() as unknown;
  const text = geminiText(responseBody);
  if (!text) {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review returned an invalid response.",
    );
  }

  return parseProviderMappings(text, providerInput);
}

function geminiText(input: unknown): string | null {
  if (!isRecord(input) || !Array.isArray(input.candidates)) return null;
  const candidate = input.candidates[0];
  if (!isRecord(candidate) || !isRecord(candidate.content) || !Array.isArray(candidate.content.parts)) return null;
  const part = candidate.content.parts[0];
  return isRecord(part) && typeof part.text === "string" ? part.text : null;
}

function parseProviderMappings(text: string, providerInput: Readonly<Record<string, unknown>>): readonly ProviderMapping[] {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text) as unknown;
  } catch {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review returned invalid JSON.",
    );
  }
  if (
    !isRecord(parsed) ||
    Object.keys(parsed).sort().join("\u0000") !== ["mappings", "uncertainties"].sort().join("\u0000") ||
    !Array.isArray(parsed.mappings) ||
    !Array.isArray(parsed.uncertainties) ||
    !parsed.uncertainties.every((value) => typeof value === "string")
  ) {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review returned an invalid mapping list.",
    );
  }

  const headers = Array.isArray(providerInput.headers)
    ? new Set(providerInput.headers.filter((value): value is string => typeof value === "string"))
    : new Set<string>();
  const allowedTargets = new Set<string>(ALLOWED_TARGET_SCHEMA);
  const seen = new Set<string>();
  const result: ProviderMapping[] = [];

  for (const rawMapping of parsed.mappings) {
    if (!isRecord(rawMapping) ||
      Object.keys(rawMapping).sort().join("\u0000") !== ["sourceHeader", "targetField", "confidence", "explanation"].sort().join("\u0000") ||
      typeof rawMapping.sourceHeader !== "string" ||
      !headers.has(rawMapping.sourceHeader) ||
      seen.has(rawMapping.sourceHeader) ||
      (rawMapping.targetField !== null &&
        (typeof rawMapping.targetField !== "string" || !allowedTargets.has(rawMapping.targetField))) ||
      typeof rawMapping.confidence !== "number" ||
      !Number.isFinite(rawMapping.confidence) ||
      rawMapping.confidence < 0 ||
      rawMapping.confidence > 1 ||
      typeof rawMapping.explanation !== "string" ||
      rawMapping.explanation.trim().length === 0) {
      throw new MappingProviderError(
        502,
        "mapping.provider_invalid_response",
        "AI-assisted mapping review returned an unsupported mapping.",
      );
    }
    seen.add(rawMapping.sourceHeader);
    result.push({
      sourceHeader: rawMapping.sourceHeader,
      targetField: rawMapping.targetField as MappingTargetField | null,
      confidence: rawMapping.confidence,
      explanation: rawMapping.explanation.trim(),
    });
  }

  if (seen.size !== headers.size) {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review did not account for every source column.",
    );
  }
  return result;
}

function mappingProviderResponseSchema(providerInput: Readonly<Record<string, unknown>>): Readonly<Record<string, unknown>> {
  const headers = Array.isArray(providerInput.headers)
    ? providerInput.headers.filter((value): value is string => typeof value === "string")
    : [];
  return {
    type: "OBJECT",
    required: ["mappings", "uncertainties"],
    properties: {
      mappings: {
        type: "ARRAY",
        minItems: headers.length,
        maxItems: headers.length,
        items: {
          type: "OBJECT",
          required: ["sourceHeader", "targetField", "confidence", "explanation"],
          properties: {
            sourceHeader: { type: "STRING", enum: headers },
            targetField: { type: "STRING", enum: ALLOWED_TARGET_SCHEMA, nullable: true },
            confidence: { type: "NUMBER", minimum: 0, maximum: 1 },
            explanation: { type: "STRING" },
          },
        },
      },
      uncertainties: {
        type: "ARRAY",
        items: { type: "STRING" },
      },
    },
  };
}

function providerProblem(error: unknown): Readonly<{ statusCode: 502 | 503; code: string; title: string }> {
  if (error instanceof MappingProviderError) {
    return { statusCode: error.statusCode, code: error.code, title: error.message };
  }
  return {
    statusCode: 502,
    code: "mapping.provider_failed",
    title: "AI-assisted mapping review did not complete.",
  };
}

class MappingProviderError extends Error {
  constructor(
    readonly statusCode: 502 | 503,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function parsePositiveInteger(value: string | undefined): number | null {
  if (typeof value !== "string" || !/^[1-9][0-9]*$/.test(value)) return null;
  const parsed = Number(value);
  return Number.isSafeInteger(parsed) ? parsed : null;
}
