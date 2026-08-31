import { createHash, randomUUID } from "node:crypto";
import type { FastifyInstance, FastifyReply } from "fastify";
import type {
  CatalogProductRecord,
  CatalogState,
  OperatorProductImageAcceptanceReceipt,
  OperatorProductImageProvenance,
  ProductImageContentType,
} from "./catalog-state.js";

const MAX_OPERATOR_IMAGE_BYTES = 10 * 1024 * 1024;
const MAX_OPERATOR_IMAGE_JSON_BYTES = Math.ceil(MAX_OPERATOR_IMAGE_BYTES * 4 / 3) + 64 * 1024;
const MAX_OPERATOR_IMAGE_FILENAME_LENGTH = 255;
const MAX_PENDING_IMAGE_PROPOSALS = 32;
const MAX_PENDING_IMAGE_PROPOSAL_BYTES = 64 * 1024 * 1024;
const ALLOWED_CONTENT_TYPES = new Set(["image/jpeg", "image/png", "image/webp"]);

export const PRODUCT_IMAGE_PROCESSING_POLICY = {
  version: "v5-002-image-cleanup-v1",
  allowedEdits: [
    "crop_or_straighten",
    "isolate_product",
    "remove_shelf_clutter",
    "correct_lighting_or_contrast",
    "improve_framing_or_resolution",
    "replace_or_add_neutral_or_category_background",
    "add_non_deceptive_shadows_or_reflections",
  ],
  prohibitedEdits: [
    "redesign_packaging",
    "change_logo_or_brand_marks",
    "change_printed_text",
    "change_flavor_size_quantity_or_container",
    "add_claims_or_certifications",
    "fabricate_branded_packshot",
  ],
} as const;

export type ProductImageProcessorInput = Readonly<{
  product: Readonly<{
    productId: string;
    listingId: string;
    displayName: string;
    sourceProductIdentity: string;
  }>;
  original: Readonly<{
    filename: string;
    contentType: "image/jpeg" | "image/png" | "image/webp";
    bytes: Uint8Array;
    sha256: string;
  }>;
  policy: typeof PRODUCT_IMAGE_PROCESSING_POLICY;
}>;

export type ProductImageProcessorResult = Readonly<{
  processedBytes: Uint8Array;
  processedContentType: ProductImageContentType;
}>;

export type ProductImageProcessor = (
  input: ProductImageProcessorInput,
) => ProductImageProcessorResult | Promise<ProductImageProcessorResult>;

const GEMINI_IMAGE_CLEANUP_PROMPT = [
  "Clean up this genuine supermarket product photo for a customer catalog.",
  "Preserve the exact product being sold. Never change the package shape, logo or brand marks, printed text, flavor, size, quantity, container, claims, certifications, or any other product identity fact.",
  "Allowed edits only: crop or straighten; isolate the genuine product; remove shelf clutter; correct lighting or contrast; improve framing or resolution; replace or add a neutral or category-appropriate background; add only non-deceptive shadows or reflections.",
  "Do not invent, redesign, reconstruct, or fabricate packaging or a branded packshot. Do not add missing labels, claims, badges, ingredients, certifications, or marketing copy.",
  "If a requested presentation cleanup cannot be done while preserving every visible product identity fact, return the original photo faithfully instead.",
  "Output exactly one image and no explanatory text.",
].join(" ");

