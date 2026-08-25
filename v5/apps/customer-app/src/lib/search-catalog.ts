import type { Category, Product } from '../api/types';

const QUERY_ALIASES: Readonly<Record<string, readonly string[]>> = {
  sprite: ['lime soda'],
  'sprite zero': ['lime soda'],
  'shower gel': ['body wash'],
};

function aliasTerms(query: string): string[] {
  if (query.length < 3) return [];
  const matches = Object.entries(QUERY_ALIASES)
    .filter(([alias]) => alias.startsWith(query) || query.startsWith(alias))
    .flatMap(([, terms]) => terms);
  return [...new Set(matches)];
}

export function normalizeSearchText(value: string): string {
  return value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim()
    .replace(/\s+/g, ' ');
}

function phraseScore(field: string | undefined, term: string, weight: number): number {
  const normalized = normalizeSearchText(field ?? '');
  if (!normalized) return 0;
  if (normalized === term) return weight + 120;
  if (normalized.startsWith(term)) return weight + 80;
  if (normalized.includes(term)) return weight + 50;
  const tokens = term.split(' ');
  return tokens.every((token) => normalized.includes(token)) ? weight : 0;
}

function categoryNames(categories: readonly Category[]): {
  categoriesById: ReadonlyMap<string, string>;
  subcategoriesById: ReadonlyMap<string, string>;
} {
  const categoriesById = new Map<string, string>();
  const subcategoriesById = new Map<string, string>();
  for (const category of categories) {
    categoriesById.set(category.id, category.name);
    for (const subcategory of category.subcategories) {
      subcategoriesById.set(subcategory.id, subcategory.name);
    }
  }
  return { categoriesById, subcategoriesById };
}

/**
 * Scores the complete customer-facing catalog vocabulary. The result ordering is
 * deterministic, so a local fixture can stand behind the same page contracts as a
 * remote Search service without making the screen own ranking logic.
 */
export function searchCatalog(
  query: string,
  products: readonly Product[],
  categories: readonly Category[]
): Product[] {
  const normalizedQuery = normalizeSearchText(query);
  if (!normalizedQuery) return [];

  const terms = [normalizedQuery, ...aliasTerms(normalizedQuery)];
  const { categoriesById, subcategoriesById } = categoryNames(categories);

  return products
    .map((product, index) => {
      const subcategoryName = product.subcategoryId
        ? subcategoriesById.get(product.subcategoryId)
        : undefined;
      const score = Math.max(
        ...terms.map((term, termIndex) => {
          const aliasPenalty = termIndex === 0 ? 0 : 100;
          return (
            Math.max(
              phraseScore(product.id, term, 900),
              phraseScore(product.name, term, 800),
              phraseScore(product.brand, term, 700),
              phraseScore(product.tagline, term, 500),
              phraseScore(subcategoryName, term, 350),
              phraseScore(categoriesById.get(product.categoryId), term, 300)
            ) - aliasPenalty
          );
        })
      );
      return { product, index, score };
    })
    .filter((entry) => entry.score > 0)
    .sort((a, b) => b.score - a.score || a.index - b.index)
    .map((entry) => entry.product);
}
