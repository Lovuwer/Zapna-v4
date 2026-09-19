import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { mock, test } from 'node:test';
import {
  createZapnaApiClient,
  type ZapnaApiClient,
} from '@zapna/api-client-ts';
import {
  buildApp,
  createMemoryImportModule,
} from '../../../api/src/app-test-support.ts';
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

const CUSTOMER_APP_ROOT = fileURLToPath(new URL('../..', import.meta.url));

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

test('Golden 40 publishes once and the real customer catalog consumes that exact live server state through the generated client', async () => {
  const networkFetch = globalThis.fetch.bind(globalThis);
  const fixtureUrl = new URL('../../../../fixtures/catalog/40-real-pilot-export.xlsx', import.meta.url);
  const [workbook, metadataText] = await Promise.all([
    readFile(fixtureUrl),
    readFile(new URL('../../../../fixtures/catalog/40-real-pilot-export.meta.json', import.meta.url), 'utf8'),
  ]);
  const metadata = JSON.parse(metadataText) as {
    source_binding: { source_type: string; data_row_count: number; headers: string[] };
    sanitization: { fixture: string; sheet_name: string; row_count: number };
  };
  assert.equal(metadata.sanitization.fixture, '40-real-pilot-export.xlsx');
  const pilotHeaders = metadata.source_binding.headers;

  const runToken = `${process.pid}-${Date.now()}`;
  activeScope = {
    storeId: `store-golden40-candidate-${runToken}`,
    outletId: `outlet-golden40-candidate-${runToken}`,
  };
  const operatorScope = `/api/v1/stores/${activeScope.storeId}/outlets/${activeScope.outletId}/operator`;
  const provider = stubPilotGemini(pilotHeaders);
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => ({
      actorId: 'owner-issue-98',
      ...activeScope,
      capabilities: [
        'catalog.import.run.create',
        'catalog.import.run.read',
        'catalog.import.validate',
        'catalog.import.apply',
        'mapping.run.create',
        'mapping.suggestion.review',
        'mapping.profile.create',
        'mapping.profile.read',
      ],
    }),
  });
  let cartStore: { getState(): { clear(): void } } | null = null;

  try {
    const baseUrl = await app.listen({ host: '127.0.0.1', port: 0 });
    liveClient = createZapnaApiClient({
      baseUrl,
      fetch: (request) => networkFetch(request),
    });

    const uploadResponse = await networkFetch(`${baseUrl}/api/v1/operator/import-snapshots`, {
      method: 'POST',
      headers: {
        'content-type': 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        'x-zapna-file-name': '40-real-pilot-export.xlsx',
        'idempotency-key': `issue-98-customer-catalog-${runToken}`,
      },
      body: workbook,
    });
    const uploadedText = await uploadResponse.text();
    assert.equal(uploadResponse.status, 201, uploadedText);
    const uploaded = JSON.parse(uploadedText);
    assert.deepEqual(uploaded.detection.tables, [{
      sheetName: metadata.sanitization.sheet_name,
      suggestedHeaderRowNumber: 1,
      headers: pilotHeaders,
      detectedRowCount: metadata.source_binding.data_row_count,
    }]);
    const selected = await putJson(
      networkFetch,
      `${baseUrl}/api/v1/operator/import-snapshots/${encodeURIComponent(uploaded.snapshotId)}/table-selection`,
      {
        expectedVersion: uploaded.version,
        sheetName: metadata.sanitization.sheet_name,
        headerRowNumber: 1,
      },
      200,
    );
    const importSnapshotId = selected.snapshotId as string;
    const importSnapshotVersion = selected.version as number;

    const proposal = await postJson(networkFetch, `${baseUrl}${operatorScope}/mapping-profile-proposals`, {
      aiSampleDisclosureAcknowledged: true,
      importSnapshotId,
      importSnapshotVersion,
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
      importSnapshotId,
      importSnapshotVersion,
      pageSize: 100,
    }, 200);
    assert.deepEqual(sourceSkus.summary, { total: 6144, ready: 6144, errors: 0, warnings: 0 });
    assert.equal(sourceSkus.rows[0].sourceFacts.sourceProductIdentity, '100482');

    const traceIndexes = [0, Math.floor(sourceSkus.summary.total / 2), sourceSkus.summary.total - 1];
    const traceSourceRows = new Map<number, any>();
    let tracePage = sourceSkus;
    let tracePageStart = 0;
    while (traceSourceRows.size < traceIndexes.length) {
      for (const traceIndex of traceIndexes) {
        const relativeIndex = traceIndex - tracePageStart;
        if (relativeIndex >= 0 && relativeIndex < tracePage.rows.length) {
          traceSourceRows.set(traceIndex, tracePage.rows[relativeIndex]);
        }
      }
      if (traceSourceRows.size === traceIndexes.length) break;
      const nextCursor = tracePage.page?.nextCursor;
      assert.equal(typeof nextCursor, 'string', 'trace paging must advance through the server-issued cursor');
      tracePageStart += tracePage.rows.length;
      tracePage = await postJson(networkFetch, `${baseUrl}${operatorScope}/source-sku-previews`, {
        mappingProfileId,
        importSnapshotId,
        importSnapshotVersion,
        pageSize: 100,
        cursor: nextCursor,
      }, 200);
    }
    assert.equal(traceSourceRows.size, traceIndexes.length);

    let enrichmentProposal = await postJsonOneOf(
      networkFetch,
      `${baseUrl}${operatorScope}/catalog-enrichment-proposals`,
      { mappingProfileId, importSnapshotId, importSnapshotVersion },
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
        { mappingProfileId, importSnapshotId, importSnapshotVersion },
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
      importSnapshotId,
      importSnapshotVersion,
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
    assert.deepEqual(customerCola.images, directCola.images);
    assert.deepEqual(
      customerCola.variants.map((variant) => variant.id).sort(),
      directCola.variants.map((variant) => variant.id).sort(),
    );
    const customerSorbet = customerProducts.find((product) => product.name === 'Orange Sorbet');
    assert.equal(customerSorbet?.soldOut, true);
    assert.equal(customerSorbet?.variants.every((variant) => !variant.inStock), true);
    assert.deepEqual(customerSorbet?.images, []);

    for (const traceIndex of traceIndexes) {
      const row = publication.rows[traceIndex];
      assert.ok(row);
      assert.equal(row.status, 'published');
      assert.equal(typeof row.sourceProductIdentity, 'string');
      assert.ok(row.sourceProductIdentity.length > 0);
      assert.equal(typeof row.productId, 'string');
      assert.equal(typeof row.listingId, 'string');

      const sourceRow = traceSourceRows.get(traceIndex);
      assert.ok(sourceRow);
      assert.equal(sourceRow.status, 'ready');
      assert.equal(sourceRow.sourceRowNumber, row.sourceRowNumber);
      assert.equal(sourceRow.sourceFacts.sourceProductIdentity, row.sourceProductIdentity);
      assert.equal(typeof sourceRow.normalized.sellingPricePaise, 'number');
      assert.equal(typeof sourceRow.normalized.onlineStockQuantity, 'number');

      const product = await catalog.getProduct(row.productId);
      assert.equal(product.id, row.productId);
      const variant = product.variants.find((candidate) => candidate.id === row.listingId);
      assert.ok(variant, `published source ${row.sourceProductIdentity} must preserve its exact Store Listing identity`);
      assert.equal(variant.price, sourceRow.normalized.sellingPricePaise);
      assert.equal(variant.mrp, sourceRow.normalized.mrpPaise ?? sourceRow.normalized.sellingPricePaise);
      assert.equal(variant.inStock, sourceRow.normalized.onlineStockQuantity > 0);
      assert.equal(product.soldOut, product.variants.every((candidate) => !candidate.inStock));
    }

    const landing = await getLanding();
    assert.match(JSON.stringify(landing), new RegExp(escapeRegExp(String(published750.listingId))));

    const categoriesPage = await getPage('categories');
    assert.match(JSON.stringify(categoriesPage), /Snacks & drinks/);
    const coldDrinksPage = await getPage('category:snacks-drinks:cold-drinks-juices', 'discount');
    assert.match(JSON.stringify(coldDrinksPage), new RegExp(escapeRegExp(directCola.id)));
    const coldDrinksProductPage = await catalog.getCategoryProductPage('snacks-drinks', {
      subcategoryId: 'cold-drinks-juices',
      sort: 'discount',
    });
    const categoryCola = coldDrinksProductPage.products.find((product) => product.id === publishedColaProductId);
    assert.ok(categoryCola);

    const search = await catalog.searchProducts('Premium Tea');
    assert.deepEqual(search.map((product) => product.name), ['Premium Tea']);
    const filteredSearch = await catalog.searchProductPage('Coca-Cola Original', {
      sort: 'price_asc',
      inStock: true,
      maxPrice: 10000,
    });
    assert.deepEqual(filteredSearch.products.map((product) => product.id), [publishedColaProductId]);

    const pdp = await catalog.getProduct(directCola.id);
    assert.deepEqual(
      pdp.variants.map((variant) => variant.id),
      directCola.variants.map((variant) => variant.id),
    );
    const selectedVariant = pdp.variants.find((variant) => variant.id === published750.listingId);
    assert.ok(selectedVariant);
    assert.equal(selectedVariant.price, 4200);
    assert.equal(selectedVariant.mrp, 4500);
    assert.equal(selectedVariant.inStock, true);

    assertRenderedPublishedProduct(categoryCola, pdp, selectedVariant.id);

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

async function putJson(
  networkFetch: typeof globalThis.fetch,
  url: string,
  body: unknown,
  expectedStatus: number,
): Promise<any> {
  const response = await networkFetch(url, {
    method: 'PUT',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(body),
  });
  const text = await response.text();
  assert.equal(response.status, expectedStatus, text);
  return JSON.parse(text);
}

function assertRenderedPublishedProduct(listingProduct: unknown, pdpProduct: unknown, expectedListingId: string): void {
  const result = spawnSync(
    process.execPath,
    [
      '--import',
      'tsx',
      '--experimental-test-module-mocks',
      '--test',
      './src/adoption/catalog-presentation-behavior.test.ts',
    ],
    {
      cwd: CUSTOMER_APP_ROOT,
      encoding: 'utf8',
      env: {
        ...process.env,
        ZAPNA_ISSUE98_PUBLISHED_PRODUCT: JSON.stringify({ listingProduct, pdpProduct, expectedListingId }),
      },
    },
  );
  assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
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