export function createGeminiProductImageProcessor(options: Readonly<{
  apiKey: string;
  model: string;
  fetch?: typeof globalThis.fetch;
}>): ProductImageProcessor {
  const apiKey = options.apiKey.trim();
  const model = options.model.trim();
  if (!apiKey || !model) throw new Error("gemini image processor requires an API key and model");
  const fetchImpl = options.fetch ?? globalThis.fetch;

  return async (input) => {
    const response = await fetchImpl(
      `https://generativelanguage.googleapis.com/v1beta/models/${encodeURIComponent(model)}:generateContent`,
      {
        method: "POST",
        headers: {
          "content-type": "application/json",
          "x-goog-api-key": apiKey,
        },
        body: JSON.stringify({
          contents: [{
            parts: [
              { text: GEMINI_IMAGE_CLEANUP_PROMPT },
              {
                inlineData: {
                  mimeType: input.original.contentType,
                  data: Buffer.from(input.original.bytes).toString("base64"),
                },
              },
            ],
          }],
          generationConfig: { responseModalities: ["IMAGE"] },
        }),
      },
    );
    if (!response.ok) throw new Error("gemini product image cleanup failed");
    const payload = await response.json() as unknown;
    const image = geminiImagePart(payload);
    if (!image) throw new Error("gemini product image cleanup returned no image");
    const bytes = Buffer.from(image.data, "base64");
    const contentType = image.mimeType as ProductImageContentType;
    if (
      bytes.length === 0 ||
      bytes.length > MAX_OPERATOR_IMAGE_BYTES * 2 ||
      !ALLOWED_CONTENT_TYPES.has(contentType) ||
      !matchesImageSignature(bytes, contentType)
    ) {
      throw new Error("gemini product image cleanup returned an invalid image");
    }
    return {
      processedBytes: new Uint8Array(bytes),
      processedContentType: contentType,
    };
  };
}

export function productImageProcessorFromEnvironment(): ProductImageProcessor | undefined {
  const apiKey = process.env.GEMINI_API_KEY?.trim();
  const model = process.env.GEMINI_IMAGE_MODEL?.trim();
  if (!apiKey || !model) return undefined;
  return createGeminiProductImageProcessor({ apiKey, model });
}

type ScopeParams = Readonly<{ storeId: string; outletId: string }>;
type ProposalParams = ScopeParams & Readonly<{ proposalId: string }>;
type ProductParams = ScopeParams & Readonly<{ productId: string }>;
type MediaParams = Readonly<{ filename: string }>;
type ProposalRequest = Readonly<{
  productId?: unknown;
  listingId?: unknown;
  originalFilename?: unknown;
  contentType?: unknown;
  imageBase64?: unknown;
}>;

export type ProductImageProposalRecord = Readonly<{
  proposalId: string;
  storeId: string;
  outletId: string;
  publicationKey: string;
  productId: string;
  listingId: string;
  displayName: string;
  original: Readonly<{
    ref: string;
    sha256: string;
    filename: string;
    contentType: ProductImageContentType;
    bytes: Uint8Array;
  }>;
  processed: Readonly<{
    ref: string;
    sha256: string;
    contentType: ProductImageContentType;
    bytes: Uint8Array;
  }>;
}>;

type ProductImageAcceptedResponse = Readonly<{
  state: "accepted";
  productId: string;
  listingId: string;
  image: Readonly<{
    source: "operator_photo";
    ref: string;
    provenance: Readonly<{
      original: ReturnType<typeof publicOriginal>;
      processed: OperatorProductImageProvenance["processed"];
    }>;
  }>;
}>;

type ProductImageAcceptanceOutcome =
  | Readonly<{ state: "accepted"; response: ProductImageAcceptedResponse }>
  | Readonly<{ state: "product_not_found" }>
  | Readonly<{ state: "catalog_changed" }>
  | Readonly<{ state: "higher_precedence_image" }>;

type ProductImageAcceptanceInFlight = Readonly<{
  storeId: string;
  outletId: string;
  outcome: Promise<ProductImageAcceptanceOutcome>;
}>;

