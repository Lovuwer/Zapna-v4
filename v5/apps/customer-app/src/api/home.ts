import type { Category } from './types';

/** A home-grid tile resolved to its display fields plus the route it navigates to. */
export interface ResolvedGridTile {
  id: string;
  name: string;
  image: string;
  categoryId: string;
  /** '' when the tile is a top-level category (no subcategory filter). */
  subcategoryId: string;
}

/**
 * Resolves a home categoryGrid section's ids (which may reference either a top-level
 * category or a subcategory) to renderable tiles, preserving the section's order and
 * dropping unknown ids. Home sections carry 8 ids → two full rows of 4 (W3-2); pulling
 * from the subcategory pool keeps every section densely filled. Pure/testable.
 */
export function resolveGridTiles(categories: Category[], ids: string[]): ResolvedGridTile[] {
  const index = new Map<string, ResolvedGridTile>();
  for (const c of categories) {
    index.set(c.id, { id: c.id, name: c.name, image: c.image, categoryId: c.id, subcategoryId: '' });
    for (const s of c.subcategories) {
      index.set(s.id, {
        id: s.id,
        name: s.name,
        image: s.image,
        categoryId: c.id,
        subcategoryId: s.id,
      });
    }
  }
  const out: ResolvedGridTile[] = [];
  for (const id of ids) {
    const tile = index.get(id);
    if (tile) out.push(tile);
  }
  return out;
}
