import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";
import type {
  CatalogProductRecord,
  CatalogState,
  CatalogVariantRecord,
} from "./catalog-state.js";
import { PHASE1_TAXONOMY } from "./phase1-taxonomy.js";

export interface CustomerCatalogVariant {
  id: string;
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
}

export interface CustomerCatalogProduct {
  id: string;
  name: string;
  images: string[];
  categoryId: string;
  subcategoryId?: string;
  etaMins: number;
  brand?: string;
  isVeg?: boolean;
  tagline?: string;
  soldOut: boolean;
  variants: CustomerCatalogVariant[];
}

type CatalogQueryValue = string | string[] | undefined;

interface CatalogListQuery {
  limit?: CatalogQueryValue;
  cursor?: CatalogQueryValue;
  category_id?: CatalogQueryValue;
  search?: CatalogQueryValue;
  sort?: CatalogQueryValue;
  brand?: CatalogQueryValue;
  max_price?: CatalogQueryValue;
  in_stock?: CatalogQueryValue;
  bestseller?: CatalogQueryValue;
  price_drop?: CatalogQueryValue;
  exclude_product_id?: CatalogQueryValue;
}

interface CategoryListQuery {
  limit?: CatalogQueryValue;
  cursor?: CatalogQueryValue;
}

interface CatalogFilterQuery {
  category_id?: string;
  search?: string;
  brand?: string;
  maxPrice?: number;
  inStock?: boolean;
  bestseller?: boolean;
  priceDrop?: boolean;
  excludedProductIds?: readonly string[];
}

interface CatalogProductParams {
  product_id: string;
}

type CatalogScopeResolution =
  | { ok: true; products: readonly CatalogProductRecord[] }
  | {
      ok: false;
      status: 400 | 404 | 503;
      code: "catalog_scope_required" | "catalog_scope_not_found" | "catalog_persistence_unavailable";
      detail: string;
    };

type CatalogScopeIdsResolution =
  | { ok: true; storeId: string; outletId: string }
  | {
      ok: false;
      status: 400;
      code: "catalog_scope_required";
      detail: string;
    };

const DEFAULT_PRODUCT_PAGE_SIZE = 100;
const MAX_PRODUCT_PAGE_SIZE = 100;
const DEFAULT_CATEGORY_PAGE_SIZE = 200;
const MAX_CATEGORY_PAGE_SIZE = 200;

function compareStableId(left: CatalogVariantRecord, right: CatalogVariantRecord): number {
  return left.id < right.id ? -1 : left.id > right.id ? 1 : 0;
}

function hasUnderstoodInStockPack(variant: CatalogVariantRecord): boolean {
  return variant.inStock &&
    typeof variant.packBaseQuantity === "number" &&
    Number.isFinite(variant.packBaseQuantity) &&
    variant.packBaseQuantity > 0;
}

function compareDefaultFirst(left: CatalogVariantRecord, right: CatalogVariantRecord): number {
  const leftUnderstood = hasUnderstoodInStockPack(left);
  const rightUnderstood = hasUnderstoodInStockPack(right);
  if (leftUnderstood !== rightUnderstood) return leftUnderstood ? -1 : 1;

  if (leftUnderstood && rightUnderstood) {
    const packDifference = left.packBaseQuantity! - right.packBaseQuantity!;
    if (packDifference !== 0) return packDifference;
    const priceDifference = left.price - right.price;
    if (priceDifference !== 0) return priceDifference;
    return compareStableId(left, right);
  }

  if (left.inStock !== right.inStock) return left.inStock ? -1 : 1;
  if (left.inStock && right.inStock) {
    const priceDifference = left.price - right.price;
    if (priceDifference !== 0) return priceDifference;
  }
  return compareStableId(left, right);
}