export function registerProductImageryRoutes(
  app: FastifyInstance,
  catalogState: CatalogState,
  processor?: ProductImageProcessor,
): void {
  const proposals = new Map<string, ProductImageProposalRecord>();
  const pendingProposalBytesByScope = new Map<string, number>();
  let pendingProposalBytesTotal = 0;
  const acceptanceInFlight = new Map<string, ProductImageAcceptanceInFlight>();
  const processImage: ProductImageProcessor = processor ?? ((input) => ({
    processedBytes: new Uint8Array(input.original.bytes),
    processedContentType: input.original.contentType,
  }));

  app.get<{ Params: MediaParams }>(
    "/media/product-images/:filename",
    async (request, reply) => {
      const match = request.params.filename.match(/^([a-f0-9]{64})\.(?:jpg|png|webp)$/);
      if (!match || !catalogState.readPublicProductImage) return reply.code(404).send();
      const asset = await catalogState.readPublicProductImage(match[1]!);
      if (!asset) return reply.code(404).send();
      return reply
        .header("content-type", asset.contentType)
        .header("cache-control", "public, max-age=31536000, immutable")
        .send(Buffer.from(asset.bytes));
    },
  );

  app.get<{ Params: ScopeParams }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/product-images",
    async (request, reply) => {
      const scope = await catalogState.readScope(request.params.storeId, request.params.outletId);
      if (!scope) {
        return reply.code(404).send({
          code: "product_image.catalog_not_found",
          title: "No published catalogue exists for this store and outlet.",
        });
      }
      return reply.send({
        products: scope.products.map(operatorImageProduct),
      });
    },
  );

  app.get<{ Params: ProductParams }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/product-images/:productId/original",
    async (request, reply) => {
      if (!catalogState.readOperatorProductImageOriginal) return reply.code(404).send();
      const original = await catalogState.readOperatorProductImageOriginal(
        request.params.storeId,
        request.params.outletId,
        request.params.productId,
      );
      if (!original) {
        return reply.code(404).send({
          code: "product_image.original_not_found",
          title: "No accepted original operator photo exists for this product.",
        });
      }
      return reply
        .header("content-type", original.contentType)
        .header("cache-control", "private, no-store")
        .header("content-disposition", `inline; filename="${safeDispositionFilename(original.filename)}"`)
        .send(Buffer.from(original.bytes));
    },
  );

  app.post<{ Params: ScopeParams; Body: ProposalRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/product-image-proposals",
    { bodyLimit: MAX_OPERATOR_IMAGE_JSON_BYTES },
    async (request, reply) => {
      const body = parseProposalRequest(request.body);
      if (!body) {
        return reply.code(400).send({
          code: "product_image.invalid_photo",
          title: "Choose one genuine JPEG, PNG, or WebP product photo up to 10 MB.",
        });
      }

      const scope = await catalogState.readScope(request.params.storeId, request.params.outletId);
      if (!scope) {
        return reply.code(404).send({
          code: "product_image.catalog_not_found",
          title: "No published catalogue exists for this store and outlet.",
        });
      }
      const product = scope.products.find((candidate) => candidate.id === body.productId);
      const listing = product?.variants.find((candidate) => candidate.id === body.listingId);
      if (!product || !listing?.source) {
        return reply.code(404).send({
          code: "product_image.product_not_found",
          title: "The selected product is not part of this store catalogue.",
        });
      }
      if (product.images.length > 0) {
        return reply.code(409).send({
          code: "product_image.higher_precedence_present",
          title: "This product already has a higher-precedence accepted image.",
        });
      }
      let processed: ProductImageProcessorResult;
      try {
        processed = await processImage({
          product: {
            productId: product.id,
            listingId: listing.id,
            displayName: product.name,
            sourceProductIdentity: listing.source.sourceProductIdentity,
          },
          original: {
            filename: body.originalFilename,
            contentType: body.contentType,
            bytes: body.bytes,
            sha256: body.sha256,
          },
          policy: PRODUCT_IMAGE_PROCESSING_POLICY,
        });
      } catch {
        return reply.code(502).send({
          code: "product_image.processing_failed",
          title: "The photo could not be safely processed. Retake it or try again.",
        });
      }
      if (!validProcessorResult(processed)) {
        return reply.code(502).send({
          code: "product_image.processing_failed",
          title: "The image processor did not return a safe reviewable result.",
        });
      }

      const processedBytes = new Uint8Array(processed.processedBytes);
      const processedSha256 = createHash("sha256").update(processedBytes).digest("hex");
      const processedRef = `/media/product-images/${processedSha256}.${contentTypeExtension(processed.processedContentType)}`;

      const proposal: ProductImageProposalRecord = {
        proposalId: randomUUID(),
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        publicationKey: scope.publicationKey,
        productId: product.id,
        listingId: listing.id,
        displayName: product.name,
        original: {
          ref: `operator-photo-original:${body.sha256}`,
          sha256: body.sha256,
          filename: body.originalFilename,
          contentType: body.contentType,
          bytes: new Uint8Array(body.bytes),
        },
        processed: {
          ref: processedRef,
          sha256: processedSha256,
          contentType: processed.processedContentType,
          bytes: processedBytes,
        },
      };
      const proposalIdsToRemove = new Set<string>();
      let bytesToRemove = 0;
      for (const [proposalId, current] of proposals) {
        if (
          current.storeId === proposal.storeId &&
          current.outletId === proposal.outletId &&
          current.productId === proposal.productId
        ) {
          proposalIdsToRemove.add(proposalId);
          bytesToRemove += retainedProposalBytes(current);
        }
      }
      const proposalBytes = retainedProposalBytes(proposal);
      let projectedScopeCount = pendingProposalCount(proposal.storeId, proposal.outletId) - proposalIdsToRemove.size;
      let projectedScopeBytes = pendingProposalBytes(proposal.storeId, proposal.outletId) - bytesToRemove;
      while (
        projectedScopeCount >= MAX_PENDING_IMAGE_PROPOSALS ||
        projectedScopeBytes + proposalBytes > MAX_PENDING_IMAGE_PROPOSAL_BYTES
      ) {
        const oldestProposalId = oldestProposalIdInScope(
          proposal.storeId,
          proposal.outletId,
          proposalIdsToRemove,
        );
        if (!oldestProposalId) break;
        const oldestProposal = proposals.get(oldestProposalId)!;
        proposalIdsToRemove.add(oldestProposalId);
        const oldestProposalBytes = retainedProposalBytes(oldestProposal);
        bytesToRemove += oldestProposalBytes;
        projectedScopeCount -= 1;
        projectedScopeBytes -= oldestProposalBytes;
      }
      if (
        projectedScopeCount >= MAX_PENDING_IMAGE_PROPOSALS ||
        projectedScopeBytes + proposalBytes > MAX_PENDING_IMAGE_PROPOSAL_BYTES ||
        proposals.size - proposalIdsToRemove.size >= MAX_PENDING_IMAGE_PROPOSALS ||
        pendingProposalBytesTotal - bytesToRemove + proposalBytes > MAX_PENDING_IMAGE_PROPOSAL_BYTES
      ) {
        return reply.code(429).send({
          code: "product_image.review_capacity_reached",
          title: "Photo review capacity is temporarily full. Try again after another review finishes.",
        });
      }
      for (const proposalId of proposalIdsToRemove) removeProposal(proposalId);
      proposals.set(proposal.proposalId, proposal);
      const proposalScopeKey = scopeKey(proposal.storeId, proposal.outletId);
      pendingProposalBytesByScope.set(
        proposalScopeKey,
        pendingProposalBytes(proposal.storeId, proposal.outletId) + proposalBytes,
      );
      pendingProposalBytesTotal += proposalBytes;

      return reply.code(201).send({
        proposalId: proposal.proposalId,
        state: "ready_for_review",
        productId: proposal.productId,
        listingId: proposal.listingId,
        displayName: proposal.displayName,
        original: publicOriginal(proposal),
        processed: publicProcessed(proposal, true),
        policy: PRODUCT_IMAGE_PROCESSING_POLICY,
      });
    },
  );

  app.post<{ Params: ProposalParams; Body: Readonly<{ acceptProcessedImage?: unknown }> }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/product-image-proposals/:proposalId/accept",
    async (request, reply) => {
      if (request.body?.acceptProcessedImage !== true) {
        return reply.code(400).send({
          code: "product_image.explicit_acceptance_required",
          title: "Review the processed photo before accepting it for customers.",
        });
      }
      const inFlightBeforeReplay = acceptanceInFlight.get(request.params.proposalId);
      if (inFlightBeforeReplay) {
        if (
          inFlightBeforeReplay.storeId !== request.params.storeId ||
          inFlightBeforeReplay.outletId !== request.params.outletId
        ) {
          return reply.code(404).send({
            code: "product_image.proposal_not_found",
            title: "The processed photo proposal is no longer available.",
          });
        }
        return sendAcceptanceOutcome(reply, await inFlightBeforeReplay.outcome);
      }
      const durableReplay = await catalogState.readOperatorProductImageAcceptance?.(
        request.params.storeId,
        request.params.outletId,
        request.params.proposalId,
      );
      if (durableReplay) {
        return reply.send(acceptedResponse(durableReplay));
      }
      const inFlightAfterReplay = acceptanceInFlight.get(request.params.proposalId);
      if (inFlightAfterReplay) {
        if (
          inFlightAfterReplay.storeId !== request.params.storeId ||
          inFlightAfterReplay.outletId !== request.params.outletId
        ) {
          return reply.code(404).send({
            code: "product_image.proposal_not_found",
            title: "The processed photo proposal is no longer available.",
          });
        }
        return sendAcceptanceOutcome(reply, await inFlightAfterReplay.outcome);
      }
      const proposal = proposals.get(request.params.proposalId);
      if (!proposal || proposal.storeId !== request.params.storeId || proposal.outletId !== request.params.outletId) {
        const replayAfterRace = await catalogState.readOperatorProductImageAcceptance?.(
          request.params.storeId,
          request.params.outletId,
          request.params.proposalId,
        );
        if (replayAfterRace) {
          return reply.send(acceptedResponse(replayAfterRace));
        }
        return reply.code(404).send({
          code: "product_image.proposal_not_found",
          title: "The processed photo proposal is no longer available.",
        });
      }
      if (!catalogState.acceptOperatorProductImage) {
        return reply.code(503).send({
          code: "product_image.persistence_unavailable",
          title: "Product image persistence is unavailable.",
        });
      }
      const outcome = performAcceptance(proposal);
      acceptanceInFlight.set(proposal.proposalId, {
        storeId: proposal.storeId,
        outletId: proposal.outletId,
        outcome,
      });
      try {
        return sendAcceptanceOutcome(reply, await outcome);
      } finally {
        if (acceptanceInFlight.get(proposal.proposalId)?.outcome === outcome) {
          acceptanceInFlight.delete(proposal.proposalId);
        }
      }
    },
  );

  async function performAcceptance(proposal: ProductImageProposalRecord): Promise<ProductImageAcceptanceOutcome> {
    const provenance: OperatorProductImageProvenance = {
      source: "operator_photo",
      original: publicOriginal(proposal),
      processed: {
        ref: proposal.processed.ref,
        contentType: proposal.processed.contentType,
        policyVersion: PRODUCT_IMAGE_PROCESSING_POLICY.version,
      },
    };
    const accepted = await catalogState.acceptOperatorProductImage!(
      proposal.storeId,
      proposal.outletId,
      {
        proposalId: proposal.proposalId,
        expectedPublicationKey: proposal.publicationKey,
        productId: proposal.productId,
        processedRef: proposal.processed.ref,
        provenance,
        asset: {
          productId: proposal.productId,
          listingId: proposal.listingId,
          original: {
            sha256: proposal.original.sha256,
            filename: proposal.original.filename,
            contentType: proposal.original.contentType,
            bytes: proposal.original.bytes,
          },
          processed: {
            sha256: proposal.processed.sha256,
            contentType: proposal.processed.contentType,
            bytes: proposal.processed.bytes,
          },
        },
      },
    );
    if (accepted.state === "not_found") {
      removeProposal(proposal.proposalId);
      return { state: "product_not_found" };
    }
    if (accepted.state === "catalog_changed") {
      removeProposal(proposal.proposalId);
      return { state: "catalog_changed" };
    }
    if (accepted.state === "higher_precedence_image") {
      removeProposal(proposal.proposalId);
      return { state: "higher_precedence_image" };
    }
    removeProposal(proposal.proposalId);
    return { state: "accepted", response: acceptedResponse(accepted.receipt) };
  }

  function removeProposal(proposalId: string): void {
    const proposal = proposals.get(proposalId);
    if (!proposal) return;
    proposals.delete(proposalId);
    const proposalScopeKey = scopeKey(proposal.storeId, proposal.outletId);
    const remainingBytes = Math.max(
      0,
      pendingProposalBytes(proposal.storeId, proposal.outletId) - retainedProposalBytes(proposal),
    );
    if (remainingBytes === 0) pendingProposalBytesByScope.delete(proposalScopeKey);
    else pendingProposalBytesByScope.set(proposalScopeKey, remainingBytes);
    pendingProposalBytesTotal = Math.max(0, pendingProposalBytesTotal - retainedProposalBytes(proposal));
  }

  function pendingProposalBytes(storeId: string, outletId: string): number {
    return pendingProposalBytesByScope.get(scopeKey(storeId, outletId)) ?? 0;
  }

  function pendingProposalCount(storeId: string, outletId: string): number {
    let count = 0;
    for (const proposal of proposals.values()) {
      if (proposal.storeId === storeId && proposal.outletId === outletId) count += 1;
    }
    return count;
  }

  function oldestProposalIdInScope(
    storeId: string,
    outletId: string,
    excludedProposalIds: ReadonlySet<string> = new Set(),
  ): string | undefined {
    for (const [proposalId, proposal] of proposals) {
      if (
        proposal.storeId === storeId &&
        proposal.outletId === outletId &&
        !excludedProposalIds.has(proposalId)
      ) return proposalId;
    }
    return undefined;
  }

}

