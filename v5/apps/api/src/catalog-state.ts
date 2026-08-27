export type StoreListingSourceFacts = Readonly<{
  sourceProductIdentity: string;
  itemCode: string | null;
  barcode: string | null;
  rawName: string;
  sellingPricePaise: number;
  mrpPaise: number | null;
  stockQuantity: number;
  onlineStockQuantity: number;
  available: boolean;
}>;

export interface CatalogVariantRecord {
  id: string;
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
  packBaseQuantity?: number;
  /** Store-private source/commerce evidence; never serialized by the customer catalog. */
  source?: StoreListingSourceFacts;
}

export interface CatalogProductRecord {
  id: string;
  name: string;
  images: readonly string[];
  categoryId: string;
  subcategoryId?: string;
  etaMins: number;
  brand?: string;
  isVeg?: boolean;
  tagline?: string;
  variants: readonly CatalogVariantRecord[];
}

type ScopeKey = string;

export type CatalogState = Readonly<{
  readScope(storeId: string, outletId: string): readonly CatalogProductRecord[] | null;
  replaceScope(storeId: string, outletId: string, products: readonly CatalogProductRecord[]): void;
}>;

function scopeKey(storeId: string, outletId: string): ScopeKey {
  return `${storeId.length}:${storeId}${outletId.length}:${outletId}`;
}

export function createCatalogState(): CatalogState {
  const scopes = new Map<ScopeKey, readonly CatalogProductRecord[]>();
  return {
    readScope(storeId, outletId) {
      return scopes.get(scopeKey(storeId, outletId)) ?? null;
    },
    replaceScope(storeId, outletId, products) {
      scopes.set(scopeKey(storeId, outletId), products.map((product) => ({
        ...product,
        images: [...product.images],
        variants: product.variants.map((variant) => ({
          ...variant,
          ...(variant.source ? { source: { ...variant.source } } : {}),
        })),
      })));
    },
  };
}