function toCustomerVariant(record: CatalogVariantRecord): CustomerCatalogVariant {
  return {
    id: record.id,
    label: record.label,
    price: record.price,
    mrp: record.mrp,
    displayPrice: record.displayPrice,
    ...(record.displayOriginalPrice === undefined ? {} : { displayOriginalPrice: record.displayOriginalPrice }),
    ...(record.displayDiscount === undefined ? {} : { displayDiscount: record.displayDiscount }),
    unitLabel: record.unitLabel,
    inStock: record.inStock,
  };
}

export function toCustomerProduct(record: CatalogProductRecord): CustomerCatalogProduct {
  const variants = [...record.variants].sort(compareDefaultFirst).map(toCustomerVariant);
  return {
    id: record.id,
    name: record.name,
    images: [...record.images],
    categoryId: record.categoryId,
    ...(record.subcategoryId === undefined ? {} : { subcategoryId: record.subcategoryId }),
    etaMins: record.etaMins,
    ...(record.brand === undefined ? {} : { brand: record.brand }),
    ...(record.isVeg === undefined ? {} : { isVeg: record.isVeg }),
    ...(record.tagline === undefined ? {} : { tagline: record.tagline }),
    soldOut: variants.every((variant) => !variant.inStock),
    variants,
  };
}

export function toCustomerProducts(records: readonly CatalogProductRecord[]): CustomerCatalogProduct[] {
  return records.map(toCustomerProduct);
}

function exactHeader(value: string | string[] | undefined): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  return !trimmed || trimmed.includes(",") ? null : trimmed;
}

function resolveCatalogScopeIds(headers: IncomingHttpHeaders): CatalogScopeIdsResolution {
  const storeId = exactHeader(headers["x-zapna-store-id"]);
  const outletId = exactHeader(headers["x-zapna-outlet-id"]);
  if (!storeId || !outletId) {
    return {
      ok: false,
      status: 400,
      code: "catalog_scope_required",
      detail: "X-Zapna-Store-ID and X-Zapna-Outlet-ID are required exactly once",
    };
  }
  return { ok: true, storeId, outletId };
}

async function resolveCatalogScope(
  headers: IncomingHttpHeaders,
  catalogState: CatalogState,
): Promise<CatalogScopeResolution> {
  const scope = resolveCatalogScopeIds(headers);
  if (!scope.ok) return scope;

  try {
    const persisted = await catalogState.readScope(scope.storeId, scope.outletId);
    if (persisted) return { ok: true, products: persisted.products };
  } catch {
    return {
      ok: false,
      status: 503,
      code: "catalog_persistence_unavailable",
      detail: "Catalog persistence is unavailable for this store and outlet scope",
    };
  }

  return {
    ok: false,
    status: 404,
    code: "catalog_scope_not_found",
    detail: "No catalog is available for this store and outlet scope",
  };
}

function parsePageSize(value: CatalogQueryValue, defaultValue: number, maxValue: number): number | null {
  if (value === undefined) return defaultValue;
  if (typeof value !== "string") return null;
  const parsed = Number(value);
  return Number.isSafeInteger(parsed) && parsed >= 1 && parsed <= maxValue ? parsed : null;
}

function parseCursor(value: CatalogQueryValue): number | null {
  if (value === undefined) return 0;
  if (typeof value !== "string") return null;
  const parsed = Number(value);
  return Number.isSafeInteger(parsed) && parsed >= 0 ? parsed : null;
}

function readOptionalScalarFilter(value: CatalogQueryValue): string | undefined | null {
  if (value === undefined) return undefined;
  return typeof value === "string" ? value : null;
}

function readOptionalStringListFilter(value: CatalogQueryValue): readonly string[] | undefined | null {
  if (value === undefined) return undefined;
  const values = Array.isArray(value) ? value : [value];
  if (values.length > 100) return null;
  const normalized = values.map((entry) => entry.trim());
  if (normalized.some((entry) => entry.length === 0)) return null;
  return [...new Set(normalized)];
}

