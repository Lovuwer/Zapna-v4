import assert from 'node:assert/strict';
import { mock, test } from 'node:test';

const apiCalls: Array<{
  path: string;
  options: Record<string, unknown> | undefined;
}> = [];

const cocaCola = {
  id: 'product:coca-cola-original',
  name: 'Coca-Cola Original',
  images: ['https://cdn.zapna.test/coca-cola.jpg'],
  categoryId: 'snacks-drinks',
  subcategoryId: 'cold-drinks-juices',
  etaMins: 0,
  brand: 'Coca-Cola',
  soldOut: false,
  variants: [
    {
      id: 'listing:coca-cola:250ml',
      label: '250 ml',
      price: 2000,
      mrp: 2000,
      displayPrice: '₹20',
      unitLabel: '250 ml',
      inStock: true,
    },
    {
      id: 'listing:coca-cola:750ml',
      label: '750 ml',
      price: 4200,
      mrp: 4500,
      displayPrice: '₹42',
      displayOriginalPrice: '₹45',
      displayDiscount: '7% OFF',
      unitLabel: '750 ml',
      inStock: true,
    },
    {
      id: 'listing:coca-cola:2l',
      label: '2 L',
      price: 9500,
      mrp: 10000,
      displayPrice: '₹95',
      displayOriginalPrice: '₹100',
      displayDiscount: '5% OFF',
      unitLabel: '2 L',
      inStock: false,
    },
  ],
};

const orangeSorbet = {
  id: 'product:orange-sorbet',
  name: 'Orange Sorbet',
  images: [],
  categoryId: 'ice-creams-frozen-desserts',
  etaMins: 0,
  soldOut: true,
  variants: [
    {
      id: 'listing:orange-sorbet:100ml',
      label: '100 ml',
      price: 6000,
      mrp: 6000,
      displayPrice: '₹60',
      unitLabel: '100 ml',
      inStock: false,
    },
    {
      id: 'listing:orange-sorbet:500ml',
      label: '500 ml',
      price: 18000,
      mrp: 18000,
      displayPrice: '₹180',
      unitLabel: '500 ml',
      inStock: false,
    },
  ],
};

const categories = [
  {
    category_id: 'snacks-drinks',
    display_name: 'Snacks & Drinks',
    sort_order: 10,
  },
  {
    category_id: 'cold-drinks-juices',
    display_name: 'Cold Drinks & Juices',
    parent_category_id: 'snacks-drinks',
    sort_order: 20,
  },
];

const apiClient = {
  GET: async (path: string, options?: Record<string, unknown>) => {
    apiCalls.push({ path, options });

    if (path === '/v1/catalog/categories') {
      return ok({
        categories,
        page: { has_more: false, next_cursor: null },
      });
    }

    if (path === '/v1/catalog/products/{product_id}') {
      return ok({ product: cocaCola });
    }

    if (path === '/v1/catalog/products') {
      const query = requestQuery(options);
      const priceDropOnly = query.price_drop === true;
      const boundedDealRail = priceDropOnly && query.limit === 8 && query.category_id === undefined;
      const categoryOnly = query.category_id === 'cold-drinks-juices';
      const products = priceDropOnly || categoryOnly
        ? [cocaCola]
        : [cocaCola, orangeSorbet];
      return ok({
        products,
        total: boundedDealRail ? 101 : products.length,
        browse: [],
        facets: {
          brands: [{ value: 'Coca-Cola', label: 'Coca-Cola', count: 1 }],
          priceCaps: [{ value: 9500, label: 'Up to ₹95' }],
          priceDropCount: 1,
        },
        page: boundedDealRail
          ? { has_more: true, next_cursor: '8' }
          : { has_more: false, next_cursor: null },
      });
    }

    throw new Error(`unexpected GET ${path}`);
  },
};

mock.module(new URL('../api-client.ts', import.meta.url).href, {
  namedExports: {
    getCustomerAppApiClient: () => apiClient,
  },
});

