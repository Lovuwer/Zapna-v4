import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";

interface CustomerCatalogVariant {
  /** Exact Store Listing identity used by cart and checkout. */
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

interface CustomerCatalogProduct {
  /** Stable customer Product-family identity. Never a Store Listing id. */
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

interface CatalogVariantRecord extends CustomerCatalogVariant {
  /**
   * Normalized quantity in the Product family's comparable base unit. Undefined means the
   * pack is not understood well enough to participate in the smallest-pack rule.
   */
  packBaseQuantity?: number;
}

type CatalogProductRecord = Omit<CustomerCatalogProduct, "soldOut" | "variants"> & {
  variants: readonly CatalogVariantRecord[];
};

interface CatalogScopeRecord {
  storeId: string;
  outletId: string;
  products: readonly CatalogProductRecord[];
}

type CatalogQueryValue = string | string[] | undefined;

interface CatalogListQuery {
  limit?: string | string[];
  cursor?: string | string[];
  category_id?: string | string[];
  search?: string | string[];
}

interface CatalogFilterQuery {
  category_id?: string;
  search?: string;
}

interface CatalogProductParams {
  product_id: string;
}

type CatalogScopeResolution =
  | { ok: true; products: readonly CatalogProductRecord[] }
  | {
      ok: false;
      status: 400 | 404;
      code: "catalog_scope_required" | "catalog_scope_not_found";
      detail: string;
    };

const DEFAULT_PAGE_SIZE = 100;
const MAX_PAGE_SIZE = 100;

/**
 * T01 deliberately starts with native Product-family records rather than adapting v4 listings.
 * Later import tracer bullets replace these server-owned scope records with persisted store/outlet
 * context, canonical Products and Store Listings without changing the customer HTTP contract.
 */
const PILOT_CATALOG: readonly CatalogProductRecord[] = [
  {
    id: "product:coca-cola-original",
    name: "Coca-Cola Original Taste",
    brand: "Coca-Cola",
    // No fake media URL: missing imagery deliberately exercises ProductArtwork's safe fallback.
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "cold-drinks-juices",
    etaMins: 0,
    variants: [
      {
        id: "listing:coca-cola-original:750ml",
        label: "750 ml",
        price: 4000,
        mrp: 4500,
        displayPrice: "₹40",
        displayOriginalPrice: "₹45",
        displayDiscount: "11% OFF",
        unitLabel: "750 ml",
        inStock: true,
        packBaseQuantity: 750,
      },
      {
        id: "listing:coca-cola-original:2l",
        label: "2 L",
        price: 9500,
        mrp: 10000,
        displayPrice: "₹95",
        displayOriginalPrice: "₹100",
        displayDiscount: "5% OFF",
        unitLabel: "2 L",
        inStock: false,
        packBaseQuantity: 2000,
      },
      {
        id: "listing:coca-cola-original:250ml",
        label: "250 ml",
        price: 2000,
        mrp: 2000,
        displayPrice: "₹20",
        unitLabel: "250 ml",
        inStock: true,
        packBaseQuantity: 250,
      },
    ],
  },
  {
    id: "product:festival-sweets",
    name: "Assorted Festival Sweets",
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "sweet-corner",
    etaMins: 0,
    variants: [
      {
        id: "listing:festival-sweets:family-box",
        label: "Family box",
        price: 14900,
        mrp: 14900,
        displayPrice: "₹149",
        unitLabel: "Family box",
        inStock: true,
      },
      {
        id: "listing:festival-sweets:value-box",
        label: "Value box",
        price: 9900,
        mrp: 9900,
        displayPrice: "₹99",
        unitLabel: "Value box",
        inStock: true,
      },
    ],
  },
  {
    id: "product:orange-sorbet",
    name: "Orange Sorbet",
    images: [],
    // Root taxonomy id is canonical; no unverified subcategory is invented for this tracer record.
    categoryId: "ice-creams-frozen-desserts",
    etaMins: 0,
    variants: [
      {
        id: "listing:orange-sorbet:b",
        label: "500 ml",
        price: 18000,
        mrp: 18000,
        displayPrice: "₹180",
        unitLabel: "500 ml",
        inStock: false,
        packBaseQuantity: 500,
      },
      {
        id: "listing:orange-sorbet:a",
        label: "100 ml",
        price: 6000,
        mrp: 6000,
        displayPrice: "₹60",
        unitLabel: "100 ml",
        inStock: false,
        packBaseQuantity: 100,
      },
    ],
  },
];

/**
 * A second recognized scope proves that a shared canonical Product does not imply shared
 * Store Listing identity or shared store-owned commerce facts.
 */
const SECONDARY_CATALOG: readonly CatalogProductRecord[] = [
  {
    id: "product:coca-cola-original",
    name: "Coca-Cola Original Taste",
    brand: "Coca-Cola",
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "cold-drinks-juices",
    etaMins: 0,
    variants: [
      {
        id: "listing:secondary:coca-cola-original:250ml",
        label: "250 ml",
        price: 2300,
        mrp: 2500,
        displayPrice: "₹23",
        displayOriginalPrice: "₹25",
        displayDiscount: "8% OFF",
        unitLabel: "250 ml",
        inStock: false,
        packBaseQuantity: 250,
      },
      {
        id: "listing:secondary:coca-cola-original:750ml",
        label: "750 ml",
        price: 4300,
        mrp: 4500,
        displayPrice: "₹43",
        displayOriginalPrice: "₹45",
        displayDiscount: "4% OFF",
        unitLabel: "750 ml",
        inStock: false,
        packBaseQuantity: 750,
      },
    ],
  },
];

/**
 * Server-authoritative scope registry for the T01 in-memory seam. A request can select only an
 * exact recognized store/outlet pair; missing, ambiguous, or mismatched headers never fall back
 * to another store's catalog. Persistence later replaces this registry, not that validation rule.
 */
const CATALOG_SCOPES: readonly CatalogScopeRecord[] = [
  {
    storeId: "store:pilot",
    outletId: "outlet:pilot",
    products: PILOT_CATALOG,
  },
  {
    storeId: "store:secondary",
    outletId: "outlet:secondary",
    products: SECONDARY_CATALOG,
  },
];

function compareStableId(left: CatalogVariantRecord, right: CatalogVariantRecord): number {
  if (left.id < right.id) return -1;
  if (left.id > right.id) return 1;
  return 0;
}

function hasUnderstoodInStockPack(variant: CatalogVariantRecord): boolean {
  return (
    variant.inStock &&
    typeof variant.packBaseQuantity === "number" &&
    Number.isFinite(variant.packBaseQuantity) &&
    variant.packBaseQuantity > 0
  );
}

/**
 * ADR 0003 / V5-002 default rule. ProductCard and PDP intentionally treat variants[0] as default:
 * 1. smallest understood in-stock pack;
 * 2. otherwise lowest-priced in-stock variant;
 * 3. otherwise stable Store Listing identity ordering.
 */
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
    return compareStableId(left, right);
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
    ...(record.displayOriginalPrice === undefined
      ? {}
      : { displayOriginalPrice: record.displayOriginalPrice }),
    ...(record.displayDiscount === undefined
      ? {}
      : { displayDiscount: record.displayDiscount }),
    unitLabel: record.unitLabel,
    inStock: record.inStock,
  };
}