function acceptedResponse(receipt: OperatorProductImageAcceptanceReceipt): ProductImageAcceptedResponse {
  return {
    state: "accepted",
    productId: receipt.productId,
    listingId: receipt.listingId,
    image: {
      source: "operator_photo",
      ref: receipt.processedRef,
      provenance: {
        original: receipt.provenance.original,
        processed: receipt.provenance.processed,
      },
    },
  };
}

function sendAcceptanceOutcome(reply: FastifyReply, outcome: ProductImageAcceptanceOutcome) {
  if (outcome.state === "accepted") return reply.send(outcome.response);
  if (outcome.state === "product_not_found") {
    return reply.code(404).send({
      code: "product_image.product_not_found",
      title: "The selected product is no longer part of this store catalogue.",
    });
  }
  if (outcome.state === "catalog_changed") {
    return reply.code(409).send({
      code: "product_image.catalog_changed",
      title: "The catalogue changed while this photo was being reviewed. Retake or stage it again.",
    });
  }
  return reply.code(409).send({
    code: "product_image.higher_precedence_present",
    title: "A higher-precedence accepted image now exists for this product.",
  });
}

function scopeKey(storeId: string, outletId: string): string {
  return JSON.stringify([storeId, outletId]);
}

function retainedProposalBytes(proposal: ProductImageProposalRecord): number {
  return proposal.original.bytes.length + proposal.processed.bytes.length;
}

