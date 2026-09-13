import assert from "node:assert/strict";
import test from "node:test";
import postgres from "postgres";
import {
  buildApp,
  createPostgresCatalogState,
  type CatalogState,
  type SourceSkuPreviewBackend,
} from "./app.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const HEADERS = ["ITEMCODE", "ITEMNAME", "SELLINGPRICE", "STOCK", "NOTES"] as const;
const TARGETS = ["item_code", "display_name", "selling_price_paise", "stock_quantity", null] as const;

test("owner import setup survives API recreation, remains scoped, and reuses a matching Mapping Profile without Gemini", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const token = `${process.pid}-${Date.now()}`;
  const scope = { storeId: `t15-store-${token}`, outletId: `t15-outlet-${token}` };
  const otherScope = { storeId: `t15-other-store-${token}`, outletId: `t15-other-outlet-${token}` };
  const operator = operatorScope(scope);
  const otherOperator = operatorScope(otherScope);
  const backend = stagedBackend(scope, new Map([
    ["parse-first", { version: 1, rows: [["SKU-1", "Cola 750ml", "42", "14", "promo"]] }],
    ["parse-recurring", { version: 2, rows: [["SKU-1", "Cola 750ml", "43", "12", "changed note"]] }],
    ["parse-enrich-concurrent", { version: 3, rows: [["SKU-2", "Orange Soda 1L", "60", "9", ""]] }],
    ["parse-attention", { version: 4, rows: [
      ["SKU-A1", "ATTENTION Cola 750ml", "44", "8", ""],
      ["SKU-A2", "ATTENTION Orange 1L", "61", "7", ""],
    ] }],
  ]));
  const firstApp = buildTestApp(backend);
  let firstClosed = false;
  let secondApp: ReturnType<typeof buildApp> | null = null;
  let thirdApp: ReturnType<typeof buildApp> | null = null;

  try {
    const proposal = await firstApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-first",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [["SKU-1", "Cola 750ml", "42", "14", "promo"]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(proposal.statusCode, 201, proposal.body);
    const proposalId = proposal.json().proposalId as string;
    assert.equal(provider.mappingCalls, 1);

    await firstApp.close();
    firstClosed = true;

    secondApp = buildTestApp(backend);
    const crossScopeConfirmation = await secondApp.inject({
      method: "POST",
      url: `${otherOperator}/mapping-profiles`,
      payload: confirmation(proposalId),
    });
    assert.equal(crossScopeConfirmation.statusCode, 404, crossScopeConfirmation.body);

    const confirmed = await secondApp.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(proposalId),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    const confirmationRetryApp = buildTestApp(backend);
    try {
      const retriedConfirmation = await confirmationRetryApp.inject({
        method: "POST",
        url: `${operator}/mapping-profiles`,
        payload: confirmation(proposalId),
      });
      assert.equal(retriedConfirmation.statusCode, 200, retriedConfirmation.body);
      assert.equal(retriedConfirmation.json().mappingProfileId, mappingProfileId);
    } finally {
      await confirmationRetryApp.close();
    }

    const resumedMapping = await secondApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-first&parseRunVersion=1`,
    });
    assert.equal(resumedMapping.statusCode, 200, resumedMapping.body);
    assert.equal(resumedMapping.json().mappingProposal.proposalId, proposalId);
    assert.equal(resumedMapping.json().mappingProfile.mappingProfileId, mappingProfileId);
    assert.equal(resumedMapping.json().enrichmentProposal, null);
    assert.equal(resumedMapping.json().enrichmentReview, null);

    const crossScopeResume = await secondApp.inject({
      method: "GET",
      url: `${otherOperator}/owner-import-session?parseRunId=parse-first&parseRunVersion=1`,
    });
    assert.equal(crossScopeResume.statusCode, 404, crossScopeResume.body);

    const recurring = await secondApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-recurring",
        parseRunVersion: 2,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: [...HEADERS, "BRAND"],
        rows: [["SKU-1", "Cola 750ml", "43", "12", "changed note", ""]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(recurring.statusCode, 200, recurring.body);
    assert.equal(recurring.json().reusedMappingProfile.mappingProfileId, mappingProfileId);
    assert.equal(provider.mappingCalls, 1, "matching trusted shape must not invoke Gemini again");

    const concurrentMappingA = buildTestApp(backend);
    const concurrentMappingB = buildTestApp(backend);
    try {
      const concurrentPayload = {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-mapping-concurrent",
        parseRunVersion: 9,
        sheetName: "Alternate",
        headerRowNumber: 1,
        headers: ["ALTID", "ALTNAME"],
        rows: [["ALT-1", "Alternate product"]],
        sourceProductIdentity: "ALTID",
      };
      const [left, right] = await Promise.all([
        concurrentMappingA.inject({ method: "POST", url: `${operator}/mapping-profile-proposals`, payload: concurrentPayload }),
        concurrentMappingB.inject({ method: "POST", url: `${operator}/mapping-profile-proposals`, payload: concurrentPayload }),
      ]);
      assert.deepEqual([left.statusCode, right.statusCode].sort(), [200, 201]);
      assert.equal(left.json().proposalId, right.json().proposalId, "concurrent retries must converge on one durable mapping proposal");
    } finally {
      await Promise.all([concurrentMappingA.close(), concurrentMappingB.close()]);
    }

    const conflictingConfirmationProposal = await secondApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-mapping-confirm-conflict",
        parseRunVersion: 10,
        sheetName: "Alternate Confirm",
        headerRowNumber: 1,
        headers: ["ALTID", "ALTNAME", "ALTVALUE"],
        rows: [["ALT-2", "Alternate product", "55"]],
        sourceProductIdentity: "ALTID",
      },
    });
    assert.equal(conflictingConfirmationProposal.statusCode, 201, conflictingConfirmationProposal.body);
    const conflictingConfirmationProposalId = conflictingConfirmationProposal.json().proposalId as string;

    let concurrentProfileSaves = 0;
    let releaseConcurrentProfileSaves!: () => void;
    const concurrentProfileSavesMayContinue = new Promise<void>((resolve) => {
      releaseConcurrentProfileSaves = resolve;
    });
    const mappingConfirmationState = (): CatalogState => {
      const base = createPostgresCatalogState(TEST_DATABASE_URL);
      return {
        ...base,
        async saveMappingProfile(record) {
          if (record.proposalId === conflictingConfirmationProposalId) {
            concurrentProfileSaves += 1;
            if (concurrentProfileSaves === 2) releaseConcurrentProfileSaves();
            await concurrentProfileSavesMayContinue;
          }
          return base.saveMappingProfile(record);
        },
      };
    };
    const conflictingConfirmationA = buildTestApp(backend, mappingConfirmationState());
    const conflictingConfirmationB = buildTestApp(backend, mappingConfirmationState());
    try {
      const baseConfirmation = {
        proposalId: conflictingConfirmationProposalId,
        humanConfirmed: true,
      };
      const [left, right] = await Promise.all([
        conflictingConfirmationA.inject({
          method: "POST",
          url: `${operator}/mapping-profiles`,
          payload: {
            ...baseConfirmation,
            mappings: [
              { sourceHeader: "ALTID", targetField: "item_code" },
              { sourceHeader: "ALTNAME", targetField: "display_name" },
              { sourceHeader: "ALTVALUE", targetField: "selling_price_paise" },
            ],
          },
        }),
        conflictingConfirmationB.inject({
          method: "POST",
          url: `${operator}/mapping-profiles`,
          payload: {
            ...baseConfirmation,
            mappings: [
              { sourceHeader: "ALTID", targetField: "item_code" },
              { sourceHeader: "ALTNAME", targetField: "display_name" },
              { sourceHeader: "ALTVALUE", targetField: "mrp_paise" },
            ],
          },
        }),
      ]);
      assert.deepEqual([left.statusCode, right.statusCode].sort(), [201, 409]);
      const conflict = left.statusCode === 409 ? left : right;
      assert.equal(conflict.json().code, "mapping.confirmation_conflict");
    } finally {
      await Promise.all([conflictingConfirmationA.close(), conflictingConfirmationB.close()]);
    }

    const recurringSession = await secondApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(recurringSession.statusCode, 200, recurringSession.body);
    assert.equal(recurringSession.json().mappingProposal, null);
    assert.equal(recurringSession.json().mappingProfile.mappingProfileId, mappingProfileId);

    const enrichmentProposal = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-recurring", parseRunVersion: 2 },
    });
    assert.equal(enrichmentProposal.statusCode, 201, enrichmentProposal.body);
    const enrichmentProposalId = enrichmentProposal.json().proposalId as string;
    assert.equal(provider.enrichmentCalls, 1);

    let concurrentEnrichmentSaves = 0;
    let releaseConcurrentEnrichmentSaves!: () => void;
    const concurrentEnrichmentSavesMayContinue = new Promise<void>((resolve) => {
      releaseConcurrentEnrichmentSaves = resolve;
    });
    const enrichmentCreationState = (): CatalogState => {
      const base = createPostgresCatalogState(TEST_DATABASE_URL);
      return {
        ...base,
        async saveEnrichmentProposal(record) {
          if (record.parseRunId === "parse-enrich-concurrent") {
            concurrentEnrichmentSaves += 1;
            if (concurrentEnrichmentSaves === 2) releaseConcurrentEnrichmentSaves();
            await concurrentEnrichmentSavesMayContinue;
          }
          return base.saveEnrichmentProposal(record);
        },
      };
    };
    const concurrentEnrichmentA = buildTestApp(backend, enrichmentCreationState());
    const concurrentEnrichmentB = buildTestApp(backend, enrichmentCreationState());
    try {
      const concurrentPayload = { mappingProfileId, parseRunId: "parse-enrich-concurrent", parseRunVersion: 3 };
      const [left, right] = await Promise.all([
        concurrentEnrichmentA.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload: concurrentPayload }),
        concurrentEnrichmentB.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload: concurrentPayload }),
      ]);
      assert.deepEqual([left.statusCode, right.statusCode].sort(), [200, 201]);
      assert.equal(left.json().proposalId, right.json().proposalId, "concurrent retries must converge on one durable enrichment proposal");
    } finally {
      await Promise.all([concurrentEnrichmentA.close(), concurrentEnrichmentB.close()]);
    }

    const attentionMapping = await secondApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-attention",
        parseRunVersion: 4,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [["SKU-A1", "ATTENTION Cola 750ml", "44", "8", ""]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(attentionMapping.statusCode, 200, attentionMapping.body);
    assert.equal(attentionMapping.json().reusedMappingProfile.mappingProfileId, mappingProfileId);

    const attentionProposal = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-attention", parseRunVersion: 4 },
    });
    assert.equal(attentionProposal.statusCode, 201, attentionProposal.body);
    const attentionProposalId = attentionProposal.json().proposalId as string;
    assert.equal(attentionProposal.json().names.summary.attention, 2);

    const initialAttentionAcceptance = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${attentionProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(initialAttentionAcceptance.statusCode, 201, initialAttentionAcceptance.body);
    assert.equal(initialAttentionAcceptance.json().accepted.publishableProducts, 0);
    const initialAttentionReviewId = initialAttentionAcceptance.json().enrichmentReviewId as string;

    let synchronizedReads = 0;
    let releaseReads!: () => void;
    const readsMayContinue = new Promise<void>((resolve) => { releaseReads = resolve; });
    const synchronizedState = (): CatalogState => {
      const base = createPostgresCatalogState(TEST_DATABASE_URL);
      return {
        ...base,
        async readEnrichmentProposal(proposalId) {
          const record = await base.readEnrichmentProposal(proposalId);
          if (proposalId !== attentionProposalId || !record) return record;
          synchronizedReads += 1;
          if (synchronizedReads === 2) releaseReads();
          await readsMayContinue;
          return record;
        },
      };
    };
    const attentionAppA = buildTestApp(backend, synchronizedState());
    const attentionAppB = buildTestApp(backend, synchronizedState());
    try {
      const [reviewA, reviewB] = await Promise.all([
        attentionAppA.inject({
          method: "POST",
          url: `${operator}/catalog-enrichment-proposals/${attentionProposalId}/review-attention`,
          payload: { kind: "name", sourceProductIdentity: "SKU-A1", decision: "keep_source" },
        }),
        attentionAppB.inject({
          method: "POST",
          url: `${operator}/catalog-enrichment-proposals/${attentionProposalId}/review-attention`,
          payload: { kind: "name", sourceProductIdentity: "SKU-A2", decision: "keep_source" },
        }),
      ]);
      assert.deepEqual([reviewA.statusCode, reviewB.statusCode], [200, 200]);
      assert.ok([reviewA, reviewB].some((response) => response.json().names.summary.attention === 0));
    } finally {
      await Promise.all([attentionAppA.close(), attentionAppB.close()]);
    }

    const attentionAcceptance = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${attentionProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(attentionAcceptance.statusCode, 201, attentionAcceptance.body);
    assert.equal(attentionAcceptance.json().attention.names, 0);
    assert.equal(attentionAcceptance.json().accepted.publishableProducts, 2);
    assert.notEqual(attentionAcceptance.json().enrichmentReviewId, initialAttentionReviewId);

    const attentionAcceptanceReplay = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${attentionProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(attentionAcceptanceReplay.statusCode, 200, attentionAcceptanceReplay.body);
    assert.equal(attentionAcceptanceReplay.json().enrichmentReviewId, attentionAcceptance.json().enrichmentReviewId);
    assert.equal(attentionAcceptanceReplay.json().accepted.publishableProducts, 2);

    const crossScopeEnrichmentAcceptance = await secondApp.inject({
      method: "POST",
      url: `${otherOperator}/catalog-enrichment-proposals/${enrichmentProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(crossScopeEnrichmentAcceptance.statusCode, 404, crossScopeEnrichmentAcceptance.body);

    await secondApp.close();
    secondApp = null;

    thirdApp = buildTestApp(backend);
    const accepted = await thirdApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${enrichmentProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    const enrichmentReviewId = accepted.json().enrichmentReviewId as string;

    await thirdApp.close();
    thirdApp = buildTestApp(backend);

    const resumedEnrichment = await thirdApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(resumedEnrichment.statusCode, 200, resumedEnrichment.body);
    assert.equal(resumedEnrichment.json().mappingProfile.mappingProfileId, mappingProfileId);
    assert.equal(resumedEnrichment.json().enrichmentProposal.proposalId, enrichmentProposalId);
    assert.equal(resumedEnrichment.json().enrichmentReview.enrichmentReviewId, enrichmentReviewId);

    const crossScopeEnrichmentResume = await thirdApp.inject({
      method: "GET",
      url: `${otherOperator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(crossScopeEnrichmentResume.statusCode, 404, crossScopeEnrichmentResume.body);

    const preview = await thirdApp.inject({
      method: "POST",
      url: `${operator}/catalog-publication-previews`,
      payload: { mappingProfileId, parseRunId: "parse-recurring", parseRunVersion: 2, enrichmentReviewId },
    });
    assert.equal(preview.statusCode, 200, preview.body);
    const importId = preview.json().importId as string;
    assert.match(importId, /^[0-9a-f]{64}$/i);

    const publication = await thirdApp.inject({
      method: "POST",
      url: `${operator}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-recurring",
        parseRunVersion: 2,
        enrichmentReviewId,
        previewToken: preview.json().previewToken,
      },
    });
    assert.equal(publication.statusCode, 201, publication.body);

    const publishedState = createPostgresCatalogState(TEST_DATABASE_URL);
    const publishedScope = await publishedState.readScope(scope.storeId, scope.outletId);
    assert.ok(publishedScope);
    const imageProduct = publishedScope.products.find((product) =>
      product.images.length === 0 && product.variants.some((variant) => variant.source));
    assert.ok(imageProduct, "published catalog must include a store listing eligible for operator imagery");
    const imageListing = imageProduct.variants.find((variant) => variant.source);
    assert.ok(imageListing?.source);
    await publishedState.close();

    const operatorPhoto = Buffer.from([0xff, 0xd8, 0xff, 0xd9]);
    const stagedImage = await thirdApp.inject({
      method: "POST",
      url: `${operator}/product-image-proposals`,
      payload: {
        productId: imageProduct.id,
        listingId: imageListing.id,
        originalFilename: "catalog-owner-photo.jpg",
        contentType: "image/jpeg",
        imageBase64: operatorPhoto.toString("base64"),
      },
    });
    assert.equal(stagedImage.statusCode, 201, stagedImage.body);

    const acceptedImage = await thirdApp.inject({
      method: "POST",
      url: `${operator}/product-image-proposals/${stagedImage.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(acceptedImage.statusCode, 200, acceptedImage.body);

    const imageState = createPostgresCatalogState(TEST_DATABASE_URL);
    const imageMutatedScope = await imageState.readScope(scope.storeId, scope.outletId);
    assert.ok(imageMutatedScope?.publicationKey.startsWith("operator-image:"));
    assert.equal(await imageState.readLatestAppliedCatalogImportId(scope.storeId, scope.outletId), importId);
    await imageState.close();

    await thirdApp.close();
    thirdApp = buildTestApp(backend);
    const resumedAfterImageAcceptance = await thirdApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(resumedAfterImageAcceptance.statusCode, 200, resumedAfterImageAcceptance.body);
    assert.equal(resumedAfterImageAcceptance.json().currentPublication.importId, importId);
    assert.match(resumedAfterImageAcceptance.json().currentPublication.importId, /^[0-9a-f]{64}$/i);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (thirdApp) await thirdApp.close();
    if (secondApp) await secondApp.close();
    if (!firstClosed) await firstApp.close();
  }
});

test("an older enrichment acceptance cannot regain durable authority after a concurrent proposal revision", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const token = `${process.pid}-${Date.now()}-review-race`;
  const scope = { storeId: `review-race-store-${token}`, outletId: `review-race-outlet-${token}` };
  const operator = operatorScope(scope);
  const backend = stagedBackend(scope, new Map([
    ["parse-profile", { version: 1, rows: [["SKU-P1", "Cola 750ml", "42", "14", ""]] }],
    ["parse-review-race", { version: 2, rows: [["SKU-R1", "ATTENTION Cola 750ml", "44", "8", ""]] }],
  ]));
  const setupApp = buildTestApp(backend);
  let delayedApp: ReturnType<typeof buildApp> | null = null;
  let currentApp: ReturnType<typeof buildApp> | null = null;
  let restartApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProposal = await setupApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-profile",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [["SKU-P1", "Cola 750ml", "42", "14", ""]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(mappingProposal.statusCode, 201, mappingProposal.body);
    const confirmed = await setupApp.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(mappingProposal.json().proposalId as string),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    const proposalResponse = await setupApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-review-race", parseRunVersion: 2 },
    });
    assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
    const proposalId = proposalResponse.json().proposalId as string;

    const firstAcceptance = await setupApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(firstAcceptance.statusCode, 201, firstAcceptance.body);
    const firstReviewId = firstAcceptance.json().enrichmentReviewId as string;

    let releaseDelayedAttach!: () => void;
    let signalDelayedAttach!: () => void;
    const delayedAttachMayContinue = new Promise<void>((resolve) => { releaseDelayedAttach = resolve; });
    const delayedAttachStarted = new Promise<void>((resolve) => { signalDelayedAttach = resolve; });
    const delayedBase = createPostgresCatalogState(TEST_DATABASE_URL);
    const delayedState: CatalogState = {
      ...delayedBase,
      async attachEnrichmentReviewToOwnerImportSession(record, expectedProposal) {
        if (record.proposalId === proposalId && record.proposalRevision === 1) {
          signalDelayedAttach();
          await delayedAttachMayContinue;
        }
        return delayedBase.attachEnrichmentReviewToOwnerImportSession(record, expectedProposal);
      },
    };
    delayedApp = buildTestApp(backend, delayedState);
    currentApp = buildTestApp(backend);

    const delayedOldRetry = delayedApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    await delayedAttachStarted;

    const revised = await currentApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload: { kind: "name", sourceProductIdentity: "SKU-R1", decision: "keep_source" },
    });
    assert.equal(revised.statusCode, 200, revised.body);
    releaseDelayedAttach();

    const staleRetryResult = await delayedOldRetry;
    assert.equal(staleRetryResult.statusCode, 409, staleRetryResult.body);
    assert.equal(staleRetryResult.json().code, "catalog.enrichment_review_conflict");

    await Promise.all([delayedApp.close(), currentApp.close()]);
    delayedApp = null;
    currentApp = null;

    restartApp = buildTestApp(backend);
    const resumedAfterRevision = await restartApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-review-race&parseRunVersion=2`,
    });
    assert.equal(resumedAfterRevision.statusCode, 200, resumedAfterRevision.body);
    assert.equal(resumedAfterRevision.json().enrichmentProposal.proposalId, proposalId);
    assert.equal(resumedAfterRevision.json().enrichmentReview, null);

    const stalePublication = await restartApp.inject({
      method: "POST",
      url: `${operator}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-review-race",
        parseRunVersion: 2,
        enrichmentReviewId: firstReviewId,
      },
    });
    assert.equal(stalePublication.statusCode, 404, stalePublication.body);
    assert.equal(stalePublication.json().code, "catalog.enrichment_review_not_found");

    const currentAcceptance = await restartApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(currentAcceptance.statusCode, 201, currentAcceptance.body);
    const currentReviewId = currentAcceptance.json().enrichmentReviewId as string;
    assert.notEqual(currentReviewId, firstReviewId);

    await restartApp.close();
    restartApp = buildTestApp(backend);
    const resumedCurrent = await restartApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-review-race&parseRunVersion=2`,
    });
    assert.equal(resumedCurrent.statusCode, 200, resumedCurrent.body);
    assert.equal(resumedCurrent.json().enrichmentReview.enrichmentReviewId, currentReviewId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (restartApp) await restartApp.close();
    if (currentApp) await currentApp.close();
    if (delayedApp) await delayedApp.close();
    await setupApp.close();
  }
});

test("publication cannot commit an accepted revision after attention review advances the proposal", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const token = `${process.pid}-${Date.now()}-publish-race`;
  const scope = { storeId: `publish-race-store-${token}`, outletId: `publish-race-outlet-${token}` };
  const operator = operatorScope(scope);
  const backend = stagedBackend(scope, new Map([
    ["parse-profile", { version: 1, rows: [["SKU-P1", "Cola 750ml", "42", "14", ""]] }],
    ["parse-publish-race", { version: 2, rows: [
      ["SKU-R1", "Cola 750ml", "44", "8", ""],
      ["SKU-R2", "ATTENTION Lime Soda 500ml", "45", "7", ""],
    ] }],
  ]));
  let setupApp: ReturnType<typeof buildApp> | null = buildTestApp(backend);
  let delayedApp: ReturnType<typeof buildApp> | null = null;
  let reviewApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProposal = await setupApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-profile",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [["SKU-P1", "Cola 750ml", "42", "14", ""]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(mappingProposal.statusCode, 201, mappingProposal.body);
    const confirmed = await setupApp.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(mappingProposal.json().proposalId as string),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    const proposalResponse = await setupApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-publish-race", parseRunVersion: 2 },
    });
    assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
    const proposalId = proposalResponse.json().proposalId as string;
    assert.equal(proposalResponse.json().names.summary.attention, 1);

    const accepted = await setupApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    assert.equal(accepted.json().accepted.publishableProducts, 1);
    const enrichmentReviewId = accepted.json().enrichmentReviewId as string;

    const preview = await setupApp.inject({
      method: "POST",
      url: `${operator}/catalog-publication-previews`,
      payload: { mappingProfileId, parseRunId: "parse-publish-race", parseRunVersion: 2, enrichmentReviewId },
    });
    assert.equal(preview.statusCode, 200, preview.body);
    const previewToken = preview.json().previewToken as string;

    await setupApp.close();
    setupApp = null;

    let releasePublicationRead!: () => void;
    let signalPublicationRead!: () => void;
    const publicationReadMayContinue = new Promise<void>((resolve) => { releasePublicationRead = resolve; });
    const publicationReadStarted = new Promise<void>((resolve) => { signalPublicationRead = resolve; });
    let delayed = false;
    const delayedBackend: SourceSkuPreviewBackend = {
      ...backend,
      async readParseRunSummary(input) {
        if (input.parseRunId === "parse-publish-race" && !delayed) {
          delayed = true;
          signalPublicationRead();
          await publicationReadMayContinue;
        }
        return backend.readParseRunSummary(input);
      },
    };
    delayedApp = buildTestApp(delayedBackend);
    reviewApp = buildTestApp(backend);

    const stalePublication = delayedApp.inject({
      method: "POST",
      url: `${operator}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-publish-race",
        parseRunVersion: 2,
        enrichmentReviewId,
        previewToken,
      },
    });
    await publicationReadStarted;

    const revised = await reviewApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload: { kind: "name", sourceProductIdentity: "SKU-R2", decision: "keep_source" },
    });
    assert.equal(revised.statusCode, 200, revised.body);
    assert.equal(revised.json().names.summary.attention, 0);
    releasePublicationRead();

    const stalePublicationResult = await stalePublication;
    assert.equal(stalePublicationResult.statusCode, 409, stalePublicationResult.body);
    assert.equal(stalePublicationResult.json().code, "catalog.enrichment_review_mismatch");

    const state = createPostgresCatalogState(TEST_DATABASE_URL);
    try {
      assert.equal(await state.readScope(scope.storeId, scope.outletId), null, "stale accepted presentation must not commit a first catalog");
    } finally {
      await state.close();
    }

    const currentAcceptance = await reviewApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(currentAcceptance.statusCode, 201, currentAcceptance.body);
    const currentReviewId = currentAcceptance.json().enrichmentReviewId as string;
    const currentPreview = await reviewApp.inject({
      method: "POST",
      url: `${operator}/catalog-publication-previews`,
      payload: { mappingProfileId, parseRunId: "parse-publish-race", parseRunVersion: 2, enrichmentReviewId: currentReviewId },
    });
    assert.equal(currentPreview.statusCode, 200, currentPreview.body);
    const currentPublication = await reviewApp.inject({
      method: "POST",
      url: `${operator}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-publish-race",
        parseRunVersion: 2,
        enrichmentReviewId: currentReviewId,
        previewToken: currentPreview.json().previewToken,
      },
    });
    assert.equal(currentPublication.statusCode, 201, currentPublication.body);
    assert.equal(currentPublication.json().summary.published, 2);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reviewApp) await reviewApp.close();
    if (delayedApp) await delayedApp.close();
    if (setupApp) await setupApp.close();
  }
});