function filterProducts(products: readonly CatalogProductRecord[], query: CatalogFilterQuery): readonly CatalogProductRecord[] {
  const category = query.category_id?.trim();
  const search = query.search?.trim().toLowerCase();
  const brand = query.brand?.trim().toLowerCase();
  const excludedProductIds = new Set(query.excludedProductIds ?? []);
  return products.filter((product) => {
    if (excludedProductIds.has(product.id)) return false;
    if (query.bestseller === true) return false;
    if (category && product.categoryId !== category && product.subcategoryId !== category) return false;
    if (brand && product.brand?.toLowerCase() !== brand) return false;
    if (query.maxPrice !== undefined) {
      const defaultVariant = [...product.variants].sort(compareDefaultFirst)[0];
      if (!defaultVariant || defaultVariant.price > query.maxPrice) return false;
    }
    if (query.priceDrop !== undefined) {
      const defaultVariant = [...product.variants].sort(compareDefaultFirst)[0];
      const hasPriceDrop = defaultVariant !== undefined && defaultVariant.price < defaultVariant.mrp;
      if (hasPriceDrop !== query.priceDrop) return false;
    }
    if (query.inStock !== undefined && product.variants.some((variant) => variant.inStock) !== query.inStock) {
      return false;
    }
    if (!search) return true;
    return product.name.toLowerCase().includes(search) ||
      product.brand?.toLowerCase().includes(search) === true ||
      product.variants.some((variant) =>
        variant.label.toLowerCase().includes(search) ||
        variant.source?.rawName.toLowerCase().includes(search) === true ||
        variant.source?.barcode?.toLowerCase().includes(search) === true
      );
  });
}

function relevanceScore(product: CustomerCatalogProduct, search: string): number {
  const normalized = search.trim().toLowerCase();
  if (!normalized) return 0;
  const name = product.name.toLowerCase();
  if (name === normalized) return 600;
  if (name.startsWith(normalized)) return 500;
  if (name.includes(normalized)) return 400;
  const brand = product.brand?.toLowerCase();
  if (brand === normalized) return 300;
  if (brand?.startsWith(normalized)) return 200;
  if (brand?.includes(normalized)) return 100;
  return 0;
}

function sortProducts(
  products: CustomerCatalogProduct[],
  sort: string | undefined,
  search: string | undefined,
): CustomerCatalogProduct[] {
  if (sort === "relevance" && search?.trim()) {
    return [...products].sort((left, right) =>
      relevanceScore(right, search) - relevanceScore(left, search) ||
      left.name.localeCompare(right.name) ||
      left.id.localeCompare(right.id)
    );
  }
  if (sort === "discount") {
    return [...products].sort((left, right) => {
      const leftVariant = left.variants[0];
      const rightVariant = right.variants[0];
      const leftDiscount = leftVariant && leftVariant.mrp > 0
        ? (leftVariant.mrp - leftVariant.price) / leftVariant.mrp
        : 0;
      const rightDiscount = rightVariant && rightVariant.mrp > 0
        ? (rightVariant.mrp - rightVariant.price) / rightVariant.mrp
        : 0;
      return rightDiscount - leftDiscount || left.id.localeCompare(right.id);
    });
  }
  if (sort === "price_desc") {
    return [...products].sort((left, right) =>
      (right.variants[0]?.price ?? 0) - (left.variants[0]?.price ?? 0) || left.id.localeCompare(right.id)
    );
  }
  if (sort !== "price_asc") return products;
  return [...products].sort((left, right) =>
    (left.variants[0]?.price ?? 0) - (right.variants[0]?.price ?? 0) || left.id.localeCompare(right.id)
  );
}

function parseOptionalMoneyFilter(value: CatalogQueryValue): number | undefined | null {
  if (value === undefined) return undefined;
  if (typeof value !== "string") return null;
  const parsed = Number(value);
  return Number.isSafeInteger(parsed) && parsed >= 0 ? parsed : null;
}

function parseOptionalBooleanFilter(value: CatalogQueryValue): boolean | undefined | null {
  if (value === undefined) return undefined;
  if (value === "true") return true;
  if (value === "false") return false;
  return null;
}