function publicOriginal(proposal: ProductImageProposalRecord) {
  return {
    ref: proposal.original.ref,
    sha256: proposal.original.sha256,
    filename: proposal.original.filename,
    contentType: proposal.original.contentType,
  };
}

function publicProcessed(proposal: ProductImageProposalRecord, includePreview: boolean) {
  return {
    ref: proposal.processed.ref,
    sha256: `sha256:${proposal.processed.sha256}`,
    contentType: proposal.processed.contentType,
    ...(includePreview
      ? { previewDataUrl: `data:${proposal.processed.contentType};base64,${Buffer.from(proposal.processed.bytes).toString("base64")}` }
      : {}),
  };
}

function operatorImageProduct(product: CatalogProductRecord) {
  const listing = product.variants[0];
  const operatorProvenance = product.imageProvenance?.source === "operator_photo"
    ? product.imageProvenance
    : undefined;
  const ref = product.images[0] ?? null;
  return {
    productId: product.id,
    listingId: listing?.id ?? null,
    sourceProductIdentity: listing?.source?.sourceProductIdentity ?? null,
    displayName: product.name,
    brand: product.brand ?? null,
    variantLabel: listing?.label ?? null,
    image: operatorProvenance
      ? {
          source: "operator_photo",
          ref,
          provenance: {
            original: operatorProvenance.original,
            processed: operatorProvenance.processed,
          },
        }
      : ref
        ? { source: "canonical_or_off", ref, provenance: null }
        : { source: "placeholder", ref: null, provenance: null },
  };
}