test("legacy revision-zero enrichment reviews resume as stale instead of stranding the owner session", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const token = `${process.pid}-${Date.now()}-legacy-review`;
  const scope = { storeId: `legacy-review-store-${token}`, outletId: `legacy-review-outlet-${token}` };
  const operator = operatorScope(scope);
  const backend = stagedBackend(scope, new Map([
    ["parse-profile", { version: 1, rows: [["SKU-P1", "Cola 750ml", "42", "14", ""]] }],
    ["parse-legacy-review", { version: 2, rows: [["SKU-L1", "Cola 750ml", "44", "8", ""]] }],
  ]));
  let app: ReturnType<typeof buildApp> | null = buildTestApp(backend);

  try {
    const mappingProposal = await app.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-profile",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [["SKU-P1", "Cola 750ml", "42", "14", ""]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(mappingProposal.statusCode, 201, mappingProposal.body);
    const confirmed = await app.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(mappingProposal.json().proposalId as string),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    const proposalResponse = await app.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-legacy-review", parseRunVersion: 2 },
    });
    assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
    const proposalId = proposalResponse.json().proposalId as string;

    const accepted = await app.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    const legacyReviewId = accepted.json().enrichmentReviewId as string;

    await app.close();
    app = null;

    const sql = postgres(TEST_DATABASE_URL!, { max: 1 });
    try {
      const changed = await sql`
        UPDATE zapna_v5_enrichment_reviews
        SET proposal_revision = 0
        WHERE enrichment_review_id = ${legacyReviewId}
        RETURNING enrichment_review_id
      `;
      assert.equal(changed.length, 1);
    } finally {
      await sql.end();
    }

    app = buildTestApp(backend);
    const resumedLegacy = await app.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-legacy-review&parseRunVersion=2`,
    });
    assert.equal(resumedLegacy.statusCode, 200, resumedLegacy.body);
    assert.equal(resumedLegacy.json().enrichmentProposal.proposalId, proposalId);
    assert.equal(resumedLegacy.json().enrichmentReview, null, "a migrated revision-zero review is stale, not a broken owner session");

    const stalePublication = await app.inject({
      method: "POST",
      url: `${operator}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-legacy-review",
        parseRunVersion: 2,
        enrichmentReviewId: legacyReviewId,
      },
    });
    assert.equal(stalePublication.statusCode, 404, stalePublication.body);
    assert.equal(stalePublication.json().code, "catalog.enrichment_review_not_found");

    const currentAcceptance = await app.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(currentAcceptance.statusCode, 201, currentAcceptance.body);
    const currentReviewId = currentAcceptance.json().enrichmentReviewId as string;
    assert.notEqual(currentReviewId, legacyReviewId);

    await app.close();
    app = buildTestApp(backend);
    const resumedCurrent = await app.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-legacy-review&parseRunVersion=2`,
    });
    assert.equal(resumedCurrent.statusCode, 200, resumedCurrent.body);
    assert.equal(resumedCurrent.json().enrichmentReview.enrichmentReviewId, currentReviewId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (app) await app.close();
  }
});

test("regression 48 resumes committed enrichment batches after API recreation and runs only unfinished work", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const token = `${process.pid}-${Date.now()}-t16`;
  const scope = { storeId: `t16-store-${token}`, outletId: `t16-outlet-${token}` };
  const operator = operatorScope(scope);
  const rows = Array.from({ length: 301 }, (_, index) => [
    `SKU-${index + 1}`,
    `Restart product ${index + 1} 100g`,
    "18",
    "5",
    "",
  ] as const);
  const backend = pagedStagedBackend(scope, "parse-t16-restart", 1, rows);
  let firstApp: ReturnType<typeof buildApp> | null = buildTestApp(backend);
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProposal = await firstApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-t16-restart",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [rows[0]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(mappingProposal.statusCode, 201, mappingProposal.body);
    const confirmed = await firstApp.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(mappingProposal.json().proposalId as string),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    const partial = await firstApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-t16-restart", parseRunVersion: 1 },
    });
    assert.equal(partial.statusCode, 202, partial.body);
    assert.deepEqual(partial.json().progress, {
      stage: "preparing_products",
      totalProducts: 301,
      completedProducts: 300,
      failedProducts: 0,
      totalBatches: 4,
      completedBatches: 3,
      failedBatches: 0,
      remainingBatches: 1,
    });
    assert.equal(provider.enrichmentCalls, 3);

    await firstApp.close();
    firstApp = null;
    secondApp = buildTestApp(backend);

    const resumed = await secondApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-t16-restart&parseRunVersion=1`,
    });
    assert.equal(resumed.statusCode, 200, resumed.body);
    assert.equal(resumed.json().enrichmentProposal, null);
    assert.deepEqual(resumed.json().enrichmentProgress, partial.json().progress);
    assert.equal(resumed.json().mappingProfile.mappingProfileId, mappingProfileId);

    const completed = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-t16-restart", parseRunVersion: 1 },
    });
    assert.equal(completed.statusCode, 201, completed.body);
    assert.equal(completed.json().progress.completedProducts, 301);
    assert.equal(completed.json().progress.completedBatches, 4);
    assert.equal(provider.enrichmentCalls, 4, "API recreation must not rerun the three completed batches");
    assert.equal(provider.mappingCalls, 1, "resume must not remap the staged import");

    const finalResume = await secondApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-t16-restart&parseRunVersion=1`,
    });
    assert.equal(finalResume.statusCode, 200, finalResume.body);
    assert.equal(finalResume.json().enrichmentProposal.proposalId, completed.json().proposalId);
    assert.equal(finalResume.json().enrichmentProgress.completedProducts, 301);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (firstApp) await firstApp.close();
    if (secondApp) await secondApp.close();
  }
});

test("concurrent API processes share one durable enrichment wave through the Postgres preparation lock", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  let activeEnrichment = 0;
  let maxConcurrentEnrichment = 0;
  globalThis.fetch = async (input, init) => {
    const request = typeof init?.body === "string" ? JSON.parse(init.body) as {
      systemInstruction?: { parts?: readonly { text?: string }[] };
    } : {};
    const isEnrichment = (request.systemInstruction?.parts?.[0]?.text ?? "").includes("supermarket presentation metadata only");
    if (!isEnrichment) return provider.fetch(input, init);
    activeEnrichment += 1;
    maxConcurrentEnrichment = Math.max(maxConcurrentEnrichment, activeEnrichment);
    await new Promise((resolve) => setTimeout(resolve, 20));
    try {
      return await provider.fetch(input, init);
    } finally {
      activeEnrichment -= 1;
    }
  };
  const token = `${process.pid}-${Date.now()}-t16-lock`;
  const scope = { storeId: `t16-lock-store-${token}`, outletId: `t16-lock-outlet-${token}` };
  const operator = operatorScope(scope);
  const rows = Array.from({ length: 401 }, (_, index) => [
    `LOCK-${index + 1}`,
    `Lock product ${index + 1} 100g`,
    "18",
    "5",
    "",
  ] as const);
  const backend = pagedStagedBackend(scope, "parse-t16-lock", 1, rows);
  let setupApp: ReturnType<typeof buildApp> | null = buildTestApp(backend);
  let leftApp: ReturnType<typeof buildApp> | null = null;
  let rightApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProposal = await setupApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-t16-lock",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [rows[0]],
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(mappingProposal.statusCode, 201, mappingProposal.body);
    const confirmed = await setupApp.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(mappingProposal.json().proposalId as string),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    leftApp = buildTestApp(backend);
    rightApp = buildTestApp(backend);
    const payload = { mappingProfileId, parseRunId: "parse-t16-lock", parseRunVersion: 1 };
    const [left, right] = await Promise.all([
      leftApp.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload }),
      rightApp.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload }),
    ]);
    assert.ok([200, 201, 202].includes(left.statusCode), left.body);
    assert.ok([200, 201, 202].includes(right.statusCode), right.body);
    const completedAfterOverlap = Math.max(left.json().progress.completedBatches, right.json().progress.completedBatches);
    assert.ok(
      provider.enrichmentCalls >= completedAfterOverlap,
      "server-owned continuation may start the next wave only after the observed durable prefix",
    );
    assert.ok(
      provider.enrichmentCalls <= left.json().progress.totalBatches,
      "overlapping API processes and background continuation must never exceed one provider call per planned batch",
    );
    assert.ok(maxConcurrentEnrichment <= 3, `observed ${maxConcurrentEnrichment} concurrent provider calls`);

    let completed = left.statusCode === 201 ? left : right.statusCode === 201 ? right : await setupApp.inject({
      method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload,
    });
    while (completed.statusCode === 202) {
      completed = await setupApp.inject({
        method: "POST",
        url: `${operator}/catalog-enrichment-proposals`,
        payload,
      });
    }
    assert.equal(completed.statusCode, 201, completed.body);
    assert.equal(
      provider.enrichmentCalls,
      completed.json().progress.totalBatches,
      "every durable batch should invoke the provider exactly once across overlapping API processes",
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (setupApp) await setupApp.close();
    if (leftApp) await leftApp.close();
    if (rightApp) await rightApp.close();
  }
});

test("distinct preparation locks do not exhaust the catalog query pool while protected work persists", {
  skip: !TEST_DATABASE_URL,
  timeout: 5_000,
}, async () => {
  const state = createPostgresCatalogState(TEST_DATABASE_URL);
  const token = `${process.pid}-${Date.now()}-t16-pool`;
  await state.readEnrichmentBatches("pool-warmup", "outlet", "profile", "parse", 1);

  let entered = 0;
  let releaseEntrants!: () => void;
  const allEntrantsReady = new Promise<void>((resolve) => { releaseEntrants = resolve; });
  try {
    const results = await Promise.all(Array.from({ length: 5 }, (_, index) => {
      const storeId = `pool-store-${token}-${index}`;
      return state.tryWithEnrichmentPreparationLock(storeId, "outlet", "profile", "parse", 1, async () => {
        entered += 1;
        if (entered === 5) releaseEntrants();
        await allEntrantsReady;
        const batches = await state.readEnrichmentBatches(storeId, "outlet", "profile", "parse", 1);
        assert.deepEqual(batches, []);
        return index;
      });
    }));
    assert.deepEqual(results.map((result) => result.acquired), [true, true, true, true, true]);
  } finally {
    await state.close();
  }
});

function buildTestApp(sourceSkuPreviewBackend: SourceSkuPreviewBackend, catalogState: CatalogState = createPostgresCatalogState(TEST_DATABASE_URL)) {
  return buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend,
    catalogState,
    productImageProcessor: async (input) => ({
      processedBytes: input.original.bytes,
      processedContentType: input.original.contentType,
    }),
  });
}

function confirmation(proposalId: string) {
  return {
    proposalId,
    humanConfirmed: true,
    mappings: HEADERS.map((sourceHeader, index) => ({ sourceHeader, targetField: TARGETS[index] })),
  };
}

function operatorScope(scope: Readonly<{ storeId: string; outletId: string }>): string {
  return `/api/v1/stores/${scope.storeId}/outlets/${scope.outletId}/operator`;
}

function stagedBackend(
  scope: Readonly<{ storeId: string; outletId: string }>,
  snapshots: ReadonlyMap<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>,
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return { ok: true, data: {
        parseRunId,
        version: snapshot.version,
        state: "staged",
        stagedRowCount: snapshot.rows.length,
        createdAt: new Date(Date.UTC(2026, 8, 5, 12, snapshot.version, 0)).toISOString(),
      } };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      assert.equal(pageSize, 100);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      const offset = cursor === undefined ? 0 : Number(cursor);
      assert.ok(Number.isSafeInteger(offset) && offset >= 0);
      const end = Math.min(offset + pageSize, snapshot.rows.length);
      return { ok: true, data: {
        items: snapshot.rows.slice(offset, end).map((values, pageIndex) => {
          const index = offset + pageIndex;
          return {
            stagedRowId: `${parseRunId}-${index + 1}`,
            sourceSheetName: "Stock",
            sourceColumns: HEADERS,
            rowNumber: index + 2,
            rowHash: `${parseRunId}-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
            rawValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
            issueCodes: [],
          };
        }),
        ...(end < snapshot.rows.length ? { nextCursor: String(end) } : {}),
      } };
    },
  };
}