function buildBrowseOptions(products: readonly CustomerCatalogProduct[]) {
  const counts = new Map<string, number>();
  for (const product of products) {
    const categoryId = product.subcategoryId ?? product.categoryId;
    counts.set(categoryId, (counts.get(categoryId) ?? 0) + 1);
  }
  const taxonomyOrder = new Map(
    PHASE1_TAXONOMY.map((category, index) => [category.categoryId, index] as const),
  );
  return [
    { value: null, label: "All", count: products.length },
    ...[...counts.entries()]
      .sort(([left], [right]) =>
        (taxonomyOrder.get(left) ?? Number.MAX_SAFE_INTEGER) -
          (taxonomyOrder.get(right) ?? Number.MAX_SAFE_INTEGER) ||
        left.localeCompare(right)
      )
      .map(([value, count]) => ({
        value,
        label: PHASE1_TAXONOMY.find((category) => category.categoryId === value)?.displayName ?? value,
        count,
      })),
  ];
}

function buildFacetOptions(products: readonly CustomerCatalogProduct[]) {
  const brandCounts = new Map<string, { label: string; count: number }>();
  for (const product of products) {
    if (!product.brand) continue;
    const key = product.brand.toLocaleLowerCase("en-US");
    const current = brandCounts.get(key);
    brandCounts.set(key, { label: current?.label ?? product.brand, count: (current?.count ?? 0) + 1 });
  }

  const priceLabels = new Map<number, string>();
  for (const product of products) {
    const variant = product.variants[0];
    if (variant) priceLabels.set(variant.price, variant.displayPrice);
  }
  const prices = [...priceLabels.keys()].sort((left, right) => left - right);
  const selectedPrices = prices.length <= 4
    ? prices
    : [...new Set([0.25, 0.5, 0.75, 1].map((fraction) =>
        prices[Math.max(0, Math.ceil(prices.length * fraction) - 1)]!
      ))];

  return {
    brands: [...brandCounts.entries()]
      .sort(([left], [right]) => left.localeCompare(right))
      .map(([, brand]) => ({ value: brand.label, label: brand.label, count: brand.count })),
    priceCaps: selectedPrices.map((value) => ({
      value,
      label: `Up to ${priceLabels.get(value) ?? ""}`,
    })),
    priceDropCount: products.filter((product) => {
      const variant = product.variants[0];
      return variant !== undefined && variant.price < variant.mrp;
    }).length,
  };
}