mock.module(new URL('../store/addresses.ts', import.meta.url).href, {
  namedExports: {
    useAddresses: {
      getState: () => ({
        selectedId: 'address-1',
        addresses: [{
          id: 'address-1',
          serviceable: true,
          storeId: 'store-1',
          outletId: 'outlet-1',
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

test('Gate I executes the native Product catalog through landing, PDP, and exact-variant cart adoption', async () => {
  apiCalls.length = 0;
  const catalog = await import('../api/catalog.ts');
  const { getLanding, getPage } = await import('../api/landing.ts');
  const { useCart } = await import('../store/cart.ts');

  const allProducts = await catalog.getAllProducts();
  assert.equal(allProducts.length, 2);
  assert.equal(allProducts[0]?.variants.length, 3);
  assert.equal(allProducts[1]?.soldOut, true);
  assert.equal(allProducts[0]?.variants[1]?.displayPrice, '₹42');
  assert.equal(allProducts[0]?.variants[1]?.displayOriginalPrice, '₹45');

  apiCalls.length = 0;
  const dealProducts = await catalog.getPriceDropProducts(8, ['product:already-in-cart']);
  assert.deepEqual(dealProducts.map((product) => product.id), [cocaCola.id]);
  const dealCalls = apiCalls.filter((call) => call.path === '/v1/catalog/products');
  assert.equal(dealCalls.length, 1);
  assert.deepEqual(requestQuery(dealCalls[0]?.options), {
    limit: 8,
    sort: 'discount',
    in_stock: true,
    price_drop: true,
    exclude_product_id: ['product:already-in-cart'],
  });

  const landing = await getLanding();
  assert.match(JSON.stringify(landing), /listing:coca-cola:750ml/);
  assert.match(JSON.stringify(landing), /"soldOut":true/);

  await getPage('category:snacks-drinks:cold-drinks-juices', 'discount');
  const unfilteredCategoryProductCalls = apiCalls.filter((call) => {
    if (call.path !== '/v1/catalog/products') return false;
    const query = requestQuery(call.options);
    return query.category_id === 'cold-drinks-juices';
  });
  assert.equal(unfilteredCategoryProductCalls.length, 1);
  const unfilteredCategoryProductCall = unfilteredCategoryProductCalls[0];
  assert.ok(unfilteredCategoryProductCall);
  assert.equal(requestQuery(unfilteredCategoryProductCall.options).sort, 'discount');
  assert.equal('price_drop' in requestQuery(unfilteredCategoryProductCall.options), false);

  apiCalls.length = 0;

  const categoryPage = await getPage(
    'category:snacks-drinks:cold-drinks-juices',
    'discount',
    true,
  );
  assert.equal(categoryPage.success.facets?.[0]?.value, 'price_drop');
  assert.equal(categoryPage.success.facets?.[0]?.count, 1);
  assert.match(JSON.stringify(categoryPage), /listing:coca-cola:2l/);

  const categoryProductCalls = apiCalls.filter((call) => {
    if (call.path !== '/v1/catalog/products') return false;
    const query = requestQuery(call.options);
    return query.category_id === 'cold-drinks-juices';
  });
  assert.equal(categoryProductCalls.length, 1);
  const categoryProductCall = categoryProductCalls[0];
  assert.ok(categoryProductCall);
  assert.equal(requestQuery(categoryProductCall.options).sort, 'discount');
  assert.deepEqual(requestHeaders(categoryProductCall.options), {
    'X-Zapna-Store-ID': 'store-1',
    'X-Zapna-Outlet-ID': 'outlet-1',
  });
  assert.equal(requestQuery(categoryProductCall.options).price_drop, true);

  const pdp = await catalog.getProduct(cocaCola.id);
  assert.deepEqual(
    pdp.variants.map((variant) => variant.id),
    cocaCola.variants.map((variant) => variant.id),
  );

  useCart.getState().clear();
  const selectedVariant = pdp.variants[1];
  assert.ok(selectedVariant);
  useCart.getState().add(pdp, selectedVariant);

  const cart = useCart.getState();
  assert.deepEqual(cart.lines, [{
    productId: cocaCola.id,
    variantId: 'listing:coca-cola:750ml',
    name: 'Coca-Cola Original',
    image: 'https://cdn.zapna.test/coca-cola.jpg',
    label: '750 ml',
    qty: 1,
  }]);
  assert.equal(cart.mutation?.productId, cocaCola.id);
  assert.equal(cart.mutation?.variantId, 'listing:coca-cola:750ml');
});

function ok(data: unknown) {
  return {
    data: { data },
    error: undefined,
    response: { status: 200 },
  };
}

function requestQuery(options: Record<string, unknown> | undefined): Record<string, unknown> {
  return requestParams(options).query ?? {};
}

function requestHeaders(options: Record<string, unknown> | undefined): Record<string, unknown> {
  return requestParams(options).header ?? {};
}

function requestParams(options: Record<string, unknown> | undefined): {
  query?: Record<string, unknown>;
  header?: Record<string, unknown>;
} {
  const params = options?.params;
  if (typeof params !== 'object' || params === null) return {};
  return params as {
    query?: Record<string, unknown>;
    header?: Record<string, unknown>;
  };
}