function pagedStagedBackend(
  scope: Readonly<{ storeId: string; outletId: string }>,
  parseRunId: string,
  version: number,
  rows: readonly (readonly string[])[],
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId: requestedParseRunId, storeId, outletId }) => {
      assert.equal(requestedParseRunId, parseRunId);
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      return { ok: true, data: {
        parseRunId,
        version,
        state: "staged",
        stagedRowCount: rows.length,
        createdAt: "2026-09-06T00:00:00.000Z",
      } };
    },
    listParseRows: async ({ parseRunId: requestedParseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(requestedParseRunId, parseRunId);
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      assert.equal(pageSize, 100);
      const start = cursor ? Number(cursor) : 0;
      assert.ok(Number.isSafeInteger(start) && start >= 0);
      const page = rows.slice(start, start + pageSize);
      const next = start + page.length;
      return { ok: true, data: {
        items: page.map((values, offset) => {
          const index = start + offset;
          return {
            stagedRowId: `${parseRunId}-${index + 1}`,
            sourceSheetName: "Stock",
            sourceColumns: HEADERS,
            rowNumber: index + 2,
            rowHash: `${parseRunId}-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
            rawValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
            issueCodes: [],
          };
        }),
        ...(next < rows.length ? { nextCursor: String(next) } : {}),
      } };
    },
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  readonly mappingCalls: number;
  readonly enrichmentCalls: number;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  let mappingCalls = 0;
  let enrichmentCalls = 0;
  return {
    get mappingCalls() { return mappingCalls; },
    get enrichmentCalls() { return enrichmentCalls; },
    fetch: async (_input, init) => {
      const request = typeof init?.body === "string" ? JSON.parse(init.body) as {
        systemInstruction?: { parts?: readonly { text?: string }[] };
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      } : {};
      const instruction = request.systemInstruction?.parts?.[0]?.text ?? "";
      const userInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
        headers?: readonly string[];
        products?: readonly { productRef: string; sourceName: string }[];
      };
      if (instruction.includes("supermarket presentation metadata only")) {
        enrichmentCalls += 1;
        const products = userInput.products ?? [];
        return geminiResponse({
          names: products.map((product) => ({
            productRef: product.productRef,
            displayName: product.sourceName,
            confidence: product.sourceName.startsWith("ATTENTION ") ? 0.5 : 0.99,
          })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({ productRef: product.productRef, categoryId: "cold-drinks-juices", confidence: 0.99 })),
          families: products.map((product) => ({
            displayName: product.sourceName,
            confidence: 0.99,
            members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
          })),
        });
      }
      mappingCalls += 1;
      const targetByHeader = new Map<string, string | null>(HEADERS.map((header, index) => [header, TARGETS[index]]));
      return geminiResponse({
        mappings: (userInput.headers ?? HEADERS).map((sourceHeader) => ({
          sourceHeader,
          targetField: targetByHeader.get(sourceHeader) ?? null,
          confidence: 0.99,
          explanation: "The source column matches this commerce fact.",
        })),
        uncertainties: [],
      });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY; else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL; else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function geminiResponse(payload: unknown): Response {
  return new Response(JSON.stringify({ candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }] }), {
    status: 200,
    headers: { "content-type": "application/json" },
  });
}
