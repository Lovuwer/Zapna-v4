import { getCustomerAppApiClient } from '../api-client';
import { useAddresses } from '../store/addresses';
import { useSession } from '../store/session';
import {
  adaptCatalogCategories,
  adaptCatalogListing,
  type CatalogCategoryWire,
  type CatalogListingWire,
} from './catalog-adapter';
import { ApiError } from './client';
import type { Category, Product } from './types';

const CATEGORY_PAGE_SIZE = 200;
const LISTING_PAGE_SIZE = 100;
const MAX_CATALOG_PAGES = 100;

export type ProductSort = 'price_asc' | 'price_desc' | 'discount';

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

function scopeHeaders(scope: CatalogScope): {
  'X-Zapna-Store-ID': string;
  'X-Zapna-Outlet-ID': string;
} {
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
  if (!sort) return products;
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
} = {}): Promise<Product[]> {
  const scope = currentCatalogScope();
  const rows: CatalogListingWire[] = [];
  let cursor: string | undefined;
  for (let pageNumber = 0; pageNumber < MAX_CATALOG_PAGES; pageNumber += 1) {
    const result = await getCustomerAppApiClient().GET('/v1/catalog/listings', {
      params: {
        header: scopeHeaders(scope),
        query: {
          limit: LISTING_PAGE_SIZE,
          ...(cursor ? { cursor } : {}),
          ...(options.categoryId ? { category_id: options.categoryId } : {}),
          ...(options.search ? { search: options.search } : {}),
        },
      },
    });
    if (result.error !== undefined || result.data === undefined) {
      throw new CatalogApiError('request_failed', result.response.status);
    }
    rows.push(...result.data.data.listings);
    if (!result.data.data.page.has_more) {
      return rows.map(adaptCatalogListing);
    }
    cursor = result.data.data.page.next_cursor;
    if (!cursor) throw new CatalogApiError('request_failed', result.response.status);
  }
  throw new CatalogApiError('pagination_limit');
}

export async function getCategoryProducts(
  categoryId: string,
  options?: { subcategoryId?: string; sort?: ProductSort },
): Promise<Product[]> {
  const selectedCategory = options?.subcategoryId ?? categoryId;
  return sortProducts(
    await listProducts({ categoryId: selectedCategory }),
    options?.sort,
  );
}

export function getAllProducts(): Promise<Product[]> {
  return listProducts();
}

export function searchProducts(query: string): Promise<Product[]> {
  const search = query.trim();
  return search ? listProducts({ search }) : Promise.resolve([]);
}

export async function getProduct(id: string): Promise<Product> {
  const scope = currentCatalogScope();
  const result = await getCustomerAppApiClient().GET('/v1/catalog/listings/{listing_id}', {
    params: {
      path: { listing_id: id },
      header: scopeHeaders(scope),
    },
  });
  if (result.error !== undefined || result.data === undefined) {
    if (result.response.status === 404) throw new ApiError('not_found');
    throw new CatalogApiError('request_failed', result.response.status);
  }
  return adaptCatalogListing(result.data.data.listing);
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
