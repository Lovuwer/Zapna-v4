import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { mock, test } from 'node:test';
import {
  createZapnaApiClient,
  type ZapnaApiClient,
} from '@zapna/api-client-ts';
import {
  buildApp,
  createPostgresCatalogState,
  type SourceSkuPreviewBackend,
} from '../../../api/src/app.ts';

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const PILOT_MAPPING = [
  { sourceHeader: 'Slno', targetField: null },
  { sourceHeader: 'Item Code', targetField: 'item_code' },
  { sourceHeader: 'Commodity/Item', targetField: 'display_name' },
  { sourceHeader: 'MRP', targetField: 'mrp_paise' },
  { sourceHeader: 'Tx%', targetField: null },
  { sourceHeader: 'Quantity', targetField: 'stock_quantity' },
  { sourceHeader: 'Rate', targetField: 'selling_price_paise' },
  { sourceHeader: 'Stk. Value', targetField: null },
] as const;

let liveClient: ZapnaApiClient | null = null;
let activeScope = { storeId: 'candidate-store-unset', outletId: 'candidate-outlet-unset' };

mock.module(new URL('../api-client.ts', import.meta.url).href, {
  namedExports: {
    getCustomerAppApiClient: () => {
      if (!liveClient) throw new Error('candidate_catalog_client_not_ready');
      return liveClient;
    },
  },
});

mock.module(new URL('../store/addresses.ts', import.meta.url).href, {
  namedExports: {
    useAddresses: {
      getState: () => ({
        selectedId: 'candidate-address',
        addresses: [{
          id: 'candidate-address',
          serviceable: true,
          storeId: activeScope.storeId,
          outletId: activeScope.outletId,
        }],
      }),
    },
  },
});

mock.module(new URL('../store/session.ts', import.meta.url).href, {
  namedExports: {
    useSession: {
      getState: () => ({ lastSession: null }),
    },
  },
});

