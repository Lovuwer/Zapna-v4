import { getCustomerAppApiClient } from '../api-client';
import { useAddresses } from '../store/addresses';
import { useSession } from '../store/session';
import {
  adaptCatalogCategories,
  type CatalogCategoryWire,
} from './catalog-adapter';
import { ApiError } from './client';
import type { Category, Product } from './types';

const CATEGORY_PAGE_SIZE = 200;
const PRODUCT_PAGE_SIZE = 100;
const MAX_CATALOG_PAGES = 100;

export type ProductSort = 'relevance' | 'price_asc' | 'price_desc' | 'discount';

export interface CatalogBrowseOption {
  value: string | null;
  label: string;
  count: number;
}

export interface CatalogBrandFacetOption {
  value: string;
  label: string;
  count: number;
}

export interface CatalogPriceCapOption {
  value: number;
  label: string;
}

export interface CatalogProductPage {
  products: Product[];
  total: number;
  browse: CatalogBrowseOption[];
  facets: {
    brands: CatalogBrandFacetOption[];
    priceCaps: CatalogPriceCapOption[];
  };
  page: {
    has_more: boolean;
    next_cursor: string | null;
  };
}

export class CatalogApiError extends Error {
  override name = 'CatalogApiError';

  constructor(
    public readonly code:
      | 'scope_unavailable'
      | 'request_failed'
      | 'pagination_limit',
    public readonly status = 0,
  ) {
    super(code);
  }
}

interface CatalogScope {
  storeId: string;
  outletId: string;
}

type CatalogScopeHeaders = {
  'X-Zapna-Store-ID': string;
  'X-Zapna-Outlet-ID': string;
};

interface NativeProductPageResponse {
  data: CatalogProductPage;
}

interface NativeProductDetailResponse {
  data: {
    product: Product;
  };
}

type NativeCatalogResult<T> = {
  data?: T;
  error?: unknown;
  response: { status: number };
};

interface NativeProductCatalogClient {
  GET(
    path: '/v1/catalog/products',
    options: {
      params: {
        header: CatalogScopeHeaders;
        query: {
          limit: number;
          cursor?: string;
          category_id?: string;
          search?: string;
          sort?: ProductSort;
          brand?: string;
          max_price?: number;
          bestseller?: boolean;
          in_stock?: boolean;
        };
      };
    },
  ): Promise<NativeCatalogResult<NativeProductPageResponse>>;
  GET(
    path: '/v1/catalog/products/{product_id}',
    options: {
      params: {
        path: { product_id: string };
        header: CatalogScopeHeaders;
      };
    },
  ): Promise<NativeCatalogResult<NativeProductDetailResponse>>;
}

/**
 * TEMPORARY V5 CONTRACT BRIDGE.
 *
 * Remove when the generated @zapna/api-client-ts contract contains BOTH:
 * - GET /v1/catalog/products
 * - GET /v1/catalog/products/{product_id}
 *
 * Guarded by real-catalog-source-contract.test.mjs, which makes CI reject this bridge as soon as
 * both generated operations exist. Until then, this preserves the shared client's base URL, auth,
 * compatibility headers, and cancellation behavior without weakening its app-wide generated type.
 */
function nativeProductCatalogClient(): NativeProductCatalogClient {
  return getCustomerAppApiClient() as unknown as NativeProductCatalogClient;
}

function currentCatalogScope(): CatalogScope {
  const addressState = useAddresses.getState();
  const selected =
    addressState.addresses.find((address) => address.id === addressState.selectedId) ??
    addressState.addresses[0];
  if (
    selected?.serviceable === true &&
    selected.storeId?.trim() &&
    selected.outletId?.trim()
  ) {
    return { storeId: selected.storeId, outletId: selected.outletId };
  }

  const session = useSession.getState().lastSession;
  if (session?.storeId?.trim() && session.outletId?.trim()) {
    return { storeId: session.storeId, outletId: session.outletId };
  }
  throw new CatalogApiError('scope_unavailable');
}

