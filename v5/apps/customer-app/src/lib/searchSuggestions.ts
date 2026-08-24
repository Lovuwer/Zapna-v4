// src/lib/searchSuggestions.ts
// Autosuggest tree for the search screen, derived purely from the catalog
// (reference: Instamart autosuggest — brand parent with indented children, plain
// query rows with a magnifier tile, collection rows in blue, MORE SUGGESTIONS split).

import type { Product } from '../api/types';

export type SuggestionKind = 'brand' | 'product' | 'collection' | 'query';

export interface SearchSuggestion {
  key: string;
  /** Query submitted when the row is tapped. */
  term: string;
  kind: SuggestionKind;
  image?: string;
  productId?: string;
  collectionId?: string;
  /** Indented rows under a brand parent (rendered with a connector line). */
  children?: SearchSuggestion[];
  /** The single promoted row — accent label + insert-arrow (reference: one per list). */
  trending?: boolean;
  /** Optional provider-owned disclosure; the local fixture does not fabricate ads. */
  sponsored?: boolean;
}

export interface SuggestionGroups {
  primary: SearchSuggestion[];
  /** Rendered under a "MORE SUGGESTIONS" divider. */
  more: SearchSuggestion[];
}

export interface CollectionRef {
  id: string;
  name: string;
  image?: string;
  children?: CollectionRef[];
}

interface BuildSuggestionOptions {
  /** Products were already ranked by the shared catalog matcher (aliases included). */
  productsAreMatches?: boolean;
}

/**
 * Split a label around the first case-insensitive occurrence of the typed query.
 * The matched part renders regular; everything else renders bold (reference
 * behavior — "Sprite **Zero**", "**Kerala** Snacks").
 */
export function splitByQuery(
  label: string,
  query: string
): { text: string; bold: boolean }[] {
  const q = query.trim();
  if (!q) return [{ text: label, bold: false }];
  const at = label.toLowerCase().indexOf(q.toLowerCase());
  if (at < 0) return [{ text: label, bold: true }];
  const parts: { text: string; bold: boolean }[] = [];
  if (at > 0) parts.push({ text: label.slice(0, at), bold: true });
  parts.push({ text: label.slice(at, at + q.length), bold: false });
  if (at + q.length < label.length) {
    parts.push({ text: label.slice(at + q.length), bold: true });
  }
  return parts;
}

const PRIMARY_MAX = 4;
const MORE_MAX = 4;
const BRAND_CHILDREN_MAX = 7;
const COLLECTION_CHILDREN_MAX = 4;

export function buildSuggestions(
  query: string,
  products: readonly Product[],
  collections: readonly CollectionRef[] = [],
  options: BuildSuggestionOptions = {}
): SuggestionGroups {
  const q = query.trim().toLowerCase();
  if (!q) return { primary: [], more: [] };

  const flat: SearchSuggestion[] = [];

  // Brand block: first brand whose name starts with the query gets a parent row
  // with its products indented beneath it.
  const brand = products
    .map((p) => p.brand)
    .find((b): b is string => !!b && b.toLowerCase().startsWith(q));
  if (brand) {
    const branded = products.filter((p) => p.brand === brand);
    flat.push({
      key: `brand:${brand}`,
      term: brand,
      kind: 'brand',
      image: branded[0]?.images[0],
      productId: branded[0]?.id,
      children: branded.slice(0, BRAND_CHILDREN_MAX).map((p) => ({
        key: `brand-product:${p.id}`,
        term: p.name,
        kind: 'product',
        image: p.images[0],
        productId: p.id,
      })),
    });
  }

  // Collection rows (categories/subcategories). Only the FIRST match is the promoted
  // "trending" row (accent + insert-arrow); the rest render as plain dark rows.
  let promoted = false;
  for (const c of collections) {
    if (c.name.toLowerCase().includes(q)) {
      flat.push({
        key: `collection:${c.id}`,
        term: c.name,
        kind: 'collection',
        image: c.image,
        collectionId: c.id,
        trending: !promoted,
        children: c.children?.slice(0, COLLECTION_CHILDREN_MAX).map((child) => ({
          key: `collection-child:${child.id}`,
          term: child.name,
          kind: 'collection',
          image: child.image,
          collectionId: child.id,
        })),
      });
      promoted = true;
    }
  }

  // Plain product-name matches not already covered by the brand block.
  for (const p of products) {
    if (brand && p.brand === brand) continue;
    if (options.productsAreMatches || p.name.toLowerCase().includes(q)) {
      flat.push({
        key: `product:${p.id}`,
        term: p.name,
        kind: 'product',
        image: p.images[0],
        productId: p.id,
      });
    }
  }

  // A nested recycler is the complete primary block; sibling rows begin below the
  // divider instead of crowding the parent/connector group.
  const nestedPrimary = !!flat[0]?.children?.length;
  const primary = nestedPrimary ? flat.slice(0, 1) : flat.slice(0, PRIMARY_MAX);
  const more = nestedPrimary
    ? flat.slice(1, 1 + MORE_MAX)
    : flat.slice(PRIMARY_MAX, PRIMARY_MAX + MORE_MAX);
  return { primary, more };
}