test('Golden 40 publishes once and the real customer catalog consumes that exact live server state through the generated client', {
  skip: !TEST_DATABASE_URL,
}, async () => {
  assert.ok(TEST_DATABASE_URL);
  const networkFetch = globalThis.fetch.bind(globalThis);
  const [csv, metadataText] = await Promise.all([
    readFile(new URL('../../../../fixtures/catalog/40-real-pilot-export.csv', import.meta.url), 'utf8'),
    readFile(new URL('../../../../fixtures/catalog/40-real-pilot-export.meta.json', import.meta.url), 'utf8'),
  ]);
  const metadata = JSON.parse(metadataText) as {
    source_binding: { headers: string[] };
    sanitization: { row_count: number };
  };
  const [pilotHeaders, ...pilotRows] = parseSimpleCsvFixture(csv);
  assert.deepEqual(pilotHeaders, metadata.source_binding.headers);
  assert.equal(pilotRows.length, metadata.sanitization.row_count);

  const runToken = `${process.pid}-${Date.now()}`;
  activeScope = {
    storeId: `store-golden40-candidate-${runToken}`,
    outletId: `outlet-golden40-candidate-${runToken}`,
  };
  const parseRunId = `parse-golden40-candidate-${runToken}`;
  const parseRunVersion = 40;
  const operatorScope = `/api/v1/stores/${activeScope.storeId}/outlets/${activeScope.outletId}/operator`;
  const provider = stubPilotGemini(pilotHeaders);
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedPilotBackend({
      parseRunId,
      parseRunVersion,
      rows: pilotRows,
      headers: pilotHeaders,
      scope: activeScope,
    }),
    catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
  });
  let cartStore: { getState(): { clear(): void } } | null = null;

  try {
    const baseUrl = await app.listen({ host: '127.0.0.1', port: 0 });
    liveClient = createZapnaApiClient({
      baseUrl,
      fetch: (request) => networkFetch(request),
    });

    const proposal = await postJson(networkFetch, `${baseUrl}${operatorScope}/mapping-profile-proposals`, {
      aiSampleDisclosureAcknowledged: true,
      sheetName: 'Stock',
      headerRowNumber: 1,
      headers: pilotHeaders,
      rows: pilotRows.slice(0, 5),
    }, 201);
    assert.equal(proposal.sourceProductIdentity.recommendedSourceHeader, 'Item Code');

    const profile = await postJson(networkFetch, `${baseUrl}${operatorScope}/mapping-profiles`, {
      proposalId: proposal.proposalId,
      humanConfirmed: true,
      sourceProductIdentity: 'Item Code',
      mappings: PILOT_MAPPING,
    }, 201);
    const mappingProfileId = profile.mappingProfileId as string;
    assert.ok(mappingProfileId);

    const sourceSkus = await postJson(networkFetch, `${baseUrl}${operatorScope}/source-sku-previews`, {
      mappingProfileId,
      parseRunId,
      parseRunVersion,
      pageSize: 100,
    }, 200);
    assert.deepEqual(sourceSkus.summary, { total: 8, ready: 8, errors: 0, warnings: 0 });
    assert.equal(sourceSkus.rows[0].sourceFacts.sourceProductIdentity, '100482');

    const enrichmentProposal = await postJson(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-enrichment-proposals`,
      { mappingProfileId, parseRunId, parseRunVersion },
      201,
    );
    const enrichmentReview = await postJson(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-enrichment-proposals/${enrichmentProposal.proposalId}/accept-ready`,
      { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      201,
    );
    assert.equal(enrichmentReview.accepted.publishableProducts, 8);

    const publicationInput = {
      mappingProfileId,
      parseRunId,
      parseRunVersion,
      enrichmentReviewId: enrichmentReview.enrichmentReviewId,
    };
    const preview = await postJson(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-publication-previews`,
      publicationInput,
      200,
    );
    assert.match(preview.previewToken, /^[0-9a-f]{64}$/);
    const publication = await postJson(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-publications`,
      { ...publicationInput, previewToken: preview.previewToken },
      201,
    );
    assert.deepEqual(publication.summary, { total: 8, published: 8, unpublished: 0 });

    const publishedColaRows = publication.rows.filter((row: Record<string, unknown>) =>
      ['100482', '100483', '100484'].includes(String(row.sourceProductIdentity)),
    );
    assert.equal(publishedColaRows.length, 3);
    assert.equal(new Set(publishedColaRows.map((row: Record<string, unknown>) => row.productId)).size, 1);
    const publishedColaProductId = String(publishedColaRows[0].productId);
    const publishedColaListingIds = publishedColaRows.map((row: Record<string, unknown>) => String(row.listingId)).sort();
    const published750 = publishedColaRows.find((row: Record<string, unknown>) => row.sourceProductIdentity === '100482');
    assert.ok(published750);

    const direct = await liveClient.GET('/v1/catalog/products', {
      params: {
        header: catalogHeaders(),
        query: { limit: 100 },
      },
    });
    assert.equal(direct.error, undefined);
    assert.ok(direct.data);
    const directProducts = direct.data.data.products;
    assert.equal(directProducts.length, 4);
    const directCola = directProducts.find((product) => product.id === publishedColaProductId);
    assert.ok(directCola);
    assert.deepEqual(directCola.variants.map((variant) => variant.id).sort(), publishedColaListingIds);

    const catalog = await import('../api/catalog.ts');
    const { getLanding, getPage } = await import('../api/landing.ts');
    const { useCart } = await import('../store/cart.ts');
    cartStore = useCart;

    const customerProducts = await catalog.getAllProducts();
    assert.deepEqual(
      customerProducts.map((product) => product.id).sort(),
      directProducts.map((product) => product.id).sort(),
    );
    const customerCola = customerProducts.find((product) => product.id === directCola.id);
    assert.ok(customerCola);
    assert.deepEqual(
      customerCola.variants.map((variant) => variant.id).sort(),
      directCola.variants.map((variant) => variant.id).sort(),
    );
    const customerSorbet = customerProducts.find((product) => product.name === 'Orange Sorbet');
    assert.equal(customerSorbet?.soldOut, true);

    const landing = await getLanding();
    assert.match(JSON.stringify(landing), new RegExp(escapeRegExp(String(published750.listingId))));

    const categoriesPage = await getPage('categories');
    assert.match(JSON.stringify(categoriesPage), /Snacks & drinks/);
    const coldDrinksPage = await getPage('category:snacks-drinks:cold-drinks-juices', 'discount');
    assert.match(JSON.stringify(coldDrinksPage), new RegExp(escapeRegExp(directCola.id)));

    const search = await catalog.searchProducts('Premium Tea');
    assert.deepEqual(search.map((product) => product.name), ['Premium Tea']);

    const pdp = await catalog.getProduct(directCola.id);
    assert.deepEqual(
      pdp.variants.map((variant) => variant.id),
      directCola.variants.map((variant) => variant.id),
    );
    const selectedVariant = pdp.variants.find((variant) => variant.id === published750.listingId);
    assert.ok(selectedVariant);
    assert.equal(selectedVariant.price, 4200);
    assert.equal(selectedVariant.mrp, 4500);

    useCart.getState().clear();
    useCart.getState().add(pdp, selectedVariant);
    const cart = useCart.getState();
    assert.equal(cart.lines[0]?.productId, publishedColaProductId);
    assert.equal(cart.lines[0]?.variantId, published750.listingId);
    assert.equal(cart.mutation?.productId, publishedColaProductId);
    assert.equal(cart.mutation?.variantId, published750.listingId);
    assert.equal(provider.mappingCalls, 1);
    assert.ok(provider.enrichmentCalls >= 1);
  } finally {
    cartStore?.getState().clear();
    liveClient = null;
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

function catalogHeaders() {
  return {
    'X-Zapna-Store-ID': activeScope.storeId,
    'X-Zapna-Outlet-ID': activeScope.outletId,
  } as const;
}

function parseSimpleCsvFixture(csv: string): string[][] {
  return csv
    .trim()
    .split(/\r?\n/)
    .map((line) => line.split(',').map((cell) => cell.trim()));
}

function stagedPilotBackend(input: Readonly<{
  parseRunId: string;
  parseRunVersion: number;
  rows: readonly (readonly string[])[];
  headers: readonly string[];
  scope: Readonly<{ storeId: string; outletId: string }>;
}>): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(parseRunId, input.parseRunId);
      assert.equal(storeId, input.scope.storeId);
      assert.equal(outletId, input.scope.outletId);
      return {
        ok: true,
        data: {
          parseRunId,
          version: input.parseRunVersion,
          state: 'staged',
          stagedRowCount: input.rows.length,
          createdAt: '2026-08-31T00:00:00.000Z',
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(parseRunId, input.parseRunId);
      assert.equal(storeId, input.scope.storeId);
      assert.equal(outletId, input.scope.outletId);
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      return {
        ok: true,
        data: {
          items: input.rows.map((values, index) => ({
            stagedRowId: `${input.parseRunId}-row-${index + 1}`,
            sourceSheetName: 'Stock',
            sourceColumns: input.headers,
            rowNumber: index + 2,
            rowHash: `${input.parseRunId}-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            rawValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            issueCodes: [],
          })),
        },
      };
    },
  };
}

async function postJson(
  networkFetch: typeof globalThis.fetch,
  url: string,
  body: unknown,
  expectedStatus: number,
): Promise<any> {
  const response = await networkFetch(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(body),
  });
  const text = await response.text();
  assert.equal(response.status, expectedStatus, text);
  return JSON.parse(text);
}

function stubPilotGemini(pilotHeaders: readonly string[]): {
  fetch: typeof globalThis.fetch;
  readonly mappingCalls: number;
  readonly enrichmentCalls: number;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = 'test-key';
  process.env.GEMINI_MODEL = 'gemini-test';
  let mappingCalls = 0;
  let enrichmentCalls = 0;
  const mappingTargets = new Map<string, string | null>(
    PILOT_MAPPING.map((mapping) => [mapping.sourceHeader, mapping.targetField]),
  );

  return {
    get mappingCalls() { return mappingCalls; },
    get enrichmentCalls() { return enrichmentCalls; },
    fetch: async (_input, init) => {
      const request = typeof init?.body === 'string' ? JSON.parse(init.body) as {
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      } : {};
      const providerInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? '{}') as {
        headers?: readonly string[];
        products?: readonly { productRef: string; sourceName: string }[];
      };
      let responseText: string;
      if (Array.isArray(providerInput.headers)) {
        mappingCalls += 1;
        assert.deepEqual(providerInput.headers, pilotHeaders);
        responseText = JSON.stringify({
          mappings: pilotHeaders.map((sourceHeader) => ({
            sourceHeader,
            targetField: mappingTargets.get(sourceHeader) ?? null,
            confidence: sourceHeader === 'Rate' || sourceHeader === 'Quantity' || sourceHeader === 'Commodity/Item' ? 0.9 : 0.99,
            explanation: 'The sampled pilot export shape supports this operator-reviewable mapping.',
          })),
          uncertainties: ['Commodity/Item', 'Quantity', 'Rate'],
        });
      } else {
        enrichmentCalls += 1;
        const products = providerInput.products ?? [];
        const refByName = new Map(products.map((product) => [product.sourceName, product.productRef] as const));
        const ref = (name: string) => {
          const value = refByName.get(name);
          assert.ok(value, `pilot enrichment input omitted ${name}`);
          return value;
        };
        const categoryFor = (name: string) => {
          if (name.startsWith('Coca-Cola')) return 'cold-drinks-juices';
          if (name.startsWith('Orange Sorbet')) return 'ice-creams-frozen-desserts';
          if (name.startsWith('Premium Tea')) return 'tea-coffee-milk-drinks';
          return 'grocery-kitchen';
        };
        responseText = JSON.stringify({
          names: products.map((product) => ({
            productRef: product.productRef,
            displayName: product.sourceName,
            confidence: 0.99,
          })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({
            productRef: product.productRef,
            categoryId: categoryFor(product.sourceName),
            confidence: 0.99,
          })),
          families: [
            {
              displayName: 'Coca-Cola Original',
              confidence: 0.99,
              members: [
                { productRef: ref('Coca-Cola Original 750 ml'), variantLabel: '750 ml' },
                { productRef: ref('Coca-Cola Original 2 L'), variantLabel: '2 L' },
                { productRef: ref('Coca-Cola Original 250 ml'), variantLabel: '250 ml' },
              ],
            },
            {
              displayName: 'Store-made Wheat Bread',
              confidence: 0.99,
              members: [{ productRef: ref('Store-made Wheat Bread 400 g'), variantLabel: '400 g' }],
            },
            {
              displayName: 'Orange Sorbet',
              confidence: 0.99,
              members: [
                { productRef: ref('Orange Sorbet 100 ml'), variantLabel: '100 ml' },
                { productRef: ref('Orange Sorbet 500 ml'), variantLabel: '500 ml' },
              ],
            },
            {
              displayName: 'Premium Tea',
              confidence: 0.99,
              members: [
                { productRef: ref('Premium Tea 250 g'), variantLabel: '250 g' },
                { productRef: ref('Premium Tea 500 g'), variantLabel: '500 g' },
              ],
            },
          ],
        });
      }
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: responseText }] } }],
      }), { status: 200, headers: { 'content-type': 'application/json' } });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}