function parseProposalRequest(input: ProposalRequest | undefined): Readonly<{
  productId: string;
  listingId: string;
  originalFilename: string;
  contentType: "image/jpeg" | "image/png" | "image/webp";
  bytes: Uint8Array;
  sha256: string;
}> | null {
  if (!input || typeof input.productId !== "string" || typeof input.listingId !== "string") return null;
  if (
    typeof input.originalFilename !== "string" ||
    input.originalFilename.trim() === "" ||
    input.originalFilename.trim().length > MAX_OPERATOR_IMAGE_FILENAME_LENGTH
  ) return null;
  if (typeof input.contentType !== "string" || !ALLOWED_CONTENT_TYPES.has(input.contentType)) return null;
  if (typeof input.imageBase64 !== "string" || input.imageBase64.length === 0) return null;

  let bytes: Uint8Array;
  try {
    const decoded = Buffer.from(input.imageBase64, "base64");
    if (decoded.length === 0 || decoded.length > MAX_OPERATOR_IMAGE_BYTES) return null;
    if (decoded.toString("base64").replace(/=+$/, "") !== input.imageBase64.replace(/=+$/, "")) return null;
    bytes = new Uint8Array(decoded);
  } catch {
    return null;
  }
  const contentType = input.contentType as "image/jpeg" | "image/png" | "image/webp";
  if (!matchesImageSignature(bytes, contentType)) return null;
  const sha256 = `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
  return {
    productId: input.productId,
    listingId: input.listingId,
    originalFilename: input.originalFilename.trim(),
    contentType,
    bytes,
    sha256,
  };
}

function matchesImageSignature(bytes: Uint8Array, contentType: string): boolean {
  if (contentType === "image/jpeg") {
    return bytes.length >= 4 && bytes[0] === 0xff && bytes[1] === 0xd8 && bytes.at(-2) === 0xff && bytes.at(-1) === 0xd9;
  }
  if (contentType === "image/png") {
    return bytes.length >= 8 && [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a].every((value, index) => bytes[index] === value);
  }
  return bytes.length >= 12 &&
    Buffer.from(bytes.subarray(0, 4)).toString("ascii") === "RIFF" &&
    Buffer.from(bytes.subarray(8, 12)).toString("ascii") === "WEBP";
}

function validProcessorResult(result: ProductImageProcessorResult): boolean {
  return result.processedBytes instanceof Uint8Array &&
    result.processedBytes.length > 0 &&
    result.processedBytes.length <= MAX_OPERATOR_IMAGE_BYTES * 2 &&
    ALLOWED_CONTENT_TYPES.has(result.processedContentType) &&
    matchesImageSignature(result.processedBytes, result.processedContentType);
}

function geminiImagePart(input: unknown): { mimeType: string; data: string } | null {
  if (!isRecord(input) || !Array.isArray(input.candidates)) return null;
  for (const candidate of input.candidates) {
    if (!isRecord(candidate) || !isRecord(candidate.content) || !Array.isArray(candidate.content.parts)) continue;
    for (const part of candidate.content.parts) {
      if (!isRecord(part) || !isRecord(part.inlineData)) continue;
      const mimeType = part.inlineData.mimeType;
      const data = part.inlineData.data;
      if (typeof mimeType === "string" && typeof data === "string" && data.length > 0) {
        return { mimeType, data };
      }
    }
  }
  return null;
}

function contentTypeExtension(contentType: ProductImageContentType): "jpg" | "png" | "webp" {
  if (contentType === "image/jpeg") return "jpg";
  if (contentType === "image/png") return "png";
  return "webp";
}

function safeDispositionFilename(filename: string): string {
  const safe = filename.replace(/["\\\r\n]/g, "_").slice(0, 120);
  return safe || "product-photo";
}

function isRecord(input: unknown): input is Record<string, any> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