export function registerCustomerCatalogRoutes(app: FastifyInstance, catalogState: CatalogState): void {
  app.get<{ Querystring: CategoryListQuery }>(
    "/v1/catalog/categories",
    async (request, reply) => {
      const scope = await resolveCatalogScope(request.headers, catalogState);
      if (!scope.ok) {
        return reply.code(scope.status).send({ error: { code: scope.code, detail: scope.detail } });
      }

      const limit = parsePageSize(request.query.limit, DEFAULT_CATEGORY_PAGE_SIZE, MAX_CATEGORY_PAGE_SIZE);
      const offset = parseCursor(request.query.cursor);
      if (limit === null || offset === null) {
        return reply.code(400).send({
          error: {
            code: "invalid_catalog_pagination",
            detail: "limit must be 1-200 and cursor must be a non-negative integer",
          },
        });
      }

      const pageRows = PHASE1_TAXONOMY.slice(offset, offset + limit);
      const nextOffset = offset + pageRows.length;
      const hasMore = nextOffset < PHASE1_TAXONOMY.length;
      return {
        data: {
          categories: pageRows.map((category) => ({
            category_id: category.categoryId,
            display_name: category.displayName,
            ...(category.parentCategoryId === undefined
              ? {}
              : { parent_category_id: category.parentCategoryId }),
            sort_order: category.sortOrder,
          })),
          page: {
            has_more: hasMore,
            next_cursor: hasMore ? String(nextOffset) : null,
          },
        },
      };
    },
  );

  app.get<{ Querystring: CatalogListQuery }>(
    "/v1/catalog/products",
    async (request, reply) => {
      const scope = await resolveCatalogScope(request.headers, catalogState);
      if (!scope.ok) {
        return reply.code(scope.status).send({ error: { code: scope.code, detail: scope.detail } });
      }

      const limit = parsePageSize(request.query.limit, DEFAULT_PRODUCT_PAGE_SIZE, MAX_PRODUCT_PAGE_SIZE);
      const offset = parseCursor(request.query.cursor);
      if (limit === null || offset === null) {
        return reply.code(400).send({
          error: {
            code: "invalid_catalog_pagination",
            detail: "limit must be 1-100 and cursor must be a non-negative integer",
          },
        });
      }

      const categoryId = readOptionalScalarFilter(request.query.category_id);
      const search = readOptionalScalarFilter(request.query.search);
      const sort = readOptionalScalarFilter(request.query.sort);
      const brand = readOptionalScalarFilter(request.query.brand);
      const maxPrice = parseOptionalMoneyFilter(request.query.max_price);
      const inStock = parseOptionalBooleanFilter(request.query.in_stock);
      const bestseller = parseOptionalBooleanFilter(request.query.bestseller);
      const priceDrop = parseOptionalBooleanFilter(request.query.price_drop);
      const excludedProductIds = readOptionalStringListFilter(request.query.exclude_product_id);
      if (categoryId === null || search === null || sort === null || brand === null || maxPrice === null || inStock === null || bestseller === null || priceDrop === null || excludedProductIds === null) {
        return reply.code(400).send({
          error: {
            code: "invalid_catalog_query",
            detail: "catalog filters are invalid or exceed their supported cardinality",
          },
        });
      }

      const searchProducts = filterProducts(scope.products, {
        ...(search === undefined ? {} : { search }),
      });
      const categoryProducts = filterProducts(searchProducts, {
        ...(categoryId === undefined ? {} : { category_id: categoryId }),
      });
      const browse = buildBrowseOptions(searchProducts.map(toCustomerProduct));
      const facets = buildFacetOptions(categoryProducts.map(toCustomerProduct));
      const products = sortProducts(filterProducts(categoryProducts, {
        ...(brand === undefined ? {} : { brand }),
        ...(maxPrice === undefined ? {} : { maxPrice }),
        ...(inStock === undefined ? {} : { inStock }),
        ...(bestseller === undefined ? {} : { bestseller }),
        ...(priceDrop === undefined ? {} : { priceDrop }),
        ...(excludedProductIds === undefined ? {} : { excludedProductIds }),
      }).map(toCustomerProduct), sort, search);
      const pageProducts = products.slice(offset, offset + limit);
      const nextOffset = offset + pageProducts.length;
      const hasMore = nextOffset < products.length;
      return {
        data: {
          products: pageProducts,
          total: products.length,
          browse,
          facets,
          page: {
            has_more: hasMore,
            next_cursor: hasMore ? String(nextOffset) : null,
          },
        },
      };
    },
  );

  app.get<{ Params: CatalogProductParams }>(
    "/v1/catalog/products/:product_id",
    async (request, reply) => {
      const scope = resolveCatalogScopeIds(request.headers);
      if (!scope.ok) {
        return reply.code(scope.status).send({ error: { code: scope.code, detail: scope.detail } });
      }

      let lookup;
      try {
        lookup = await catalogState.readProduct(scope.storeId, scope.outletId, request.params.product_id);
      } catch {
        return reply.code(503).send({
          error: {
            code: "catalog_persistence_unavailable",
            detail: "Catalog persistence is unavailable for this store and outlet scope",
          },
        });
      }
      if (!lookup.scopeExists) {
        return reply.code(404).send({
          error: {
            code: "catalog_scope_not_found",
            detail: "No catalog is available for this store and outlet scope",
          },
        });
      }
      if (!lookup.product) {
        return reply.code(404).send({
          error: {
            code: "catalog_product_not_found",
            detail: "No customer Product exists for this Product identity in this store scope",
          },
        });
      }
      return { data: { product: toCustomerProduct(lookup.product) } };
    },
  );
}
