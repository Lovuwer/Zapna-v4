import { ApiError, fakeFetch } from './client';
import categoriesFixture from './fixtures/categories.json';
import productsFixture from './fixtures/products.json';
import sidebarsFixture from './fixtures/sidebars.json';
import type { Category, Product, Subcategory } from './types';
import { searchCatalog } from '../lib/search-catalog';

const categoriesData = categoriesFixture as Category[];
const productsData = productsFixture as Product[];
const sidebarsData = sidebarsFixture as Record<string, Subcategory[]>;

export function getCategories(): Promise<Category[]> {
  return fakeFetch(categoriesData);
}

/** Synchronous taxonomy resolution shared by the client metadata fetch and control plane. */
export function resolveCategory(id: string, categories: Category[] = categoriesData): Category | null {
  const category = categories.find((entry) => entry.id === id);
  if (category) return category;

  for (const parent of categories) {
    const subcategory = parent.subcategories.find((entry) => entry.id === id);
    if (subcategory) {
      const sidebar =
        sidebarsData[id]?.map((entry) => ({ ...entry })) ?? [
          subcategory,
          ...parent.subcategories.filter((entry) => entry.id !== id),
        ];
      return {
        id: subcategory.id,
        name: subcategory.name,
        image: subcategory.image,
        subcategories: [],
        sidebar,
      };
    }
  }

  for (const entries of Object.values(sidebarsData)) {
    const entry = entries.find((candidate) => candidate.id === id);
    if (entry) {
      return {
        id: entry.id,
        name: entry.name,
        image: entry.image,
        subcategories: [],
        sidebar: entries.map((candidate) => ({ ...candidate })),
      };
    }
  }

  return null;
}

/**
 * Resolves root categories, subcategory-owned PLPs, and curated sidebar entries.
 * The async wrapper preserves the catalog fixture latency and clone isolation.
 */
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

/** The one price-drop predicate: the PLP facet count and the PLP filter must not disagree. */
export function hasPriceDrop(product: Product): boolean {
  const variant = product.variants[0];
  return variant !== undefined && variant.price < variant.mrp;
}

export type ProductSort = 'price_asc' | 'price_desc' | 'discount';

/** Sorts a copy so the server envelope can keep the same fixture item references. */
export function sortProducts(products: Product[], sort?: ProductSort): Product[] {
  if (!sort) return products;
  return [...products].sort((a, b) => {
    if (sort === 'price_asc') return (a.variants[0]?.price ?? 0) - (b.variants[0]?.price ?? 0);
    if (sort === 'price_desc') return (b.variants[0]?.price ?? 0) - (a.variants[0]?.price ?? 0);
    return discountOf(b) - discountOf(a);
  });
}

/** A curated rail entry lists an explicit slice of its owner's products (`Subcategory.productIds`). */
function curatedProductIds(id: string): string[] | undefined {
  for (const entries of Object.values(sidebarsData)) {
    const entry = entries.find((candidate) => candidate.id === id);
    if (entry?.productIds) return entry.productIds;
  }
  return undefined;
}

/** Pure listing selection shared by the fixture API and control-plane assembler. */
export function selectCategoryProducts(
  allProducts: Product[],
  categoryId: string,
  subcategoryId?: string
): Product[] {
  // Curated entries are not a level the catalogue tags, so the `subcategoryId` filter below finds
  // nothing for them — every curated rail tile navigated to an empty grid until this branch.
  const curated = curatedProductIds(subcategoryId ?? categoryId);
  if (curated) return allProducts.filter((product) => curated.includes(product.id));
  if (subcategoryId) return allProducts.filter((product) => product.subcategoryId === subcategoryId);
  const field = categoriesData.some((category) => category.id === categoryId)
    ? 'categoryId'
    : 'subcategoryId';
  return allProducts.filter((product) => product[field] === categoryId);
}

export async function getCategoryProducts(
  categoryId: string,
  opts?: { subcategoryId?: string; sort?: ProductSort }
): Promise<Product[]> {
  const products = await fakeFetch(productsData);
  return sortProducts(selectCategoryProducts(products, categoryId, opts?.subcategoryId), opts?.sort);
}

export function getAllProducts(): Promise<Product[]> {
  return fakeFetch(productsData);
}

/** Catalog-wide ranked search. Search pages use `api/search` for paging and facets. */
export async function searchProducts(query: string): Promise<Product[]> {
  if (!query.trim()) return [];
  const products = await fakeFetch(productsData);
  return searchCatalog(query, products, categoriesData);
}

export async function getProduct(id: string): Promise<Product> {
  const products = await fakeFetch(productsData);
  const product = products.find((entry) => entry.id === id);
  if (!product) throw new ApiError('not_found');
  return product;
}

export async function getProductsByIds(ids: string[]): Promise<Product[]> {
  const products = await fakeFetch(productsData);
  const byId = new Map(products.map((product) => [product.id, product]));
  return ids.flatMap((id) => {
    const product = byId.get(id);
    return product ? [product] : [];
  });
}