function scopeHeaders(scope: CatalogScope): CatalogScopeHeaders {
  return {
    'X-Zapna-Store-ID': scope.storeId,
    'X-Zapna-Outlet-ID': scope.outletId,
  };
}

export async function getCategories(): Promise<Category[]> {
  const scope = currentCatalogScope();
  const rows: CatalogCategoryWire[] = [];
  let cursor: string | undefined;
  for (let pageNumber = 0; pageNumber < MAX_CATALOG_PAGES; pageNumber += 1) {
    const result = await getCustomerAppApiClient().GET('/v1/catalog/categories', {
      params: {
        header: scopeHeaders(scope),
        query: {
          limit: CATEGORY_PAGE_SIZE,
          ...(cursor ? { cursor } : {}),
        },
      },
    });
    if (result.error !== undefined || result.data === undefined) {
      throw new CatalogApiError('request_failed', result.response.status);
    }
    rows.push(...result.data.data.categories);
    if (!result.data.data.page.has_more) {
      return adaptCatalogCategories(rows);
    }
    cursor = result.data.data.page.next_cursor;
    if (!cursor) throw new CatalogApiError('request_failed', result.response.status);
  }
  throw new CatalogApiError('pagination_limit');
}

export function resolveCategory(id: string, categories: Category[]): Category | null {
  const root = categories.find((entry) => entry.id === id);
  if (root) return root;
  for (const parent of categories) {
    const child = parent.subcategories.find((entry) => entry.id === id);
    if (child) {
      return {
        id: child.id,
        name: child.name,
        image: child.image,
        subcategories: [],
        sidebar: [child, ...parent.subcategories.filter((entry) => entry.id !== id)],
      };
    }
  }
  return null;
}

export async function getCategory(id: string): Promise<Category> {
  const category = resolveCategory(id, await getCategories());
  if (category) return category;
  throw new ApiError('not_found');
}

function discountOf(product: Product): number {
  const variant = product.variants[0];
  if (!variant || variant.mrp === 0) return 0;
  return (variant.mrp - variant.price) / variant.mrp;
}

export function hasPriceDrop(product: Product): boolean {
  const variant = product.variants[0];
  return variant !== undefined && variant.price < variant.mrp;
}

export function sortProducts(products: Product[], sort?: ProductSort): Product[] {
  if (!sort || sort === 'relevance') return products;
  return [...products].sort((left, right) => {
    if (sort === 'price_asc') {
      return (left.variants[0]?.price ?? 0) - (right.variants[0]?.price ?? 0);
    }
    if (sort === 'price_desc') {
      return (right.variants[0]?.price ?? 0) - (left.variants[0]?.price ?? 0);
    }
    return discountOf(right) - discountOf(left);
  });
}

export function selectCategoryProducts(
  products: Product[],
  categoryId: string,
  subcategoryId?: string,
): Product[] {
  const selectedCategory = subcategoryId ?? categoryId;
  return products.filter(
    (product) =>
      product.categoryId === selectedCategory ||
      product.subcategoryId === selectedCategory,
  );
}

async function listProducts(options: {
  categoryId?: string;
  search?: string;
  sort?: ProductSort;
  brand?: string;
  maxPrice?: number;
  bestseller?: boolean;
  inStock?: boolean;
} = {}): Promise<Product[]> {
  const rows: Product[] = [];
  let cursor: string | undefined;
  for (let pageNumber = 0; pageNumber < MAX_CATALOG_PAGES; pageNumber += 1) {
    const page = await fetchProductPage({ ...options, cursor });
    rows.push(...page.products);
    if (!page.page.has_more) {
      return rows;
    }
    const nextCursor = page.page.next_cursor;
    if (!nextCursor) throw new CatalogApiError('request_failed');
    cursor = nextCursor;
  }
  throw new CatalogApiError('pagination_limit');
}