function toCustomerProduct(record: CatalogProductRecord): CustomerCatalogProduct {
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

function exactHeader(value: string | string[] | undefined): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  // Node may expose repeated headers as an array or a comma-joined value; reject either form.
  if (!trimmed || trimmed.includes(",")) return null;
  return trimmed;
}

function resolveCatalogScope(headers: IncomingHttpHeaders): CatalogScopeResolution {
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

  const scope = CATALOG_SCOPES.find(
    (candidate) => candidate.storeId === storeId && candidate.outletId === outletId,
  );
  if (!scope) {
    return {
      ok: false,
      status: 404,
      code: "catalog_scope_not_found",
      detail: "No catalog is available for this store and outlet scope",
    };
  }

  return { ok: true, products: scope.products };
}

function parsePageSize(value: CatalogQueryValue): number | null {
  if (value === undefined) return DEFAULT_PAGE_SIZE;
  if (typeof value !== "string") return null;
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed) || parsed < 1 || parsed > MAX_PAGE_SIZE) return null;
  return parsed;
}

function parseCursor(value: CatalogQueryValue): number | null {
  if (value === undefined) return 0;
  if (typeof value !== "string") return null;
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed) || parsed < 0) return null;
  return parsed;
}

function readOptionalScalarFilter(value: CatalogQueryValue): string | undefined | null {
  if (value === undefined) return undefined;
  return typeof value === "string" ? value : null;
}

function filterProducts(
  products: CustomerCatalogProduct[],
  query: CatalogFilterQuery,
): CustomerCatalogProduct[] {
  const category = query.category_id?.trim();
  const search = query.search?.trim().toLowerCase();
  return products.filter((product) => {
    if (category && product.categoryId !== category && product.subcategoryId !== category) {
      return false;
    }
    if (!search) return true;
    return (
      product.name.toLowerCase().includes(search) ||
      product.brand?.toLowerCase().includes(search) === true ||
      product.variants.some((variant) => variant.label.toLowerCase().includes(search))
    );
  });
}

export function registerCustomerCatalogRoutes(app: FastifyInstance): void {
  app.get<{ Querystring: CatalogListQuery }>(
    "/v1/catalog/products",
    async (request, reply) => {
      const scope = resolveCatalogScope(request.headers);
      if (!scope.ok) {
        return reply.code(scope.status).send({
          error: { code: scope.code, detail: scope.detail },
        });
      }

      const limit = parsePageSize(request.query.limit);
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
      if (categoryId === null || search === null) {
        return reply.code(400).send({
          error: {
            code: "invalid_catalog_query",
            detail: "category_id and search must each be supplied at most once",
          },
        });
      }

      const products = filterProducts(scope.products.map(toCustomerProduct), {
        ...(categoryId === undefined ? {} : { category_id: categoryId }),
        ...(search === undefined ? {} : { search }),
      });
      const pageProducts = products.slice(offset, offset + limit);
      const nextOffset = offset + pageProducts.length;
      const hasMore = nextOffset < products.length;
      return {
        data: {
          products: pageProducts,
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
      const scope = resolveCatalogScope(request.headers);
      if (!scope.ok) {
        return reply.code(scope.status).send({
          error: { code: scope.code, detail: scope.detail },
        });
      }

      const product = scope.products
        .map(toCustomerProduct)
        .find((candidate) => candidate.id === request.params.product_id);
      if (!product) {
        return reply.code(404).send({
          error: {
            code: "catalog_product_not_found",
            detail: "No customer Product exists for this Product identity in this store scope",
          },
        });
      }

      return { data: { product } };
    },
  );
}
