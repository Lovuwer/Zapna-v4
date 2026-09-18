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
} from '../../../api/src/app-test-support.ts';
import {
  detectGolden40Table,
  detectedGolden40Backend,
} from '../../../operator-dashboard/src/imports/golden40-fixture.test-support.mjs';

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
  const fixtureUrl = new URL('../../../../fixtures/catalog/40-real-pilot-export.xlsx', import.meta.url);
  const [table, metadataText] = await Promise.all([
    detectGolden40Table(fixtureUrl),
    readFile(new URL('../../../../fixtures/catalog/40-real-pilot-export.meta.json', import.meta.url), 'utf8'),
  ]);
  const metadata = JSON.parse(metadataText) as {
    source_binding: { source_type: string; data_row_count: number; headers: string[] };
    sanitization: { fixture: string; sheet_name: string; row_count: number };
  };
  assert.equal(table.sourceType, metadata.source_binding.source_type);
  assert.equal(table.sheetName, metadata.sanitization.sheet_name);
  assert.equal(table.headerRowNumber, 1);
  assert.deepEqual(table.headers, metadata.source_binding.headers);
  assert.equal(table.rows.length, metadata.source_binding.data_row_count);
  assert.equal(table.rows.length, metadata.sanitization.row_count);
  assert.equal(metadata.sanitization.fixture, '40-real-pilot-export.xlsx');
  const pilotHeaders = table.headers;
  const pilotRows = table.rows;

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
    sourceSkuPreviewBackend: detectedGolden40Backend({
      table,
      parseRunId,
      parseRunVersion,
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
      sheetName: table.sheetName,
      headerRowNumber: 1,
      headers: pilotHeaders,
      rows: pilotRows.slice(0, 5),
      sourceProductIdentity: 'Item Code',
    }, 201);
    assert.equal(proposal.sourceProductIdentity.recommendedSourceHeader, 'Item Code');

    const profile = await postJson(networkFetch, `${baseUrl}${operatorScope}/mapping-profiles`, {
      proposalId: proposal.proposalId,
      humanConfirmed: true,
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
    assert.deepEqual(sourceSkus.summary, { total: 6144, ready: 6144, errors: 0, warnings: 0 });
    assert.equal(sourceSkus.rows[0].sourceFacts.sourceProductIdentity, '100482');

    let enrichmentProposal = await postJsonOneOf(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-enrichment-proposals`,
      { mappingProfileId, parseRunId, parseRunVersion },
      [201, 202],
    );
    let completedProducts = 0;
    for (let continuation = 0; enrichmentProposal.status === 202 && continuation < 100; continuation += 1) {
      const progress = enrichmentProposal.body.progress as { completedProducts: number; totalProducts: number };
      assert.equal(progress.totalProducts, 6144);
      if (progress.completedProducts === completedProducts) {
        const retryAfterMs = enrichmentProposal.body.retryAfterMs;
        assert.equal(typeof retryAfterMs, 'number', 'unchanged durable progress must include explicit retry timing');
        assert.ok(Number.isSafeInteger(retryAfterMs) && retryAfterMs > 0);
        await new Promise((resolve) => setTimeout(resolve, retryAfterMs));
      } else {
        assert.ok(progress.completedProducts > completedProducts, 'durable product progress must never move backwards');
        completedProducts = progress.completedProducts;
      }
      enrichmentProposal = await postJsonOneOf(
        networkFetch,
        `${baseUrl}${operatorScope}/catalog-enrichment-proposals`,
        { mappingProfileId, parseRunId, parseRunVersion },
        [201, 202],
      );
    }
    assert.equal(enrichmentProposal.status, 201, JSON.stringify(enrichmentProposal.body));
    const enrichmentReview = await postJson(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-enrichment-proposals/${enrichmentProposal.body.proposalId}/accept-ready`,
      { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      201,
    );
    assert.equal(enrichmentReview.accepted.publishableProducts, 6144);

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
    assert.deepEqual(publication.summary, { total: 6144, published: 6144, unpublished: 0 });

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
        query: { limit: 100, search: 'Coca-Cola Original', sort: 'relevance' },
      },
    });
    assert.equal(direct.error, undefined);
    assert.ok(direct.data);
    const directProducts = direct.data.data.products;
    assert.equal(directProducts.length, 1);
    const directCola = directProducts.find((product) => product.id === publishedColaProductId);
    assert.ok(directCola);
    assert.deepEqual(directCola.variants.map((variant) => variant.id).sort(), publishedColaListingIds);

    const catalog = await import('../api/catalog.ts');
    const { getLanding, getPage } = await import('../api/landing.ts');
    const { useCart } = await import('../store/cart.ts');
    cartStore = useCart;

    const customerProducts = await catalog.getAllProducts();
    assert.equal(customerProducts.length, 6140);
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

async function postJsonOneOf(
  networkFetch: typeof globalThis.fetch,
  url: string,
  body: unknown,
  expectedStatuses: readonly number[],
): Promise<{ status: number; body: any }> {
  const response = await networkFetch(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(body),
  });
  const text = await response.text();
  assert.ok(expectedStatuses.includes(response.status), `${text}\n${response.status} not in ${expectedStatuses.join(', ')}`);
  return { status: response.status, body: JSON.parse(text) };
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
        assert.ok(products.length <= 100, `pilot enrichment batch exceeded the bounded product target: ${products.length}`);
        const categoryFor = (name: string) => {
          if (name.startsWith('Coca-Cola')) return 'cold-drinks-juices';
          if (name.startsWith('Orange Sorbet')) return 'ice-creams-frozen-desserts';
          if (name.startsWith('Premium Tea')) return 'tea-coffee-milk-drinks';
          return 'grocery-kitchen';
        };
        const knownFamilyDisplayName = (name: string): string | null => {
          if (name.startsWith('Coca-Cola Original ')) return 'Coca-Cola Original';
          if (name.startsWith('Store-made Wheat Bread ')) return 'Store-made Wheat Bread';
          if (name.startsWith('Orange Sorbet ')) return 'Orange Sorbet';
          if (name.startsWith('Premium Tea ')) return 'Premium Tea';
          return null;
        };
        const familyGroups = new Map<string, {
          displayName: string;
          members: Array<{ productRef: string; sourceName: string }>;
        }>();
        for (const product of products) {
          const displayName = knownFamilyDisplayName(product.sourceName);
          const key = displayName ? `known:${displayName}` : `singleton:${product.productRef}`;
          const group = familyGroups.get(key) ?? {
            displayName: displayName ?? product.sourceName,
            members: [],
          };
          group.members.push(product);
          familyGroups.set(key, group);
        }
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
          families: [...familyGroups.values()].map((family) => ({
            displayName: family.displayName,
            confidence: 0.99,
            members: family.members.map((member) => ({
              productRef: member.productRef,
              variantLabel: member.sourceName,
            })),
          })),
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