async function fetchProductPage(options: {
  categoryId?: string;
  search?: string;
  sort?: ProductSort;
  brand?: string;
  maxPrice?: number;
  bestseller?: boolean;
  inStock?: boolean;
  limit?: number;
  cursor?: string;
} = {}): Promise<CatalogProductPage> {
  const scope = currentCatalogScope();
  const result = await nativeProductCatalogClient().GET('/v1/catalog/products', {
    params: {
      header: scopeHeaders(scope),
      query: {
        limit: options.limit ?? PRODUCT_PAGE_SIZE,
        ...(options.cursor ? { cursor: options.cursor } : {}),
        ...(options.categoryId ? { category_id: options.categoryId } : {}),
        ...(options.search ? { search: options.search } : {}),
        ...(options.sort ? { sort: options.sort } : {}),
        ...(options.brand ? { brand: options.brand } : {}),
        ...(options.maxPrice !== undefined ? { max_price: options.maxPrice } : {}),
        ...(options.bestseller !== undefined ? { bestseller: options.bestseller } : {}),
        ...(options.inStock !== undefined ? { in_stock: options.inStock } : {}),
      },
    },
  });
  if (result.error !== undefined || result.data === undefined) {
    throw new CatalogApiError('request_failed', result.response.status);
  }
  return result.data.data;
}

export async function getCategoryProducts(
  categoryId: string,
  options?: { subcategoryId?: string; sort?: ProductSort },
): Promise<Product[]> {
  const selectedCategory = options?.subcategoryId ?? categoryId;
  return listProducts({ categoryId: selectedCategory, sort: options?.sort });
}

export function getAllProducts(): Promise<Product[]> {
  return listProducts();
}

export function searchProducts(query: string): Promise<Product[]> {
  const search = query.trim();
  return search ? listProducts({ search, sort: 'relevance' }) : Promise.resolve([]);
}

export async function searchProductPage(
  query: string,
  options: {
    offset?: number;
    limit?: number;
    categoryId?: string | null;
    sort?: ProductSort;
    brand?: string | null;
    maxPrice?: number | null;
    bestseller?: boolean;
    inStock?: boolean;
  } = {},
): Promise<CatalogProductPage> {
  const search = query.trim();
  if (!search) {
    return {
      products: [],
      total: 0,
      browse: [],
      facets: { brands: [], priceCaps: [] },
      page: { has_more: false, next_cursor: null },
    };
  }
  const offset = Math.max(0, options.offset ?? 0);
  return fetchProductPage({
    search,
    limit: Math.max(1, options.limit ?? PRODUCT_PAGE_SIZE),
    ...(offset > 0 ? { cursor: String(offset) } : {}),
    ...(options.categoryId ? { categoryId: options.categoryId } : {}),
    ...(options.sort ? { sort: options.sort } : {}),
    ...(options.brand ? { brand: options.brand } : {}),
    ...(options.maxPrice !== null && options.maxPrice !== undefined
      ? { maxPrice: options.maxPrice }
      : {}),
    ...(options.bestseller !== undefined ? { bestseller: options.bestseller } : {}),
    ...(options.inStock !== undefined ? { inStock: options.inStock } : {}),
  });
}

export async function getProduct(id: string): Promise<Product> {
  const scope = currentCatalogScope();
  const result = await nativeProductCatalogClient().GET(
    '/v1/catalog/products/{product_id}',
    {
      params: {
        path: { product_id: id },
        header: scopeHeaders(scope),
      },
    },
  );
  if (result.error !== undefined || result.data === undefined) {
    if (result.response.status === 404) throw new ApiError('not_found');
    throw new CatalogApiError('request_failed', result.response.status);
  }
  return result.data.data.product;
}

export async function getProductsByIds(ids: string[]): Promise<Product[]> {
  const results = await Promise.all(
    ids.map(async (id) => {
      try {
        return await getProduct(id);
      } catch (error) {
        if (error instanceof ApiError && error.code === 'not_found') return null;
        throw error;
      }
    }),
  );
  return results.filter((product): product is Product => product !== null);
}
